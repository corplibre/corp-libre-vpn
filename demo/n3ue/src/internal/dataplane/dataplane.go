package dataplane

import (
	"context"
	"encoding/binary"
	"errors"
	"net"
	"net/netip"
	"sync"
	"sync/atomic"
	"time"

	"golang.zx2c4.com/wireguard/tun"
	"golang.zx2c4.com/wireguard/tun/netstack"
)

// Device carries the IP packets of a PDU session to and from the applications.
type Device interface {
	Read(b []byte) (int, error)
	Write(b []byte) error
}

// PDU describes an established PDU session.
type PDU struct {
	Address net.IP
	QFI     uint8
	up      net.IP // N3IWF user plane address inside the tunnel
	sa      *SA
}

var (
	// Protect, when set, keeps a socket out of the VPN it carries (Android VpnService.protect).
	Protect func(fd int) bool
	// Errorf receives the reasons packets were dropped.
	Errorf = func(string, ...any) {}

	mu        sync.RWMutex
	bySPI     = map[uint32]*SA{}
	signal    *SA
	inner     net.IP // address of this UE inside the signalling tunnel
	conn      *net.UDPConn
	peer      *net.UDPAddr
	stack     tun.Device
	stackNet  *netstack.Net
	pduQueue  []*SA // user plane SAs not yet bound to a PDU session
	sessions  []*PDU
	device    Device
	onPDU     = func(PDU) {}
	ipID      uint16
	stopAlive chan struct{}
	sockets   []int
)

// Socket hands the NAT-T socket to Protect; call it for every UDP socket of IKE.
func Socket(c *net.UDPConn) {
	raw, err := c.SyscallConn()
	if err != nil {
		return
	}
	_ = raw.Control(func(fd uintptr) {
		mu.Lock()
		sockets = append(sockets, int(fd))
		mu.Unlock()
		if Protect != nil && !Protect(int(fd)) {
			Errorf("could not protect socket %d", int(fd))
		}
	})
}

// Sockets lists the file descriptors of the IKE and ESP sockets.
func Sockets() []int {
	mu.RLock()
	defer mu.RUnlock()
	return append([]int(nil), sockets...)
}

// NATT sets the socket and peer that carry ESP, and keeps the NAT binding open.
func NATT(c *net.UDPConn, p *net.UDPAddr) {
	mu.Lock()
	defer mu.Unlock()
	conn, peer = c, p
	if stopAlive != nil {
		return
	}
	stopAlive = make(chan struct{})
	go func(stop chan struct{}) {
		t := time.NewTicker(20 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
				mu.RLock()
				c, p := conn, peer
				mu.RUnlock()
				if c != nil {
					_, _ = c.WriteToUDP([]byte{0xff}, p)
				}
			}
		}
	}(stopAlive)
}

// Signalling installs the SA that carries NAS over TCP and starts the inner TCP stack.
func Signalling(sa *SA, address net.IP) error {
	ip, ok := netip.AddrFromSlice(address.To4())
	if !ok {
		return errors.New("inner address is not IPv4")
	}
	dev, n, err := netstack.CreateNetTUN([]netip.Addr{ip}, nil, 1300)
	if err != nil {
		return err
	}
	mu.Lock()
	defer mu.Unlock()
	signal, inner, stack, stackNet = sa, address.To4(), dev, n
	bySPI[sa.in.spi] = sa
	go func() {
		bufs, sizes := [][]byte{make([]byte, 2048)}, []int{0}
		for {
			if _, err := dev.Read(bufs, sizes, 0); err != nil {
				return
			}
			send(sa, bufs[0][:sizes[0]])
		}
	}()
	return nil
}

// Dial opens the NAS connection to the N3IWF through the signalling SA.
func Dial(ctx context.Context, address string) (net.Conn, error) {
	mu.RLock()
	n := stackNet
	mu.RUnlock()
	if n == nil {
		return nil, errors.New("no signalling SA")
	}
	ap, err := netip.ParseAddrPort(address)
	if err != nil {
		return nil, err
	}
	return n.DialContextTCPAddrPort(ctx, ap)
}

// UserPlane installs a child SA created by the N3IWF for a PDU session.
func UserPlane(sa *SA) {
	mu.Lock()
	defer mu.Unlock()
	bySPI[sa.in.spi] = sa
	pduQueue = append(pduQueue, sa)
}

// Bind ties the oldest unbound user plane SA to an accepted PDU session.
func Bind(address, up net.IP, qfi uint8) error {
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		mu.Lock()
		if len(pduQueue) > 0 {
			break
		}
		mu.Unlock()
		if time.Now().After(deadline) {
			return errors.New("no user plane SA for the PDU session")
		}
	}
	p := &PDU{Address: address.To4(), QFI: qfi, up: append(net.IP(nil), up.To4()...), sa: pduQueue[0]}
	pduQueue = pduQueue[1:]
	sessions = append(sessions, p)
	notify := onPDU
	mu.Unlock()
	notify(*p)
	return nil
}

// OnPDU sets the function called when a PDU session is ready.
func OnPDU(f func(PDU)) {
	mu.Lock()
	defer mu.Unlock()
	onPDU = f
}

// Bytes of the applications' packets carried since the last Attach.
var received, sent atomic.Int64

// Traffic returns how much the applications have received and sent.
func Traffic() (rx, tx int64) { return received.Load(), sent.Load() }

// Attach connects the applications' packets to the PDU session with the given source address.
func Attach(d Device) {
	mu.Lock()
	device = d
	mu.Unlock()
	received.Store(0)
	sent.Store(0)
	go func() {
		b := make([]byte, 2048)
		for {
			n, err := d.Read(b)
			if err != nil {
				return
			}
			uplink(b[:n])
		}
	}()
}

func uplink(pkt []byte) {
	if len(pkt) < 20 || pkt[0]>>4 != 4 {
		return // IPv4 only
	}
	src := net.IP(pkt[12:16])
	mu.RLock()
	var p *PDU
	for _, s := range sessions {
		if s.Address.Equal(src) {
			p = s
		}
	}
	from := inner
	ipID++
	id := ipID
	mu.RUnlock()
	if p == nil {
		return
	}
	// Outer IPv4 (UE to N3IWF UP address) and GRE with the QFI in the key.
	sent.Add(int64(len(pkt)))
	out := make([]byte, 28+len(pkt))
	out[0], out[8], out[9] = 0x45, 64, 47
	binary.BigEndian.PutUint16(out[2:], uint16(len(out)))
	binary.BigEndian.PutUint16(out[4:], id)
	copy(out[12:16], from)
	copy(out[16:20], p.up)
	binary.BigEndian.PutUint16(out[10:], checksum(out[:20]))
	out[20] = 0x20 // key present
	binary.BigEndian.PutUint16(out[22:], 0x0800)
	binary.BigEndian.PutUint32(out[24:], uint32(p.QFI&0x3f)<<24)
	copy(out[28:], pkt)
	send(p.sa, out)
}

func checksum(b []byte) uint16 {
	var sum uint32
	for i := 0; i+1 < len(b); i += 2 {
		sum += uint32(binary.BigEndian.Uint16(b[i:]))
	}
	for sum > 0xffff {
		sum = sum>>16 + sum&0xffff
	}
	return ^uint16(sum)
}

func send(sa *SA, pkt []byte) {
	out, err := sa.Seal(pkt)
	if err != nil {
		Errorf("seal: %v", err)
		return
	}
	mu.RLock()
	c, p := conn, peer
	mu.RUnlock()
	if c == nil {
		return // the session ended while the packet was on its way
	}
	if _, err := c.WriteToUDP(out, p); err != nil {
		Errorf("send ESP: %v", err)
	}
}

// Inbound handles an ESP packet received on the NAT-T socket.
func Inbound(pkt []byte) {
	if len(pkt) < 8 {
		return
	}
	mu.RLock()
	sa := bySPI[binary.BigEndian.Uint32(pkt)]
	dev, app, sig := stack, device, signal
	mu.RUnlock()
	if sa == nil {
		Errorf("ESP for an unknown SPI")
		return
	}
	ip, err := sa.Open(pkt)
	if err != nil {
		Errorf("open: %v", err)
		return
	}
	if len(ip) < 20 || ip[0]>>4 != 4 {
		return
	}
	switch {
	case ip[9] == 6 && sa == sig:
		if _, err := dev.Write([][]byte{ip}, 0); err != nil {
			Errorf("inner stack: %v", err)
		}
	case ip[9] == 47 && app != nil:
		if payload := degre(ip[int(ip[0]&0x0f)*4:]); payload != nil {
			received.Add(int64(len(payload)))
			if err := app.Write(payload); err != nil {
				Errorf("write packet: %v", err)
			}
		}
	}
}

// degre returns the IPv4 packet carried in a GRE packet, or nil.
func degre(g []byte) []byte {
	if len(g) < 4 || binary.BigEndian.Uint16(g[2:]) != 0x0800 {
		return nil
	}
	n := 4
	for _, bit := range []byte{0x80, 0x20, 0x10} { // checksum, key, sequence
		if g[0]&bit != 0 {
			n += 4
		}
	}
	if len(g) <= n {
		return nil
	}
	return g[n:]
}

// Reset drops every SA and session.
func Reset() {
	mu.Lock()
	defer mu.Unlock()
	if stopAlive != nil {
		close(stopAlive)
		stopAlive = nil
	}
	if stack != nil {
		_ = stack.Close()
	}
	bySPI, signal, stack, stackNet, pduQueue, sessions, device = map[uint32]*SA{}, nil, nil, nil, nil, nil, nil
	sockets, conn, peer = nil, nil, nil
}
