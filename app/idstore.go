package main

import (
	"context"
	"errors"
	"log"
	"sync/atomic"
	"time"

	"github.com/valkey-io/valkey-go"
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

// connect는 연결될 때까지 재시도한다. Valkey가 없어도 앱의 다른 경로는 응답하도록 백그라운드에서 실행한다.
func (v *valkeyIDs) connect(ctx context.Context, addr, password string) {
	for {
		c, err := valkey.NewClient(valkey.ClientOption{
			InitAddress:       []string{addr},
			Password:          password,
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
func (v *valkeyIDs) Next(ctx context.Context) (int64, error) {
	p := v.client.Load()
	if p == nil {
		return 0, errNotConnected
	}
	ctx, cancel := context.WithTimeout(ctx, valkeyQueryTimeout)
	defer cancel()
	c := *p
	return c.Do(ctx, c.B().Incr().Key(idKey).Build()).AsInt64()
}
