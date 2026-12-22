package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDrain(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "drain")
	started, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	h := withDrain(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery == "slow" {
			close(started)
			<-release
		}
		w.WriteHeader(200)
	}), marker)
	request := func(method, path string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, path, nil))
		return w
	}
	state := func() string { return request("GET", "/api/health").Header().Get("X-Report-Drain") }
	go func() {
		defer close(done)
		request("POST", "/mcp?slow")
	}()
	<-started
	if err := os.WriteFile(marker, nil, 0600); err != nil {
		close(release)
		t.Fatal(err)
	}
	if state() != "waiting" {
		t.Error("lost in-flight request")
	}
	close(release)
	<-done
	for _, path := range []string{"/api/reports/jobs", "/mcp"} {
		if w := request("POST", path); w.Code != 503 || w.Header().Get("Retry-After") == "" {
			t.Error(path, w.Code)
		}
	}
	if state() != "ready" || request("GET", "/api/reports/session").Code != 200 {
		t.Error("expected ready with reads allowed")
	}
	old := time.Now().Add(-3 * time.Minute)
	if err := os.Chtimes(marker, old, old); err != nil {
		t.Fatal(err)
	}
	if state() != "open" || request("POST", "/api/reports/jobs").Code != 200 {
		t.Error("expired lease should reopen submissions")
	}
}
