package task

import (
	"fmt"
	"strconv"
	"todocli/internal/ui"
	"todocli/jsonfile"
	"todocli/model"
)

func DeleteTask(getInput func(msg string) string) {
	TextListOfTasks()

	idStr := getInput("Enter a task id to delete:")
	id64, err := strconv.ParseInt(idStr, 10, 0)
	id := int(id64)
	if err != nil {
		ui.MakeErrorBox().Print("", "Id must be a number")
		DeleteTask(getInput)
		return
	}
	tasks, _ := jsonfile.LoadTasks()
	if isExisted := id > len(tasks); isExisted {
		ui.MakeErrorBox().Print("", "Task does not exist")
		return
	}
	newTasks := []model.Task{}
	for _, task := range tasks {
		if task.ID != id {
			newTasks = append(newTasks, task)
		}
	}
	tasks = ReassignIDs(newTasks)
	areSaved := SaveTasks(tasks)
	fmt.Println(34, areSaved)
	if areSaved == nil {
		TextListOfTasks()
		fmt.Println(ui.ColorTextByName("\nTask deleted successfully.", "green"))
		return
	} else {
		ui.MakeErrorBox().Print("", "something went wrong!")
		return
	}
}
