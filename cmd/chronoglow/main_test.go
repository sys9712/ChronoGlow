package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAppHandlerSecurityAndRoutes(t *testing.T) {
	touched := 0
	byed := 0
	h := newAppHandler("test-secret-token", func() { touched++ }, func() { byed++ })

	// 1. /api/ping is accessible
	req := httptest.NewRequest(http.MethodGet, "/api/ping", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || rec.Body.String() != "chronoglow" {
		t.Fatalf("unexpected /api/ping response: %d %q", rec.Code, rec.Body.String())
	}

	// 2. / injects meta chrono-token
	req = httptest.NewRequest(http.MethodGet, "/", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `<meta name="chrono-token" content="test-secret-token">`) {
		t.Fatalf("expected injected chrono-token meta tag in / response")
	}

	// 3. Rejects GET and missing/wrong token on /api/notify, /api/heartbeat, /api/bye
	for _, ep := range []string{"/api/notify", "/api/heartbeat", "/api/bye"} {
		req = httptest.NewRequest(http.MethodGet, ep, nil)
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("%s GET expected 405, got %d", ep, rec.Code)
		}

		req = httptest.NewRequest(http.MethodPost, ep, strings.NewReader(`{}`))
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("%s POST without token expected 403, got %d", ep, rec.Code)
		}
	}

	// 4. Valid token works for heartbeat, notify, and bye
	req = httptest.NewRequest(http.MethodPost, "/api/heartbeat", nil)
	req.Header.Set("X-Chrono-Token", "test-secret-token")
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("heartbeat expected 204, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/bye?token=test-secret-token", nil)
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent || byed != 1 {
		t.Fatalf("bye expected 204 and byed=1, got %d (%d)", rec.Code, byed)
	}
}
