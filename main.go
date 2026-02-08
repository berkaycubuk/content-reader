package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"content-reader/chunker"
	"content-reader/extractor"
	"content-reader/fetcher"
	"content-reader/tts"
)

const (
	kokoroBaseURL = "http://localhost:8880"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	if len(os.Args) < 2 {
		return fmt.Errorf("usage: %s <url>", os.Args[0])
	}

	url := os.Args[1]

	fmt.Printf("Fetching content from %s...\n", url)

	// Fetch webpage content
	f := fetcher.New()
	html, err := f.Fetch(url)
	if err != nil {
		return fmt.Errorf("failed to fetch content: %w", err)
	}

	fmt.Println("Extracting readable text...")

	// Extract readable text
	e := extractor.New()
	text, err := e.Extract(html, url)
	if err != nil {
		return fmt.Errorf("failed to extract text: %w", err)
	}

	fmt.Printf("Extracted %d characters of text\n", len(text))

	// Chunk the text
	ch := chunker.New()
	chunks, err := ch.Chunk(text)
	if err != nil {
		return fmt.Errorf("failed to chunk text: %w", err)
	}

	fmt.Printf("Split into %d chunks for processing\n", len(chunks))
	fmt.Println("Generating speech...")

	// Generate speech for each chunk
	ttsClient := tts.New(kokoroBaseURL)
	tmpDir, err := os.MkdirTemp("", "content-reader-*")
	if err != nil {
		return fmt.Errorf("failed to create temp directory: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	var chunkFiles []string
	for i, chunk := range chunks {
		fmt.Printf("Processing chunk %d/%d...\n", i+1, len(chunks))

		audioData, err := ttsClient.GenerateSpeech(chunk)
		if err != nil {
			return fmt.Errorf("failed to generate speech for chunk %d: %w", i+1, err)
		}

		chunkFile := filepath.Join(tmpDir, fmt.Sprintf("chunk_%03d.mp3", i))
		if err := os.WriteFile(chunkFile, audioData, 0644); err != nil {
			return fmt.Errorf("failed to save chunk %d: %w", i+1, err)
		}
		chunkFiles = append(chunkFiles, chunkFile)
	}

	// Generate output filename
	filename := generateFilename(url)

	// Combine audio files
	if len(chunkFiles) == 1 {
		// Only one chunk, just rename it
		if err := os.Rename(chunkFiles[0], filename); err != nil {
			return fmt.Errorf("failed to save audio file: %w", err)
		}
	} else {
		// Multiple chunks, combine them
		fmt.Println("Combining audio chunks...")
		if err := combineAudioFiles(chunkFiles, filename); err != nil {
			return fmt.Errorf("failed to combine audio files: %w", err)
		}
	}

	fmt.Printf("Successfully generated audio file: %s\n", filename)
	return nil
}

// combineAudioFiles combines multiple MP3 files into one using ffmpeg
func combineAudioFiles(inputFiles []string, outputFile string) error {
	// Check if ffmpeg is available
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return fmt.Errorf("ffmpeg not found in PATH. Please install ffmpeg to combine audio chunks")
	}

	// Create a temporary file list for ffmpeg concat
	listFile := filepath.Join(filepath.Dir(inputFiles[0]), "filelist.txt")
	var listContent strings.Builder
	for _, file := range inputFiles {
		listContent.WriteString(fmt.Sprintf("file '%s'\n", file))
	}

	if err := os.WriteFile(listFile, []byte(listContent.String()), 0644); err != nil {
		return fmt.Errorf("failed to create file list: %w", err)
	}

	// Run ffmpeg to concatenate files
	cmd := exec.Command("ffmpeg", "-f", "concat", "-safe", "0", "-i", listFile, "-c", "copy", outputFile, "-y")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ffmpeg failed: %w\nOutput: %s", err, string(output))
	}

	return nil
}

// generateFilename creates a filename based on the URL
func generateFilename(url string) string {
	// Remove protocol and clean up the URL
	cleanURL := strings.TrimPrefix(url, "https://")
	cleanURL = strings.TrimPrefix(cleanURL, "http://")

	// Replace special characters with underscores
	reg := regexp.MustCompile(`[^a-zA-Z0-9-]+`)
	cleanURL = reg.ReplaceAllString(cleanURL, "_")

	// Limit length
	if len(cleanURL) > 50 {
		cleanURL = cleanURL[:50]
	}

	// Remove trailing underscores
	cleanURL = strings.TrimRight(cleanURL, "_")

	// Add timestamp to ensure uniqueness
	timestamp := time.Now().Format("20060102_150405")

	filename := fmt.Sprintf("%s_%s.mp3", cleanURL, timestamp)

	return filepath.Clean(filename)
}
