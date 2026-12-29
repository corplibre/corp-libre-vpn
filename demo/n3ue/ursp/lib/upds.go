// SPDX-License-Identifier: Apache-2.0

package ursp

// UE policy delivery service messages, 3GPP TS 24.501 annex D.

import (
	"encoding/binary"
	"fmt"
)

// Message types (table D.6.1.1).
const (
	MsgManageCommand   = 0x01
	MsgManageComplete  = 0x02
	MsgManageReject    = 0x03
	MsgStateIndication = 0x04
)

const (
	partURSP  = 0x01
	iEIOSID   = 0x41
	causeProt = 0x6F // protocol error, unspecified
)

// PLMN is a mobile country and network code.
type PLMN struct {
	MCC string `yaml:"mcc" json:"mcc"`
	MNC string `yaml:"mnc" json:"mnc"`
}

func (p PLMN) marshal() ([]byte, error) {
	if len(p.MCC) != 3 || (len(p.MNC) != 2 && len(p.MNC) != 3) {
		return nil, fmt.Errorf("ursp: bad PLMN %s/%s", p.MCC, p.MNC)
	}
	for _, c := range p.MCC + p.MNC {
		if c < '0' || c > '9' {
			return nil, fmt.Errorf("ursp: bad PLMN %s/%s", p.MCC, p.MNC)
		}
	}
	d := func(s string, i int) byte { return s[i] - '0' }
	mnc3 := byte(0x0F)
	if len(p.MNC) == 3 {
		mnc3 = d(p.MNC, 2)
	}
	return []byte{
		d(p.MCC, 1)<<4 | d(p.MCC, 0),
		mnc3<<4 | d(p.MCC, 2),
		d(p.MNC, 1)<<4 | d(p.MNC, 0),
	}, nil
}

func unmarshalPLMN(b []byte) PLMN {
	p := PLMN{
		MCC: fmt.Sprintf("%d%d%d", b[0]&0x0F, b[0]>>4, b[1]&0x0F),
		MNC: fmt.Sprintf("%d%d", b[2]&0x0F, b[2]>>4),
	}
	if b[1]>>4 != 0x0F {
		p.MNC += fmt.Sprintf("%d", b[1]>>4)
	}
	return p
}

// Section is a UE policy section: the unit identified by PLMN and UPSC.
type Section struct {
	PLMN  PLMN   `json:"plmn"`
	UPSC  uint16 `json:"upsc"`
	Rules []Rule `json:"rules"` // empty means "delete this section"
	// Ignored counts rules dropped while decoding.
	Ignored int `json:"-"`
}

// UPSI identifies a stored UE policy section.
type UPSI struct {
	PLMN PLMN   `json:"plmn"`
	UPSC uint16 `json:"upsc"`
}

// Message is a decoded UE policy delivery service message.
type Message struct {
	PTI      uint8
	Type     uint8
	Sections []Section // command
	Failed   []Failure // command reject
	UPSIs    []UPSI    // state indication
	ANDSP    bool      // state indication
	OSIDs    []string  // state indication
}

// Failure is one instruction the UE could not execute.
type Failure struct {
	PLMN  PLMN
	UPSC  uint16
	Order uint16
	Cause uint8
}

// MarshalCommand builds MANAGE UE POLICY COMMAND. The PCF uses PTI 0x80-0xFE.
func MarshalCommand(pti uint8, sections []Section) ([]byte, error) {
	var list []byte
	// one sublist per PLMN, in order of first appearance
	var order []PLMN
	byPLMN := map[PLMN][]Section{}
	for _, s := range sections {
		if _, ok := byPLMN[s.PLMN]; !ok {
			order = append(order, s.PLMN)
		}
		byPLMN[s.PLMN] = append(byPLMN[s.PLMN], s)
	}
	for _, plmn := range order {
		sub, err := plmn.marshal()
		if err != nil {
			return nil, err
		}
		for _, s := range byPLMN[plmn] {
			instr := binary.BigEndian.AppendUint16(nil, s.UPSC)
			if len(s.Rules) > 0 {
				rules, err := MarshalRules(s.Rules)
				if err != nil {
					return nil, err
				}
				part := append([]byte{partURSP}, rules...)
				// the length of a UE policy part counts the contents that
				// follow the length field, including the type octet
				instr = append(instr, lv16(part)...)
			}
			sub = append(sub, lv16(instr)...)
		}
		list = append(list, lv16(sub)...)
	}
	msg := append([]byte{pti, MsgManageCommand}, lv16(list)...)
	if len(msg) > 65535 {
		return nil, fmt.Errorf("ursp: command of %d octets is too long", len(msg))
	}
	return msg, nil
}

// MarshalComplete builds MANAGE UE POLICY COMPLETE.
func MarshalComplete(pti uint8) []byte { return []byte{pti, MsgManageComplete} }

// MarshalReject builds MANAGE UE POLICY COMMAND REJECT.
func MarshalReject(pti uint8, failed []Failure) ([]byte, error) {
	var order []PLMN
	byPLMN := map[PLMN][]Failure{}
	for _, f := range failed {
		if _, ok := byPLMN[f.PLMN]; !ok {
			order = append(order, f.PLMN)
		}
		byPLMN[f.PLMN] = append(byPLMN[f.PLMN], f)
	}
	var result []byte
	for _, plmn := range order {
		p, err := plmn.marshal()
		if err != nil {
			return nil, err
		}
		result = append(append(result, byte(len(byPLMN[plmn]))), p...)
		for _, f := range byPLMN[plmn] {
			cause := f.Cause
			if cause == 0 {
				cause = causeProt
			}
			result = binary.BigEndian.AppendUint16(result, f.UPSC)
			result = binary.BigEndian.AppendUint16(result, f.Order)
			result = append(result, cause)
		}
	}
	return append([]byte{pti, MsgManageReject}, lv16(result)...), nil
}

// MarshalStateIndication builds UE STATE INDICATION. The UE uses PTI 0x01-0x77.
//
// With no stored section the UPSI list is empty; annex D gives a minimum
// length for the list, but an empty UE has nothing to put in it.
func MarshalStateIndication(pti uint8, upsis []UPSI, osIDs []string) ([]byte, error) {
	var order []PLMN
	byPLMN := map[PLMN][]uint16{}
	for _, u := range upsis {
		if _, ok := byPLMN[u.PLMN]; !ok {
			order = append(order, u.PLMN)
		}
		byPLMN[u.PLMN] = append(byPLMN[u.PLMN], u.UPSC)
	}
	var list []byte
	for _, plmn := range order {
		sub, err := plmn.marshal()
		if err != nil {
			return nil, err
		}
		for _, c := range byPLMN[plmn] {
			sub = binary.BigEndian.AppendUint16(sub, c)
		}
		list = append(list, lv16(sub)...)
	}
	msg := append([]byte{pti, MsgStateIndication}, lv16(list)...)
	msg = append(msg, 1, 0) // UE policy classmark: ANDSP not supported
	if len(osIDs) > 0 {
		var ids []byte
		for _, s := range osIDs {
			b, err := uuidBytes(s)
			if err != nil {
				return nil, err
			}
			ids = append(ids, b...)
		}
		var err error
		if msg, err = appendLV8(append(msg, iEIOSID), ids); err != nil {
			return nil, err
		}
	}
	return msg, nil
}

// Unmarshal decodes any of the four messages.
func Unmarshal(b []byte) (*Message, error) {
	r := &reader{b: b}
	m := &Message{PTI: r.u8(), Type: r.u8()}
	if r.err != nil {
		return nil, r.err
	}
	switch m.Type {
	case MsgManageCommand:
		list := &reader{b: r.lv16()}
		for list.more() {
			sub := &reader{b: list.lv16()}
			plmn := unmarshalPLMN(sub.take(3))
			for sub.more() {
				instr := &reader{b: sub.lv16()}
				s := Section{PLMN: plmn, UPSC: instr.u16()}
				for instr.more() {
					part := &reader{b: instr.lv16()}
					typ := part.u8() & 0x0F
					if part.err != nil {
						return m, part.err
					}
					if typ != partURSP {
						continue
					}
					rules, ignored, err := UnmarshalRules(part.b)
					if err != nil {
						return m, err
					}
					s.Rules = append(s.Rules, rules...)
					s.Ignored += ignored
				}
				if instr.err != nil {
					return m, instr.err
				}
				m.Sections = append(m.Sections, s)
			}
			if sub.err != nil {
				return m, sub.err
			}
		}
		if list.err != nil {
			return m, list.err
		}
	case MsgManageComplete:
	case MsgManageReject:
		res := &reader{b: r.lv16()}
		for res.more() {
			n := int(res.u8())
			plmn := unmarshalPLMN(res.take(3))
			for i := 0; i < n && res.err == nil; i++ {
				f := Failure{PLMN: plmn, UPSC: res.u16()}
				f.Order = res.u16()
				f.Cause = res.u8()
				m.Failed = append(m.Failed, f)
			}
		}
		if res.err != nil {
			return m, res.err
		}
	case MsgStateIndication:
		list := &reader{b: r.lv16()}
		for list.more() {
			sub := &reader{b: list.lv16()}
			plmn := unmarshalPLMN(sub.take(3))
			for sub.more() {
				m.UPSIs = append(m.UPSIs, UPSI{plmn, sub.u16()})
			}
			if sub.err != nil {
				return m, sub.err
			}
		}
		if list.err != nil {
			return m, list.err
		}
		classmark := r.lv8()
		m.ANDSP = len(classmark) > 0 && classmark[0]&1 != 0
		for r.more() {
			iei := r.u8()
			v := r.lv8()
			if iei == iEIOSID {
				for len(v) >= 16 {
					m.OSIDs = append(m.OSIDs, uuidString(v[:16]))
					v = v[16:]
				}
			}
		}
	default:
		return m, fmt.Errorf("ursp: unknown message type 0x%02x", m.Type)
	}
	return m, r.err
}
