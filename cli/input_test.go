package cli

import (
	"strings"
	"testing"
)

func TestGetInputFromReader(t *testing.T) {
	// Simulate user typing "hello\n"
	input := strings.NewReader("hello\n")
	got := getInputFromReader("Enter something: ", input)

	want := "hello"
	if got != want {
		t.Errorf("expected %q, got %q", want, got)
	}
}
