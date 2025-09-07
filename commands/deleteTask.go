package commands

import (
	"todocli/JSONFile"
	"todocli/types"
)

func DeleteTask(id int) bool {
	tasks, _ := JSONFile.LoadTasks()
	newTasks := []types.Task{}
	for _, task := range tasks {
		if task.ID != id {
			newTasks = append(newTasks, task)
		}
	}
	tasks = ReassignIDs(newTasks)
	return SaveTasks(tasks) == nil
}
