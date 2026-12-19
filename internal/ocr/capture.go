package ocr

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"time"

	"github.com/kbinani/screenshot"
)

func SnapRoute() (string, error) {
	// Get the number of available displays.
	displayCount := screenshot.NumActiveDisplays()

	if displayCount == 0 {
		return "", fmt.Errorf("no active displays found")
	}

	// Capture the primary display.
	bounds := screenshot.GetDisplayBounds(0)
	img, err := screenshot.CaptureRect(bounds)
	if err != nil {
		return "", fmt.Errorf("capture display: %w", err)
	}

	// Create a screenshot filename.
	filename := fmt.Sprintf("route-%s.png", time.Now().Format("20060102-150405"))
	path := filepath.Join("..", "..", "data", filename)

	// Create the screenshot file.
	file, err := os.Create(path)
	if err != nil {
		return "", fmt.Errorf("create screenshot: %w", err)
	}
	defer file.Close()

	// Save the captured image as PNG.
	if err := png.Encode(file, img); err != nil {
		return "", fmt.Errorf("save screenshot: %w", err)
	}

	return path, nil
}

func ReadCurrentRoute() (string, error) {
	screenshotPath, err := SnapRoute()
	if err != nil {
		return "", err
	}

	// Open the screenshot.
	file, err := os.Open(screenshotPath)
	if err != nil {
		return "", fmt.Errorf("open screenshot: %w", err)
	}
	defer file.Close()

	// Decode the PNG image.
	img, err := png.Decode(file)
	if err != nil {
		return "", fmt.Errorf("decode screenshot: %w", err)
	}

	// Crop the top-left corner.
	cropped := CropRoute(img)

	// Save the cropped image so we can inspect it.
	croppedPath := filepath.Join(filepath.Dir(screenshotPath), "route-crop.png")

	croppedFile, err := os.Create(croppedPath)
	if err != nil {
		return "", fmt.Errorf("create cropped screenshot: %w", err)
	}

	if err := png.Encode(croppedFile, cropped); err != nil {
		croppedFile.Close()
		return "", fmt.Errorf("save cropped screenshot: %w", err)
	}
	croppedFile.Close()

	// Run OCR on the cropped image.
	engine := NewTesseract("tesseract")

	text, err := engine.ReadText(croppedPath)
	if err != nil {
		return "", err
	}

	routeName := ExtractRouteName(text)

	if routeName == "" {
		return "", fmt.Errorf("could not identify route from OCR text: %s", text)
	}

	return routeName, nil
}
