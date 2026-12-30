package eval

import (
	"fmt"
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
	if _, err := trace.NewReplayer(s.trace); err != nil {
		return err
	}
	_, err := investigate.PrefetchFromTrace(s.trace)
	return err
}
