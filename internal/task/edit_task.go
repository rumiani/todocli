package task

import (
	"fmt"
	"strconv"
	"todocli/internal/ui"
	"todocli/jsonfile"
)

func EditTask(getInput func(msg string) string) {
	TextListOfTasks()
	editedTaskIDStr := getInput("Enter a task id to edit:")
	editedTaskID64, err := strconv.ParseInt(editedTaskIDStr, 10, 0)
	editedTaskID := int(editedTaskID64)

	if err != nil {
		ui.MakeErrorBox().Print("", "\nId must be a number")
		return
	}
	tasks, _ := jsonfile.LoadTasks()
	if isExisted := editedTaskID > len(tasks); isExisted {
		ui.MakeErrorBox().Print("", "Task does not exist")
		return
	}

	editedTask := getInput("Enter the new task:")

	for i := range tasks {
		if tasks[i].ID == editedTaskID {
			tasks[i].Task = editedTask
			tasks = ReassignIDs(tasks)
			SaveTasks(tasks)
			TextListOfTasks()
			fmt.Println(ui.ColorTextByName("\nTask edited successfully.", "green"))
			return
		}
	}
	ui.MakeErrorBox().Print("", "something went wrong!")

}
