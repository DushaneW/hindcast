package eval

import (
	"strings"
	"testing"

	"github.com/DushaneW/Hindcast/internal/investigate"
	"github.com/DushaneW/Hindcast/internal/tool"
	"github.com/DushaneW/Hindcast/internal/trace"
)

func validScenario() *Scenario {
	s := &Scenario{trace: &trace.Trace{Header: trace.Header{Alert: []byte(`{"alerts":[{}]}`), Tools: []tool.Spec{{Name: "logs"}}}, Calls: []trace.Call{{ID: "c1", Tool: "logs", Args: []byte("{}")}}}}
	s.Expect.RootCause = []string{"timeout"}
	return s
}

func invalidScenario(t *testing.T, s *Scenario, want string) {
	t.Helper()
	if err := s.Validate(); err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("expected %q, got %v", want, err)
	}
}

func TestValidateReplay(t *testing.T) {
	s := validScenario()
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
	s.trace.Header.Alert = []byte("{}")
	invalidScenario(t, s, "no alerts")
}

func TestValidateCorpus(t *testing.T) {
	cases, err := Load("../../scenarios")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range cases {
		if err := s.Validate(); err != nil {
			t.Errorf("%s: %v", s.Name, err)
		}
	}
}

func TestValidateTools(t *testing.T) {
	s := validScenario()
	s.trace.Calls[0].Tool = "metrics"
	invalidScenario(t, s, "unknown tool")
}

func TestValidateIDs(t *testing.T) {
	s := validScenario()
	s.trace.Calls = append(s.trace.Calls, s.trace.Calls[0])
	invalidScenario(t, s, "duplicate call ID")
}

func TestValidateCitations(t *testing.T) {
	s := validScenario()
	s.Expect.Cites = []string{"metrics"}
	invalidScenario(t, s, "lacks recording")
}

func TestValidateDuration(t *testing.T) {
	s := validScenario()
	s.trace.Calls[0].DurationMS = -1
	invalidScenario(t, s, "negative duration")
}

func TestValidateArgs(t *testing.T) {
	s := validScenario()
	s.trace.Calls[0].Args = []byte("[]")
	invalidScenario(t, s, "arguments must")
}

func TestValidatePatterns(t *testing.T) {
	s := validScenario()
	s.Expect.RootCause = []string{" "}
	invalidScenario(t, s, "blank root")
}

func TestValidateEmpty(t *testing.T) {
	s := validScenario()
	s.trace.Calls = nil
	invalidScenario(t, s, "no recorded")
}

func TestCorpusReferences(t *testing.T) {
	scenarios, err := Load("../../scenarios")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range scenarios {
		if len(s.Expect.RootCause) == 0 || s.Expect.Reference == "" {
			continue
		}
		if failures := s.matchRootCause(&investigate.Report{RootCause: s.Expect.Reference}); len(failures) > 0 {
			t.Errorf("%s: %v", s.Name, failures)
		}
		if len(s.matchRootCause(&investigate.Report{RootCause: "unknown"})) == 0 {
			t.Errorf("%s accepts unknown", s.Name)
		}
	}
}
