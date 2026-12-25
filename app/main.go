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
			writeError(w, http.StatusServiceUnavailable, "id unavailable")
			return
		}
		writeJSON(w, struct {
			ID          string `json:"id"`
			GeneratedBy string `json:"generated_by"`
		}{strconv.FormatInt(id, 10), podName})
	}
}

func writeError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	writeJSON(w, map[string]string{"error": msg})
}

const maxNotificationBytes = 8 << 10

// handleNotify는 알림을 큐에 넣고 바로 접수됨(202)으로 답한다. 처리는 워커가 한다.
func handleNotify(ids idGenerator, pub publisher) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Message string `json:"message"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxNotificationBytes)).Decode(&body); err != nil || body.Message == "" {
			writeError(w, http.StatusBadRequest, "message required")
			return
		}
		id, err := ids.Next(r.Context())
		if err != nil {
			log.Printf("ID 생성 실패: %v", err)
			writeError(w, http.StatusServiceUnavailable, "id unavailable")
			return
		}
		n := notification{ID: strconv.FormatInt(id, 10), Message: body.Message}
		if err := pub.Publish(r.Context(), n); err != nil {
			log.Printf("알림 접수 실패: id=%s %v", n.ID, err)
			writeError(w, http.StatusServiceUnavailable, "queue unavailable")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusAccepted)
		writeJSON(w, map[string]string{"id": n.ID, "status": "accepted"})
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

	worker := len(os.Args) > 1 && os.Args[1] == "worker"
	service := "notiflex-api"
	if worker {
		service = "notiflex-worker"
	}
	stopTracing, err := startTracing(ctx, service, podName)
	if err != nil {
		log.Fatalf("트레이싱 설정 오류: %v", err)
	}
	defer stopTracing()

	broker := os.Getenv("KAFKA_BROKER")
	// 같은 이미지를 "worker" 인자로 실행하면 웹 서버 대신 큐의 메시지를 처리한다.
	if worker {
		log.Printf("notiflex-worker %s 시작", version)
		if err := runWorker(ctx, broker); err != nil {
			log.Fatalf("워커 시작 실패: %v", err)
		}
		log.Print("정상 종료")
		return
	}

	ids := &valkeyIDs{}
	go ids.connect(ctx, os.Getenv("VALKEY_ADDR"), os.Getenv("VALKEY_PASSWORD_FILE"))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handleHealth)
	mux.HandleFunc("GET /version", handleVersion(podName))
	mux.HandleFunc("GET /id", handleID(ids, podName))
	mux.HandleFunc("GET /metrics", handleMetrics)
	// Kafka를 쓰지 않는 환경에서는 접수 경로를 열지 않는다.
	if broker != "" {
		pub, err := newKafkaPublisher(broker)
		if err != nil {
			log.Fatalf("Kafka 설정 오류: %v", err)
		}
		mux.HandleFunc("POST /notifications", handleNotify(ids, pub))
	}

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           traceRequests(logRequests(countRequests(mux))),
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
