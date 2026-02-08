package fetcher

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNew(t *testing.T) {
	f := New()
	if f == nil {
		t.Fatal("New() returned nil")
	}
	if f.client == nil {
		t.Fatal("client is nil")
	}
}

func TestFetch_Success(t *testing.T) {
	expectedContent := "<html><body>Test Content</body></html>"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(expectedContent))
	}))
	defer server.Close()

	f := New()
	content, err := f.Fetch(server.URL)
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}
	if content != expectedContent {
		t.Errorf("Fetch() content = %v, want %v", content, expectedContent)
	}
}

func TestFetch_EmptyURL(t *testing.T) {
	f := New()
	_, err := f.Fetch("")
	if err == nil {
		t.Fatal("Fetch() expected error for empty URL, got nil")
	}
}

func TestFetch_InvalidStatusCode(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	f := New()
	_, err := f.Fetch(server.URL)
	if err == nil {
		t.Fatal("Fetch() expected error for non-200 status code, got nil")
	}
}

func TestFetch_InvalidURL(t *testing.T) {
	f := New()
	_, err := f.Fetch("not-a-valid-url")
	if err == nil {
		t.Fatal("Fetch() expected error for invalid URL, got nil")
	}
}
