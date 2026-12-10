package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIOSVersionCIBaseline(t *testing.T) {
	p := iosVersionPolicy{BaselineBuild: 117, CIBaselineRun: 36}
	for _, c := range []struct{ run, want int }{{36, 117}, {37, 118}, {40, 121}} {
		got, err := p.ciBuild(c.run)
		if err != nil || got != c.want {
			t.Fatalf("run %d: %d %v, want %d", c.run, got, err, c.want)
		}
	}
	if _, err := p.ciBuild(1); err == nil {
		t.Fatal("new repository must explicitly reset its CI anchor")
	}
}

func TestIOSVersionPolicyValidation(t *testing.T) {
	root := t.TempDir()
	if _, err := loadIOSVersionPolicy(root); err == nil {
		t.Fatal("missing policy accepted")
	}
	if err := os.Mkdir(filepath.Join(root, "ios"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{`{`, `{"baselineBuild":0,"ciBaselineRun":36}`} {
		if err := os.WriteFile(filepath.Join(root, "ios/build-version.json"), []byte(raw), 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := loadIOSVersionPolicy(root); err == nil {
			t.Fatal("invalid policy accepted")
		}
	}
}
