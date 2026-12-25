// A simple starter Go program.
package main

import (
	"fmt"
	"os"
	"strings"
)

// greet returns a greeting for the given name (in Uzbek).
func greet(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "Salom, dunyo!"
	}
	return fmt.Sprintf("Salom, %s!", name)
}

func main() {
	// The first argument is used as the name: `go run . Shakhzod`
	name := ""
	if len(os.Args) > 1 {
		name = os.Args[1]
	}
	fmt.Println(greet(name))
}
