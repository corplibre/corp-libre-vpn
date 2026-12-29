// SPDX-License-Identifier: Apache-2.0

package ursp

// UE side: stored policy sections and the PDU sessions they call for.

import (
	"encoding/json"
	"os"
	"sort"
)

// Store is the set of UE policy sections a UE holds.
type Store struct {
	Sections []Section `json:"sections"`
}

// LoadStore reads a stored policy. A missing file gives an empty store.
func LoadStore(path string) (*Store, error) {
	s := &Store{}
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return s, nil
	} else if err != nil {
		return s, err
	}
	return s, json.Unmarshal(b, s)
}

// Save writes the store atomically.
func (s *Store) Save(path string) error { return WriteJSON(path, s) }

// WriteJSON replaces a file with the JSON form of v.
func WriteJSON(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(path+".tmp", b, 0o644); err != nil {
		return err
	}
	// readers may run as another user; do not depend on the writer's umask
	if err := os.Chmod(path+".tmp", 0o644); err != nil {
		return err
	}
	return os.Rename(path+".tmp", path)
}

// UPSIs lists the stored sections, for UE STATE INDICATION.
func (s *Store) UPSIs() []UPSI {
	var out []UPSI
	for _, sec := range s.Sections {
		out = append(out, UPSI{sec.PLMN, sec.UPSC})
	}
	return out
}

// Apply executes the instructions of a MANAGE UE POLICY COMMAND: a section
// with rules is added or replaced, one without rules is deleted.
func (s *Store) Apply(command *Message) {
	for _, in := range command.Sections {
		kept := s.Sections[:0]
		for _, have := range s.Sections {
			if have.PLMN != in.PLMN || have.UPSC != in.UPSC {
				kept = append(kept, have)
			}
		}
		s.Sections = kept
		if len(in.Rules) > 0 {
			s.Sections = append(s.Sections, in)
		}
	}
}

// Rules returns all stored rules in priority order.
func (s *Store) Rules() []Rule {
	var out []Rule
	for _, sec := range s.Sections {
		for _, r := range sec.Rules {
			r.Routes = append([]Route(nil), r.Routes...)
			out = append(out, r)
		}
	}
	Sort(out)
	return out
}

// Session is a PDU session the policy calls for, with the rules that use it.
type Session struct {
	DNN     string  `json:"dnn"`
	SNSSAI  *SNSSAI `json:"snssai,omitempty"`
	Default bool    `json:"default"` // carries traffic no other rule claims
	Rules   []Rule  `json:"rules,omitempty"`
}

func (s Session) key() string {
	if s.SNSSAI == nil {
		return s.DNN
	}
	return s.DNN + "/" + string(rune(s.SNSSAI.SST)) + s.SNSSAI.SD
}

// Plan turns rules into the PDU sessions to establish, the default one first.
// For each rule the highest priority route that uses a PDU session is taken;
// rules offloaded outside PDU sessions need none. fallback supplies whatever a
// route leaves open, and is the default session if no match-all rule exists.
func Plan(rules []Rule, fallback Session) []Session {
	rules = append([]Rule(nil), rules...)
	Sort(rules)
	var out []Session
	index := map[string]int{}
	add := func(spec Session) int {
		if i, ok := index[spec.key()]; ok {
			return i
		}
		index[spec.key()] = len(out)
		out = append(out, spec)
		return len(out) - 1
	}
	haveDefault := false
	for _, rule := range rules {
		if len(rule.Routes) == 0 || rule.Routes[0].NonSeamless {
			continue
		}
		route := rule.Routes[0]
		spec := Session{DNN: route.DNN, SNSSAI: route.SNSSAI}
		if spec.DNN == "" {
			spec.DNN = fallback.DNN
		}
		if spec.SNSSAI == nil {
			spec.SNSSAI = fallback.SNSSAI
		}
		i := add(spec)
		out[i].Rules = append(out[i].Rules, rule)
		if rule.Traffic.MatchAll {
			out[i].Default, haveDefault = true, true
		}
	}
	if !haveDefault {
		i := add(Session{DNN: fallback.DNN, SNSSAI: fallback.SNSSAI})
		out[i].Default = true
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Default && !out[j].Default })
	return out
}
