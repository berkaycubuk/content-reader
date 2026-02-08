package chunker

import (
	"strings"
	"testing"
)

func TestNew(t *testing.T) {
	c := New()
	if c == nil {
		t.Fatal("New() returned nil")
	}
	if c.maxSize != MaxChunkSize {
		t.Errorf("maxSize = %d, want %d", c.maxSize, MaxChunkSize)
	}
}

func TestNewWithSize(t *testing.T) {
	customSize := 500
	c := NewWithSize(customSize)
	if c == nil {
		t.Fatal("NewWithSize() returned nil")
	}
	if c.maxSize != customSize {
		t.Errorf("maxSize = %d, want %d", c.maxSize, customSize)
	}
}

func TestChunk_ShortText(t *testing.T) {
	text := "This is a short text. It has two sentences."
	c := New()
	chunks, err := c.Chunk(text)
	if err != nil {
		t.Fatalf("Chunk() error = %v", err)
	}
	if len(chunks) != 1 {
		t.Errorf("Expected 1 chunk, got %d", len(chunks))
	}
}

func TestChunk_LongText(t *testing.T) {
	// Create a text longer than MaxChunkSize
	sentence := "This is a sentence. "
	text := strings.Repeat(sentence, 100)

	c := New()
	chunks, err := c.Chunk(text)
	if err != nil {
		t.Fatalf("Chunk() error = %v", err)
	}
	if len(chunks) < 2 {
		t.Errorf("Expected multiple chunks for long text, got %d", len(chunks))
	}

	// Verify each chunk is within size limit (except possibly the last one)
	for i, chunk := range chunks {
		if len(chunk) > MaxChunkSize+100 { // Allow some margin
			t.Errorf("Chunk %d exceeds max size: %d characters", i, len(chunk))
		}
	}
}

func TestChunk_EmptyText(t *testing.T) {
	c := New()
	_, err := c.Chunk("")
	if err == nil {
		t.Fatal("Chunk() expected error for empty text, got nil")
	}
}

func TestChunk_SingleLongSentence(t *testing.T) {
	// Create a very long sentence without punctuation
	text := strings.Repeat("word ", MaxChunkSize)

	c := New()
	chunks, err := c.Chunk(text)
	if err != nil {
		t.Fatalf("Chunk() error = %v", err)
	}
	if len(chunks) < 1 {
		t.Error("Expected at least one chunk")
	}
}

func TestChunk_MultipleSentences(t *testing.T) {
	text := "First sentence. Second sentence! Third sentence? Fourth sentence."

	c := NewWithSize(30)
	chunks, err := c.Chunk(text)
	if err != nil {
		t.Fatalf("Chunk() error = %v", err)
	}
	if len(chunks) < 2 {
		t.Errorf("Expected multiple chunks, got %d", len(chunks))
	}
}

func TestChunk_PreservesContent(t *testing.T) {
	text := "Sentence one. Sentence two. Sentence three."

	c := New()
	chunks, err := c.Chunk(text)
	if err != nil {
		t.Fatalf("Chunk() error = %v", err)
	}

	// Verify no content is lost
	combined := strings.Join(chunks, " ")
	if !strings.Contains(combined, "Sentence one") {
		t.Error("Content lost: 'Sentence one'")
	}
	if !strings.Contains(combined, "Sentence two") {
		t.Error("Content lost: 'Sentence two'")
	}
	if !strings.Contains(combined, "Sentence three") {
		t.Error("Content lost: 'Sentence three'")
	}
}

func TestSplitIntoSentences(t *testing.T) {
	text := "First sentence. Second sentence! Third sentence?"

	c := New()
	sentences := c.splitIntoSentences(text)

	if len(sentences) != 3 {
		t.Errorf("Expected 3 sentences, got %d", len(sentences))
	}
}
