package main

import (
	"log"
	"os"

	"01.tomorrow-school.ai/git/bsagidan/ascii-art.git/internal/app"
)

func main() {
	log.SetFlags(0)

	args := os.Args[1:]

	err := app.Run(args)
	if err != nil {
		log.Fatal(err)
	}
}
