package minio_storage

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync/atomic"
	"testing"
)

func TestPrivateBucketUsesSignedURLsWithoutPolicyChanges(t *testing.T) {
	const path = "/private-media/evolution-go-medias/photo.png"
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path != path || r.URL.Query().Has("policy") {
			t.Errorf("unexpected bucket operation: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if r.Header.Get("Authorization") == "" {
			t.Error("expected authenticated object request")
		}
		w.Header().Set("ETag", `"aabbccdd"`)
		switch r.Method {
		case http.MethodPut:
			if _, err := io.Copy(io.Discard, r.Body); err != nil {
				t.Error(err)
			}
		case http.MethodHead:
			w.Header().Set("Content-Length", "5")
			w.Header().Set("Last-Modified", "Mon, 02 Jan 2006 15:04:05 GMT")
		default:
			t.Errorf("unexpected method: %s", r.Method)
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer server.Close()

	// Capture stdout locally so a regression cannot print the signed URL in CI.
	output, err := os.CreateTemp(t.TempDir(), "stdout")
	if err != nil {
		t.Fatal(err)
	}
	defer output.Close()
	previous := os.Stdout
	os.Stdout = output
	defer func() { os.Stdout = previous }()

	storage, err := NewMinioMediaStorage(strings.TrimPrefix(server.URL, "http://"), "test-access", "test-secret", "private-media", "us-east-1", false)
	if err != nil {
		t.Fatal(err)
	}
	if requests.Load() != 0 {
		t.Error("construction must not contact the bucket")
	}
	checkURL := func(raw string, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		u, err := url.Parse(raw)
		if err != nil || u.Path != path || u.Query().Get("X-Amz-Signature") == "" || u.Query().Get("X-Amz-Expires") != "604800" {
			t.Fatal("expected a seven-day signed object URL")
		}
	}
	checkURL(storage.Store(t.Context(), []byte("image"), "photo.png", "image/png"))
	checkURL(storage.GetURL(t.Context(), "photo.png"))
	if requests.Load() != 2 {
		t.Errorf("expected PUT and HEAD only, got %d requests", requests.Load())
	}
	info, err := output.Stat()
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() != 0 {
		t.Error("storage must not print signed URLs")
	}
}
