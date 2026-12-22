package main

import (
	"net/http"
	"os"
	"sync/atomic"
	"time"
)

// The deployer refreshes this lease inside the container. If it dies before
// switching images, the old service automatically reopens submissions.
func withDrain(next http.Handler, marker string) http.Handler {
	var active atomic.Int64
	draining := func() bool {
		info, err := os.Stat(marker)
		return err == nil && time.Since(info.ModTime()) < 2*time.Minute
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && (r.URL.Path == "/api/reports/jobs" || r.URL.Path == "/mcp") {
			// Count before checking the lease so a concurrent probe never misses
			// a request that has crossed the gate but has not yet queued a job.
			active.Add(1)
			defer active.Add(-1)
			if draining() {
				w.Header().Set("Retry-After", "15")
				w.Header().Set("Cache-Control", "no-store")
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.Header().Set("X-Content-Type-Options", "nosniff")
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte(`{"error":"服务升级中，请稍后重试"}`))
				return
			}
		}
		if r.Method == http.MethodGet && r.URL.Path == "/api/health" {
			state := "open"
			if draining() {
				state = "waiting"
				if active.Load() == 0 {
					state = "ready"
				}
			}
			w.Header().Set("X-Report-Drain", state)
		}
		next.ServeHTTP(w, r)
	})
}
