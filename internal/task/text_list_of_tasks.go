package task

import (
	"os"
	"strconv"
	"text/tabwriter"
	"todocli/internal/ui"
	"todocli/jsonfile"
)

func TextListOfTasks() string {
	loadTasks := jsonfile.LoadTasks
	tasks, _ := loadTasks()

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	output := "ID\tSTATUS\tTASK\t\n"

	doneCount := 0
	for _, t := range tasks {
		if t.Status == "done" {
			doneCount++
		}
		var status string = t.Status
		var task string = t.Task
		if t.Status == "done" {
			status = ui.ColorTextByName(t.Status, "green")
			task = ui.Strikethrough(t.Task)
		} else {
			status = ui.ColorTextByName(t.Status, "red")
		}
		output += strconv.Itoa(t.ID) + "\t" + status + "\t" + task + "\n"
	}

	total := len(tasks)
	output += "Total: " + strconv.Itoa(total) +
		" Done: " + strconv.Itoa(doneCount) +
		" Undone: " + strconv.Itoa(total-doneCount)

	boxedOutput := ui.MakeTaskListBox(total == doneCount).String("", output)
	w.Write([]byte(boxedOutput))

	w.Flush()
	return output
}
