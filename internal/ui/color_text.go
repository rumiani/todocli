package ui

func ColorTextByName(text string, colorName string) string {
	colors := map[string]string{
		"red":     "\033[31m",
		"green":   "\033[32m",
		"yellow":  "\033[33m",
		"blue":    "\033[34m",
		"magenta": "\033[35m",
		"cyan":    "\033[36m",
		"white":   "\033[37m",
	}
	reset := "\033[0m"
	color, ok := colors[colorName]
	if !ok {
		color = "\033[0m" // default: no color
	}
	return color + text + reset
}
