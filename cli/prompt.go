package cli

import (
	"fmt"
	"strconv"
	"todocli/commands"
	"todocli/constants"
)

func PromptOptions(getInput func(msg string) string) string {

	for {
		input := getInput("--------------------\nEnter a new command:")
		switch input {
		case "a", "add":
			text := getInput("Enter a task:")
			add := commands.AddTask(text)
			if add {
				fmt.Println("\nTask added successfully: " + text)
			} else {
				return "something went wrong!"
			}
		case "d", "r", "delete", "remove":
			commands.TextListOfTasks()
			idStr := getInput("Enter a task id to delete:")
			id64, err := strconv.ParseInt(idStr, 10, 0)
			if err != nil {
				fmt.Println("\nId must be a number")
			}
			id := int(id64)
			deleteResult := commands.DeleteTask(id)
			if deleteResult {
				fmt.Println("\nTask deleted successfully.")
			} else {
				fmt.Println("\nsomething went wrong!")
			}
		case "dall", "delete all", "remove all":
			deleteAllResult := commands.DeleteAllTasks()
			if deleteAllResult {
				fmt.Println("\nAll tasks deleted successfully.")
			} else {
				fmt.Println("\nSomething went wrong!")
			}
		case "l", "tasks", "ls", "list":
			commands.TextListOfTasks()
		case "e", "edit":
			commands.TextListOfTasks()
			editedTaskIDStr := getInput("Enter a task id to edit:")
			editedTaskID64, err := strconv.ParseInt(editedTaskIDStr, 10, 0)
			if err != nil {
				fmt.Println("\nId must be a number")

			} else {
				editedTaskID := int(editedTaskID64)
				editedTask := getInput("Enter the new task:")
				editResult := commands.EditTask(editedTaskID, editedTask)
				if editResult {
					fmt.Println("\nTask edited successfully.")

				} else {
					fmt.Println("\nsomething went wrong!")

				}
			}
		case "h", "help":
			fmt.Print(constants.CommandList)
		case "s", "status":
			commands.TextListOfTasks()
			editedTaskIDStr := getInput("Enter a task id to change its status:")
			editedTaskID64, err := strconv.ParseInt(editedTaskIDStr, 10, 0)
			if err != nil {
				fmt.Println("\nId must be a number")

			} else {
				editedTaskID := int(editedTaskID64)
				editResult := commands.ChangeStatusTask(editedTaskID)
				if editResult {
					fmt.Println("\nTask status changed successfully.")

				} else {
					fmt.Println("\nsomething went wrong!")

				}
			}
		case "q", "quit":
			fmt.Println("\nGoodbye!")
			return "exit"
		default:
			fmt.Print("\nInvalid command! please try again.\n" + constants.CommandList)
		}
	}

}
