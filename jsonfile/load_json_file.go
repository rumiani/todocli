package jsonfile

import (
	"encoding/json"
	"os"
	"todocli/model"
)

func LoadTasks() ([]model.Task, error) {
	file, err := os.Open(TasksFile)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var tasks []model.Task
	decoder := json.NewDecoder(file)
	err = decoder.Decode(&tasks)
	if err != nil {
		return nil, err
	}

	return tasks, nil
}
