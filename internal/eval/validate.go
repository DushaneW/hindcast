package eval

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/DushaneW/Hindcast/internal/alert"
	"github.com/DushaneW/Hindcast/internal/investigate"
	"github.com/DushaneW/Hindcast/internal/trace"
)

// Validate checks replay prerequisites without contacting a model.
func (s *Scenario) Validate() error {
	if s.trace == nil {
		return fmt.Errorf("missing trace")
	}
	if _, err := alert.Parse(s.trace.Header.Alert); err != nil {
		return err
	}
	offered := map[string]bool{}
	for _, spec := range s.trace.Header.Tools {
		if strings.TrimSpace(spec.Name) == "" || offered[spec.Name] {
			return fmt.Errorf("empty or duplicate tool %q", spec.Name)
		}
		offered[spec.Name] = true
	}
	ids := map[string]bool{}
	recorded := map[string]bool{}
	if len(s.trace.Calls) == 0 {
		return fmt.Errorf("no recorded calls")
	}
	for _, c := range s.trace.Calls {
		if strings.TrimSpace(c.ID) == "" || ids[c.ID] {
			return fmt.Errorf("empty or duplicate call ID %q", c.ID)
		}
		if c.DurationMS < 0 {
			return fmt.Errorf("call %s: negative duration", c.ID)
		}
		if raw := bytes.TrimSpace(c.Args); len(raw) > 0 && raw[0] != '{' {
			return fmt.Errorf("call %s: arguments must be an object", c.ID)
		}
		ids[c.ID] = true
		recorded[c.Tool] = true

		if !offered[c.Tool] {
			return fmt.Errorf("call %s: unknown tool %q", c.ID, c.Tool)
		}
	}

	for _, name := range s.Expect.Cites {
		if !recorded[name] {
			return fmt.Errorf("expected citation lacks recording: %q", name)
		}
	}
	for _, pattern := range s.Expect.RootCause {
		if strings.TrimSpace(pattern) == "" {
			return fmt.Errorf("blank root cause pattern")
		}
	}
	if _, err := trace.NewReplayer(s.trace); err != nil {
		return err
	}
	_, err := investigate.PrefetchFromTrace(s.trace)
	return err
}
