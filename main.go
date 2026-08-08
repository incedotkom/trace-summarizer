package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

type options struct {
	file   string
	group  string
	pretty bool
}

var errUsage = errors.New("usage: trsum <traces.jsonl> [--group route|method|status] [--pretty]")

func parseOptions(args []string) (options, error) {
	opts := options{file: "-", group: "route"}
	fileSet := false
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--group" || arg == "-group":
			if i+1 >= len(args) {
				return options{}, errUsage
			}
			i++
			opts.group = args[i]
		case strings.HasPrefix(arg, "--group="):
			opts.group = strings.TrimPrefix(arg, "--group=")
		case arg == "--pretty":
			opts.pretty = true
		case arg == "-h" || arg == "--help":
			return options{}, errUsage
		case strings.HasPrefix(arg, "-"):
			return options{}, fmt.Errorf("unknown flag %q", arg)
		default:
			if fileSet {
				return options{}, errors.New("only one input file is supported")
			}
			opts.file = arg
			fileSet = true
		}
	}
	switch opts.group {
	case "route", "method", "status":
	default:
		return options{}, fmt.Errorf("unsupported group %q", opts.group)
	}
	return opts, nil
}

func run(args []string, stdin io.Reader, stdout io.Writer) error {
	opts, err := parseOptions(args)
	if err != nil {
		return err
	}
	reader := stdin
	var file *os.File
	if opts.file != "-" {
		file, err = os.Open(opts.file)
		if err != nil {
			return fmt.Errorf("open %s: %w", opts.file, err)
		}
		defer file.Close()
		reader = file
	}
	traces, err := ReadTraces(reader)
	if err != nil {
		return err
	}
	summaries, err := Summarize(traces, opts.group)
	if err != nil {
		return err
	}
	encoder := json.NewEncoder(stdout)
	if opts.pretty {
		encoder.SetIndent("", "  ")
	}
	if err := encoder.Encode(summaries); err != nil {
		return fmt.Errorf("encode output: %w", err)
	}
	return nil
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "trsum:", err)
		os.Exit(2)
	}
}
