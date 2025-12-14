package app

import (
	"fmt"
	"log"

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

	fmt.Println(text)
}
