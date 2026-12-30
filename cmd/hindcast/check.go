package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/DushaneW/Hindcast/internal/eval"
)

func cmdCheck(_ context.Context, args []string) error { return check(args, os.Stdout) }

func check(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	match := fs.String("match", "", "scenario name regexp")
	fs.Usage = func() { fmt.Fprintln(fs.Output(), "usage: hindcast check [flags] scenarios-dir"); fs.PrintDefaults() }
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return flag.ErrHelp
	}
	scenarios, err := eval.LoadMatching(fs.Arg(0), *match)
	if err != nil {
		return err
	}
	if len(scenarios) == 0 {
		return fmt.Errorf("no scenarios found")
	}
	for _, s := range scenarios {
		if err := s.Validate(); err != nil {
			return fmt.Errorf("scenario %s: %w", s.Name, err)
		}
		if _, err := fmt.Fprintln(out, "OK", s.Name); err != nil {
			return err
		}
	}
	return nil
}
