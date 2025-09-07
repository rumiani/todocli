package JSONFile

import (
	"encoding/json"
	"os"
	"testing"
	"todocli/types"
)

func TestJSONFileRoot(t *testing.T) {
	// clean before test
	if err := os.Remove(TasksFile); err != nil && !os.IsNotExist(err) {
		t.Fatalf("Failed to remove existing file: %v", err)
	}

	// Initialize file
	if err := JSONFileInitializer(); err != nil {
		t.Fatalf("JSONFileInitializer failed: %v", err)
	}

	// Check file exists
	info, err := os.Stat(TasksFile)
	if err != nil {
		t.Fatalf("File not created: %v", err)
	}
	if info.Size() == 0 {
		t.Log("File created successfully in root with empty JSON array")
	}

	// Check LoadTasks returns empty slice
	tasks, err := LoadTasks()
	if err != nil {
		t.Fatalf("LoadTasks failed: %v", err)
	}
	if len(tasks) != 0 {
		t.Errorf("Expected 0 tasks, got %d", len(tasks))
	}

	// Add a task and test LoadTasks
	testTasks := []types.Task{{ID: 1, Task: "Root Task", Status: "Undone"}}

	// Open file, write, and close immediately
	f, err := os.OpenFile(TasksFile, os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		t.Fatalf("Failed to open file for writing: %v", err)
	}
	if err := json.NewEncoder(f).Encode(testTasks); err != nil {
		f.Close()
		t.Fatalf("Failed to encode tasks: %v", err)
	}
	f.Close() // close file before removing

	loadedTasks, err := LoadTasks()
	if err != nil {
		t.Fatalf("LoadTasks failed after writing task: %v", err)
	}
	if len(loadedTasks) != 1 || loadedTasks[0].Task != "Root Task" {
		t.Errorf("Expected 'Root Task', got %+v", loadedTasks)
	}

	// clean up after test
	if err := os.RemoveAll("tasks"); err != nil {
		t.Fatalf("Failed to remove tasks folder after test: %v", err)
	}
}
