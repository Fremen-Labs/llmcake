package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestVersion(t *testing.T) {
	var out, err bytes.Buffer
	if code := run([]string{"version"}, &out, &err); code != 0 {
		t.Fatalf("exit %d, stderr %q", code, err.String())
	}
	if got := out.String(); got != "llmcake "+version+"\n" {
		t.Fatalf("stdout %q", got)
	}
	if err.Len() != 0 {
		t.Fatalf("stderr %q", err.String())
	}
}

func TestUsage(t *testing.T) {
	var out, err bytes.Buffer
	if code := run(nil, &out, &err); code != 1 {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(err.String(), "usage: llmcake version") {
		t.Fatalf("stderr %q", err.String())
	}
	if out.Len() != 0 {
		t.Fatalf("stdout %q", out.String())
	}
}

func TestUnknown(t *testing.T) {
	var out, err bytes.Buffer
	if code := run([]string{"claim"}, &out, &err); code != 1 {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(err.String(), "unknown command") {
		t.Fatalf("stderr %q", err.String())
	}
}
