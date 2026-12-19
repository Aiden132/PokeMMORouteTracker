package ocr

import (
	"image"
	"testing"
)

func TestCropRoute(t *testing.T) {
	// Create a sample 1920x1080 image.
	img := image.NewRGBA(image.Rect(0, 0, 1920, 1080))

	cropped := CropRoute(img)

	bounds := cropped.Bounds()

	if bounds.Dx() != 600 {
		t.Errorf("Expected width 600, got %d", bounds.Dx())
	}

	if bounds.Dy() != 40 {
    	t.Errorf("Expected height 40, got %d", bounds.Dy())
	}
}

func TestExtractRouteName(t *testing.T) {
	ocrText := `ic]
Route 103 ROUTE: CHS
G Sun 02:03 - Winter - G Clear
© $134,861`

	route := ExtractRouteName(ocrText)

	expected := "Route 103"

	if route != expected {
		t.Errorf("Expected %q, got %q", expected, route)
	}
}
