package main

import (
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
