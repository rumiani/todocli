package jsonfile

import (
	"encoding/json"
	"os"
	"path/filepath"
	"todocli/model"
)

var TasksFile = "internal/storage/tasks.json"

func JSONFileInitializer() error {
	if err := os.MkdirAll(filepath.Dir(TasksFile), 0755); err != nil {
		return err
	}
	f, err := os.OpenFile(TasksFile, os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	stat, err := f.Stat()
	if err != nil {
		return err
	}
	if stat.Size() == 0 {
		return json.NewEncoder(f).Encode([]model.Task{})
	}
	return nil
}
