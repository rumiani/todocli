package task

import (
	"fmt"
	"strings"
	"todocli/internal/ui"
	"todocli/model"
)

func DeleteAllTasks(getInput func(msg string) string) {
	deleteAllStr := getInput("Are you sure you want to delete all tasks? y/n:")
	switch strings.ToLower(deleteAllStr) {
	case "y", "":
		SaveTasks([]model.Task{})
		TextListOfTasks()
		fmt.Println(ui.ColorTextByName("\nAll tasks deleted successfully.", "green"))
		return
	case "n":
		return
	default:
		fmt.Println("Invalid input. Please enter y or n.")
	}
}
