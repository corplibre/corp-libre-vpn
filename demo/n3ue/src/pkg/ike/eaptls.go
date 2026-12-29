package ike

import (
	"encoding/base64"
	"github.com/free5gc/n3iwue/internal/dataplane"
	"os"

	"github.com/free5gc/n3iwue/internal/eaptls"
	"github.com/free5gc/n3iwue/internal/logger"
	"github.com/free5gc/n3iwue/internal/packet/nasPacket"
	"github.com/free5gc/n3iwue/pkg/context"
)

var eapTlsSession *eaptls.Session

// Reset drops the state of an earlier registration, so that the same process can register again.
func Reset() {
	eapTlsSession = nil
}

// handleEapTls answers one EAP-TLS request carried in a NAS Authentication Request.
// It returns the NAS Authentication Response and whether more authentication rounds follow.
// Certificates are read from EAPTLS_DIR (ca.pem, ue.pem, ue.key).
func handleEapTls(n3ue *context.N3UE, raw []byte) ([]byte, bool) {
	log := logger.NASLog
	id, start, data, err := eaptls.Parse(raw, eaptls.CodeRequest)
	if err != nil {
		log.Errorf("%v", err)
		return nil, false
	}
	if start {
		dir := os.Getenv("EAPTLS_DIR")
		name := os.Getenv("EAPTLS_SERVER_NAME")
		if name == "" {
			name = "ausf.5gc.test"
		}
		eapTlsSession, err = eaptls.NewPeer(dir+"/ca.pem", dir+"/ue.pem", dir+"/ue.key", name)
		if err != nil {
			log.Errorf("EAP-TLS setup: %v", err)
			return nil, false
		}
		data = nil
	}
	if eapTlsSession == nil {
		log.Error("EAP-TLS request without a start")
		return nil, false
	}
	out, done, err := eapTlsSession.Step(data)
	if err != nil {
		log.Errorf("EAP-TLS handshake: %v", err)
		dataplane.Fail("n3iwf_certificate")
		return nil, false
	}
	log.Infof("EAP-TLS round: received %d, sending %d bytes, done=%v", len(data), len(out), done)
	if done {
		emsk, err := eapTlsSession.EMSK()
		if err != nil {
			log.Errorf("EAP-TLS key export: %v", err)
			return nil, false
		}
		ue := n3ue.RanUeContext
		ue.DerivateKamfFromKausf(emsk[:32], n3ue.N3ueInfo.GetSNN())
		ue.DerivateAlgKey()
		eapTlsSession.Close()
		eapTlsSession = nil
		log.Info("EAP-TLS: server accepted our certificate, NAS keys derived")
	}
	rsp := eaptls.Packet(eaptls.CodeResponse, id, false, out)
	return nasPacket.GetAuthenticationResponse(nil, base64.StdEncoding.EncodeToString(rsp)), !done
}
