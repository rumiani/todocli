package cli

import (
	"testing"
)

func TestPromptOptions_Quit(t *testing.T) {
	// Fake input provider
	inputs := []string{"q"}
	i := 0
	mockInput := func(msg string) string {
		defer func() { i++ }()
		return inputs[i]
	}

	result := PromptOptions(mockInput)

	if result != "exit" {
		t.Errorf("Expected 'exit', got %s", result)
	}
}

func TestPromptOptions_InvalidThenQuit(t *testing.T) {
	// User first enters an invalid command, then quits
	inputs := []string{"invalid", "quit"}
	i := 0
	mockInput := func(msg string) string {
		defer func() { i++ }()
		return inputs[i]
	}

	result := PromptOptions(mockInput)

	if result != "exit" {
		t.Errorf("Expected 'exit', got %s", result)
	}
}
