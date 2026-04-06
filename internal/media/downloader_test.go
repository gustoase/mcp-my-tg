package media

import (
	"testing"
)

func TestIsTextFile(t *testing.T) {
	tests := []struct {
		mimeType string
		fileName string
		expected bool
	}{
		{"text/plain", "file.txt", true},
		{"application/json", "data.json", true},
		{"text/html", "page.html", true},
		{"application/javascript", "script.js", true},
		{"image/jpeg", "photo.jpg", false},
		{"video/mp4", "video.mp4", false},
		{"application/pdf", "doc.pdf", false},
		{"application/octet-stream", "file.py", true},   // .py extension
		{"application/octet-stream", "file.go", true},   // .go extension
		{"application/octet-stream", "file.bin", false},  // unknown extension
		{"", "readme.md", true},
		{"", "config.yaml", true},
		{"", "Dockerfile", false},  // no extension
		{"text/csv", "data.csv", true},
		{"application/x-yaml", "config.yml", true},
	}

	for _, tt := range tests {
		result := isTextFile(tt.mimeType, tt.fileName)
		if result != tt.expected {
			t.Errorf("isTextFile(%q, %q) = %v, expected %v", tt.mimeType, tt.fileName, result, tt.expected)
		}
	}
}
