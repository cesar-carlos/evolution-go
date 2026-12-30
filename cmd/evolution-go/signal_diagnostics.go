package main

import (
	"github.com/gomessguii/logger"
	signalLog "go.mau.fi/libsignal/logger"
	"go.mau.fi/libsignal/signalerror"
)

// libsignal v0.2.3 logs these two intermediate steps before trying previous
// sessions. Match the exact site, level and text. Any drift keeps the original
// severity. Only WhatsMeow can attribute the final result to a specific client.
type signalDiagnostics struct {
	signalLog.Loggable
	debug func(string, ...any)
}

func (l signalDiagnostics) Error(caller, message string) {
	if caller == "SessionCipher.go:319" && message == "Unable to verify ciphertext mac: "+signalerror.ErrBadMAC.Error() {
		l.debug("Signal session verification stage=current result=pending")
		return
	}
	l.Loggable.Error(caller, message)
}

func (l signalDiagnostics) Warning(caller, message string) {
	if caller == "SessionCipher.go:263" && message == "failed to verify ciphertext MAC: "+signalerror.ErrBadMAC.Error() {
		l.debug("Signal session verification stage=fallback result=pending")
		return
	}
	l.Loggable.Warning(caller, message)
}

// The library has a process-wide logger. Initialize it only at startup,
// before launching workers. Respect an existing logger if one was installed.
func installSignalDiagnostics() {
	if signalLog.Logger != nil {
		return
	}
	signalLog.Configure("all")
	var adapter signalLog.Loggable = signalDiagnostics{Loggable: signalLog.Logger, debug: logger.LogDebug}
	signalLog.Setup(&adapter)
}
