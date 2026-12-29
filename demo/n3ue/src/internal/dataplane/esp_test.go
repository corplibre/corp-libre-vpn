package dataplane

import (
	"bytes"
	"testing"

	ike_message "github.com/free5gc/ike/message"
)

func pair(t *testing.T, esn bool) (*SA, *SA) {
	k := func(n int, c byte) []byte { return bytes.Repeat([]byte{c}, n) }
	a := Keys{InSPI: 1, OutSPI: 2, EncrID: ike_message.ENCR_AES_CBC, IntegID: ike_message.AUTH_HMAC_SHA1_96,
		InEncr: k(32, 1), InInteg: k(20, 2), OutEncr: k(32, 3), OutInteg: k(20, 4), ExtendedSeqNumbers: esn}
	b := a
	b.InSPI, b.OutSPI = a.OutSPI, a.InSPI
	b.InEncr, b.InInteg, b.OutEncr, b.OutInteg = a.OutEncr, a.OutInteg, a.InEncr, a.InInteg
	x, err := NewSA(a)
	if err != nil {
		t.Fatal(err)
	}
	y, err := NewSA(b)
	if err != nil {
		t.Fatal(err)
	}
	return x, y
}

func TestSealOpen(t *testing.T) {
	for _, esn := range []bool{false, true} {
		a, b := pair(t, esn)
		for n := 20; n < 60; n++ {
			in := bytes.Repeat([]byte{0x45}, n)
			p, err := a.Seal(in)
			if err != nil {
				t.Fatal(err)
			}
			got, err := b.Open(p)
			if err != nil || !bytes.Equal(got, in) {
				t.Fatalf("esn %v len %d: %v", esn, n, err)
			}
			if _, err := b.Open(p); err == nil {
				t.Fatal("replay accepted")
			}
			p[len(p)-1] ^= 1
			if _, err := a.Open(p); err == nil {
				t.Fatal("tampered packet accepted")
			}
		}
	}
}

func TestDegre(t *testing.T) {
	g := []byte{0x20, 0, 0x08, 0, 1, 0, 0, 0, 0x45, 0}
	if got := degre(g); !bytes.Equal(got, []byte{0x45, 0}) {
		t.Fatalf("got %x", got)
	}
}
