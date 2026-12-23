package main

import (
	"fmt"
	"net/http"
	"sort"
	"strings"
	"sync"
)

type requestKey struct {
	path string
	code int
}

// 경로와 상태 코드별 요청 수. Pod마다 따로 세고, 합산은 Prometheus에서 한다.
var (
	requestsMu sync.Mutex
	requests   = map[requestKey]uint64{}
)

// 핸들러가 보낸 상태 코드를 기억한다.
type statusRecorder struct {
	http.ResponseWriter
	code int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.code = code
	s.ResponseWriter.WriteHeader(code)
}

func countRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &statusRecorder{ResponseWriter: w, code: http.StatusOK}
		next.ServeHTTP(rec, r)

		// 요청받은 주소를 그대로 쓰면 없는 주소마다 시계열이 늘어나므로 등록한 경로만 구분한다.
		path := "other"
		if _, p, ok := strings.Cut(r.Pattern, " "); ok {
			path = p
		}
		requestsMu.Lock()
		requests[requestKey{path, rec.code}]++
		requestsMu.Unlock()
	})
}

// Prometheus 텍스트 형식으로 요청 수를 내보낸다.
func handleMetrics(w http.ResponseWriter, r *http.Request) {
	requestsMu.Lock()
	lines := make([]string, 0, len(requests))
	for k, n := range requests {
		lines = append(lines, fmt.Sprintf("http_requests_total{path=%q,code=\"%d\"} %d\n", k.path, k.code, n))
	}
	requestsMu.Unlock()
	sort.Strings(lines)

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	fmt.Fprint(w, "# HELP http_requests_total 처리한 HTTP 요청 수\n# TYPE http_requests_total counter\n", strings.Join(lines, ""))
}
