package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"phyexp/server/internal/storage"
)

func TestPublicStatistics(t *testing.T) {
	queue, err := storage.Open(t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer queue.Close()
	s := New(queue, "test", "", true)
	send := func(method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			req.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		s.ServeHTTP(w, req)
		return w
	}
	event := `{"eventId":"00000000-0000-4000-8000-000000000001"}`
	page := send("POST", "/api/stats/pageviews", event, nil)
	if page.Code != 204 {
		t.Fatal(page.Body)
	}
	cookie := page.Result().Cookies()[0]
	if cookie.Name != "stats_visitor" || !cookie.HttpOnly || !cookie.Secure {
		t.Fatal(cookie)
	}
	if w := send("POST", "/api/stats/pageviews", event, cookie); w.Code != 204 {
		t.Fatal(w)
	}
	if w := send("POST", "/api/stats/pageviews", event+"{}", cookie); w.Code != 400 {
		t.Fatal(w)
	}
	if w := send("GET", "/api/stats?days=100", "", nil); w.Code != 400 {
		t.Fatal(w)
	}
	view := send("GET", "/api/stats?days=7", "", nil)
	var stats storage.Statistics
	if view.Code != 200 || len(view.Result().Cookies()) != 0 || strings.Contains(view.Body.String(), cookie.Value) || json.Unmarshal(view.Body.Bytes(), &stats) != nil || stats.Total.PV != 1 || stats.Total.UV != 1 {
		t.Fatal(view)
	}
}
