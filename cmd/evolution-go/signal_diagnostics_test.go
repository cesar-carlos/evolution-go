package main

import (
	"fmt"
	"slices"
	"testing"

	signalLog "go.mau.fi/libsignal/logger"
)

type signalRecorder struct {
	signalLog.Loggable
	lines []string
}

func (s *signalRecorder) Warning(caller, message string) {
	s.lines = append(s.lines, "warn "+caller+" "+message)
}
func (s *signalRecorder) Error(caller, message string) {
	s.lines = append(s.lines, "error "+caller+" "+message)
}

func TestSignalDiagnosticsExactIntermediatePair(t *testing.T) {
	const (
		a        = "SessionCipher.go:319"
		b        = "SessionCipher.go:263"
		failure  = "Unable to verify ciphertext mac: mismatching MAC in signal message"
		fallback = "failed to verify ciphertext MAC: mismatching MAC in signal message"
	)
	r := &signalRecorder{}
	var debug []string
	l := signalDiagnostics{Loggable: r, debug: func(format string, args ...any) {
		debug = append(debug, fmt.Sprintf(format, args...))
	}}
	l.Error(a, failure)
	l.Warning(b, fallback)
	l.Error("Other.go:319", failure)
	l.Warning("SessionCipher.go:264", fallback)
	l.Error(a, failure+" detail")
	l.Warning(b, fallback+" detail")
	l.Warning(a, failure)
	l.Error(b, fallback)
	if !slices.Equal(debug, []string{
		"Signal session verification stage=current result=pending",
		"Signal session verification stage=fallback result=pending",
	}) || !slices.Equal(r.lines, []string{
		"error Other.go:319 " + failure,
		"warn SessionCipher.go:264 " + fallback,
		"error " + a + " " + failure + " detail",
		"warn " + b + " " + fallback + " detail",
		"warn " + a + " " + failure,
		"error " + b + " " + fallback,
	}) {
		t.Fatal("unexpected log routing")
	}
}

func TestSignalDiagnosticsStartup(t *testing.T) {
	original := signalLog.Logger
	defer func() { signalLog.Logger = original }()
	signalLog.Logger = nil
	installSignalDiagnostics()
	if _, ok := signalLog.Logger.(signalDiagnostics); !ok {
		t.Fatal("missing startup adapter")
	}
	custom := &signalRecorder{}
	signalLog.Logger = custom
	installSignalDiagnostics()
	if signalLog.Logger != custom {
		t.Fatal("overwrote custom logger")
	}
}
