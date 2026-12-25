package main

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestLogRequests(t *testing.T) {
	var buf bytes.Buffer
	log.SetOutput(&buf)
	defer log.SetOutput(os.Stderr)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handleHealth)
	mux.HandleFunc("GET /id", handleID(&fakeIDs{}, "test"))
	h := logRequests(mux)
	for _, path := range []string{"/health", "/metrics", "/id?token=secret", "/none", "/a%0Ab"} {
		h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", path, nil))
	}

	out := buf.String()
	for _, want := range []string{
		`method=GET path="/id" status=200 duration=`,
		`method=GET path="/none" status=404 duration=`,
		`path="/a\nb" status=404`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("%q 없음:\n%s", want, out)
		}
	}
	if n := strings.Count(out, "\n"); n != 3 {
		t.Errorf("로그 %d줄, 3줄이어야 함:\n%s", n, out)
	}
	if strings.Contains(out, "secret") {
		t.Errorf("쿼리 문자열이 로그에 남음:\n%s", out)
	}
}
