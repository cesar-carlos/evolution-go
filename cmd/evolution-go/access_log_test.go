package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestCeremonyAccessLogOmitsCredential(t *testing.T) {
	var output bytes.Buffer
	router := gin.New()
	router.Use(gin.LoggerWithConfig(gin.LoggerConfig{Output: &output, Skip: skipCeremonyLog}))
	for _, path := range []string{"/passkey-ceremony/fake-private", "/passkey-ceremony/fake-private/response", "/passkey-ceremony/fake-private/confirm", "/ordinary"} {
		router.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, path, nil))
	}
	if bytes.Contains(output.Bytes(), []byte("fake-private")) || !bytes.Contains(output.Bytes(), []byte("/ordinary")) {
		t.Fatal("access log did not isolate ceremony routes")
	}
}
