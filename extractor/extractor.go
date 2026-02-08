package extractor

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/go-shiori/go-readability"
)

// Extractor handles extracting readable content from HTML
type Extractor struct{}

// New creates a new Extractor
func New() *Extractor {
	return &Extractor{}
}

// Extract extracts the main readable text content from HTML
func (e *Extractor) Extract(html, urlStr string) (string, error) {
	if html == "" {
		return "", fmt.Errorf("html content cannot be empty")
	}

	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return "", fmt.Errorf("failed to parse URL: %w", err)
	}

	article, err := readability.FromReader(strings.NewReader(html), parsedURL)
	if err != nil {
		return "", fmt.Errorf("failed to parse HTML: %w", err)
	}

	if article.TextContent == "" {
		return "", fmt.Errorf("no readable content found")
	}

	return article.TextContent, nil
}
