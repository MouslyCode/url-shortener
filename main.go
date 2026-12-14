package main

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
)

const maxURLLength = 4096

type URLStore struct {
	mu   sync.RWMutex
	urls map[string]string
}

func NewURLStore() *URLStore {
	return &URLStore{urls: make(map[string]string)}
}

func (s *URLStore) Add(target string) (string, error) {
	for {
		code, err := generateCode()
		if err != nil {
			return "", err
		}

		s.mu.Lock()
		if _, exists := s.urls[code]; !exists {
			s.urls[code] = target
			s.mu.Unlock()
			return code, nil
		}
		s.mu.Unlock()
	}
}

func (s *URLStore) Get(code string) (string, bool) {
	s.mu.RLock()
	target, ok := s.urls[code]
	s.mu.RUnlock()
	return target, ok
}

func generateCode() (string, error) {
	var randomBytes [9]byte
	if _, err := rand.Read(randomBytes[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(randomBytes[:]), nil
}

type server struct {
	store *URLStore
}

func (s *server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.URL.Path == "/health":
		if r.Method != http.MethodGet {
			methodNotAllowed(w, http.MethodGet)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, "ok")
	case r.URL.Path == "/shorten":
		if r.Method != http.MethodPost {
			methodNotAllowed(w, http.MethodPost)
			return
		}
		s.shorten(w, r)
	case r.Method == http.MethodGet:
		s.redirect(w, r)
	default:
		methodNotAllowed(w, http.MethodGet)
	}
}

func (s *server) shorten(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, maxURLLength+1))
	if err != nil {
		http.Error(w, "could not read request body", http.StatusBadRequest)
		return
	}
	if len(body) > maxURLLength {
		http.Error(w, "URL is too long", http.StatusRequestEntityTooLarge)
		return
	}

	target := strings.TrimSpace(string(body))
	if err := validateURL(target); err != nil {
		http.Error(w, "body must be a valid http or https URL", http.StatusBadRequest)
		return
	}

	code, err := s.store.Add(target)
	if err != nil {
		http.Error(w, "could not create short URL", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusCreated)
	_, _ = io.WriteString(w, code)
}

func validateURL(raw string) error {
	parsed, err := url.Parse(raw)
	if err != nil {
		return err
	}
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
		return errors.New("URL must have an http or https scheme and a host")
	}
	return nil
}

func (s *server) redirect(w http.ResponseWriter, r *http.Request) {
	code := strings.TrimPrefix(r.URL.Path, "/")
	if code == "" || strings.Contains(code, "/") {
		http.NotFound(w, r)
		return
	}

	target, ok := s.store.Get(code)
	if !ok {
		http.NotFound(w, r)
		return
	}
	http.Redirect(w, r, target, http.StatusFound)
}

func methodNotAllowed(w http.ResponseWriter, allowed string) {
	w.Header().Set("Allow", allowed)
	http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	addr := ":" + strings.TrimPrefix(port, ":")
	log.Printf("URL shortener listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, &server{store: NewURLStore()}))
}
