package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/DushaneW/Hindcast/internal/alert"
	"github.com/DushaneW/Hindcast/internal/trace"
)

func cmdInspect(_ context.Context, args []string) error { return inspect(args, os.Stdin, os.Stdout) }

type callSummary struct {
	ID         string `json:"id"`
	Tool       string `json:"tool"`
	DurationMS int64  `json:"duration_ms"`
	Failed     bool   `json:"failed"`
	Prefetch   bool   `json:"prefetch"`
}

// Keep arguments, raw results and alert annotations out of the summary.
type traceSummary struct {
	Timeline []callSummary `json:"timeline,omitempty"`
	TotalMS  int64         `json:"sum_ms"`
	Prefetch int64         `json:"prefetch"`
	Failures int64         `json:"failures"`
	Alert    string        `json:"alert"`
	Tools    int           `json:"tools"`
	Calls    int           `json:"calls"`
	Report   bool          `json:"report"`
}

func inspect(args []string, in io.Reader, out io.Writer) error {
	fs := flag.NewFlagSet("inspect", flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "print machine-readable metadata")
	timeline := fs.Bool("timeline", false, "include calls in record order")
	failedOnly := fs.Bool("failed", false, "only include failed calls")
	toolName := fs.String("tool", "", "only include calls to this exact tool")
	minMS := fs.Int64("min-ms", 0, "minimum call duration in milliseconds")
	fs.Usage = func() { fmt.Fprintln(fs.Output(), "usage: hindcast inspect [flags] trace.jsonl|-"); fs.PrintDefaults() }
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return flag.ErrHelp
	}
	var tr *trace.Trace
	var err error
	if fs.Arg(0) == "-" {
		tr, err = trace.Read(in)
	} else {
		tr, err = trace.ReadFile(fs.Arg(0))
	}
	if err != nil {
		return err
	}
	p, err := alert.Parse(tr.Header.Alert)
	if err != nil {
		return err
	}
	s := traceSummary{Alert: p.Primary().Name(), Tools: len(tr.Header.Tools), Report: tr.Report != nil}
	for _, c := range tr.Calls {
		failed := c.Error != "" || c.Result.IsError
		if *failedOnly && !failed {
			continue
		}
		if *toolName != "" && c.Tool != *toolName {
			continue
		}
		if c.DurationMS < *minMS {
			continue
		}
		s.Calls++
		s.TotalMS += c.DurationMS
		if c.Prefetch {
			s.Prefetch++
		}

		if *timeline {
			s.Timeline = append(s.Timeline, callSummary{ID: c.ID, Tool: c.Tool, DurationMS: c.DurationMS, Failed: failed, Prefetch: c.Prefetch})
		}
		if failed {
			s.Failures++
		}
	}
	if *asJSON {
		return json.NewEncoder(out).Encode(s)
	}
	_, err = fmt.Fprintf(out, "alert %q  tools %d  calls %d  report %t  failures %d  prefetch %d  sum_ms %d\n", s.Alert, s.Tools, s.Calls, s.Report, s.Failures, s.Prefetch, s.TotalMS)
	for _, c := range s.Timeline {
		if err != nil {
			return err
		}
		_, err = fmt.Fprintf(out, "%q  %q  %dms  failed=%t  prefetch=%t\n", c.ID, c.Tool, c.DurationMS, c.Failed, c.Prefetch)
	}
	return err
}
