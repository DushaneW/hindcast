package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sampleRecording(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "example.jsonl")
	data := `{"type":"header","version":1,"alert":{"alerts":[{"labels":{"alertname":"Lag"}}]}}
{"type":"call","id":"c1","tool":"logs","args":{"query":"private"},"prefetch":true,"duration_ms":7,"result":{"text":"private","is_error":true}}
{"type":"call","id":"c2","tool":"metrics","error":"private","duration_ms":12}
{"type":"call","id":"c3","tool":"logs","duration_ms":2,"result":{"text":"private"}}
`
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func summaryText(t *testing.T, args ...string) string {
	t.Helper()
	var b strings.Builder
	if err := inspect(append(args, sampleRecording(t)), nil, &b); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "private") {
		t.Fatal("exposed payload")
	}
	return b.String()
}

func TestInspect(t *testing.T) {
	if !strings.Contains(summaryText(t), `alert "Lag"  tools 0  calls 3  report false`) {
		t.Fatal("missing summary")
	}
}

func TestInspectJSON(t *testing.T) {
	var s traceSummary
	if err := json.Unmarshal([]byte(summaryText(t, "-json")), &s); err != nil || s.Calls != 3 {
		t.Fatal(s, err)
	}
}

func TestInspectFailures(t *testing.T) {
	if !strings.Contains(summaryText(t), "failures 2") {
		t.Fatal("bad failures")
	}
}

func TestInspectPrefetch(t *testing.T) {
	if !strings.Contains(summaryText(t), "prefetch 1") {
		t.Fatal("bad prefetch")
	}
}

func TestInspectTotalMS(t *testing.T) {
	if !strings.Contains(summaryText(t), "sum_ms 21") {
		t.Fatal("bad sum_ms")
	}
}

func TestInspectTimeline(t *testing.T) {
	s := summaryText(t, "-timeline")
	if !strings.Contains(s, `"c1"  "logs"  7ms  failed=true  prefetch=true`) || !strings.Contains(s, `"c3"`) {
		t.Fatal(s)
	}
}

func TestInspectFailed(t *testing.T) {
	s := summaryText(t, "-timeline", "-failed")
	if !strings.Contains(s, "calls 2 ") || strings.Contains(s, `"c3"`) {
		t.Fatal(s)
	}
}

func TestInspectTool(t *testing.T) {
	s := summaryText(t, "-timeline", "-tool", "metrics")
	if !strings.Contains(s, "calls 1 ") || strings.Contains(s, `"c3"`) {
		t.Fatal(s)
	}
}

func TestInspectSlow(t *testing.T) {
	s := summaryText(t, "-timeline", "-min-ms", "12")
	if !strings.Contains(s, "calls 1 ") || strings.Contains(s, `"c3"`) {
		t.Fatal(s)
	}
}

func TestInspectPipe(t *testing.T) {
	data, err := os.ReadFile(sampleRecording(t))
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	if err := inspect([]string{"-"}, strings.NewReader(string(data)), &b); err != nil || !strings.Contains(b.String(), "calls 3") {
		t.Fatal(err, b.String())
	}
}
