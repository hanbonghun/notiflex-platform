package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/valkey-io/valkey-go"
	"go.opentelemetry.io/otel/trace"
)

const (
	idKey              = "notiflex:id"
	valkeyRetryDelay   = 3 * time.Second
	valkeyQueryTimeout = 2 * time.Second
)

var errNotConnected = errors.New("Valkey에 아직 연결되지 않음")

type idGenerator interface {
	Next(ctx context.Context) (int64, error)
}

// 모든 Pod가 Valkey의 카운터 하나를 함께 쓴다.
type valkeyIDs struct {
	client atomic.Pointer[valkey.Client]
}

// readPassword는 파일에서 비밀번호를 읽는다. 파일 끝의 줄바꿈은 비밀번호에 포함하지 않는다.
func readPassword(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	password := strings.TrimRight(string(b), "\r\n")
	if password == "" {
		return "", fmt.Errorf("비밀번호 파일이 비어 있음: %s", path)
	}
	return password, nil
}

// connect는 연결될 때까지 재시도한다. Valkey가 없어도 앱의 다른 경로는 응답하도록 백그라운드에서 실행한다.
func (v *valkeyIDs) connect(ctx context.Context, addr, passwordFile string) {
	for {
		c, err := valkey.NewClient(valkey.ClientOption{
			InitAddress: []string{addr},
			// 새로 연결할 때마다 읽으므로 비밀번호가 교체되면 다음 연결부터 새 값을 쓴다.
			AuthCredentialsFn: func(valkey.AuthCredentialsContext) (valkey.AuthCredentials, error) {
				password, err := readPassword(passwordFile)
				return valkey.AuthCredentials{Password: password}, err
			},
			ForceSingleClient: true,
			DisableCache:      true,
		})
		if err == nil {
			v.client.Store(&c)
			log.Print("Valkey 연결됨")
			return
		}
		log.Printf("Valkey 연결 재시도: %v", err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(valkeyRetryDelay):
		}
	}
}

// Next는 카운터를 1 올린 값을 반환한다. INCR은 하나씩 처리되므로 동시에 호출해도 번호가 겹치지 않는다.
func (v *valkeyIDs) Next(ctx context.Context) (id int64, err error) {
	ctx, span := tracer.Start(ctx, "valkey INCR", trace.WithSpanKind(trace.SpanKindClient))
	defer func() { endSpan(span, err) }()
	p := v.client.Load()
	if p == nil {
		return 0, errNotConnected
	}
	ctx, cancel := context.WithTimeout(ctx, valkeyQueryTimeout)
	defer cancel()
	c := *p
	return c.Do(ctx, c.B().Incr().Key(idKey).Build()).AsInt64()
}
