// Shows the most common functions for working with strings.
//
//	go run ./examples/stringmethods
package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func main() {
	// A string never changes in Go: these functions return a new one.
	text := strings.TrimSpace("  Salom, Go dunyosi!  ")
	fmt.Printf("TrimSpace:  %q\n", text)
	fmt.Println("ToUpper:   ", strings.ToUpper(text))
	fmt.Println("ToLower:   ", strings.ToLower(text))
	fmt.Println("ReplaceAll:", strings.ReplaceAll(text, "Go", "Rust"))

	fmt.Println("Contains:  ", strings.Contains(text, "Go"))
	fmt.Println("HasPrefix: ", strings.HasPrefix(text, "Salom"))
	fmt.Println("Index:     ", strings.Index(text, "Go"))

	fruits := strings.Split("olma,anor,uzum", ",")
	fmt.Printf("Split:      %q\n", fruits)
	fmt.Println("Join:      ", strings.Join(fruits, " va "))

	// len counts bytes, not characters: oʻ takes three, one for o and two for ʻ.
	word := "oʻzbek"
	fmt.Println("len:       ", len(word), "bytes")
	fmt.Println("RuneCount: ", utf8.RuneCountInString(word), "characters")
}
