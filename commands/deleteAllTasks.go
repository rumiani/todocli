package commands

import (
	"todocli/types"
)

func DeleteAllTasks() bool {
	return SaveTasks([]types.Task{}) == nil
}
