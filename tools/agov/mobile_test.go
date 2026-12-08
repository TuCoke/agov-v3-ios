package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestMobileRouteBindsEveryRequestToDisplay(t *testing.T) {
	for _, action := range []string{"screenshot", "inspect", "displays", "status", "touch"} {
		q := mobileRequest{Action: action, DisplayID: 17, Phase: "down", X: 4, Y: 9}
		method, path, body, e := mobileRoute(q)
		if e != nil || path != "/"+action+"?displayId=17" {
			t.Fatalf("%s %s %v", action, path, e)
		}
		if action == "touch" && (method != "POST" || !json.Valid(body)) {
			t.Fatal("invalid touch")
		}
	}
	if _, _, _, e := mobileRoute(mobileRequest{Action: "touch", Phase: "shell"}); e == nil {
		t.Fatal("accepted invalid phase")
	}
}
func TestMobileFetchAuthenticationAndErrorPropagation(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer secret" {
			http.NotFound(w, r)
			return
		}
		http.Error(w, "display retired", 409)
	}))
	defer s.Close()
	if _, _, e := mobileFetch(context.Background(), s.URL, "secret", "GET", "/screenshot?displayId=17", nil); e == nil {
		t.Fatal("silenced SDK failure")
	}
}
func TestInspectorKeyStaysInBuildDirectory(t *testing.T) {
	p := t.TempDir()
	a, e := ensureInspectorConfig(p)
	if e != nil {
		t.Fatal(e)
	}
	b, e := ensureInspectorConfig(p)
	if e != nil || a != b || len(a.Token) != 64 {
		t.Fatal("key not stable")
	}
	if _, e = os.Stat(filepath.Join(p, "resources", ".agov-inspector.json")); !os.IsNotExist(e) {
		t.Fatal("created a source resource")
	}
}
