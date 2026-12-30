package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/AdrienClairembault/glpi-agent-poc-3/internal/command"
)

// Command is an action that can be run from the command line.
type Command interface {
	// Key returns the name used to select the command on the command line.
	Key() string

	// Description returns a short summary of what the command does.
	Description() string

	// Usage returns the arguments the command expects.
	Usage() string

	// ParseArgs sets the command values from args.
	ParseArgs(args []string) error

	// Execute runs the command.
	Execute(ctx context.Context, out io.Writer) error
}

func main() {
	// Use a "run function" pattern so that the main function can be tested
	// indirectly through the "run" function without having to worry about
	// dependencies on os.Args and os.Stdout.
	if err := run(context.Background(), os.Args, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "An error occurred: %s\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, out io.Writer) error {
	cmds := []Command{&command.Query{}}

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

	return executeCommand(ctx, cmd, args[2:], out)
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

func executeCommand(
	ctx context.Context,
	cmd Command,
	args []string,
	out io.Writer,
) error {
	if err := cmd.ParseArgs(args); err != nil {
		return err
	}

	return cmd.Execute(ctx, out)
}
