package main

import (
	"log"
	"net/http"
	"time"
)

// 요청마다 로그를 한 줄 남긴다. 쿼리 문자열에는 민감한 값이 있을 수 있어 경로만 적는다.
func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 상태 확인과 메트릭 수집은 몇 초마다 들어오므로 남기지 않는다.
		if r.URL.Path == "/health" || r.URL.Path == "/metrics" {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, code: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Printf("method=%s path=%q status=%d duration=%s%s", r.Method, r.URL.Path, rec.code, time.Since(start), traceSuffix(r.Context()))
	})
}
