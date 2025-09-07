package JSONFile

import (
	"encoding/json"
	"os"
	"todocli/types"
)

var TasksFile = "tasks/tasks.json"

func LoadTasks() ([]types.Task, error) {
	file, err := os.Open(TasksFile)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var tasks []types.Task
	decoder := json.NewDecoder(file)
	err = decoder.Decode(&tasks)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}
