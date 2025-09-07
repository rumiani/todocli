package commands

import "todocli/JSONFile"

func EditTask(id int, editedTask string) bool {
	tasks, _ := JSONFile.LoadTasks()
	for i := range tasks {
		if tasks[i].ID == id {
			tasks[i].Task = editedTask
			tasks = ReassignIDs(tasks)
			return SaveTasks(tasks) == nil
		}
	}
	return false
}
