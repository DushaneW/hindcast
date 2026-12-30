package eval

import (
	"fmt"
	"github.com/DushaneW/Hindcast/internal/alert"
	"github.com/DushaneW/Hindcast/internal/investigate"
	"github.com/DushaneW/Hindcast/internal/trace"
	"strings"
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
	for _, c := range s.trace.Calls {
		if strings.TrimSpace(c.ID) == "" || ids[c.ID] {
			return fmt.Errorf("empty or duplicate call ID %q", c.ID)
		}
		ids[c.ID] = true
	}
	for _, c := range s.trace.Calls {
		if !offered[c.Tool] {
			return fmt.Errorf("call %s: unknown tool %q", c.ID, c.Tool)
		}
	}
	if _, err := trace.NewReplayer(s.trace); err != nil {
		return err
	}
	_, err := investigate.PrefetchFromTrace(s.trace)
	return err
}
