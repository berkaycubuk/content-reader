package chunker

import (
	"fmt"
	"regexp"
	"strings"
)

const (
	// MaxChunkSize is the maximum size of each chunk in characters
	MaxChunkSize = 1500
)

// Chunker handles splitting text into manageable pieces
type Chunker struct {
	maxSize int
}

// New creates a new Chunker with default settings
func New() *Chunker {
	return &Chunker{
		maxSize: MaxChunkSize,
	}
}

// NewWithSize creates a new Chunker with custom max size
func NewWithSize(maxSize int) *Chunker {
	return &Chunker{
		maxSize: maxSize,
	}
}

// Chunk splits text into smaller chunks respecting sentence boundaries
func (c *Chunker) Chunk(text string) ([]string, error) {
	if text == "" {
		return nil, fmt.Errorf("text cannot be empty")
	}

	// Split text into sentences
	sentences := c.splitIntoSentences(text)
	if len(sentences) == 0 {
		return nil, fmt.Errorf("no sentences found in text")
	}

	var chunks []string
	var currentChunk strings.Builder

	for _, sentence := range sentences {
		sentence = strings.TrimSpace(sentence)
		if sentence == "" {
			continue
		}

		// If adding this sentence would exceed max size, start a new chunk
		if currentChunk.Len() > 0 && currentChunk.Len()+len(sentence)+1 > c.maxSize {
			chunks = append(chunks, strings.TrimSpace(currentChunk.String()))
			currentChunk.Reset()
		}

		// If a single sentence is too long, split it further
		if len(sentence) > c.maxSize {
			// Add current chunk if not empty
			if currentChunk.Len() > 0 {
				chunks = append(chunks, strings.TrimSpace(currentChunk.String()))
				currentChunk.Reset()
			}
			// Split long sentence by character limit
			for len(sentence) > c.maxSize {
				chunks = append(chunks, sentence[:c.maxSize])
				sentence = sentence[c.maxSize:]
			}
			if len(sentence) > 0 {
				currentChunk.WriteString(sentence)
			}
		} else {
			if currentChunk.Len() > 0 {
				currentChunk.WriteString(" ")
			}
			currentChunk.WriteString(sentence)
		}
	}

	// Add the last chunk if not empty
	if currentChunk.Len() > 0 {
		chunks = append(chunks, strings.TrimSpace(currentChunk.String()))
	}

	if len(chunks) == 0 {
		return nil, fmt.Errorf("no chunks created from text")
	}

	return chunks, nil
}

// splitIntoSentences splits text into sentences using basic heuristics
func (c *Chunker) splitIntoSentences(text string) []string {
	// Regex to split by sentence-ending punctuation followed by whitespace
	sentenceRegex := regexp.MustCompile(`[.!?]+[\s]+`)

	// Split the text
	parts := sentenceRegex.Split(text, -1)

	// Find the delimiters to reconstruct sentences with their punctuation
	delimiters := sentenceRegex.FindAllString(text, -1)

	var sentences []string
	for i, part := range parts {
		if strings.TrimSpace(part) == "" {
			continue
		}

		sentence := part
		if i < len(delimiters) {
			// Remove the whitespace from delimiter, add period back
			delimiter := strings.TrimSpace(delimiters[i])
			sentence = part + delimiter
		}

		sentences = append(sentences, sentence)
	}

	return sentences
}
