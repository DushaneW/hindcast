package main

import (
	"context"
	"strings"
	"testing"
)

func TestCheck(t *testing.T) {
	var b strings.Builder
	if err := check([]string{"../../scenarios"}, &b); err != nil || !strings.Contains(b.String(), "OK k3s-sandbox-failure") {
		t.Fatal(b.String(), err)
	}
	if err := check([]string{t.TempDir()}, &b); err == nil {
		t.Fatal("empty suite accepted")
	}
}

func TestCheckMatch(t *testing.T) {
	var b strings.Builder
	if err := check([]string{"-match", "^k3s-", "../../scenarios"}, &b); err != nil || b.String() != "OK k3s-sandbox-failure\n" {
		t.Fatal(b.String(), err)
	}
	for _, pattern := range []string{"[", "^absent$"} {
		if check([]string{"-match", pattern, "../../scenarios"}, &b) == nil {
			t.Error(pattern)
		}
	}
}

func TestEvalEmptyMatch(t *testing.T) {
	err := cmdEval(context.Background(), []string{"-match", "^missing$", "../../scenarios"})
	if err == nil || !strings.Contains(err.Error(), "no scenarios") {
		t.Fatal(err)
	}
}
