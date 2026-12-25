package main

import (
	"context"
	"errors"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeIDs struct {
	n   int64
	err error
}

func (f *fakeIDs) Next(context.Context) (int64, error) {
	f.n++
	return f.n, f.err
}

func TestHandleID(t *testing.T) {
	ids := &fakeIDs{}
	// Pod가 달라도 같은 저장소를 쓰면 번호가 이어진다.
	for i, pod := range []string{"pod-a", "pod-b"} {
		w := httptest.NewRecorder()
		handleID(ids, pod)(w, httptest.NewRequest("GET", "/id", nil))
		want := []string{`{"id":"1","generated_by":"pod-a"}`, `{"id":"2","generated_by":"pod-b"}`}[i]
		if got := strings.TrimSpace(w.Body.String()); got != want {
			t.Errorf("응답 = %s, 원하는 값 %s", got, want)
		}
	}
}

func TestHandleIDUnavailable(t *testing.T) {
	for _, ids := range []idGenerator{&fakeIDs{err: errors.New("secret-host 연결 실패")}, &valkeyIDs{}} {
		w := httptest.NewRecorder()
		handleID(ids, "test")(w, httptest.NewRequest("GET", "/id", nil))
		if w.Code != 503 {
			t.Errorf("상태 코드 = %d, 원하는 값 503", w.Code)
		}
		if strings.Contains(w.Body.String(), "secret-host") {
			t.Errorf("내부 오류가 응답에 노출됨: %s", w.Body.String())
		}
	}
}

func TestReadPassword(t *testing.T) {
	path := filepath.Join(t.TempDir(), "password")
	if _, err := readPassword(path); err == nil {
		t.Error("파일이 없는데 오류가 없음")
	}
	for content, want := range map[string]string{"pw": "pw", "pw\n": "pw", "\n": ""} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := readPassword(path)
		if got != want || (err != nil) != (want == "") {
			t.Errorf("%q: 결과 = %q, %v", content, got, err)
		}
	}
}
