package nwucp

import (
	"sync"
	"testing"

	"github.com/free5gc/n3iwue/internal/logger"
	"github.com/free5gc/n3iwue/pkg/context"
)

// After the dispatcher has died of a panic, later events (disconnect, the PDU session retry timer)
// must be dropped, not take the process down with them.
func TestSendAfterDispatcherPanic(t *testing.T) {
	logger.KeepRunning() // as libn3iwf does
	s, err := NewServer(nil)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	s.Run(&wg)
	// Handling this needs the UE, which this server does not have: the dispatcher panics.
	s.SendNwucpEvt(&context.RetryPduSessionEvt{})
	wg.Wait()

	s.SendNwucpEvt(&context.RetryPduSessionEvt{})
}
