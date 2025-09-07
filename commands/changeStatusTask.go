package commands

import (
	"todocli/JSONFile"
)

func ChangeStatusTask(id int) bool {
	tasks, _ := JSONFile.LoadTasks()
	for i := range tasks {
		if tasks[i].ID == id {
			if tasks[i].Status == "done" {
				tasks[i].Status = "undone"
			} else {
				tasks[i].Status = "done"
			}
			return SaveTasks(tasks) == nil
		}
	}
	return false
}
