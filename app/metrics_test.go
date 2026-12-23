package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMetrics(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handleHealth)
	mux.HandleFunc("GET /metrics", handleMetrics)
	h := countRequests(mux)

	get := func(path string) string {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		return w.Body.String()
	}
	get("/health")
	get("/health")
	get("/none-1")
	get("/none-2")

	body := get("/metrics")
	for _, want := range []string{
		`http_requests_total{path="/health",code="200"} 2`,
		`http_requests_total{path="other",code="404"} 2`,
	} {
		if !strings.Contains(body, want+"\n") {
			t.Errorf("%q 없음:\n%s", want, body)
		}
	}
}
