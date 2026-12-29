package dataplane

import "sync/atomic"

// How far the current attempt has come, for the app to show, and why it failed if known.
const (
	StageConnecting   = 1 // no answer from the N3IWF yet
	StageAuthenticate = 2 // it answered: certificates and subscriber are being checked
	StageSession      = 3 // registered: waiting for the PDU session
)

var (
	stage  atomic.Int32
	reason atomic.Pointer[string]
)

// ResetProgress starts a new attempt.
func ResetProgress() {
	stage.Store(StageConnecting)
	reason.Store(nil)
}

func SetStage(s int32) { stage.Store(s) }

func Stage() int32 { return stage.Load() }

// Fail notes why the attempt cannot succeed. The first reason wins.
func Fail(code string) { reason.CompareAndSwap(nil, &code) }

func Reason() string {
	if r := reason.Load(); r != nil {
		return *r
	}
	return ""
}
