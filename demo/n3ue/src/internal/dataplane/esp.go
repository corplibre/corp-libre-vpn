// Package dataplane replaces the kernel parts of n3iwue (XFRM, GRE, VRF) with code that runs in an
// unprivileged process: ESP in tunnel mode, carried in the NAT-T UDP socket, and GRE for PDU sessions.
package dataplane

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"hash"
	"sync"

	ike_message "github.com/free5gc/ike/message"
)

// direction holds one unidirectional ESP security association.
type direction struct {
	spi    uint32
	block  cipher.Block
	mac    func() hash.Hash
	macKey []byte
	icvLen int
	macs   sync.Pool
}

func newDirection(spi uint32, encrID uint16, encrKey []byte, integID uint16, integKey []byte) (*direction, error) {
	if encrID != ike_message.ENCR_AES_CBC {
		return nil, errors.New("unsupported ESP encryption")
	}
	block, err := aes.NewCipher(encrKey)
	if err != nil {
		return nil, err
	}
	d := &direction{spi: spi, block: block, macKey: append([]byte(nil), integKey...)}
	switch integID {
	case ike_message.AUTH_HMAC_SHA1_96:
		d.mac, d.icvLen = sha1.New, 12
	case ike_message.AUTH_HMAC_MD5_96:
		d.mac, d.icvLen = md5.New, 12
	case ike_message.AUTH_HMAC_SHA2_256_128:
		d.mac, d.icvLen = sha256.New, 16
	default:
		return nil, errors.New("unsupported ESP integrity")
	}
	return d, nil
}

// icv appends the integrity value of data to dst. The HMAC state is reused: making one per packet
// was a large part of the garbage of the data path, and an iOS extension has little memory.
func (d *direction) icv(dst, data []byte, esnHigh *uint32) []byte {
	h, _ := d.macs.Get().(hash.Hash)
	if h == nil {
		h = hmac.New(d.mac, d.macKey)
	}
	defer d.macs.Put(h)
	h.Reset()
	h.Write(data)
	if esnHigh != nil {
		var b [4]byte
		binary.BigEndian.PutUint32(b[:], *esnHigh)
		h.Write(b[:])
	}
	var sum [64]byte
	return append(dst, h.Sum(sum[:0])[:d.icvLen]...)
}

// SA is a pair of ESP security associations (one child SA).
type SA struct {
	in, out *direction
	esn     bool

	mu      sync.Mutex
	seq     uint64 // last sequence number sent
	highest uint64 // highest sequence number accepted
	window  uint64 // bit n set: highest-n was accepted
}

// Keys are the key material of a child SA as seen by this end.
type Keys struct {
	InSPI, OutSPI      uint32
	EncrID, IntegID    uint16
	InEncr, InInteg    []byte
	OutEncr, OutInteg  []byte
	ExtendedSeqNumbers bool
}

func NewSA(k Keys) (*SA, error) {
	in, err := newDirection(k.InSPI, k.EncrID, k.InEncr, k.IntegID, k.InInteg)
	if err != nil {
		return nil, err
	}
	out, err := newDirection(k.OutSPI, k.EncrID, k.OutEncr, k.IntegID, k.OutInteg)
	if err != nil {
		return nil, err
	}
	return &SA{in: in, out: out, esn: k.ExtendedSeqNumbers}, nil
}

// Seal encapsulates one inner packet (tunnel mode, next header IPv4).
func (s *SA) Seal(inner []byte) ([]byte, error) {
	s.mu.Lock()
	s.seq++
	seq := s.seq
	s.mu.Unlock()
	if !s.esn && seq > 0xffffffff {
		return nil, errors.New("ESP sequence numbers used up")
	}
	d := s.out
	bs := d.block.BlockSize()
	pad := (bs - (len(inner)+2)%bs) % bs
	body := len(inner) + pad + 2
	pkt := make([]byte, 8+bs+body, 8+bs+body+d.icvLen)
	plain := pkt[8+bs:]
	n := copy(plain, inner)
	for i := 1; i <= pad; i++ {
		plain[n] = byte(i)
		n++
	}
	plain[n], plain[n+1] = byte(pad), 4 // 4: IPv4 in IP
	binary.BigEndian.PutUint32(pkt, d.spi)
	binary.BigEndian.PutUint32(pkt[4:], uint32(seq))
	iv := pkt[8 : 8+bs]
	if _, err := rand.Read(iv); err != nil {
		return nil, err
	}
	cipher.NewCBCEncrypter(d.block, iv).CryptBlocks(plain, plain)
	var high *uint32
	if s.esn {
		h := uint32(seq >> 32)
		high = &h
	}
	return d.icv(pkt, pkt, high), nil
}

const replayWindow = 64

// Open checks and decapsulates one ESP packet addressed to this SA.
func (s *SA) Open(pkt []byte) ([]byte, error) {
	d := s.in
	bs := d.block.BlockSize()
	n := len(pkt) - d.icvLen
	if n < 8+2*bs || (n-8-bs)%bs != 0 {
		return nil, errors.New("bad ESP length")
	}
	low := binary.BigEndian.Uint32(pkt[4:])
	s.mu.Lock()
	defer s.mu.Unlock()
	seq := uint64(low)
	var high *uint32
	if s.esn {
		h := uint32(s.highest >> 32)
		// RFC 4303 appendix A, without the rare case of a window that spans two epochs.
		if low < uint32(s.highest) && uint32(s.highest)-low > 1<<31 {
			h++
		}
		high = &h
		seq |= uint64(h) << 32
	}
	if !hmac.Equal(pkt[n:], d.icv(nil, pkt[:n], high)) {
		return nil, errors.New("bad ESP integrity value")
	}
	if seq <= s.highest {
		if back := s.highest - seq; back >= replayWindow || s.window&(1<<back) != 0 {
			return nil, errors.New("replayed ESP packet")
		}
	}
	plain := make([]byte, n-8-bs)
	cipher.NewCBCDecrypter(d.block, pkt[8:8+bs]).CryptBlocks(plain, pkt[8+bs:n])
	pad := int(plain[len(plain)-2])
	if plain[len(plain)-1] != 4 || pad+2 > len(plain) {
		return nil, errors.New("unexpected ESP payload")
	}
	if seq > s.highest {
		s.window = s.window<<(seq-s.highest) | 1
		s.highest = seq
	} else {
		s.window |= 1 << (s.highest - seq)
	}
	return plain[:len(plain)-2-pad], nil
}
