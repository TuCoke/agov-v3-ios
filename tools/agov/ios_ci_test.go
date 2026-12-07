package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSimulatorSelectionUsesNumericVersion(t *testing.T) {
	id, err := selectSimulator([]byte(`{"devices":{"com.apple.CoreSimulator.SimRuntime.iOS-9-3":[{"name":"iPhone Z","udid":"old","isAvailable":true}],"com.apple.CoreSimulator.SimRuntime.iOS-18-5":[{"name":"iPhone A","udid":"new","isAvailable":true},{"name":"iPhone Z","udid":"offline","isAvailable":false}]}}`))
	if err != nil || id != "new" {
		t.Fatalf("%s: %v", id, err)
	}
	if _, err = selectSimulator([]byte(`{"devices":{}}`)); err == nil {
		t.Fatal("expected unavailable simulator error")
	}
}

func TestIOSCIReportSeparatesExecutionAndPass(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sdk"), 0755); err != nil {
		t.Fatal(err)
	}
	for name, value := range map[string]string{
		"sdk-public-api.csv":        "package,api,file,line\nimages,Capture,/sdk/images.go,10\nmotion,Click,/sdk/motion.go,20\n",
		"sdk-function-coverage.txt": "/sdk/images.go:10:\tCapture\t75.0%\n",
		"sdk/images.json":           `{"case":"images","status":"FAIL","error":"frame mismatch"}`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(value), 0644); err != nil {
			t.Fatal(err)
		}
	}
	if err := reportIOSCI(dir); err != nil {
		t.Fatal(err)
	}
	report, err := os.ReadFile(filepath.Join(dir, "sdk-results.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"| images | FAIL | frame mismatch |", "recorded execution: 1.", "No execution recorded: 1."} {
		if !strings.Contains(string(report), expected) {
			t.Fatalf("missing %q: %s", expected, report)
		}
	}
}
