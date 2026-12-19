package ocr

import (
	"image"
	"strings"
)

func CropRoute(img image.Image) image.Image {
	bounds := img.Bounds()

	cropWidth := 600
	cropHeight := 200

	if cropWidth > bounds.Dx() {
		cropWidth = bounds.Dx()
	}

	if cropHeight > bounds.Dy() {
		cropHeight = bounds.Dy()
	}

	region := image.Rect(
		bounds.Min.X,
		bounds.Min.Y,
		bounds.Min.X+cropWidth,
		bounds.Min.Y+cropHeight,
	)

	return img.(interface {
		SubImage(r image.Rectangle) image.Image
	}).SubImage(region)
}

func ExtractRouteName(text string) string {
	lines := strings.Split(text, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(strings.ToLower(line), "route ") {
			parts := strings.Fields(line)

			if len(parts) >= 2 {
				return parts[0] + " " + parts[1]
			}
		}
	}

	return ""
}
