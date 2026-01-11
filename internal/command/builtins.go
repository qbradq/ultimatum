package command

import (
	"fmt"
	"strings"
)

func init() {
	Register("echo", Echo)
	Register("quit", Quit)
}

// Echo prints the arguments to standard output.
func Echo(args []string) error {
	fmt.Println(strings.Join(args, " "))
	return nil
}

// Quit returns ErrQuit to signal application exit.
func Quit(args []string) error {
	return ErrQuit
}
