//go:build android || ios

// Package main is the library the Android app and the iOS tunnel extension load.
package main

/*
#include <stdlib.h>
#include "log.h"
*/
import "C"

import (
	"context"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/free5gc/n3iwue/internal/dataplane"
	"github.com/free5gc/n3iwue/internal/logger"
	"github.com/free5gc/n3iwue/internal/nwucp"
	"github.com/free5gc/n3iwue/internal/util"
	ue "github.com/free5gc/n3iwue/pkg/context"
	"github.com/free5gc/n3iwue/pkg/factory"
	"github.com/free5gc/n3iwue/pkg/ike"
	"github.com/free5gc/n3iwue/pkg/service"
)

var (
	mu     sync.Mutex
	app    *service.N3iwueApp
	cancel context.CancelFunc
	// generation numbers the sessions, so that stopping a replaced one leaves its successor alone.
	generation int
	// ended is closed when the current session is lost or torn down; lost tells which.
	ended chan struct{}
	lost  bool
	// registered is set once a PDU session exists; only then is there anything to deregister.
	registered bool
)

func end(wasLost bool) {
	if ended != nil {
		lost = wasLost
		close(ended)
		ended = nil
	}
}

func logf(format string, args ...any) {
	s := C.CString(fmt.Sprintf(format, args...))
	defer C.free(unsafe.Pointer(s))
	C.logline(s)
}

type logWriter struct{}

func (logWriter) Write(b []byte) (int, error) {
	logf("%s", b)
	return len(b), nil
}

func init() {
	logger.SetOutput(logWriter{})
	logger.KeepRunning()
}

type tunFile struct{ f *os.File }

func (t tunFile) Read(b []byte) (int, error) { return t.f.Read(b) }
func (t tunFile) Write(b []byte) error {
	_, err := t.f.Write(b)
	return err
}

//export n3Start
func n3Start(config, dir, serverName *C.char, attempt C.int) *C.char {
	mu.Lock()
	defer mu.Unlock()
	// Before anything else: the app asks how far this attempt is while it runs.
	dataplane.ResetProgress()
	// A new start replaces whatever is left of the previous session.
	teardown()
	generation++
	_ = os.Setenv("EAPTLS_DIR", C.GoString(dir))
	_ = os.Setenv("EAPTLS_SERVER_NAME", C.GoString(serverName))
	if err := factory.InitConfigFactory(C.GoString(config)); err != nil {
		logf("config: %v", err)
		return C.CString("error bad_config")
	}
	dataplane.Errorf = logf
	done := make(chan struct{})
	ended, lost = done, false
	waiting = done
	session := generation
	onLost := func() {
		// Called on the stack's own goroutine, which teardown waits for: do not block it.
		go func() {
			mu.Lock()
			defer mu.Unlock()
			if session == generation {
				logf("connection lost")
				end(true)
			}
		}()
	}
	ike.OnLost, nwucp.OnClosed = onLost, onLost
	up := make(chan string, 1)
	dataplane.OnPDU(func(p dataplane.PDU) {
		select {
		case up <- p.Address.String():
		default:
		}
	})
	util.InitN3UEContext()
	ctx, stop := context.WithCancel(context.Background())
	a, err := service.NewApp(ctx, &factory.N3ueConfig)
	if err != nil {
		stop()
		logf("create: %v", err)
		return C.CString("error n3iwf_failed")
	}
	app, cancel = a, stop
	go func() {
		if err := a.Run(); err != nil {
			logf("run: %v", err)
		}
	}()
	deadline := time.After(30 * time.Second)
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
wait:
	for {
		select {
		case address := <-up:
			registered = true
			return C.CString(fmt.Sprintf("ok %s %d", address, generation))
		case <-tick.C:
			if cancelled.Load() >= int32(attempt) {
				teardown()
				logf("start cancelled")
				return C.CString("error cancelled")
			}
		case <-deadline:
			break wait
		}
	}
	{
		// Where it stopped tells what to say, unless a step said why.
		code := dataplane.Reason()
		if code == "" {
			switch dataplane.Stage() {
			case dataplane.StageConnecting:
				code = "n3iwf_no_answer"
			case dataplane.StageAuthenticate:
				code = "n3iwf_auth_failed"
			default:
				code = "n3iwf_no_session"
			}
		}
		teardown()
		logf("no PDU session within 30s: %s", code)
		return C.CString("error " + code)
	}
}

// waiting is the ended channel of the current generation, kept after it has been closed.
var waiting chan struct{}

// n3Wait blocks until the session ends and returns 1 if it was lost, 0 if it was stopped.
//
//export n3Wait
func n3Wait(session C.int) C.int {
	mu.Lock()
	if int(session) != generation || waiting == nil {
		mu.Unlock()
		return 0
	}
	ch := waiting
	mu.Unlock()
	<-ch
	mu.Lock()
	defer mu.Unlock()
	if int(session) == generation && lost {
		return 1
	}
	return 0
}

// cancelled is the newest attempt that has been called off.
var cancelled atomic.Int32

// n3Cancel makes the given attempt give up. It does not take mu, which n3Start holds.
//
//export n3Cancel
func n3Cancel(attempt C.int) {
	cancelled.Store(int32(attempt))
}

// n3Stage tells how far the running attempt has come. It does not take mu, which n3Start holds.
//
//export n3Stage
func n3Stage() C.int {
	return C.int(dataplane.Stage())
}

//export n3Traffic
func n3Traffic(sent C.int) C.longlong {
	rx, tx := dataplane.Traffic()
	if sent != 0 {
		return C.longlong(tx)
	}
	return C.longlong(rx)
}

//export n3Socket
func n3Socket(i C.int) C.int {
	s := dataplane.Sockets()
	if int(i) >= len(s) {
		return -1
	}
	return C.int(s[i])
}

//export n3Attach
func n3Attach(fd C.int) {
	// The VPN interface is handed over in blocking mode unless told otherwise.
	_ = syscall.SetNonblock(int(fd), true)
	f := os.NewFile(uintptr(fd), "tun")
	mu.Lock()
	tun = f
	mu.Unlock()
	dataplane.Attach(tunFile{f})
}

var tun *os.File

//export n3Stop
func n3Stop(session C.int) {
	mu.Lock()
	defer mu.Unlock()
	if int(session) == generation {
		teardown()
	}
}

// teardown ends the current session. The caller holds mu.
func teardown() {
	end(false)
	ike.OnLost, nwucp.OnClosed = nil, nil
	if app != nil {
		if registered {
			app.SendNwucpEvt(ue.NewSendDeregistrationEvt())
			time.Sleep(2 * time.Second)
			registered = false
		}
		cancel()
		app.WaitRoutineStopped()
		app = nil
	}
	dataplane.Reset()
	ike.Reset()
	if tun != nil {
		_ = tun.Close()
		tun = nil
	}
}

func main() {}
