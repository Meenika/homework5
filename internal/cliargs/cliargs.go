package cliargs

import (
	"errors"
	"io"
	"strings"
	"strconv"
)

// ErrUsage marks invalid command-line arguments.
var ErrUsage = errors.New("usage: args <name> [repeat]")

// Options contains validated user arguments.
type Options struct {
	Name   string
	Repeat int
}

// UserArgs returns a new slice without os.Args[0].
func UserArgs(all []string) []string {
	if len(all) <= 1 {
        return []string{}
    }
    result := make([]string, len(all)-1)
    copy(result, all[1:])
    return result
}

// Parse validates the arguments passed after os.Args[0].
func Parse(args []string) (Options, error) {
 if len(args) < 1 || len(args) > 2 {
        return Options{}, ErrUsage
    }
    name := strings.TrimSpace(args[0])
    if name == "" {
        return Options{}, ErrUsage
    }
    repeat := 1
    if len(args) == 2 {
        n, err := strconv.Atoi(args[1])
        if err != nil || n <= 0 {
            return Options{}, ErrUsage
        }
        repeat = n
    }
    return Options{
        Name:   name,
        Repeat: repeat,
    }, nil
}

// Run writes the command result to the supplied writer.
func Run(args []string, out io.Writer) error {
    options, err := Parse(args)
    if err != nil {
        return err
    }
    for i := 0; i < options.Repeat; i++ {
        _, err := io.WriteString(out, "hello, "+options.Name+"\n")
        if err != nil {
            return err
        }
    }
    return nil
}

// Example returns deterministic output used by cmd and the example test.
func Example() string {
	var out strings.Builder
	_ = Run([]string{"Maria", "2"}, &out)
	return out.String()
}
