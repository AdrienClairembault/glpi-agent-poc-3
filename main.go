package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"glpi-agent/command"
)

// Command is an action that can be run from the command line.
type Command interface {
	// Key returns the name used to select the command on the command line.
	Key() string

	// Description returns a short summary of what the comman does.
	Description() string

	// Usage returns the arguments the command expects.
	Usage() string

	// ExecuteCLI parses args and runs the command.
	ExecuteCLI(args []string) error
}

func main() {
	cmds := []Command{command.Query{}}

	if len(os.Args) > 1 && (os.Args[1] == "-h" || os.Args[1] == "--help") {
		usage := getHelpMessage(cmds)
		fmt.Print(usage)
		os.Exit(0)
	}

	if len(os.Args) < 2 {
		exitWithError(errors.New("no command specified"))
	}

	cmd, err := findCommand(cmds, os.Args[1])
	if err != nil {
		exitWithError(err)
	}

	if err := cmd.ExecuteCLI(os.Args[2:]); err != nil {
		exitWithError(err)
	}
}

// exitWithError prints err to stderr and ends the program with status 1.
func exitWithError(err error) {
	fmt.Fprintf(os.Stderr, "An error occurred: %s\n", err)
	os.Exit(1)
}

// getHelpMessage returns the help text, with one line per command.
func getHelpMessage(cmds []Command) string {
	var usage strings.Builder
	usage.WriteString("Possible usages:\n")
	for _, cmd := range cmds {
		fmt.Fprintf(
			&usage,
			"- %s: %s %s %s\n",
			cmd.Description(),
			filepath.Base(os.Args[0]),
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
