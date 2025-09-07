// input.go
package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// GetInput reads from stdin (for real use)
func GetInput(msg string) string {
	return getInputFromReader(msg, os.Stdin)
}

// getInputFromReader is internal, used in tests
func getInputFromReader(msg string, r io.Reader) string {
	reader := bufio.NewReader(r)
	fmt.Print("\n" + msg)
	input, _ := reader.ReadString('\n')
	return strings.TrimSpace(input)
}
