package ascii

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
)

const (
	maxAsciiChar    = 127
	asciiSpace      = 32
	asciiCharHeight = 8
)

var (
	ErrincorrectFormat = errors.New("incorrect format")
)

func LoadFont(file *os.File) ([][]string, error) {
	allowedAsciiChars := maxAsciiChar - asciiSpace
	font := make([][]string, allowedAsciiChars)

	scanner := bufio.NewScanner(file)
	for i := range allowedAsciiChars {
		scanner.Scan()
		for range asciiCharHeight {
			ok := scanner.Scan()
			if !ok {
				return nil, fmt.Errorf("reading file %w", ErrincorrectFormat)
			}

			font[i] = append(font[i], scanner.Text())
		}
	}

	return font, nil
}

func Print(text string, font [][]string) {
	var builder strings.Builder

	for _, r := range text {
		// handle newline here

		var letter = font[r-asciiSpace]
		// enc := json.NewEncoder(os.Stdout)
		// enc.SetIndent("", "    ")
		// enc.Encode(letter)

		for _, line := range letter {
			builder.WriteString(line + "\n")

		}

		letterToPrint := builder.String()
		fmt.Print(letterToPrint)
		builder.Reset()
		fmt.Println()
	}
}
