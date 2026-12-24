package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync/atomic"
	"time"
)

// 빌드할 때 -ldflags로 이미지 태그를 넣는다. CI에서는 sha-<커밋 앞 7자리>가 들어간다.
var version = "dev"

// Pod마다 따로 세는 인메모리 카운터. 재시작하면 0부터 다시 시작한다.
var counter atomic.Int64

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("응답 쓰기 실패: %v", err)
	}
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]string{"status": "ok"})
}

func handleVersion(podName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, struct {
			Version  string `json:"version"`
			ServedBy string `json:"served_by"`
		}{version, podName})
	}
}

func handleID(podName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, struct {
			ID          string `json:"id"`
			GeneratedBy string `json:"generated_by"`
		}{strconv.FormatInt(counter.Add(1), 10), podName})
	}
}

func main() {
	// 쿠버네티스에서 호스트 이름은 Pod 이름과 같다.
	podName, err := os.Hostname()
	if err != nil {
		log.Fatalf("호스트 이름 조회 실패: %v", err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handleHealth)
	mux.HandleFunc("GET /version", handleVersion(podName))
	mux.HandleFunc("GET /id", handleID(podName))
	mux.HandleFunc("GET /metrics", handleMetrics)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           logRequests(countRequests(mux)),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("notiflex-api %s 시작: %s", version, srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
