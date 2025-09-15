package task

import (
	"encoding/json"
	"os"
	"todocli/jsonfile"
	"todocli/model"
)

func SaveTasks(tasks []model.Task) error {
	file, err := os.Create(jsonfile.TasksFile)
	if err != nil {
		return err
	}
	defer file.Close()
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(tasks)
}
