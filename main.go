package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"glpi-agent/command"
)

// Command is an action that can be run from the command line.
type Command interface {
	// Key returns the name used to select the command on the command line.
	Key() string

	// Description returns a short summary of what the command does.
	Description() string

	// Usage returns the arguments the command expects.
	Usage() string

	// ExecuteCLI parses args and runs the command.
	ExecuteCLI(args []string, out io.Writer) error
}

func main() {
	// Use a "run function" pattern so that the main function can be easily
	// tested indirectly through the "run" function
	if err := run(os.Args, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "An error occurred: %s\n", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	cmds := []Command{command.Query{}}

	if len(args) > 1 && (args[1] == "-h" || args[1] == "--help") {
		usage := getHelpMessage(filepath.Base(args[0]), cmds)
		fmt.Fprint(out, usage)
		return nil
	}

	if len(args) < 2 {
		return errors.New("no command specified")
	}

	cmd, err := findCommand(cmds, args[1])
	if err != nil {
		return err
	}

	return cmd.ExecuteCLI(args[2:], out)
}

// getHelpMessage returns the help text, with one line per command.
func getHelpMessage(program string, cmds []Command) string {
	var usage strings.Builder
	usage.WriteString("Possible usages:\n")
	for _, cmd := range cmds {
		fmt.Fprintf(
			&usage,
			"- %s: %s %s %s\n",
			cmd.Description(),
			program,
			cmd.Key(),
			cmd.Usage(),
		)
	}

	return usage.String()
}

// findCommand returns the command for the given key or an error if there is none.
func findCommand(cmds []Command, key string) (Command, error) {
	for _, cmd := range cmds {
		if cmd.Key() == key {
			return cmd, nil
		}
	}

	return nil, fmt.Errorf("command not found: %q", key)
}
