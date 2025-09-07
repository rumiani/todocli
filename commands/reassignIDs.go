package commands

import (
	"todocli/types"
)

func ReassignIDs(tasks []types.Task) []types.Task {
	for i := range tasks {
		tasks[i].ID = i + 1
	}
	return tasks
}
