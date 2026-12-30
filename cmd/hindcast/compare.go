package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/DushaneW/Hindcast/internal/eval"
	"io"
	"os"
)

func cmdCompare(_ context.Context, args []string) error { return compare(args, os.Stdout) }
func readResults(path string) ([]eval.Result, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var rows []eval.Result
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return rows, nil
}
func compare(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("compare", flag.ContinueOnError)
	gate := fs.Bool("fail-on-regression", false, "return status 1 for regressions")
	changed := fs.Bool("changed", false, "omit unchanged outcomes")
	asJSON := fs.Bool("json", false, "print comparison as JSON")
	fs.Usage = func() {
		fmt.Fprintln(fs.Output(), "usage: hindcast compare [flags] baseline.json candidate.json")
		fs.PrintDefaults()
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 2 {
		fs.Usage()
		return flag.ErrHelp
	}
	a, err := readResults(fs.Arg(0))
	if err != nil {
		return err
	}
	b, err := readResults(fs.Arg(1))
	if err != nil {
		return err
	}
	changes, err := eval.Compare(a, b)
	if err != nil {
		return err
	}
	if *changed {
		filtered := changes[:0]
		for _, c := range changes {
			if c.Before != c.After {
				filtered = append(filtered, c)
			}
		}
		changes = filtered
	}
	if *asJSON {
		if err := json.NewEncoder(out).Encode(changes); err != nil {
			return err
		}
	}
	regressed := false
	for _, c := range changes {
		regressed = regressed || c.Regression()
		if *asJSON {
			continue
		}
		if _, err := fmt.Fprintf(out, "%q  %s -> %s\n", c.Scenario, c.Before, c.After); err != nil {
			return err
		}
	}
	if *gate && regressed {
		return exitError(1)
	}
	return nil
}
