package main

import (
	"slices"
	"testing"
)

func TestRemovesDotFromEndOfNames(t *testing.T) {
	got := cleanNames([]string{"dns.google.", "localhost"})
	want := []string{"dns.google", "localhost"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRejectsTextThatIsNotAnIP(t *testing.T) {
	if names, err := lookupDomains("go.dev"); err == nil {
		t.Errorf("got %q and no error", names)
	}
}
