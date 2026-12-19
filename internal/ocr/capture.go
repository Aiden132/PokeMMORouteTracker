package ocr

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"

	"github.com/kbinani/screenshot"
)

func SnapRoute() (string, error) {
	// Check for available displays.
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

	// Create the data directory if it doesn't exist.
	dataDir := "data"

	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return "", fmt.Errorf("create data directory: %w", err)
	}

	// Always overwrite the same screenshot.
	path := filepath.Join(dataDir, "current-route.png")

	file, err := os.Create(path)
	if err != nil {
		return "", fmt.Errorf("create screenshot: %w", err)
	}

	if err := png.Encode(file, img); err != nil {
		file.Close()
		return "", fmt.Errorf("save screenshot: %w", err)
	}

	if err := file.Close(); err != nil {
		return "", fmt.Errorf("close screenshot: %w", err)
	}

	return path, nil
}

func ReadCurrentRoute() (string, error) {
	// Capture the current screen.
	screenshotPath, err := SnapRoute()
	if err != nil {
		return "", err
	}

	// Open the screenshot.
	file, err := os.Open(screenshotPath)
	if err != nil {
		return "", fmt.Errorf("open screenshot: %w", err)
	}

	img, err := png.Decode(file)
	file.Close()

	if err != nil {
		return "", fmt.Errorf("decode screenshot: %w", err)
	}

	dataDir := filepath.Dir(screenshotPath)

	// Crop the route information.
	cropped := CropRoute(img)

	// Save the cropped image.
	croppedPath := filepath.Join(dataDir, "route-crop.png")

	croppedFile, err := os.Create(croppedPath)
	if err != nil {
		return "", fmt.Errorf("create cropped image: %w", err)
	}

	err = png.Encode(croppedFile, cropped)
	croppedFile.Close()

	if err != nil {
		return "", fmt.Errorf("save cropped image: %w", err)
	}

	// Process the crop into black and white.
	processed := ProcessRouteImage(cropped)

	// Save the processed image.
	processedPath := filepath.Join(dataDir, "route-processed.png")

	processedFile, err := os.Create(processedPath)
	if err != nil {
		return "", fmt.Errorf("create processed image: %w", err)
	}

	err = png.Encode(processedFile, processed)
	processedFile.Close()

	if err != nil {
		return "", fmt.Errorf("save processed image: %w", err)
	}

	// Run OCR on the processed image.
	engine := NewTesseract("tesseract")

	text, err := engine.ReadText(processedPath)
	if err != nil {
		return "", err
	}

	// Extract the route name.
	routeName := ExtractRouteName(text)

	if routeName == "" {
		return "", fmt.Errorf("could not identify route from OCR text: %s", text)
	}

	return routeName, nil
}
