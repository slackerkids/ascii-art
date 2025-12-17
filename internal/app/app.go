package app

import (
	"log"

	"01.tomorrow-school.ai/git/bsagidan/ascii-art.git/internal/ascii"
	"01.tomorrow-school.ai/git/bsagidan/ascii-art.git/internal/validation"
)

func Run(args []string) {
	log.SetFlags(0)

	err := validation.InputValidation(args)
	if err != nil {
		log.Fatal(err, "\nUsage: go run ./cmd/main.go \"Text\"")
	}

	var text string = args[0]

	err = validation.IsASCII(text)
	if err != nil {
		log.Fatal(err)
	}

	fontName := "standard.txt"            // for future to enable ability for changing font
	font, err := ascii.LoadFont(fontName) // returns *[][]string
	if err != nil {
		log.Fatal(err)
	}

	ascii.Print(text, font)
}
