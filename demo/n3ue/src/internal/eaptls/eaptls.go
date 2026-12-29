// Package eaptls is a minimal EAP-TLS (RFC 5216 / RFC 9190, TLS 1.3 only) server and peer
// for 5G primary authentication (TS 33.501 Annex B). Fragmentation and session resumption
// are not implemented.
package eaptls

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"slices"
	"time"
)

const (
	CodeRequest  = 1
	CodeResponse = 2
	CodeSuccess  = 3
	CodeFailure  = 4
	Type         = 13 // EAP-TLS

	flagLength = 0x80
	flagMore   = 0x40
	flagStart  = 0x20
)

// Packet builds an EAP-TLS request or response.
func Packet(code, id uint8, start bool, data []byte) []byte {
	p := make([]byte, 6+len(data))
	p[0], p[1], p[4] = code, id, Type
	binary.BigEndian.PutUint16(p[2:], uint16(len(p)))
	if start {
		p[5] = flagStart
	}
	copy(p[6:], data)
	return p
}

// Parse returns the identifier, the start flag and the TLS data of an EAP-TLS packet.
func Parse(p []byte, wantCode uint8) (id uint8, start bool, data []byte, err error) {
	if len(p) < 6 || int(binary.BigEndian.Uint16(p[2:])) != len(p) {
		return 0, false, nil, errors.New("eap-tls: malformed packet")
	}
	if p[0] != wantCode || p[4] != Type {
		return 0, false, nil, fmt.Errorf("eap-tls: unexpected code %d type %d", p[0], p[4])
	}
	flags, data := p[5], p[6:]
	if flags&flagMore != 0 {
		return 0, false, nil, errors.New("eap-tls: fragmentation is not supported")
	}
	if flags&flagLength != 0 {
		if len(data) < 4 {
			return 0, false, nil, errors.New("eap-tls: short length field")
		}
		data = data[4:]
	}
	return p[1], flags&flagStart != 0, data, nil
}

// pipe is a net.Conn that hands TLS records over one EAP round trip at a time.
type pipe struct {
	in   chan []byte
	want chan struct{}
	quit chan struct{}
	buf  []byte
	out  bytes.Buffer
}

func (p *pipe) Read(b []byte) (int, error) {
	if len(p.buf) == 0 {
		select {
		case p.want <- struct{}{}:
		case <-p.quit:
			return 0, io.EOF
		}
		select {
		case p.buf = <-p.in:
		case <-p.quit:
			return 0, io.EOF
		}
	}
	n := copy(b, p.buf)
	p.buf = p.buf[n:]
	return n, nil
}
func (p *pipe) Write(b []byte) (int, error)      { return p.out.Write(b) }
func (p *pipe) Close() error                     { return nil }
func (p *pipe) LocalAddr() net.Addr              { return &net.IPAddr{} }
func (p *pipe) RemoteAddr() net.Addr             { return &net.IPAddr{} }
func (p *pipe) SetDeadline(time.Time) error      { return nil }
func (p *pipe) SetReadDeadline(time.Time) error  { return nil }
func (p *pipe) SetWriteDeadline(time.Time) error { return nil }

// Session is one TLS handshake carried in EAP.
type Session struct {
	p       *pipe
	conn    *tls.Conn
	done    chan error
	started bool
	closed  bool
}

func newSession(mk func(net.Conn) *tls.Conn, run func(*tls.Conn) error) *Session {
	p := &pipe{in: make(chan []byte), want: make(chan struct{}), quit: make(chan struct{})}
	s := &Session{p: p, conn: mk(p), done: make(chan error, 1)}
	go func() { s.done <- run(s.conn) }()
	return s
}

// Step feeds the TLS data received from the other side (nil on the first call) and returns
// what has to be sent back. done is true once the handshake part of this side has finished.
func (s *Session) Step(in []byte) (out []byte, done bool, err error) {
	if s.closed {
		return nil, true, errors.New("eap-tls: session already finished")
	}
	timeout := time.After(10 * time.Second)
	if !s.started {
		s.started = true
		select { // wait until the handshake goroutine asks for input
		case <-s.p.want:
			if in == nil {
				return s.drain(), false, nil
			}
		case err = <-s.done:
			s.closed = true
			return s.drain(), true, err
		case <-timeout:
			return nil, true, errors.New("eap-tls: timeout")
		}
	}
	select {
	case s.p.in <- in:
	case <-timeout:
		return nil, true, errors.New("eap-tls: timeout")
	}
	select {
	case <-s.p.want:
		return s.drain(), false, nil
	case err = <-s.done:
		s.closed = true
		return s.drain(), true, err
	case <-timeout:
		return nil, true, errors.New("eap-tls: timeout")
	}
}

func (s *Session) drain() []byte {
	b := append([]byte(nil), s.p.out.Bytes()...)
	s.p.out.Reset()
	return b
}

// Close releases the handshake goroutine.
func (s *Session) Close() {
	select {
	case <-s.p.quit:
	default:
		close(s.p.quit)
	}
}

// EMSK returns the 64-octet EMSK (RFC 9190 section 2.3). Kausf is its first 32 octets.
func (s *Session) EMSK() ([]byte, error) {
	st := s.conn.ConnectionState()
	k, err := st.ExportKeyingMaterial("EXPORTER_EAP_TLS_Key_Material", []byte{Type}, 128)
	if err != nil {
		return nil, err
	}
	return k[64:], nil
}

func load(caFile, certFile, keyFile string) (*x509.CertPool, tls.Certificate, error) {
	ca, err := os.ReadFile(caFile)
	if err != nil {
		return nil, tls.Certificate{}, err
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(ca) {
		return nil, tls.Certificate{}, errors.New("eap-tls: no CA certificate in " + caFile)
	}
	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	return pool, cert, err
}

// NewServer authenticates a peer whose certificate is signed by the CA and names the SUPI
// (subject CN or a DNS SAN equal to "imsi-<digits>"). Each check (e.g. OCSPCheck) is run
// on the verified certificate and its issuer; any error rejects the peer.
func NewServer(caFile, certFile, keyFile, supi string,
	checks ...func(leaf, issuer *x509.Certificate) error,
) (*Session, error) {
	pool, cert, err := load(caFile, certFile, keyFile)
	if err != nil {
		return nil, err
	}
	cfg := &tls.Config{
		MinVersion:             tls.VersionTLS13,
		CurvePreferences:       []tls.CurveID{tls.X25519, tls.CurveP256}, // keep NAS messages small
		Certificates:           []tls.Certificate{cert},
		ClientAuth:             tls.RequireAndVerifyClientCert,
		ClientCAs:              pool,
		SessionTicketsDisabled: true,
		VerifyConnection: func(cs tls.ConnectionState) error {
			if len(cs.PeerCertificates) == 0 {
				return errors.New("eap-tls: no client certificate")
			}
			leaf := cs.PeerCertificates[0]
			if leaf.Subject.CommonName != supi && !slices.Contains(leaf.DNSNames, supi) {
				return fmt.Errorf("eap-tls: certificate %q does not belong to %s", leaf.Subject.CommonName, supi)
			}
			if len(checks) == 0 {
				return nil
			}
			if len(cs.VerifiedChains) == 0 || len(cs.VerifiedChains[0]) < 2 {
				return errors.New("eap-tls: no issuer for the client certificate")
			}
			for _, check := range checks {
				if err := check(leaf, cs.VerifiedChains[0][1]); err != nil {
					return err
				}
			}
			return nil
		},
	}
	return newSession(
		func(c net.Conn) *tls.Conn { return tls.Server(c, cfg) },
		func(c *tls.Conn) error {
			if err := c.HandshakeContext(context.Background()); err != nil {
				return err
			}
			_, err := c.Write([]byte{0}) // protected success indication, RFC 9190 section 2.5
			return err
		}), nil
}

// NewPeer is the UE side. serverName must match a DNS SAN of the AUSF certificate.
func NewPeer(caFile, certFile, keyFile, serverName string) (*Session, error) {
	pool, cert, err := load(caFile, certFile, keyFile)
	if err != nil {
		return nil, err
	}
	cfg := &tls.Config{
		MinVersion:       tls.VersionTLS13,
		CurvePreferences: []tls.CurveID{tls.X25519, tls.CurveP256},
		Certificates:     []tls.Certificate{cert},
		RootCAs:          pool,
		ServerName:       serverName,
	}
	return newSession(
		func(c net.Conn) *tls.Conn { return tls.Client(c, cfg) },
		func(c *tls.Conn) error {
			if err := c.HandshakeContext(context.Background()); err != nil {
				return err
			}
			b := make([]byte, 1)
			if _, err := io.ReadFull(c, b); err != nil {
				return err
			}
			if b[0] != 0 {
				return errors.New("eap-tls: bad success indication")
			}
			return nil
		}), nil
}
