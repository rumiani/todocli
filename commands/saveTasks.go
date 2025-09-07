package commands

import (
	"encoding/json"
	"os"
	"todocli/types"
)

func SaveTasks(tasks []types.Task) error {
	const filename = "tasks/tasks.json"

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(tasks)
}
