package main

import "testing"

func TestGreetsWorldWhenNameIsEmpty(t *testing.T) {
	want := "Salom, dunyo!"
	for _, name := range []string{"", "   "} {
		if got := greet(name); got != want {
			t.Errorf("greet(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestGreetsGivenName(t *testing.T) {
	want := "Salom, Shakhzod!"
	for _, name := range []string{"Shakhzod", "  Shakhzod "} {
		if got := greet(name); got != want {
			t.Errorf("greet(%q) = %q, want %q", name, got, want)
		}
	}
}
