package commands

import (
	"os"
	"strconv"
	"text/tabwriter"
	"todocli/JSONFile"
)

func TextListOfTasks() string {
	tasks, _ := JSONFile.LoadTasks()

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	output := "ID\tSTATUS\tTASK\n"

	doneCount := 0
	for _, t := range tasks {
		if t.Status == "done" {
			doneCount++
		}
		output += strconv.Itoa(t.ID) + "\t" + t.Status + "\t" + t.Task + "\n"
	}

	total := len(tasks)
	output += "Total: " + strconv.Itoa(total) +
		" Done: " + strconv.Itoa(doneCount) +
		" Undone: " + strconv.Itoa(total-doneCount) + "\n"

	w.Write([]byte(output))
	w.Flush()
	return output
}
