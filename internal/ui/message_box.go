package ui

import (
	"github.com/Delta456/box-cli-maker/v2"
)

func MakeErrorBox() box.Box {
	return box.New(box.Config{Px: 2, Py: 1, Type: "Double", Color: "Red"})
}

func MakeSuccessBox() box.Box {
	return box.New(box.Config{Px: 1, Py: 1, Type: "Round", Color: "Green"})
}
func MakeTaskListBox(allTasksDone bool) box.Box {
	color := "Red"
	if allTasksDone {
		color = "Green"
	}
	return box.New(box.Config{Px: 1, Py: 1, Type: "Round", Color: color})
}
