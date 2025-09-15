package task

import (
	"reflect"
	"testing"
	"todocli/model"
)

func TestReassignIDs(t *testing.T) {
	tasks := []model.Task{
		{ID: 5, Task: "task", Status: "undone"},
		{ID: 3, Task: "another task", Status: "done"},
		{ID: 4, Task: "my task", Status: "undone"},
	}

	got := ReassignIDs(tasks)

	want := []model.Task{
		{ID: 1, Task: "task", Status: "undone"},
		{ID: 2, Task: "another task", Status: "done"},
		{ID: 3, Task: "my task", Status: "undone"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("ReassignIDs() = %v, want %v", got, want)
	}
}
