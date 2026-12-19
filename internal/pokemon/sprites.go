package pokemon

import (
	"fmt"
	"os"
	"path/filepath"
)

func GetSprite(id int, gender string, shiny bool) string {
	genderID := 0

	if gender == "female" {
		genderID = 1
	}

	filename := fmt.Sprintf("%d-%d", id, genderID)

	if shiny {
		filename += "-s"
	}

	return filename + ".png"
}

func GetPokemonSprite(p Pokemon, gender string, shiny bool) string {
	return GetSprite(p.ID, gender, shiny)
}

func GetPokemonSpritePath(spriteDir string, p Pokemon, gender string, shiny bool) string {
	filename := GetPokemonSprite(p, gender, shiny)

	return filepath.Join(spriteDir, filename)
}

func SpriteExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
