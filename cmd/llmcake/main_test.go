package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestVersion(t *testing.T) {
	var out, err bytes.Buffer
	if code := run(context.Background(), []string{"version"}, strings.NewReader(""), &out, &err); code != 0 {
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
	if code := run(context.Background(), nil, strings.NewReader(""), &out, &err); code != 1 {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(err.String(), "usage: llmcake [--home DIR] <claim|serve|mcp|hook|health|version>") {
		t.Fatalf("stderr %q", err.String())
	}
	if out.Len() != 0 {
		t.Fatalf("stdout %q", out.String())
	}
}

func TestUnknown(t *testing.T) {
	var out, err bytes.Buffer
	if code := run(context.Background(), []string{"nope"}, strings.NewReader(""), &out, &err); code != 1 {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(err.String(), "unknown command") {
		t.Fatalf("stderr %q", err.String())
	}
}

func TestClaimEmbeddedCatalog(t *testing.T) {
	dir := t.TempDir()
	var out, err bytes.Buffer
	code := run(context.Background(), []string{"--home", dir, "claim", "thank you"}, strings.NewReader(""), &out, &err)
	if code != 0 {
		t.Fatalf("exit %d stderr %q", code, err.String())
	}
	if err.Len() != 0 {
		t.Fatalf("stderr %q", err.String())
	}
	if !strings.HasPrefix(out.String(), "ok cake=") {
		t.Fatalf("stdout %q", out.String())
	}
}
