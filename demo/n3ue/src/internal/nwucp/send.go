// Modified by corp-libre from free5gc/n3iwue (c512b77).

package nwucp

import (
	"github.com/corplibre/ursp"
	"net"
	"strconv"

	"github.com/free5gc/n3iwue/internal/logger"
	"github.com/free5gc/n3iwue/internal/packet/nasPacket"
	"github.com/free5gc/n3iwue/internal/packet/ngapPacket"
	"github.com/free5gc/n3iwue/internal/security"
	"github.com/free5gc/n3iwue/pkg/factory"
	"github.com/free5gc/nas"
	"github.com/free5gc/nas/nasMessage"
	"github.com/free5gc/nas/nasType"
	"github.com/free5gc/openapi/models"
)

func SendNasMsg(ue *security.RanUeContext, conn net.Conn, msg []byte) {
	nwucpLog := logger.NWuCPLog
	if conn == nil {
		nwucpLog.Errorf("TCP connection with N3IWF is nil")
		return
	}

	pdu, err := ngapPacket.EncodeNasPduInEnvelopeWithSecurity(
		ue,
		msg,
		nas.SecurityHeaderTypeIntegrityProtectedAndCiphered,
		true,
		false,
	)
	if err != nil {
		nwucpLog.Errorf("EncodeNasPduWithSecurity: %+v", err)
		return
	}

	_, err = conn.Write(pdu)
	if err != nil {
		nwucpLog.Errorf("tcpConnWithN3IWF.Write: %+v", err)
		return
	}
}

// configuredSession is the session from the configuration file, used for
// whatever the UE policy does not specify.
func configuredSession() ursp.Session {
	policy := factory.N3ueInfo.SmPolicy[0]
	sst, err := strconv.ParseUint(policy.SNSSAI.SST, 16, 8)
	if err != nil {
		sst = 1
	}
	return ursp.Session{DNN: policy.DNN, SNSSAI: &ursp.SNSSAI{SST: uint8(sst), SD: policy.SNSSAI.SD}}
}

func SendPduSessionEstablishmentRequest(ue *security.RanUeContext,
	conn net.Conn, pduSessionId uint8, spec ursp.Session,
) error {
	nwucpLog := logger.NWuCPLog

	var sNssai *models.Snssai
	if spec.SNSSAI != nil {
		sNssai = &models.Snssai{Sst: int32(spec.SNSSAI.SST), Sd: spec.SNSSAI.SD}
	}

	pdu := nasPacket.GetUlNasTransport_PduSessionEstablishmentRequest(
		pduSessionId,
		nasMessage.ULNASTransportRequestTypeInitialRequest,
		spec.DNN,
		sNssai,
	)

	forwardData := make([]byte, len(pdu))
	copy(forwardData, pdu[:])

	SendNasMsg(ue, conn, forwardData)
	nwucpLog.Tracef("send nas complete")
	return nil
}

func (s *Server) SendDeregistration() {
	n3ueContext := s.Context()
	if n3ueContext.GUTI != nil {
		mobileIdentity5GS := nasType.MobileIdentity5GS{
			Len:    n3ueContext.GUTI.Len,
			Buffer: n3ueContext.GUTI.Octet[:],
		}
		deregistrationRequest := nasPacket.GetDeregistrationRequest(0x02, 0x01, 0x00, mobileIdentity5GS)

		SendNasMsg(n3ueContext.RanUeContext, n3ueContext.N3IWFRanUe.TCPConnection, deregistrationRequest)
	}
}
