// Modified by corp-libre from free5gc/n3iwue (c512b77).

package nwucp

import (
	"time"

	"github.com/free5gc/n3iwue/internal/dataplane"
	"github.com/free5gc/n3iwue/internal/logger"
	"github.com/free5gc/n3iwue/internal/packet/nasPacket"
	"github.com/free5gc/n3iwue/internal/uepolicy"
	context "github.com/free5gc/n3iwue/pkg/context"
	"github.com/free5gc/nas"
)

func (s *Server) handleEvent(evt context.NwucpEvt) {
	switch t := evt.(type) {
	case *context.StartNwucpConnEvt:
		s.handleStartNwucpConnEvt()
	case *context.HandleRegistrationAcceptEvt:
		s.handleRegistrationAccept(t)
	case *context.HandleDLNASTransportEvt:
		s.handleDLNASTransport(t)
	case *context.StartPduSessionEstablishmentEvt:
		s.handleStartPduSessionEstablishmentEvt()
	case *context.RetryPduSessionEvt:
		// Still unanswered: an accept or a reject moves the count on.
		if s.Context().PduSessionCount == t.Count {
			t.Retry()
		}
	case *context.SendDeregistrationEvt:
		s.handleSendDeregistrationEvt()
	case *context.HandleDeregistrationReqUeTerminatedEvt:
		s.handleDeregistrationReqUeTerminated(t)
	}
}

func (s *Server) handleStartNwucpConnEvt() {
	errChan := make(chan error)

	s.serverWg.Add(1)
	go s.serveConn(errChan)
	if err, ok := <-errChan; ok {
		logger.NWuCPLog.Errorf("NWUCP service startup failed: %+v", err)
		return
	}
}

func (s *Server) handleRegistrationAccept(evt *context.HandleRegistrationAcceptEvt) {
	nwucpLog := logger.NWuCPLog
	nwucpLog.Tracef("Get Registration Accept")
	dataplane.SetStage(dataplane.StageSession)

	n3ueSelf := s.Context()
	nasMsg := evt.NasMsg
	n3ueSelf.RanUeContext.DLCount.AddOne()
	n3ueSelf.GUTI = nasMsg.RegistrationAccept.GUTI5G

	// send NAS Registration Complete Msg
	pdu := nasPacket.GetRegistrationComplete(nil)
	SendNasMsg(n3ueSelf.RanUeContext, n3ueSelf.N3IWFRanUe.TCPConnection, pdu)

	s.SendProcedureEvt(context.NewSuccessRegistrationEvt())
}

func (s *Server) handleDLNASTransport(evt *context.HandleDLNASTransportEvt) {
	nwucpLog := logger.NWuCPLog
	nwucpLog.Tracef("Get DLNAS Transport")

	n3ueSelf := s.Context()
	nasMsg := evt.NasMsg

	payloadContainer := nasMsg.DLNASTransport.PayloadContainer
	byteArray := payloadContainer.Buffer[:payloadContainer.Len]
	// URSP: payload container type "UE policy container"
	if nasMsg.DLNASTransport.GetPayloadContainerType() == 0x05 {
		if answer := uepolicy.Handle(byteArray); answer != nil {
			SendNasMsg(n3ueSelf.RanUeContext, n3ueSelf.N3IWFRanUe.TCPConnection, uepolicy.ULTransport(answer))
		}
		s.handleStartPduSessionEstablishmentEvt()
		return
	}
	if err := nasMsg.GsmMessageDecode(&byteArray); err != nil {
		nwucpLog.Errorf("NAS Decode Fail: %+v", err)
		return
	}

	switch nasMsg.GsmMessage.GetMessageType() {
	case nas.MsgTypePDUSessionEstablishmentReject:
		nwucpLog.Errorf("PDU session %d rejected", n3ueSelf.PduSessionCount)
		dataplane.Fail("n3iwf_session_rejected")
		n3ueSelf.PduSessionCount++
		s.requestNextPduSession()
	case nas.MsgTypePDUSessionEstablishmentAccept:
		nwucpLog.Tracef("Get PDUSession Establishment Accept")

		pduAddress, err := nasPacket.GetPDUAddress(nasMsg.PDUSessionEstablishmentAccept)
		if err != nil {
			nwucpLog.Errorf("GetPDUAddress Fail: %+v", err)
			return
		}

		nwucpLog.Infof("PDU Address: %s", pduAddress.String())
		n3ueSelf.N3ueInfo.DnIPAddr = pduAddress.String()

		qfi := uint8(1)
		if q := n3ueSelf.TemporaryQosInfo; q != nil && len(q.QfiList) > 0 {
			qfi = q.QfiList[0]
			for _, f := range q.QfiList {
				if f == 1 {
					qfi = 1
				}
			}
		}
		if err = dataplane.Bind(pduAddress, n3ueSelf.TemporaryUPIPAddr, qfi); err != nil {
			nwucpLog.Errorf("PDU session: %v", err)
			return
		}

		n3ueSelf.PduSessionCount++
		s.SendProcedureEvt(context.NewPduSessionEstablishedEvt())
		s.requestNextPduSession()
	}
}

// handleStartPduSessionEstablishmentEvt starts the PDU sessions once: when the
// UE policy arrives, or when waiting for it times out.
func (s *Server) handleStartPduSessionEstablishmentEvt() {
	logger.NWuCPLog.Tracef("Get Start PduSession Establishment")
	if uepolicy.Plan(configuredSession()) {
		// The AMF may handle two messages that arrive together in either order, and drops a
		// session request that overtakes Registration Complete. Over a slow path TCP sends
		// them together unless the first has had time to leave.
		time.Sleep(1500 * time.Millisecond)
		s.requestNextPduSession()
	}
}

func (s *Server) requestNextPduSession() {
	spec, ok := uepolicy.Next()
	if !ok {
		return
	}
	count := s.Context().PduSessionCount
	attempts := 0
	var send func()
	send = func() {
		n3ueSelf := s.Context()
		err := SendPduSessionEstablishmentRequest(n3ueSelf.RanUeContext, n3ueSelf.N3IWFRanUe.TCPConnection,
			count, spec)
		if err != nil {
			logger.NWuCPLog.Errorf("SendPduSessionEstablishmentRequest Fail: %+v", err)
		}
		// The core can drop a request (a passing failure of its own, or one that overtook
		// Registration Complete) and it says nothing this UE acts on.
		if attempts++; attempts < 3 {
			time.AfterFunc(8*time.Second, func() {
				if s.serverCtx.Err() == nil {
					s.SendNwucpEvt(&context.RetryPduSessionEvt{Count: count, Retry: send})
				}
			})
		}
	}
	send()
}

func (s *Server) handleSendDeregistrationEvt() {
	nwucpLog := logger.NWuCPLog
	nwucpLog.Tracef("Get Send Deregistration")

	s.SendDeregistration()
}

func (s *Server) handleDeregistrationReqUeTerminated(evt *context.HandleDeregistrationReqUeTerminatedEvt) {
	nwucpLog := logger.NWuCPLog
	nwucpLog.Tracef("Get Deregistration Request UE Terminated")

	n3ueSelf := s.Context()
	nasMsg := evt.NasMsg
	deregistrationRequest := nasMsg.DeregistrationRequestUETerminatedDeregistration
	if deregistrationRequest == nil {
		nwucpLog.Errorf("Deregistration Request UE Terminated is nil")
		return
	}

	deregType := deregistrationRequest.SpareHalfOctetAndDeregistrationType
	deregistrationAccept := nasPacket.GetDeregistrationAccept()
	if deregType.GetReRegistrationRequired() == 1 {
		nwucpLog.Infof("handleDeregistrationReqUeTerminated(): Core network triggered re-registration required")
		n3ueSelf.ReRegistrationRequired = true
	}

	// Send Deregistration Accept
	SendNasMsg(n3ueSelf.RanUeContext, n3ueSelf.N3IWFRanUe.TCPConnection, deregistrationAccept)

	// Stop TCP connection
	s.StopTCPConnection()
}
