package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func newTestHandler() http.Handler {
	return &server{store: NewURLStore()}
}

func TestShortenAndRedirect(t *testing.T) {
	handler := newTestHandler()
	request := httptest.NewRequest(http.MethodPost, "/shorten", strings.NewReader("https://example.com/path?q=1"))
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Fatalf("POST /shorten status = %d, want %d; body: %s", recorder.Code, http.StatusCreated, recorder.Body.String())
	}
	code := recorder.Body.String()
	if code == "" || strings.ContainsAny(code, "/\n") {
		t.Fatalf("invalid short code %q", code)
	}

	request = httptest.NewRequest(http.MethodGet, "/"+code, nil)
	recorder = httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusFound {
		t.Fatalf("GET /%s status = %d, want %d", code, recorder.Code, http.StatusFound)
	}
	if got := recorder.Header().Get("Location"); got != "https://example.com/path?q=1" {
		t.Errorf("Location = %q, want original URL", got)
	}
}

func TestHealth(t *testing.T) {
	recorder := httptest.NewRecorder()
	newTestHandler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/health", nil))

	if recorder.Code != http.StatusOK {
		t.Fatalf("GET /health status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got := recorder.Body.String(); got != "ok" {
		t.Errorf("GET /health body = %q, want %q", got, "ok")
	}
}

func TestShortenRejectsInvalidRequests(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		path       string
		body       string
		wantStatus int
	}{
		{name: "empty URL", method: http.MethodPost, path: "/shorten", wantStatus: http.StatusBadRequest},
		{name: "unsupported scheme", method: http.MethodPost, path: "/shorten", body: "ftp://example.com", wantStatus: http.StatusBadRequest},
		{name: "missing host", method: http.MethodPost, path: "/shorten", body: "https:///path", wantStatus: http.StatusBadRequest},
		{name: "too long", method: http.MethodPost, path: "/shorten", body: "https://example.com/" + strings.Repeat("a", maxURLLength), wantStatus: http.StatusRequestEntityTooLarge},
		{name: "wrong method", method: http.MethodGet, path: "/shorten", wantStatus: http.StatusMethodNotAllowed},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(test.method, test.path, strings.NewReader(test.body))
			newTestHandler().ServeHTTP(recorder, request)
			if recorder.Code != test.wantStatus {
				t.Errorf("status = %d, want %d; body: %s", recorder.Code, test.wantStatus, recorder.Body.String())
			}
		})
	}
}

func TestRedirectReturnsNotFound(t *testing.T) {
	for _, path := range []string{"/unknown", "/", "/multiple/parts"} {
		t.Run(path, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			newTestHandler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
			if recorder.Code != http.StatusNotFound {
				t.Errorf("GET %s status = %d, want %d", path, recorder.Code, http.StatusNotFound)
			}
		})
	}
}

func TestStoreConcurrentAccess(t *testing.T) {
	store := NewURLStore()
	const count = 20
	codes := make(chan string, count)
	errs := make(chan error, count)
	var wg sync.WaitGroup

	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			code, err := store.Add(fmt.Sprintf("https://example.com/%d", i))
			if err != nil {
				errs <- err
				return
			}
			codes <- code
			if _, ok := store.Get(code); !ok {
				errs <- fmt.Errorf("code %q not found after insertion", code)
			}
		}(i)
	}
	wg.Wait()
	close(codes)
	close(errs)

	for err := range errs {
		t.Error(err)
	}
	seen := make(map[string]bool)
	for code := range codes {
		if seen[code] {
			t.Errorf("duplicate code %q", code)
		}
		seen[code] = true
	}
}
