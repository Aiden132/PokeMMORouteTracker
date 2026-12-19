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
	// Tell Tesseract to recognize a single line of text.
	cmd := exec.Command(
		t.Executable,
		imagePath,
		"stdout",
		"--psm", "7",
	)

	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("tesseract OCR failed: %w", err)
	}

	return strings.TrimSpace(string(output)), nil
}
