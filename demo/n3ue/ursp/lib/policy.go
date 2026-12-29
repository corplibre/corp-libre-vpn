// SPDX-License-Identifier: Apache-2.0

package ursp

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v2"
)

// Policy is the PCF side configuration: which section a subscriber gets.
type Policy struct {
	PLMN PLMN `yaml:"plmn"`
	// UPSC is the section code. Change it whenever the rules change: a UE
	// that already reports this code is not sent the section again.
	UPSC    uint16 `yaml:"upsc"`
	Default []Rule `yaml:"default"`
	// Subscribers overrides the rules per SUPI (for example imsi-001010000000077).
	Subscribers map[string][]Rule `yaml:"subscribers,omitempty"`
}

// LoadPolicy reads and validates a policy file.
func LoadPolicy(path string) (*Policy, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var p Policy
	if err := yaml.UnmarshalStrict(b, &p); err != nil {
		return nil, err
	}
	if _, err := p.PLMN.marshal(); err != nil {
		return nil, err
	}
	if err := Validate(p.Default); err != nil {
		return nil, fmt.Errorf("default: %w", err)
	}
	for supi, rules := range p.Subscribers {
		if err := Validate(rules); err != nil {
			return nil, fmt.Errorf("%s: %w", supi, err)
		}
	}
	return &p, nil
}

// SectionFor returns the section for a subscriber, and false if there is none.
func (p *Policy) SectionFor(supi string) (Section, bool) {
	rules, ok := p.Subscribers[supi]
	if !ok {
		rules = p.Default
	}
	return Section{PLMN: p.PLMN, UPSC: p.UPSC, Rules: rules}, len(rules) > 0
}
