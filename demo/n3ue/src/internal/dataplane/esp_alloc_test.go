package dataplane

import (
	"testing"

	ike_message "github.com/free5gc/ike/message"
)

func BenchmarkSeal(b *testing.B) {
	k := make([]byte, 32)
	m := make([]byte, 20)
	sa, err := NewSA(Keys{InSPI: 1, OutSPI: 2, EncrID: ike_message.ENCR_AES_CBC, IntegID: ike_message.AUTH_HMAC_SHA1_96,
		InEncr: k, InInteg: m, OutEncr: k, OutInteg: m})
	if err != nil {
		b.Fatal(err)
	}
	pkt := make([]byte, 1200)
	b.ReportAllocs()
	for b.Loop() {
		if _, err := sa.Seal(pkt); err != nil {
			b.Fatal(err)
		}
	}
}
