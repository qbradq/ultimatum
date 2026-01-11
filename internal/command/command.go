package command

import (
	"errors"
	"fmt"

	"github.com/buildkite/shellwords"
)

// Command is a function that executes a command with the given arguments.
type Command func(args []string) error

var (
	// registry stores the registered commands.
	registry = make(map[string]Command)

	// ErrQuit is returned when the quit command is executed.
	ErrQuit = errors.New("quit command executed")

	// ErrUnknownCommand is returned when the command is not found.
	ErrUnknownCommand = errors.New("unknown command")
)

// Register registers a command with the given name.
func Register(name string, cmd Command) {
	registry[name] = cmd
}

// ParseAndExecute parses the command line and executes the command.
func ParseAndExecute(line string) error {
	args, err := shellwords.Split(line)
	if err != nil {
		return fmt.Errorf("failed to parse command line: %w", err)
	}

	if len(args) == 0 {
		return nil
	}

	cmdName := args[0]
	cmdArgs := args[1:]

	cmd, ok := registry[cmdName]
	if !ok {
		return fmt.Errorf("%w: %s", ErrUnknownCommand, cmdName)
	}

	return cmd(cmdArgs)
}
