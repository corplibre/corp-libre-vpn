// SPDX-License-Identifier: Apache-2.0

package ursp

// Writes every message type, wrapped in plain NAS transport, as a hex dump for
// text2pcap, so that an independent decoder can check the encoding:
//   URSP_DUMP=messages.hex go test -run Dump

import (
	"encoding/binary"
	"fmt"
	"os"
	"strings"
	"testing"
)

func TestDumpForInterop(t *testing.T) {
	path := os.Getenv("URSP_DUMP")
	if path == "" {
		t.Skip("URSP_DUMP not set")
	}
	rules := []Rule{
		{Precedence: 1, Traffic: Traffic{Apps: []OSApp{{OSID: AndroidOSID, AppID: "ENTERPRISE"}}},
			Routes: []Route{{Precedence: 1, SSCMode: 1, SNSSAI: &SNSSAI{SST: 1, SD: "112233"}, DNN: "internet", PDUSessionType: 1, PreferredAccess: 2}}},
		{Precedence: 2, Traffic: Traffic{IPv4: []string{"172.22.0.0/24"}, Protocols: []uint8{17}, Ports: []uint16{5060},
			PortRanges: []PortRange{{10000, 20000}}, FQDNs: []string{"ims.example.org"}},
			Routes: []Route{{Precedence: 1, NonSeamless: true}}},
		{Precedence: 3, Traffic: Traffic{DNNs: []string{"ims"}, ConnCaps: []string{"ims", "internet"}},
			Routes: []Route{{Precedence: 1, DNN: "ims"}}},
		{Precedence: 255, Traffic: Traffic{MatchAll: true},
			Routes: []Route{{Precedence: 1, SNSSAI: &SNSSAI{SST: 1, SD: "010203"}, DNN: "internet"}}},
	}
	command, err := MarshalCommand(0x80, []Section{{PLMN: plmn, UPSC: 1, Rules: rules}, {PLMN: plmn, UPSC: 7}})
	if err != nil {
		t.Fatal(err)
	}
	state, err := MarshalStateIndication(1, []UPSI{{plmn, 1}}, []string{AndroidOSID})
	if err != nil {
		t.Fatal(err)
	}
	reject, err := MarshalReject(0x80, []Failure{{PLMN: plmn, UPSC: 1, Order: 1}})
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	for i, m := range [][]byte{command, MarshalComplete(0x80), reject, state} {
		msgType := byte(0x68) // DL NAS TRANSPORT
		if i > 0 {
			msgType = 0x67 // UL NAS TRANSPORT
		}
		b := binary.BigEndian.AppendUint16([]byte{0x7e, 0x00, msgType, 0x05}, uint16(len(m)))
		b = append(b, m...)
		for off := 0; off < len(b); off += 16 {
			fmt.Fprintf(&out, "%06x % x\n", off, b[off:min(off+16, len(b))])
		}
	}
	if err := os.WriteFile(path, []byte(out.String()), 0o644); err != nil {
		t.Fatal(err)
	}
}
