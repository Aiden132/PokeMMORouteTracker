package ocr

import (
	"image"
	"image/color"
	"regexp"
	"strings"
)

// Detects uppercase HUD labels following the main location name.
var hudSuffixRegex = regexp.MustCompile(
	`\s+[A-Z]{2,}(?:\s+[A-Z0-9/_-]+)*.*$`,
)

func CropRoute(img image.Image) image.Image {
	bounds := img.Bounds()

	// Capture the location header.
	left := bounds.Min.X
	top := bounds.Min.Y + 35

	width := 600
	height := 40

	if width > bounds.Dx() {
		width = bounds.Dx()
	}

	if top+height > bounds.Max.Y {
		height = bounds.Max.Y - top
	}

	region := image.Rect(
		left,
		top,
		left+width,
		top+height,
	)

	return img.(interface {
		SubImage(r image.Rectangle) image.Image
	}).SubImage(region)
}

func ProcessRouteImage(img image.Image) image.Image {
	bounds := img.Bounds()

	processed := image.NewGray(image.Rect(
		0, 0,
		bounds.Dx(),
		bounds.Dy(),
	))

	for y := 0; y < bounds.Dy(); y++ {
		for x := 0; x < bounds.Dx(); x++ {
			r, g, b, _ := img.At(
				bounds.Min.X+x,
				bounds.Min.Y+y,
			).RGBA()

			// Keep only bright, nearly pure-white pixels.
			if r > 50000 &&
				g > 50000 &&
				b > 50000 &&
				max(r, max(g, b))-min(r, min(g, b)) < 10000 {

				processed.SetGray(x, y, color.Gray{Y: 255})
			} else {
				processed.SetGray(x, y, color.Gray{Y: 0})
			}
		}
	}

	// Enlarge the image using nearest-neighbor scaling.
	scale := 3

	scaled := image.NewGray(image.Rect(
		0, 0,
		bounds.Dx()*scale,
		bounds.Dy()*scale,
	))

	for y := 0; y < scaled.Bounds().Dy(); y++ {
		for x := 0; x < scaled.Bounds().Dx(); x++ {
			scaled.SetGray(x, y, processed.GrayAt(x/scale, y/scale))
		}
	}

	return scaled
}

func RemoveSmallComponents(img *image.Gray, minSize int) *image.Gray {
	bounds := img.Bounds()
	visited := make([]bool, bounds.Dx()*bounds.Dy())

	directions := []image.Point{
		{X: 1, Y: 0},
		{X: -1, Y: 0},
		{X: 0, Y: 1},
		{X: 0, Y: -1},
	}

	for y := 0; y < bounds.Dy(); y++ {
		for x := 0; x < bounds.Dx(); x++ {
			index := y*bounds.Dx() + x

			if visited[index] || img.GrayAt(x, y).Y == 0 {
				continue
			}

			queue := []image.Point{{X: x, Y: y}}
			component := []image.Point{}
			visited[index] = true

			for len(queue) > 0 {
				point := queue[0]
				queue = queue[1:]
				component = append(component, point)

				for _, direction := range directions {
					nx := point.X + direction.X
					ny := point.Y + direction.Y

					if nx < 0 || ny < 0 ||
						nx >= bounds.Dx() || ny >= bounds.Dy() {
						continue
					}

					nextIndex := ny*bounds.Dx() + nx

					if visited[nextIndex] || img.GrayAt(nx, ny).Y == 0 {
						continue
					}

					visited[nextIndex] = true
					queue = append(queue, image.Point{X: nx, Y: ny})
				}
			}

			if len(component) < minSize {
				for _, point := range component {
					img.SetGray(point.X, point.Y, color.Gray{Y: 0})
				}
			}
		}
	}

	return img
}

// Removes trailing uppercase HUD information.
func CleanHUDText(text string) string {
	text = strings.TrimSpace(text)
	text = hudSuffixRegex.ReplaceAllString(text, "")

	return strings.TrimSpace(text)
}


func ExtractRouteName(text string) string {
    lines := strings.Split(text, "\n")

    for _, line := range lines {
        line = strings.TrimSpace(line)

        if line == "" {
            continue
        }

        line = CleanHUDText(line)

        if line == "" {
            continue
        }

        // Ignore short OCR fragments.
        if len(strings.TrimSpace(line)) < 4 {
            continue
        }

        // Normalize common OCR mistakes.
        line = strings.ReplaceAll(line, "Routed", "Route ")
        line = strings.ReplaceAll(line, "ROUTE", "Route")

        return strings.TrimSpace(line)
    }

    return ""
}
