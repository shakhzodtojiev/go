package main

// The go command runs this function and compares what it prints with the
// text after "Output:".
func Example() {
	main()
	// Output:
	// TrimSpace:  "Salom, Go dunyosi!"
	// ToUpper:    SALOM, GO DUNYOSI!
	// ToLower:    salom, go dunyosi!
	// ReplaceAll: Salom, Rust dunyosi!
	// Contains:   true
	// HasPrefix:  true
	// Index:      7
	// Split:      ["olma" "anor" "uzum"]
	// Join:       olma va anor va uzum
	// len:        7 bytes
	// RuneCount:  6 characters
}
