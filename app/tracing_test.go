package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/twmb/franz-go/pkg/kgo"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestTracing(t *testing.T) {
	spans := tracetest.NewSpanRecorder()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans)))

	// API가 메시지에 실은 번호를 워커가 이어받는다.
	r := &kgo.Record{Value: []byte(`{"id":"1","message":"안녕"}`)}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /notifications", func(w http.ResponseWriter, req *http.Request) {
		injectTrace(req.Context(), r)
		w.WriteHeader(http.StatusServiceUnavailable)
	})
	mux.HandleFunc("GET /health", handleHealth)
	h := traceRequests(logRequests(countRequests(mux)))
	req := httptest.NewRequest("POST", "/notifications", nil)
	req.Header.Set("traceparent", "00-0123456789abcdef0123456789abcdef-0123456789abcdef-01")
	h.ServeHTTP(httptest.NewRecorder(), req)
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/health", nil))
	handleRecord(context.Background(), r)

	got := spans.Ended()
	if len(got) != 2 {
		t.Fatalf("구간 수 = %d, 원하는 값 2 (/health는 기록하지 않는다)", len(got))
	}
	api, worker := got[0], got[1]
	if api.Name() != "POST /notifications" || api.Status().Code.String() != "Error" {
		t.Errorf("API 구간 = %s %v", api.Name(), api.Status())
	}
	if api.SpanContext().TraceID().String() == "0123456789abcdef0123456789abcdef" {
		t.Error("외부에서 보낸 트레이스 번호를 그대로 씀")
	}
	if worker.SpanContext().TraceID() != api.SpanContext().TraceID() || worker.Parent().SpanID() != api.SpanContext().SpanID() {
		t.Error("워커 구간이 API 구간에 이어지지 않음")
	}
}
