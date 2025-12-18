package ascii

import (
	"fmt"
	"strings"
)

func LoadFont(fontName string) ([][]string, error) {
	allowedAsciiChars := 127 - 32
	font := make([][]string, allowedAsciiChars)

	// read 8 lines then write into index of letter
	// font[i] = []string{
	// 	"     ",
	// 	...
	// }

	return font, nil
}

func Print(text string, font [][]string) {
	var builder strings.Builder

	for _, r := range text {
		// handle newline here

		var letter = font[r-32]

		for _, line := range letter {
			builder.WriteString(line)
		}

		letterToPrint := builder.String()
		fmt.Print(letterToPrint)
		builder.Reset()
		fmt.Println()
	}
}
