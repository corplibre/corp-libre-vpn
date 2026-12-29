// SPDX-License-Identifier: Apache-2.0

package ursp

import (
	"bytes"
	"encoding/hex"
	"reflect"
	"testing"
)

var plmn = PLMN{MCC: "001", MNC: "01"}

// Hand-assembled from TS 24.501 figures D.6.2.x and TS 24.526 figures 5.2.x:
// one match-all rule to S-NSSAI 1/010203, DNN "internet".
func TestCommandVector(t *testing.T) {
	rules := []Rule{{Precedence: 255, Traffic: Traffic{MatchAll: true},
		Routes: []Route{{Precedence: 1, SNSSAI: &SNSSAI{SST: 1, SD: "010203"}, DNN: "internet"}}}}
	got, err := MarshalCommand(0x80, []Section{{PLMN: plmn, UPSC: 1, Rules: rules}})
	if err != nil {
		t.Fatal(err)
	}
	want, _ := hex.DecodeString("8001" + // PTI, MANAGE UE POLICY COMMAND
		"002a" + // list length
		"0028" + "00f110" + // sublist length, PLMN 001/01
		"0023" + "0001" + // instruction length, UPSC
		"001f" + "01" + // part length, type URSP
		"001c" + "ff" + // rule length, rule precedence
		"0001" + "01" + // traffic descriptor: match-all
		"0016" + // route selection descriptor list length
		"0014" + "01" + "0011" + // descriptor length, precedence, contents length
		"020401010203" + // S-NSSAI 1/010203
		"040908696e7465726e6574") // DNN "internet"
	if !bytes.Equal(got, want) {
		t.Fatalf("got  %x\nwant %x", got, want)
	}
	m, err := Unmarshal(got)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(m.Sections[0].Rules, rules) || m.Sections[0].PLMN != plmn {
		t.Fatalf("round trip: %+v", m.Sections)
	}
}

func TestRoundTripAllComponents(t *testing.T) {
	rules := []Rule{
		{Precedence: 1, Traffic: Traffic{
			Apps:       []OSApp{{OSID: AndroidOSID, AppID: "ENTERPRISE"}},
			IPv4:       []string{"172.22.0.0/24", "10.0.0.1/32"},
			Protocols:  []uint8{17},
			Ports:      []uint16{5060},
			PortRanges: []PortRange{{10000, 20000}},
			DNNs:       []string{"ims"},
			FQDNs:      []string{"ims.mnc001.mcc001.3gppnetwork.org"},
			ConnCaps:   []string{"ims", "internet"},
		}, Routes: []Route{
			{Precedence: 1, SSCMode: 1, SNSSAI: &SNSSAI{SST: 1}, DNN: "ims", PDUSessionType: 1, PreferredAccess: 2},
			{Precedence: 2, NonSeamless: true},
		}},
	}
	b, err := MarshalRules(rules)
	if err != nil {
		t.Fatal(err)
	}
	got, ignored, err := UnmarshalRules(b)
	if err != nil || ignored != 0 || !reflect.DeepEqual(got, rules) {
		t.Fatalf("%v %d\n%+v", err, ignored, got)
	}
}

func TestUnknownComponentIgnoresOnlyThatRule(t *testing.T) {
	good, err := MarshalRules([]Rule{{Precedence: 9, Traffic: Traffic{MatchAll: true},
		Routes: []Route{{Precedence: 1, DNN: "internet"}}}})
	if err != nil {
		t.Fatal(err)
	}
	// precedence 1, traffic descriptor of spare type 0xEE, empty route list
	bad := []byte{0x00, 0x06, 0x01, 0x00, 0x01, 0xEE, 0x00, 0x00}
	rules, ignored, err := UnmarshalRules(append(bad, good...))
	if err != nil || ignored != 1 || len(rules) != 1 || rules[0].Precedence != 9 {
		t.Fatalf("%v %d %+v", err, ignored, rules)
	}
}

func TestTruncatedAndGarbageDoNotPanic(t *testing.T) {
	p, err := LoadPolicy("example-policy.yaml")
	if err != nil {
		t.Fatal(err)
	}
	s, ok := p.SectionFor("imsi-001010000000077")
	if !ok {
		t.Fatal("no section")
	}
	msg, err := MarshalCommand(0x80, []Section{s})
	if err != nil {
		t.Fatal(err)
	}
	for i := range msg {
		Unmarshal(msg[:i])
		c := append([]byte(nil), msg...)
		c[i] ^= 0xFF
		Unmarshal(c)
	}
	if _, err := Unmarshal(msg[:len(msg)-1]); err == nil {
		t.Fatal("truncated command accepted")
	}
}

func TestStateRejectComplete(t *testing.T) {
	b, err := MarshalStateIndication(1, []UPSI{{plmn, 1}, {plmn, 7}}, []string{AndroidOSID})
	if err != nil {
		t.Fatal(err)
	}
	m, err := Unmarshal(b)
	if err != nil || len(m.UPSIs) != 2 || m.UPSIs[1].UPSC != 7 || m.OSIDs[0] != AndroidOSID {
		t.Fatalf("%v %+v", err, m)
	}
	if m, err = Unmarshal([]byte{1, 4, 0, 0, 1, 0}); err != nil || len(m.UPSIs) != 0 {
		t.Fatalf("empty state indication: %v %+v", err, m)
	}
	b, err = MarshalReject(0x81, []Failure{{PLMN: plmn, UPSC: 1, Order: 1}})
	if err != nil {
		t.Fatal(err)
	}
	if m, err = Unmarshal(b); err != nil || m.Failed[0].Cause != 0x6F || m.PTI != 0x81 {
		t.Fatalf("%v %+v", err, m)
	}
	if m, err = Unmarshal(MarshalComplete(0x82)); err != nil || m.Type != MsgManageComplete {
		t.Fatalf("%v %+v", err, m)
	}
}
