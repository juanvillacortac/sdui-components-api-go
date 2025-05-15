package main

import (
	"os"

	"github.com/spf13/cobra"
)

var requestedKeys []string

var componentsCmd = &cobra.Command{
	Use:   "components",
	Short: "Commands for components handling",
}

func Init(rootCmd *cobra.Command) {
	rootCmd.AddCommand(componentsCmd)
}

type bellSkipper struct{}

// Write implements an io.WriterCloser over os.Stderr, but it skips the terminal
// bell character.
func (bs *bellSkipper) Write(b []byte) (int, error) {
	const charBell = 7 // c.f. readline.CharBell
	if len(b) == 1 && b[0] == charBell {
		return 0, nil
	}
	return os.Stderr.Write(b)
}

// Close implements an io.WriterCloser over os.Stderr.
func (bs *bellSkipper) Close() error {
	return os.Stderr.Close()
}

func main() {
	componentsCmd.Execute()
}
