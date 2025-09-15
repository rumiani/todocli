package jsonfile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"todocli/model"
)

func TestJSONFileInitializerAndLoadTasks(t *testing.T) {
	// Use a temporary dir so we don’t touch real files
	tempDir := t.TempDir()
	TasksFile = filepath.Join(tempDir, "tasks.json")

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
		t.Log("File created successfully with empty JSON array")
	}

	// LoadTasks should return empty slice
	tasks, err := LoadTasks()
	if err != nil {
		t.Fatalf("LoadTasks failed: %v", err)
	}
	if len(tasks) != 0 {
		t.Errorf("expected 0 tasks, got %d", len(tasks))
	}

	// Write one task manually
	testTasks := []model.Task{{ID: 1, Task: "Root Task", Status: "Undone"}}
	f, err := os.OpenFile(TasksFile, os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		t.Fatalf("Failed to open file for writing: %v", err)
	}
	if err := json.NewEncoder(f).Encode(testTasks); err != nil {
		f.Close()
		t.Fatalf("Failed to encode tasks: %v", err)
	}
	f.Close()

	// Load again, expect the task
	loadedTasks, err := LoadTasks()
	if err != nil {
		t.Fatalf("LoadTasks failed after writing task: %v", err)
	}
	if len(loadedTasks) != 1 || loadedTasks[0].Task != "Root Task" {
		t.Errorf("Expected 'Root Task', got %+v", loadedTasks)
	}
}
