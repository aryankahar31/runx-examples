package main

import (
	"runtime"
	"strings"
	"testing"
)

func TestGoVersion(t *testing.T) {
	if !strings.HasPrefix(runtime.Version(), "go1.22.") {
		t.Fatalf("expected go1.22.x, got %s", runtime.Version())
	}
}
