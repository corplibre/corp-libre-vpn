// SPDX-License-Identifier: Apache-2.0

// Package ursp encodes and decodes UE Route Selection Policy rules
// (3GPP TS 24.526 clause 5.2) and the UE policy delivery service messages
// that carry them (3GPP TS 24.501 annex D).
//
// A Rule is used for three things: as configuration on the PCF side (YAML),
// as the wire format, and as the stored policy on the UE side.
package ursp

import (
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"sort"
	"strings"
)

// Traffic descriptor component type identifiers (TS 24.526 table 5.2.1).
const (
	tdMatchAll  = 0x01
	tdOSIDApp   = 0x08
	tdIPv4      = 0x10
	tdProtocol  = 0x30
	tdPort      = 0x50
	tdPortRange = 0x51
	tdDNN       = 0x88
	tdConnCap   = 0x90
	tdFQDN      = 0x91
)

// Route selection descriptor component type identifiers.
const (
	rsSSCMode         = 0x01
	rsSNSSAI          = 0x02
	rsDNN             = 0x04
	rsPDUSessionType  = 0x08
	rsPreferredAccess = 0x10
	rsNonSeamless     = 0x20
)

// Connection capability identifiers.
var connCaps = map[string]byte{"ims": 0x01, "mms": 0x02, "supl": 0x04, "internet": 0x08}

// PortRange is an inclusive remote port range.
type PortRange struct {
	Low  uint16 `yaml:"low" json:"low"`
	High uint16 `yaml:"high" json:"high"`
}

// OSApp is an "OS Id + OS App Id" component.
type OSApp struct {
	OSID  string `yaml:"osId" json:"osId"` // UUID
	AppID string `yaml:"appId" json:"appId"`
}

// AndroidOSID is the OS Id that Android defines for its slice categories.
const AndroidOSID = "97a498e3-fc92-5c94-8986-0333d06e4e47"

// Traffic is a traffic descriptor. All present component types have to match;
// several values of the same type are alternatives.
type Traffic struct {
	MatchAll   bool        `yaml:"matchAll,omitempty" json:"matchAll,omitempty"`
	Apps       []OSApp     `yaml:"apps,omitempty" json:"apps,omitempty"`
	IPv4       []string    `yaml:"ipv4,omitempty" json:"ipv4,omitempty"` // CIDR
	Protocols  []uint8     `yaml:"protocols,omitempty" json:"protocols,omitempty"`
	Ports      []uint16    `yaml:"ports,omitempty" json:"ports,omitempty"`
	PortRanges []PortRange `yaml:"portRanges,omitempty" json:"portRanges,omitempty"`
	DNNs       []string    `yaml:"dnns,omitempty" json:"dnns,omitempty"`
	ConnCaps   []string    `yaml:"connectionCapabilities,omitempty" json:"connectionCapabilities,omitempty"`
	FQDNs      []string    `yaml:"fqdns,omitempty" json:"fqdns,omitempty"`
}

// SNSSAI identifies a network slice. SD is six hex digits or empty.
type SNSSAI struct {
	SST uint8  `yaml:"sst" json:"sst"`
	SD  string `yaml:"sd,omitempty" json:"sd,omitempty"`
}

// Route is a route selection descriptor.
type Route struct {
	Precedence      uint8   `yaml:"precedence" json:"precedence"`
	SSCMode         uint8   `yaml:"sscMode,omitempty" json:"sscMode,omitempty"`
	SNSSAI          *SNSSAI `yaml:"snssai,omitempty" json:"snssai,omitempty"`
	DNN             string  `yaml:"dnn,omitempty" json:"dnn,omitempty"`
	PDUSessionType  uint8   `yaml:"pduSessionType,omitempty" json:"pduSessionType,omitempty"` // 1 = IPv4
	PreferredAccess uint8   `yaml:"preferredAccess,omitempty" json:"preferredAccess,omitempty"`
	NonSeamless     bool    `yaml:"nonSeamlessOffload,omitempty" json:"nonSeamlessOffload,omitempty"`
}

// Rule is one URSP rule. A lower precedence value means a higher priority.
type Rule struct {
	Precedence uint8   `yaml:"precedence" json:"precedence"`
	Traffic    Traffic `yaml:"traffic" json:"traffic"`
	Routes     []Route `yaml:"routes" json:"routes"`
}

// ErrUnsupported marks a component this implementation cannot interpret.
// TS 24.526 requires such a rule to be ignored, not the whole policy.
var ErrUnsupported = errors.New("ursp: unsupported component")

var errShort = errors.New("ursp: truncated")

// --- byte helpers ---

type reader struct {
	b   []byte
	err error
}

func (r *reader) take(n int) []byte {
	if r.err != nil || n > len(r.b) {
		r.err = errShort
		return make([]byte, n)
	}
	v := r.b[:n]
	r.b = r.b[n:]
	return v
}
func (r *reader) u8() uint8   { return r.take(1)[0] }
func (r *reader) u16() uint16 { return binary.BigEndian.Uint16(r.take(2)) }
func (r *reader) lv8() []byte { return r.take(int(r.u8())) }
func (r *reader) lv16() []byte {
	return r.take(int(r.u16()))
}
func (r *reader) more() bool { return r.err == nil && len(r.b) > 0 }

func lv16(v []byte) []byte {
	return append(binary.BigEndian.AppendUint16(nil, uint16(len(v))), v...)
}

func appendLV8(b []byte, v []byte) ([]byte, error) {
	if len(v) > 255 {
		return nil, fmt.Errorf("ursp: value of %d octets does not fit", len(v))
	}
	return append(append(b, byte(len(v))), v...), nil
}

// DNN and FQDN values are coded as labels, as an APN (TS 23.003).
func encodeLabels(s string) ([]byte, error) {
	var out []byte
	for _, label := range strings.Split(s, ".") {
		if label == "" || len(label) > 63 {
			return nil, fmt.Errorf("ursp: bad name %q", s)
		}
		out = append(append(out, byte(len(label))), label...)
	}
	return out, nil
}

func decodeLabels(b []byte) (string, error) {
	r := &reader{b: b}
	var labels []string
	for r.more() {
		labels = append(labels, string(r.lv8()))
	}
	return strings.Join(labels, "."), r.err
}

func uuidBytes(s string) ([]byte, error) {
	b, err := hex.DecodeString(strings.ReplaceAll(s, "-", ""))
	if err != nil || len(b) != 16 {
		return nil, fmt.Errorf("ursp: bad OS Id %q", s)
	}
	return b, nil
}

func uuidString(b []byte) string {
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// --- traffic descriptor ---

func (t Traffic) marshal() ([]byte, error) {
	var out []byte
	var err error
	if t.MatchAll {
		out = append(out, tdMatchAll)
	}
	for _, a := range t.Apps {
		id, e := uuidBytes(a.OSID)
		if e != nil {
			return nil, e
		}
		out = append(append(out, tdOSIDApp), id...)
		if out, err = appendLV8(out, []byte(a.AppID)); err != nil {
			return nil, err
		}
	}
	for _, c := range t.IPv4 {
		_, n, e := net.ParseCIDR(c)
		if e != nil || n.IP.To4() == nil {
			return nil, fmt.Errorf("ursp: bad IPv4 prefix %q", c)
		}
		out = append(append(append(out, tdIPv4), n.IP.To4()...), n.Mask...)
	}
	for _, p := range t.Protocols {
		out = append(out, tdProtocol, p)
	}
	for _, p := range t.Ports {
		out = binary.BigEndian.AppendUint16(append(out, tdPort), p)
	}
	for _, p := range t.PortRanges {
		out = binary.BigEndian.AppendUint16(append(out, tdPortRange), p.Low)
		out = binary.BigEndian.AppendUint16(out, p.High)
	}
	for _, kv := range []struct {
		id     byte
		values []string
	}{{tdDNN, t.DNNs}, {tdFQDN, t.FQDNs}} {
		for _, v := range kv.values {
			l, e := encodeLabels(v)
			if e != nil {
				return nil, e
			}
			if out, err = appendLV8(append(out, kv.id), l); err != nil {
				return nil, err
			}
		}
	}
	if len(t.ConnCaps) > 0 {
		ids := make([]byte, 0, len(t.ConnCaps))
		for _, name := range t.ConnCaps {
			id, ok := connCaps[name]
			if !ok {
				return nil, fmt.Errorf("ursp: unknown connection capability %q", name)
			}
			ids = append(ids, id)
		}
		if out, err = appendLV8(append(out, tdConnCap), ids); err != nil {
			return nil, err
		}
	}
	if len(out) == 0 {
		return nil, errors.New("ursp: empty traffic descriptor")
	}
	if t.MatchAll && len(out) != 1 {
		return nil, errors.New("ursp: match-all cannot be combined")
	}
	return out, nil
}

func unmarshalTraffic(b []byte) (Traffic, error) {
	var t Traffic
	r := &reader{b: b}
	for r.more() {
		switch id := r.u8(); id {
		case tdMatchAll:
			t.MatchAll = true
		case tdOSIDApp:
			os := r.take(16)
			t.Apps = append(t.Apps, OSApp{OSID: uuidString(os), AppID: string(r.lv8())})
		case tdIPv4:
			ip, mask := net.IP(r.take(4)), net.IPMask(r.take(4))
			ones, _ := mask.Size()
			t.IPv4 = append(t.IPv4, fmt.Sprintf("%s/%d", ip, ones))
		case tdProtocol:
			t.Protocols = append(t.Protocols, r.u8())
		case tdPort:
			t.Ports = append(t.Ports, r.u16())
		case tdPortRange:
			low := r.u16()
			t.PortRanges = append(t.PortRanges, PortRange{low, r.u16()})
		case tdDNN, tdFQDN:
			s, err := decodeLabels(r.lv8())
			if err != nil {
				return t, err
			}
			if id == tdDNN {
				t.DNNs = append(t.DNNs, s)
			} else {
				t.FQDNs = append(t.FQDNs, s)
			}
		case tdConnCap:
			for _, c := range r.lv8() {
				for name, v := range connCaps {
					if v == c {
						t.ConnCaps = append(t.ConnCaps, name)
					}
				}
			}
		default:
			// The length of an unknown component is unknown: stop here.
			return t, fmt.Errorf("%w: traffic descriptor type 0x%02x", ErrUnsupported, id)
		}
	}
	return t, r.err
}

// --- route selection descriptor ---

func (s SNSSAI) value() ([]byte, error) {
	if s.SD == "" {
		return []byte{s.SST}, nil
	}
	sd, err := hex.DecodeString(s.SD)
	if err != nil || len(sd) != 3 {
		return nil, fmt.Errorf("ursp: bad SD %q", s.SD)
	}
	return append([]byte{s.SST}, sd...), nil
}

func (d Route) marshal() ([]byte, error) {
	var c []byte
	var err error
	if d.NonSeamless {
		c = []byte{rsNonSeamless}
	}
	if d.SSCMode != 0 {
		c = append(c, rsSSCMode, d.SSCMode)
	}
	if d.SNSSAI != nil {
		v, e := d.SNSSAI.value()
		if e != nil {
			return nil, e
		}
		if c, err = appendLV8(append(c, rsSNSSAI), v); err != nil {
			return nil, err
		}
	}
	if d.DNN != "" {
		l, e := encodeLabels(d.DNN)
		if e != nil {
			return nil, e
		}
		if c, err = appendLV8(append(c, rsDNN), l); err != nil {
			return nil, err
		}
	}
	if d.PDUSessionType != 0 {
		c = append(c, rsPDUSessionType, d.PDUSessionType)
	}
	if d.PreferredAccess != 0 {
		c = append(c, rsPreferredAccess, d.PreferredAccess)
	}
	if len(c) == 0 {
		return nil, errors.New("ursp: empty route selection descriptor")
	}
	if d.NonSeamless && len(c) != 1 {
		return nil, errors.New("ursp: non-seamless offload cannot be combined")
	}
	return append([]byte{d.Precedence}, lv16(c)...), nil
}

func unmarshalRoute(b []byte) (Route, error) {
	r := &reader{b: b}
	d := Route{Precedence: r.u8()}
	c := &reader{b: r.lv16()}
	for c.more() {
		switch id := c.u8(); id {
		case rsSSCMode:
			d.SSCMode = c.u8() & 0x07
		case rsSNSSAI:
			v := c.lv8()
			if len(v) == 0 {
				return d, errShort
			}
			d.SNSSAI = &SNSSAI{SST: v[0]}
			if len(v) >= 4 {
				d.SNSSAI.SD = hex.EncodeToString(v[1:4])
			}
		case rsDNN:
			s, err := decodeLabels(c.lv8())
			if err != nil {
				return d, err
			}
			d.DNN = s
		case rsPDUSessionType:
			d.PDUSessionType = c.u8() & 0x07
		case rsPreferredAccess:
			d.PreferredAccess = c.u8() & 0x03
		case rsNonSeamless:
			d.NonSeamless = true
		default:
			return d, fmt.Errorf("%w: route selection type 0x%02x", ErrUnsupported, id)
		}
	}
	if r.err != nil {
		return d, r.err
	}
	return d, c.err
}

// --- rules ---

// MarshalRules encodes the contents of a UE policy part of type URSP.
func MarshalRules(rules []Rule) ([]byte, error) {
	var out []byte
	for _, rule := range rules {
		td, err := rule.Traffic.marshal()
		if err != nil {
			return nil, err
		}
		if len(rule.Routes) == 0 {
			return nil, errors.New("ursp: rule without route selection descriptor")
		}
		var list []byte
		for _, d := range rule.Routes {
			v, err := d.marshal()
			if err != nil {
				return nil, err
			}
			list = append(list, lv16(v)...)
		}
		body := append([]byte{rule.Precedence}, lv16(td)...)
		body = append(body, lv16(list)...)
		out = append(out, lv16(body)...)
	}
	return out, nil
}

// UnmarshalRules decodes URSP rules. Rules or route selection descriptors with
// components that cannot be interpreted are left out and counted in ignored.
func UnmarshalRules(b []byte) (rules []Rule, ignored int, err error) {
	r := &reader{b: b}
	for r.more() {
		body := &reader{b: r.lv16()}
		rule := Rule{Precedence: body.u8()}
		td := body.lv16()
		list := &reader{b: body.lv16()}
		if r.err != nil || body.err != nil {
			return nil, ignored, errShort
		}
		rule.Traffic, err = unmarshalTraffic(td)
		if errors.Is(err, ErrUnsupported) {
			ignored++
			continue
		} else if err != nil {
			return nil, ignored, err
		}
		for list.more() {
			d, err := unmarshalRoute(list.lv16())
			if errors.Is(err, ErrUnsupported) {
				continue
			} else if err != nil {
				return nil, ignored, err
			}
			rule.Routes = append(rule.Routes, d)
		}
		if list.err != nil {
			return nil, ignored, list.err
		}
		if len(rule.Routes) == 0 {
			ignored++
			continue
		}
		rules = append(rules, rule)
	}
	return rules, ignored, r.err
}

// Sort orders rules and their route selection descriptors by priority.
func Sort(rules []Rule) {
	sort.SliceStable(rules, func(i, j int) bool { return rules[i].Precedence < rules[j].Precedence })
	for _, rule := range rules {
		routes := rule.Routes
		sort.SliceStable(routes, func(i, j int) bool { return routes[i].Precedence < routes[j].Precedence })
	}
}

// Validate checks the constraints TS 24.526 places on a whole policy.
func Validate(rules []Rule) error {
	seen := map[uint8]bool{}
	matchAll := 0
	for _, r := range rules {
		if seen[r.Precedence] {
			return fmt.Errorf("ursp: two rules with precedence %d", r.Precedence)
		}
		seen[r.Precedence] = true
		if r.Traffic.MatchAll {
			matchAll++
		}
	}
	if matchAll > 1 {
		return errors.New("ursp: more than one match-all rule")
	}
	_, err := MarshalRules(rules)
	return err
}
