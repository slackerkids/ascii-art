package app

import (
	"encoding/json"
	"fmt"
	"os"

	"01.tomorrow-school.ai/git/bsagidan/ascii-art.git/internal/ascii"
	"01.tomorrow-school.ai/git/bsagidan/ascii-art.git/internal/validation"
)

func Run(args []string) error {
	err := validation.InputValidation(args)
	if err != nil {
		return fmt.Errorf("input validation: %w\nusage: go run ./cmd/main.go \"Text\"", err)
	}

	var text string = args[0]

	err = validation.IsASCII(text)
	if err != nil {
		return fmt.Errorf("ascii validation: %w", err)
	}

	path := "assets/"
	fontName := "standard.txt"

	file, err := os.Open(path + fontName)
	if err != nil {
		return fmt.Errorf("reading file: %w", err)
	}

	font, err := ascii.LoadFont(file)
	if err != nil {
		return fmt.Errorf("loading font: %w", err)
	}

	// ascii.Print(text, font)
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "    ")
	enc.Encode(font)
	return nil
}
