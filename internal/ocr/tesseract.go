package ocr

import (
	"fmt"
	"os/exec"
	"strings"
)

type Tesseract struct {
	Executable string
}

func NewTesseract(executable string) *Tesseract {
	return &Tesseract{
		Executable: executable,
	}
}

func (t *Tesseract) ReadText(imagePath string) (string, error) {
	cmd := exec.Command(t.Executable, imagePath, "stdout")

	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("tesseract OCR failed: %w", err)
	}

	return strings.TrimSpace(string(output)), nil
}
