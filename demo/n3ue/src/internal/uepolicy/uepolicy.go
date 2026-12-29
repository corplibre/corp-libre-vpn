// Package uepolicy holds the UE's URSP state: the stored policy, the NAS
// messages that carry it, and the PDU sessions it asks for.
//
// Files in NWU_STATE_DIR:
//
//	ue-policy.json   stored policy sections (survives restarts)
//	sessions.json    established PDU sessions and the rules using them,
//	                 read by whatever applies the routing on the host OS
package uepolicy

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"sync"

	"github.com/corplibre/ursp"

	"github.com/free5gc/n3iwue/internal/logger"
)

// Established is a PDU session that is up.
type Established struct {
	ursp.Session
	ID        uint8  `json:"pduSessionId"`
	Interface string `json:"interface"`
	Address   string `json:"address"`
}

var (
	mu      sync.Mutex
	pending []ursp.Session // not yet requested
	current *ursp.Session  // requested, no answer yet
	up      []Established
	planned bool
)

// NWU_OS_ROUTING: the host OS owns routing; without it n3iwue uses its VRFs.
func osRouting() bool { return os.Getenv("NWU_OS_ROUTING") != "" }

func path(name string) string {
	dir := os.Getenv("NWU_STATE_DIR")
	if dir == "" {
		dir = "."
	}
	return filepath.Join(dir, name)
}

func load() *ursp.Store {
	s, err := ursp.LoadStore(path("ue-policy.json"))
	if err != nil {
		logger.NWuCPLog.Warnf("URSP: stored policy unreadable: %v", err)
		return &ursp.Store{}
	}
	return s
}

// RegistrationIE returns the optional IEs that add the UE STATE INDICATION to a
// Registration Request: payload container type (8-) and payload container (7B).
func RegistrationIE() []byte {
	msg, err := ursp.MarshalStateIndication(1, load().UPSIs(), []string{ursp.AndroidOSID})
	if err != nil {
		logger.NWuCPLog.Errorf("URSP: UE STATE INDICATION: %v", err)
		return nil
	}
	out := []byte{0x80 | 0x05, 0x7B, 0, 0}
	binary.BigEndian.PutUint16(out[2:], uint16(len(msg)))
	return append(out, msg...)
}

// ULTransport wraps a UE policy message in a plain UL NAS TRANSPORT.
func ULTransport(msg []byte) []byte {
	out := []byte{0x7E, 0x00, 0x67, 0x05, 0, 0}
	binary.BigEndian.PutUint16(out[4:], uint16(len(msg)))
	return append(out, msg...)
}

// Handle processes a downlink UE policy message and returns the answer.
func Handle(msg []byte) (answer []byte) {
	log := logger.NWuCPLog
	m, err := ursp.Unmarshal(msg)
	if err != nil || m.Type != ursp.MsgManageCommand {
		log.Errorf("URSP: cannot use message: %v", err)
		if m == nil || m.Type != ursp.MsgManageCommand {
			return nil
		}
		var failed []ursp.Failure
		for i, s := range m.Sections {
			failed = append(failed, ursp.Failure{PLMN: s.PLMN, UPSC: s.UPSC, Order: uint16(i + 1)})
		}
		if len(failed) == 0 {
			return nil
		}
		answer, _ = ursp.MarshalReject(m.PTI, failed)
		return answer
	}
	mu.Lock()
	defer mu.Unlock()
	store := load()
	store.Apply(m)
	if err := store.Save(path("ue-policy.json")); err != nil {
		log.Errorf("URSP: cannot store policy: %v", err)
		return nil
	}
	for _, s := range m.Sections {
		log.Infof("URSP: section %s/%s-%d stored: %d rules (%d ignored)",
			s.PLMN.MCC, s.PLMN.MNC, s.UPSC, len(s.Rules), s.Ignored)
	}
	return ursp.MarshalComplete(m.PTI)
}

// Plan fixes the sessions to establish from the stored policy. fallback is the
// configured session, used for anything the policy leaves open. Only the first
// call after Reset does anything.
func Plan(fallback ursp.Session) bool {
	mu.Lock()
	defer mu.Unlock()
	if planned {
		return false
	}
	planned = true
	rules := load().Rules()
	pending = ursp.Plan(rules, fallback)
	if osRouting() {
		unroute()
		offload(rules)
	}
	for _, s := range pending {
		logger.NWuCPLog.Infof("URSP: plan PDU session DNN %s S-NSSAI %+v default=%v rules=%d",
			s.DNN, s.SNSSAI, s.Default, len(s.Rules))
	}
	return true
}

// Reset forgets the plan, for a new registration.
func Reset() {
	mu.Lock()
	defer mu.Unlock()
	planned, pending, current, up = false, nil, nil, nil
	_ = os.Remove(path("sessions.json"))
	if osRouting() {
		unroute()
	}
}

// Next returns the next session to request.
func Next() (ursp.Session, bool) {
	mu.Lock()
	defer mu.Unlock()
	if len(pending) == 0 {
		current = nil
		return ursp.Session{}, false
	}
	s := pending[0]
	current, pending = &s, pending[1:]
	return s, true
}

// Up records that the session last returned by Next is established.
func Up(id uint8, iface, address string) {
	mu.Lock()
	defer mu.Unlock()
	if current == nil {
		return
	}
	e := Established{Session: *current, ID: id, Interface: iface, Address: address}
	up = append(up, e)
	if osRouting() {
		route(e)
	}
	if err := ursp.WriteJSON(path("sessions.json"), up); err != nil {
		logger.NWuCPLog.Errorf("URSP: cannot write sessions: %v", err)
	}
}
