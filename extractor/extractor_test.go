package extractor

import (
	"testing"
)

func TestNew(t *testing.T) {
	e := New()
	if e == nil {
		t.Fatal("New() returned nil")
	}
}

func TestExtract_Success(t *testing.T) {
	html := `
		<html>
			<head><title>Test Article</title></head>
			<body>
				<article>
					<h1>Test Title</h1>
					<p>This is a test paragraph with some content.</p>
					<p>This is another paragraph.</p>
				</article>
			</body>
		</html>
	`

	e := New()
	content, err := e.Extract(html, "https://example.com")
	if err != nil {
		t.Fatalf("Extract() error = %v", err)
	}
	if content == "" {
		t.Error("Extract() returned empty content")
	}
	if !containsAny(content, []string{"Test Title", "test paragraph"}) {
		t.Errorf("Extract() content doesn't contain expected text, got: %s", content)
	}
}

func TestExtract_EmptyHTML(t *testing.T) {
	e := New()
	_, err := e.Extract("", "https://example.com")
	if err == nil {
		t.Fatal("Extract() expected error for empty HTML, got nil")
	}
}

func TestExtract_InvalidHTML(t *testing.T) {
	html := `<html><body></body></html>`
	e := New()
	_, err := e.Extract(html, "https://example.com")
	if err == nil {
		t.Fatal("Extract() expected error for HTML with no content, got nil")
	}
}

func TestExtract_ComplexHTML(t *testing.T) {
	html := `
		<html>
			<head><title>Complex Article</title></head>
			<body>
				<nav>Navigation links</nav>
				<article>
					<h1>Main Article</h1>
					<p>Main content paragraph.</p>
				</article>
				<footer>Footer content</footer>
			</body>
		</html>
	`

	e := New()
	content, err := e.Extract(html, "https://example.com")
	if err != nil {
		t.Fatalf("Extract() error = %v", err)
	}
	if !containsAny(content, []string{"Main Article", "Main content"}) {
		t.Errorf("Extract() content doesn't contain main article text")
	}
}

// Helper function to check if content contains any of the expected strings
func containsAny(content string, expected []string) bool {
	for _, exp := range expected {
		if contains(content, exp) {
			return true
		}
	}
	return false
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && (s[0:len(substr)] == substr || contains(s[1:], substr))))
}
