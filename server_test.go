package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type transportFunc func(*http.Request) (*http.Response, error)

func (f transportFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestPage(t *testing.T) {
	old := nonce
	nonce = "test-session"
	defer func() { nonce = old }()
	w := httptest.NewRecorder()
	handler(w, httptest.NewRequest("GET", origin+"/", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), nonce) || strings.Contains(w.Body.String(), "LOCAL_NONCE") {
		t.Fatal("page session missing")
	}
}
func TestGateway(t *testing.T) {
	old, prev := client, nonce
	defer func() { client, nonce = old, prev }()
	nonce = "session"
	for _, tc := range []struct{ path, method, suffix, reply, want string }{
		{"/models", "GET", "/models", `{"data":[{"id":"sample"},{"id":"sample"}]}`, `["sample"]`},
		{"/ask", "POST", "/chat/completions", `{"choices":[{"message":{"content":"明月"}}]}`, "明月"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			client = &http.Client{Transport: transportFunc(func(r *http.Request) (*http.Response, error) {
				if r.Method != tc.method || r.URL.String() != "https://example.org/v1"+tc.suffix || r.Header.Get("Authorization") != "Bearer test-key" {
					t.Fatal("unexpected request")
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(tc.reply))}, nil
			})}
			r := httptest.NewRequest("POST", origin+tc.path, strings.NewReader(`{"key":"test-key","endpoint":"https://example.org/v1`+tc.suffix+`","model":"sample","text":"秋夜"}`))
			r.Header.Set("Origin", origin)
			r.Header.Set("X-Mojian", nonce)
			w := httptest.NewRecorder()
			handler(w, r)
			if w.Code != 200 || strings.TrimSpace(w.Body.String()) != tc.want {
				t.Fatalf("%d %s", w.Code, w.Body.String())
			}
		})
	}
}
