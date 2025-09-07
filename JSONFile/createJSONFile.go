package JSONFile

import (
	"encoding/json"
	"os"
	"todocli/types"
)

func JSONFileInitializer() error {
	if err := os.MkdirAll("tasks", 0755); err != nil {
		return err
	}
	f, err := os.OpenFile("tasks/tasks.json", os.O_CREATE|os.O_RDWR, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	stat, _ := f.Stat()
	if stat.Size() == 0 {
		return json.NewEncoder(f).Encode([]types.Task{})
	}
	return nil
}
