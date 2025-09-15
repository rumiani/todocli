package task

import (
	"fmt"
	"todocli/internal/ui"
	"todocli/jsonfile"
	"todocli/model"
)

func AddTask(task string) {
	tasks, _ := jsonfile.LoadTasks()
	tasks = append(tasks, model.Task{Task: task, Status: "Undone"})
	tasks = ReassignIDs(tasks)
	SaveTasks(tasks)
	TextListOfTasks()
	fmt.Println(ui.ColorTextByName(("\nTask added successfully --> ")+task, "green"))
}
