package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunCheck(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := run([]string{"-config", "../../demo.yml", "-check"}, &stdout, &stderr); err != nil {
		t.Fatalf("run check: %v\nstderr: %s", err, stderr.String())
	}
	if !strings.Contains(stdout.String(), "generates 4 files") {
		t.Fatalf("unexpected stdout: %s", stdout.String())
	}
}

func TestRunDryRun(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer

	if err := run([]string{"-config", "../../demo.yml", "-dry-run"}, &stdout, &stderr); err != nil {
		t.Fatalf("run dry-run: %v\nstderr: %s", err, stderr.String())
	}
	if !strings.Contains(stdout.String(), "src/telegram/handlers/register.go") {
		t.Fatalf("dry-run did not print register.go path: %s", stdout.String())
	}
}
