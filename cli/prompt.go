package cli

import (
	"fmt"
	"strings"
	"todocli/internal/task"
	"todocli/internal/ui"
)

func PromptOptions(getInput func(msg string) string) {
	fmt.Println("Welcome to your cli todo app.\nType O to see the Options.")
	task.TextListOfTasks()
	for {
		input := getInput("--> Enter a new task:")
		switch input {
		case "a", "A", "Add", "add":
			continue
		case "d", "r", "D", "R", "delete", "remove":
			task.DeleteTask(getInput)
		case "c", "C", "dall", "clean", "delete all", "remove all":
			task.DeleteAllTasks(getInput)
		case "l", "L", "tasks", "ls", "LS", "list":
			task.TextListOfTasks()
		case "e", "E", "edit":
			task.EditTask(getInput)
		case "o", "O", "0", "help", "option", "options", "opt", "Opt", "":
			fmt.Print(ui.CommandList)
		case "s", "S", "status":
			task.ChangeStatus(getInput)
		case "q", "Q", "exit", "quit":
			fmt.Println("Goodbye!")
			return
		default:
			if len(strings.TrimSpace(input)) < 3 {
				ui.MakeErrorBox().Print("", "A task must be at least 3 letters long!\nType O for options")
			} else {
				task.AddTask(input)
			}
		}
	}

}
