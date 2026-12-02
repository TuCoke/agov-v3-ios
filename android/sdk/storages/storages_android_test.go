//go:build android

package storages

import (
	"fmt"
	"os"
	"sync"
	"testing"
)

func TestConcurrentIndependentKeysAndEmptyValue(t *testing.T) {
	dir := baseDir
	baseDir = t.TempDir()
	defer func() { baseDir = dir }()
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			k := fmt.Sprint(i)
			if err := PutWithError("suite", k, ""); err != nil {
				t.Error(err)
			}
		}(i)
	}
	wg.Wait()
	all := GetAll("suite")
	if len(all) != 20 {
		t.Fatalf("lost updates: %d", len(all))
	}
	delete(all, "0")
	if !Contains("suite", "0") || Get("suite", "0") != "" {
		t.Fatal("empty value or returned map alias")
	}
	if err := RemoveWithError("suite", "0"); err != nil || Contains("suite", "0") {
		t.Fatal("remove", err)
	}
	if err := ClearWithError("suite"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(tablePath("suite")); !os.IsNotExist(err) {
		t.Fatal("table file remains", err)
	}
}

func TestMalformedTableIsPreserved(t *testing.T) {
	old := baseDir
	baseDir = t.TempDir()
	defer func() { baseDir = old }()
	for _, data := range []string{`{"existing":"value"`, `null`, `{"existing":"value","bad":3}`} {
		t.Run(data, func(t *testing.T) {
			if err := os.WriteFile(tablePath("broken"), []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
			if err := PutWithError("broken", "new", "value"); err == nil {
				t.Fatal("write accepted unreadable table")
			}
			if err := RemoveWithError("broken", "existing"); err == nil {
				t.Fatal("delete accepted unreadable table")
			}
			saved, err := os.ReadFile(tablePath("broken"))
			if err != nil || string(saved) != data {
				t.Fatalf("changed damaged table %q %v", saved, err)
			}
		})
	}
}
