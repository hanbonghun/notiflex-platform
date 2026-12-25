package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

// 종료할 때 남은 트레이스를 보내는 시간. 요청 마무리 20초, preStop 5초와 합쳐 30초보다 짧아야 한다.
const traceFlushTimeout = 3 * time.Second

// startTracing을 부르기 전이나 주소가 없는 환경에서는 아무것도 기록하지 않는다.
var tracer = otel.Tracer("notiflex")

// startTracing은 트레이스를 모아 Tempo로 보내기 시작하고, 남은 것을 보내고 끝내는 함수를 반환한다.
// 백그라운드에서 보내므로 Tempo가 없어도 요청 처리는 기다리지 않는다.
func startTracing(ctx context.Context, service, podName string) (func(), error) {
	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") == "" {
		return func() {}, nil
	}
	exporter, err := otlptracegrpc.New(ctx)
	if err != nil {
		return nil, err
	}
	provider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
		sdktrace.WithResource(resource.NewSchemaless(
			attribute.String("service.name", service),
			attribute.String("service.version", version),
			attribute.String("k8s.pod.name", podName),
		)),
	)
	otel.SetTracerProvider(provider)
	return func() {
		ctx, cancel := context.WithTimeout(context.Background(), traceFlushTimeout)
		defer cancel()
		if err := provider.Shutdown(ctx); err != nil {
			log.Printf("남은 트레이스 전송 실패: %v", err)
		}
	}, nil
}

// endSpan은 오류가 있으면 실패로 표시하고 구간을 끝낸다.
func endSpan(span trace.Span, err error) {
	if err != nil {
		span.SetStatus(codes.Error, err.Error())
	}
	span.End()
}

// traceSuffix는 로그에서 트레이스를 찾을 수 있도록 줄 끝에 붙일 번호를 반환한다.
func traceSuffix(ctx context.Context) string {
	if sc := trace.SpanContextFromContext(ctx); sc.IsValid() {
		return " trace_id=" + sc.TraceID().String()
	}
	return ""
}

// traceRequests는 요청마다 트레이스를 새로 시작한다. 외부에 공개된 API라 호출한 쪽이 보낸 트레이스 번호는 쓰지 않는다.
func traceRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 상태 확인과 메트릭 수집은 몇 초마다 들어오므로 남기지 않는다.
		if r.URL.Path == "/health" || r.URL.Path == "/metrics" {
			next.ServeHTTP(w, r)
			return
		}
		ctx, span := tracer.Start(r.Context(), "HTTP "+r.Method, trace.WithSpanKind(trace.SpanKindServer))
		defer span.End()
		r = r.WithContext(ctx)
		rec := &statusRecorder{ResponseWriter: w, code: http.StatusOK}
		next.ServeHTTP(rec, r)

		// 등록한 경로만 이름에 넣는다. 어떤 경로인지는 요청을 처리한 뒤에 알 수 있다.
		if _, path, ok := strings.Cut(r.Pattern, " "); ok {
			span.SetName(r.Pattern)
			span.SetAttributes(attribute.String("http.route", path))
		}
		span.SetAttributes(attribute.Int("http.response.status_code", rec.code))
		if rec.code >= 500 {
			span.SetStatus(codes.Error, http.StatusText(rec.code))
		}
	})
}

// Kafka 메시지의 헤더에 트레이스 번호를 실어 API와 워커의 구간을 잇는다.
type recordCarrier struct{ *kgo.Record }

func (c recordCarrier) Get(key string) string {
	for _, h := range c.Headers {
		if h.Key == key {
			return string(h.Value)
		}
	}
	return ""
}

func (c recordCarrier) Set(key, value string) {
	c.Headers = append(c.Headers, kgo.RecordHeader{Key: key, Value: []byte(value)})
}

func (c recordCarrier) Keys() []string {
	keys := make([]string, 0, len(c.Headers))
	for _, h := range c.Headers {
		keys = append(keys, h.Key)
	}
	return keys
}

func injectTrace(ctx context.Context, r *kgo.Record) {
	propagation.TraceContext{}.Inject(ctx, recordCarrier{r})
}

func extractTrace(ctx context.Context, r *kgo.Record) context.Context {
	return propagation.TraceContext{}.Extract(ctx, recordCarrier{r})
}
