package commands

import (
	"os"
	"testing"
	"todocli/JSONFile"
	"todocli/types"
)

func TestCommands(t *testing.T) {

	resetTasks := func() {
		// make sure tasks folder/file exists
		if err := JSONFile.JSONFileInitializer(); err != nil {
			t.Fatalf("Failed to initialize JSON file: %v", err)
		}
		// empty tasks
		if err := SaveTasks([]types.Task{}); err != nil {
			t.Fatalf("Failed to reset tasks: %v", err)
		}
	}

	t.Run("AddTask", func(t *testing.T) {
		resetTasks()
		if !AddTask("Test Task") {
			t.Error("AddTask failed")
		}
		tasks, _ := JSONFile.LoadTasks()
		if len(tasks) != 1 || tasks[0].Task != "Test Task" {
			t.Errorf("Expected task 'Test Task', got %+v", tasks)
		}
	})

	t.Run("DeleteTask", func(t *testing.T) {
		resetTasks()
		AddTask("Task to delete")
		if !DeleteTask(1) {
			t.Error("DeleteTask failed")
		}
		tasks, _ := JSONFile.LoadTasks()
		if len(tasks) != 0 {
			t.Errorf("Expected no tasks, got %+v", tasks)
		}
	})

	t.Run("EditTask", func(t *testing.T) {
		resetTasks()
		AddTask("Old Task")
		if !EditTask(1, "New Task") {
			t.Error("EditTask failed")
		}
		tasks, _ := JSONFile.LoadTasks()
		if tasks[0].Task != "New Task" {
			t.Errorf("Expected 'New Task', got %s", tasks[0].Task)
		}
	})

	t.Run("DeleteAllTasks", func(t *testing.T) {
		resetTasks()
		AddTask("Task1")
		AddTask("Task2")
		if !DeleteAllTasks() {
			t.Error("DeleteAllTasks failed")
		}
		tasks, _ := JSONFile.LoadTasks()
		if len(tasks) != 0 {
			t.Errorf("Expected no tasks, got %+v", tasks)
		}
	})
	if err := os.RemoveAll("tasks"); err != nil {
		t.Fatalf("Failed to remove tasks folder after test: %v", err)
	}
}
