package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"github.com/DushaneW/Hindcast/internal/alert"
	"github.com/DushaneW/Hindcast/internal/trace"
	"io"
	"os"
)

func cmdInspect(_ context.Context, args []string) error { return inspect(args, os.Stdout) }

// Keep arguments, raw results and alert annotations out of the summary.
type traceSummary struct {
	TotalMS  int64  `json:"sum_ms"`
	Prefetch int64  `json:"prefetch"`
	Failures int64  `json:"failures"`
	Alert    string `json:"alert"`
	Tools    int    `json:"tools"`
	Calls    int    `json:"calls"`
	Report   bool   `json:"report"`
}

func inspect(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("inspect", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "print machine-readable metadata")
	fs.Usage = func() { fmt.Fprintln(fs.Output(), "usage: hindcast inspect [flags] trace.jsonl"); fs.PrintDefaults() }
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return flag.ErrHelp
	}
	tr, err := trace.ReadFile(fs.Arg(0))
	if err != nil {
		return err
	}
	p, err := alert.Parse(tr.Header.Alert)
	if err != nil {
		return err
	}
	s := traceSummary{Alert: p.Primary().Name(), Tools: len(tr.Header.Tools), Calls: len(tr.Calls), Report: tr.Report != nil}
	for _, c := range tr.Calls {
		s.TotalMS += c.DurationMS
		if c.Prefetch {
			s.Prefetch++
		}
		if c.Error != "" || c.Result.IsError {
			s.Failures++
		}
	}
	if *asJSON {
		return json.NewEncoder(out).Encode(s)
	}
	_, err = fmt.Fprintf(out, "alert %q  tools %d  calls %d  report %t  failures %d  prefetch %d  sum_ms %d\n", s.Alert, s.Tools, s.Calls, s.Report, s.Failures, s.Prefetch, s.TotalMS)
	return err
}
