package ocr

import (
	"os"
	"strings"
	"testing"
)

func TestReadText(t *testing.T) {
	engine := NewTesseract("tesseract")

	text, err := engine.ReadText("../../data/test.png")
	if err != nil {
		t.Fatalf("OCR failed: %v", err)
	}

	if text == "" {
		t.Fatal("Expected OCR to return text, got empty string")
	}

	t.Logf("OCR recognized: %s", text)
}
func TestSnapRoute(t *testing.T) {
	path, err := SnapRoute()
	if err != nil {
		t.Fatalf("Screenshot failed: %v", err)
	}

	t.Logf("Screenshot saved to: %s", path)

	if _, err := os.Stat(path); err != nil {
		t.Fatalf("Screenshot file was not created: %v", err)
	}
}
func TestReadCurrentRoute(t *testing.T) {
	route, err := ReadCurrentRoute()
	if err != nil {
		t.Fatalf("Failed to read current route: %v", err)
	}

	t.Logf("Detected route: %s", route)

	if !strings.HasPrefix(route, "Route ") {
		t.Fatalf("Expected a route name, got: %s", route)
	}
}
