package tts

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNew(t *testing.T) {
	c := New("http://localhost:8880")
	if c == nil {
		t.Fatal("New() returned nil")
	}
	if c.client == nil {
		t.Fatal("client is nil")
	}
	if c.baseURL != "http://localhost:8880" {
		t.Errorf("baseURL = %v, want %v", c.baseURL, "http://localhost:8880")
	}
}

func TestGenerateSpeech_Success(t *testing.T) {
	expectedAudio := []byte("fake audio data")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("Expected POST request, got %s", r.Method)
		}
		if r.URL.Path != "/v1/audio/speech" {
			t.Errorf("Expected path /v1/audio/speech, got %s", r.URL.Path)
		}

		body, _ := io.ReadAll(r.Body)
		var req SpeechRequest
		if err := json.Unmarshal(body, &req); err != nil {
			t.Errorf("Failed to unmarshal request: %v", err)
		}

		if req.Voice != "af_heart" {
			t.Errorf("Expected voice af_heart, got %s", req.Voice)
		}
		if req.ResponseFormat != "mp3" {
			t.Errorf("Expected response format mp3, got %s", req.ResponseFormat)
		}
		if req.Model != "kokoro" {
			t.Errorf("Expected model kokoro, got %s", req.Model)
		}

		w.WriteHeader(http.StatusOK)
		w.Write(expectedAudio)
	}))
	defer server.Close()

	c := New(server.URL)
	audio, err := c.GenerateSpeech("Hello, world!")
	if err != nil {
		t.Fatalf("GenerateSpeech() error = %v", err)
	}
	if string(audio) != string(expectedAudio) {
		t.Errorf("GenerateSpeech() audio = %v, want %v", audio, expectedAudio)
	}
}

func TestGenerateSpeech_EmptyText(t *testing.T) {
	c := New("http://localhost:8880")
	_, err := c.GenerateSpeech("")
	if err == nil {
		t.Fatal("GenerateSpeech() expected error for empty text, got nil")
	}
}

func TestGenerateSpeech_ServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte("Internal server error"))
	}))
	defer server.Close()

	c := New(server.URL)
	_, err := c.GenerateSpeech("Hello, world!")
	if err == nil {
		t.Fatal("GenerateSpeech() expected error for server error, got nil")
	}
}

func TestGenerateSpeech_InvalidURL(t *testing.T) {
	c := New("http://invalid-url-that-does-not-exist:99999")
	_, err := c.GenerateSpeech("Hello, world!")
	if err == nil {
		t.Fatal("GenerateSpeech() expected error for invalid URL, got nil")
	}
}
