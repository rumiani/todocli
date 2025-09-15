package ui

func Strikethrough(text string) string {
	return "\x1b[9m" + text + "\x1b[0m"
}
