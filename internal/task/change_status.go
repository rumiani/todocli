package task

import (
	"fmt"
	"strconv"
	"todocli/internal/ui"
	"todocli/jsonfile"
)

func ChangeStatus(getInput func(msg string) string) {
	TextListOfTasks()
	editedTaskIDStr := getInput("Enter a task id to change its status:")
	editedTaskID64, err := strconv.ParseInt(editedTaskIDStr, 10, 0)
	editedTaskID := int(editedTaskID64)
	if isNumber := err != nil; isNumber {
		ui.MakeErrorBox().Print("", "Id must be a number")
		return
	}

	tasks, _ := jsonfile.LoadTasks()
	if isExisted := editedTaskID > len(tasks); isExisted {
		ui.MakeErrorBox().Print("", "Task does not exist")
		return
	}

	for i := range tasks {
		if tasks[i].ID == editedTaskID {
			if tasks[i].Status == "done" {
				tasks[i].Status = "undone"
			} else {
				tasks[i].Status = "done"
			}
			SaveTasks(tasks)
			TextListOfTasks()
			fmt.Println(ui.ColorTextByName("\nTask status changed successfully.", "green"))
			return
		}
	}
}
