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
	var result strings.Builder

	for i := range asciiCharHeight {
		var builder strings.Builder

		for _, r := range text {
			character := font[r-asciiSpace]
			line := character[i]

			builder.WriteString(line)
		}
		lineToPrint := builder.String()

		result.WriteString(lineToPrint)
		result.WriteRune('\n')
	}

	fmt.Print(result.String())
}
