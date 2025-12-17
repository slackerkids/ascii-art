package main

import (
	"os"

	"01.tomorrow-school.ai/git/bsagidan/ascii-art.git/internal/app"
)

func main() {
	args := os.Args[1:]
	app.Run(args)
}
