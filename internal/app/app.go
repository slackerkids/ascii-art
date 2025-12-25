package app

import (
	"fmt"
	"os"

	"01.tomorrow-school.ai/git/bsagidan/ascii-art.git/internal/ascii"
	"01.tomorrow-school.ai/git/bsagidan/ascii-art.git/internal/validation"
)

func Run(args []string) error {
	err := validation.InputValidation(args)
	if err != nil {
		return fmt.Errorf("input validation: %w", err)
	}

	input := args[0]

	err = validation.IsASCII(input)
	if err != nil {
		return fmt.Errorf("ascii validation: %w", err)
	}

	path := "assets/"
	fontName := "standard.txt"

	file, err := os.Open(path + fontName)
	if err != nil {
		return fmt.Errorf("reading file: %w", err)
	}
	defer file.Close()

	font, err := ascii.NewFont(fontName, file)
	if err != nil {
		return fmt.Errorf("loading font: %w", err)
	}

	text, err := font.AsciiString(input)
	if err != nil {
		return fmt.Errorf("building ascii string: %w", err)
	}

	font.Print(text)
	return nil
}
