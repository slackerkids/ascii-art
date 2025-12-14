package main

import (
	"os"

	"01.tomorrow-school.ai/git/bsagidan/ascii-art.git/internal/app"
)

func main() {
	args := os.Args[1:]
	app.Run(args)
}

// fmt.Println("ascii-art")

// font := make([][]string, 95)

// font[0] = []string{
// 	"      ",
// 	"      ",
// 	"      ",
// 	"      ",
// 	"      ",
// 	"      ",
// 	"      ",
// 	"      ",
// }

// char := ' ' // 32
// fmt.Printf("%#v\n", font[char-32])

//32 -> 0
//33 -> 1
//34 -> 2
