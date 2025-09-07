package commands

import (
	"todocli/JSONFile"
	"todocli/types"
)

func AddTask(task string) bool {
	tasks, _ := JSONFile.LoadTasks()
	tasks = append(tasks, types.Task{Task: task, Status: "Undone"})
	tasks = ReassignIDs(tasks)
	return SaveTasks(tasks) == nil
}
