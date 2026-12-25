package main

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
)

type fakePublisher struct {
	sent []notification
	err  error
}

func (f *fakePublisher) Publish(_ context.Context, n notification) error {
	if f.err == nil {
		f.sent = append(f.sent, n)
	}
	return f.err
}

func TestHandleNotify(t *testing.T) {
	secret := errors.New("secret-host 연결 실패")
	for name, tc := range map[string]struct {
		body   string
		idErr  error
		pubErr error
		code   int
		sent   int
	}{
		"접수":       {`{"message":"안녕"}`, nil, nil, 202, 1},
		"내용 없음":    {`{"message":""}`, nil, nil, 400, 0},
		"JSON 아님":  {`안녕`, nil, nil, 400, 0},
		"너무 큼":     {`{"message":"` + strings.Repeat("a", maxNotificationBytes) + `"}`, nil, nil, 400, 0},
		"번호 생성 실패": {`{"message":"안녕"}`, secret, nil, 503, 0},
		"큐 저장 실패":  {`{"message":"안녕"}`, nil, secret, 503, 0},
	} {
		t.Run(name, func(t *testing.T) {
			pub := &fakePublisher{err: tc.pubErr}
			w := httptest.NewRecorder()
			handleNotify(&fakeIDs{err: tc.idErr}, pub)(w, httptest.NewRequest("POST", "/notifications", strings.NewReader(tc.body)))
			if w.Code != tc.code || len(pub.sent) != tc.sent {
				t.Errorf("상태 코드 = %d, 보낸 수 = %d, 원하는 값 %d, %d", w.Code, len(pub.sent), tc.code, tc.sent)
			}
			if strings.Contains(w.Body.String(), "secret-host") {
				t.Errorf("내부 오류가 응답에 노출됨: %s", w.Body.String())
			}
			if tc.sent == 1 && pub.sent[0] != (notification{ID: "1", Message: "안녕"}) {
				t.Errorf("보낸 메시지 = %+v", pub.sent[0])
			}
		})
	}
}

func TestProcess(t *testing.T) {
	for value, ok := range map[string]bool{
		`{"id":"1","message":"안녕"}`: true,
		`{"test":1}`:                false,
		`안녕`:                        false,
	} {
		if err := process(context.Background(), []byte(value)); (err == nil) != ok {
			t.Errorf("%s: 오류 = %v", value, err)
		}
	}
}
