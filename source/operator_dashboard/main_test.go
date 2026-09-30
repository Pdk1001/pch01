package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindSamplePLCMessagePathSearchesParents(t *testing.T) {
	tempRoot := t.TempDir()
	repoRoot := filepath.Join(tempRoot, "repo")
	packageDir := filepath.Join(repoRoot, "deploy", "operator_dashboard", "package")
	if err := os.MkdirAll(packageDir, 0o755); err != nil {
		t.Fatalf("create package dir: %v", err)
	}

	samplePath := filepath.Join(repoRoot, "plc_data_sample.json")
	if err := os.WriteFile(samplePath, []byte(`{"plc":"demo"}`), 0o644); err != nil {
		t.Fatalf("write sample payload: %v", err)
	}

	if got := findSamplePLCMessagePath(packageDir); got != samplePath {
		t.Fatalf("expected %q, got %q", samplePath, got)
	}
}

func TestLoadSamplePLCMessageHandlesBOM(t *testing.T) {
	tempRoot := t.TempDir()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatalf("get cwd: %v", err)
	}
	defer os.Chdir(cwd)

	if err := os.Chdir(tempRoot); err != nil {
		t.Fatalf("chdir temp root: %v", err)
	}

	payload := []byte("\xef\xbb\xbf{\"plc\":\"demo\",\"tags\":{}}")
	if err := os.WriteFile(filepath.Join(tempRoot, "plc_data_sample.json"), payload, 0o644); err != nil {
		t.Fatalf("write sample payload: %v", err)
	}

	msg, path, err := loadSamplePLCMessage()
	if err != nil {
		t.Fatalf("load sample message: %v", err)
	}
	if msg == nil || msg.PLC != "demo" {
		t.Fatalf("expected demo payload, got %#v", msg)
	}
	if path == "" {
		t.Fatalf("expected path to be set")
	}
}
