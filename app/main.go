package main

import (
	"context"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"
)

// 빌드할 때 -ldflags로 이미지 태그를 넣는다. CI에서는 sha-<커밋 앞 7자리>가 들어간다.
var version = "dev"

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

func handleID(ids idGenerator, podName string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := ids.Next(r.Context())
		if err != nil {
			log.Printf("ID 생성 실패: %v", err)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			writeJSON(w, map[string]string{"error": "id unavailable"})
			return
		}
		writeJSON(w, struct {
			ID          string `json:"id"`
			GeneratedBy string `json:"generated_by"`
		}{strconv.FormatInt(id, 10), podName})
	}
}

// 종료 신호 뒤 처리 중인 요청을 기다리는 시간. preStop 5초와 합쳐 Pod의 종료 유예 시간(기본 30초)보다 짧아야 한다.
const shutdownTimeout = 20 * time.Second

// serve는 ctx가 끝나면 새 연결을 받지 않고 처리 중인 요청을 마친 뒤 반환한다.
func serve(ctx context.Context, srv *http.Server, ln net.Listener) error {
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	log.Print("종료 신호 수신, 처리 중인 요청을 마치고 종료")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

func main() {
	// 쿠버네티스에서 호스트 이름은 Pod 이름과 같다.
	podName, err := os.Hostname()
	if err != nil {
		log.Fatalf("호스트 이름 조회 실패: %v", err)
	}

	// 쿠버네티스는 Pod를 내릴 때 SIGTERM을 보낸다.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer stop()

	ids := &valkeyIDs{}
	go ids.connect(ctx, os.Getenv("VALKEY_ADDR"), os.Getenv("VALKEY_PASSWORD_FILE"))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handleHealth)
	mux.HandleFunc("GET /version", handleVersion(podName))
	mux.HandleFunc("GET /id", handleID(ids, podName))
	mux.HandleFunc("GET /metrics", handleMetrics)

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           logRequests(countRequests(mux)),
		ReadHeaderTimeout: 5 * time.Second,
	}
	ln, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		log.Fatalf("포트 열기 실패: %v", err)
	}

	log.Printf("notiflex-api %s 시작: %s", version, srv.Addr)
	if err := serve(ctx, srv, ln); err != nil {
		log.Fatalf("서버 종료 오류: %v", err)
	}
	log.Print("정상 종료")
}
