// SPDX-License-Identifier: Apache-2.0

package ursp

import (
	"path/filepath"
	"testing"
)

func TestStoreAndPlan(t *testing.T) {
	policy, err := LoadPolicy("example-policy.yaml")
	if err != nil {
		t.Fatal(err)
	}
	section, _ := policy.SectionFor("imsi-001010000000077")
	b, err := MarshalCommand(0x80, []Section{section})
	if err != nil {
		t.Fatal(err)
	}
	m, err := Unmarshal(b)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "policy.json")
	s, err := LoadStore(path)
	if err != nil {
		t.Fatal(err)
	}
	s.Apply(m)
	s.Apply(m) // the same section again replaces, not duplicates
	if err := s.Save(path); err != nil {
		t.Fatal(err)
	}
	if s, err = LoadStore(path); err != nil || len(s.UPSIs()) != 1 {
		t.Fatalf("%v %+v", err, s)
	}
	plan := Plan(s.Rules(), Session{DNN: "fallback"})
	if len(plan) != 2 || plan[0].DNN != "internet" || !plan[0].Default ||
		plan[1].DNN != "ims" || plan[1].Default || len(plan[1].Rules) != 2 {
		t.Fatalf("%+v", plan)
	}
	s.Apply(&Message{Sections: []Section{{PLMN: section.PLMN, UPSC: section.UPSC}}})
	if len(s.Sections) != 0 {
		t.Fatal("section not deleted")
	}
	if plan = Plan(nil, Session{DNN: "internet"}); len(plan) != 1 || !plan[0].Default {
		t.Fatalf("%+v", plan)
	}
}
