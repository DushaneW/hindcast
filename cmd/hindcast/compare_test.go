package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func compareExample(t *testing.T, args ...string) (string, error) {
	t.Helper()
	for _, data := range []string{`[{"scenario":"api","pass":true},{"scenario":"db","pass":true}]`, `[{"scenario":"db","pass":true},{"scenario":"api","pass":false}]`} {
		path := filepath.Join(t.TempDir(), "results.json")
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		args = append(args, path)
	}
	var b strings.Builder
	err := compare(args, &b)
	return b.String(), err
}

func TestCompareFiles(t *testing.T) {
	s, err := compareExample(t)
	if err != nil || !strings.Contains(s, "pass -> fail") {
		t.Fatal(s, err)
	}
}

func TestCompareGate(t *testing.T) {
	s, err := compareExample(t, "-fail-on-regression")
	if err != exitError(1) || s == "" {
		t.Fatal(s, err)
	}
}

func TestCompareChanged(t *testing.T) {
	s, err := compareExample(t, "-changed")
	if err != nil || strings.Contains(s, "db") || !strings.Contains(s, "api") {
		t.Fatal(s, err)
	}
}

func TestCompareJSON(t *testing.T) {
	s, err := compareExample(t, "-json", "-changed", "-fail-on-regression")
	if err != exitError(1) || !json.Valid([]byte(s)) || strings.Contains(s, "db") {
		t.Fatal(s, err)
	}
}

func TestInvalidOutcomes(t *testing.T) {
	for _, data := range []string{`[{"scenario":"api"}]`, `[{"scenario":"api","pass":true,"error":"offline"}]`, `[{"scenario":"api","pass":null}]`} {
		path := filepath.Join(t.TempDir(), "results.json")
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := readResults(path); err == nil {
			t.Error(data)
		}
	}
}
