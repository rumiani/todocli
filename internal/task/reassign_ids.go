package task

import (
	"todocli/model"
)

func ReassignIDs(tasks []model.Task) []model.Task {
	for i := range tasks {
		tasks[i].ID = i + 1
	}
	return tasks
}
