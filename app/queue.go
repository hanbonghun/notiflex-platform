package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
	"go.opentelemetry.io/otel/trace"
)

const (
	notificationTopic  = "notifications"
	workerGroup        = "notiflex-worker"
	kafkaTimeout       = 3 * time.Second
	kafkaRetryDelay    = 3 * time.Second
	kafkaMaxFetchBytes = 1 << 20 // 밀린 메시지를 한꺼번에 읽어 메모리가 넘치지 않게 한다.
)

type notification struct {
	ID      string `json:"id"`
	Message string `json:"message"`
}

type publisher interface {
	Publish(ctx context.Context, n notification) error
}

type kafkaPublisher struct {
	client *kgo.Client
}

// newKafkaPublisher는 바로 연결하지 않는다. 보낼 때 연결하므로 Kafka가 없어도 앱의 다른 경로는 응답한다.
func newKafkaPublisher(broker string) (*kafkaPublisher, error) {
	c, err := kgo.NewClient(
		kgo.SeedBrokers(broker),
		kgo.DefaultProduceTopic(notificationTopic),
		kgo.RecordDeliveryTimeout(kafkaTimeout),
	)
	if err != nil {
		return nil, err
	}
	return &kafkaPublisher{c}, nil
}

// Publish는 Kafka가 저장했다고 답할 때까지 기다린다.
// 시간 초과로 실패해도 메시지가 저장됐을 수 있으므로, 호출한 쪽이 다시 보내면 두 번 처리될 수 있다.
func (k *kafkaPublisher) Publish(ctx context.Context, n notification) (err error) {
	ctx, span := tracer.Start(ctx, "kafka send "+notificationTopic, trace.WithSpanKind(trace.SpanKindProducer))
	defer func() { endSpan(span, err) }()
	b, err := json.Marshal(n)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, kafkaTimeout)
	defer cancel()
	done := make(chan error, 1)
	r := &kgo.Record{Key: []byte(n.ID), Value: b}
	injectTrace(ctx, r)
	k.client.Produce(ctx, r, func(_ *kgo.Record, err error) { done <- err })
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// process는 메시지 하나를 처리한다. 실제 발송 대신 로그를 남긴다. 알림 내용은 민감할 수 있어 길이만 적는다.
func process(ctx context.Context, value []byte) error {
	var n notification
	if err := json.Unmarshal(value, &n); err != nil {
		return err
	}
	if n.ID == "" || n.Message == "" {
		return fmt.Errorf("id 또는 message가 없음")
	}
	log.Printf("알림 처리: id=%s length=%d%s", n.ID, len(n.Message), traceSuffix(ctx))
	return nil
}

// handleRecord는 메시지를 넣은 요청의 트레이스에 이어서 처리 구간을 기록한다.
func handleRecord(ctx context.Context, r *kgo.Record) {
	ctx, span := tracer.Start(extractTrace(ctx, r), "kafka process "+notificationTopic, trace.WithSpanKind(trace.SpanKindConsumer))
	err := process(ctx, r.Value)
	// 형식이 틀린 메시지는 다시 읽어도 실패하므로 기록만 남기고 넘어간다.
	if err != nil {
		log.Printf("알림 건너뜀: partition=%d offset=%d %v%s", r.Partition, r.Offset, err, traceSuffix(ctx))
	}
	endSpan(span, err)
}

// runWorker는 ctx가 끝날 때까지 메시지를 꺼내 처리한다.
// 처리한 뒤에 어디까지 읽었는지 저장하므로, 중간에 죽으면 다시 처리할 수는 있어도 건너뛰지는 않는다.
func runWorker(ctx context.Context, broker string) error {
	c, err := kgo.NewClient(
		kgo.SeedBrokers(broker),
		kgo.ConsumerGroup(workerGroup),
		kgo.ConsumeTopics(notificationTopic),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()), // 처음 켜면 쌓여 있던 것부터 읽는다.
		kgo.DisableAutoCommit(),
		kgo.FetchMaxBytes(kafkaMaxFetchBytes),
		kgo.FetchMaxPartitionBytes(kafkaMaxFetchBytes),
	)
	if err != nil {
		return err
	}
	defer c.Close()

	for {
		fetches := c.PollFetches(ctx)
		if ctx.Err() != nil {
			return nil
		}
		fetches.EachError(func(_ string, partition int32, err error) {
			log.Printf("메시지 읽기 실패, 재시도: partition=%d %v", partition, err)
		})
		if fetches.Empty() {
			// 오류가 이어질 때 로그가 쏟아지지 않게 잠시 쉰다.
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(kafkaRetryDelay):
			}
			continue
		}
		fetches.EachRecord(func(r *kgo.Record) {
			handleRecord(ctx, r)
			// 종료 신호가 와도 방금 처리한 위치는 저장한다.
			commitCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), kafkaTimeout)
			defer cancel()
			if err := c.CommitRecords(commitCtx, r); err != nil {
				log.Printf("읽은 위치 저장 실패: partition=%d offset=%d %v", r.Partition, r.Offset, err)
			}
		})
	}
}
