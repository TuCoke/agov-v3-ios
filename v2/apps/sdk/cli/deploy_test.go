package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	if scenario := os.Getenv("AGOV_TEST_ADB"); scenario != "" {
		if scenario == "exit" {
			os.Exit(37)
		}
		args := os.Args[1:]
		if len(args) < 3 || args[0] != "-s" || args[1] != "test-device" {
			fmt.Fprintln(os.Stderr, "unqualified adb command", args)
			os.Exit(2)
		}
		log, err := os.OpenFile(os.Getenv("AGOV_TEST_ADB_LOG"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			os.Exit(3)
		}
		fmt.Fprintln(log, strings.Join(args[2:], " "))
		log.Close()
		if args[2] == "push" && scenario == "push-fails" {
			fmt.Fprintln(os.Stderr, "adb: fake transport failure")
			os.Exit(17)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestDeployStopsOnFailedPush(t *testing.T) {
	root := t.TempDir()
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	libs := filepath.Join(root, "resources", "libs", "arm64-v8a")
	if err := os.MkdirAll(libs, 0755); err != nil {
		t.Fatal(err)
	}
	for _, lib := range requiredNativeLibraries {
		if err := os.WriteFile(filepath.Join(libs, lib), nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	log := filepath.Join(root, "adb.log")
	t.Setenv("AGOV_TEST_ADB", "push-fails")
	t.Setenv("AGOV_TEST_ADB_LOG", log)
	err = deploy(env{adb: executable}, buildOpts{proj: root, abi: "arm64-v8a", serial: "test-device"}, "app")
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 17 || !strings.Contains(err.Error(), "libagovkit.so") {
		t.Fatalf("expected named push failure, got %v", err)
	}
	contents, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(contents), "push ") != 1 || !strings.Contains(string(contents), "rm -f") || strings.Contains(string(contents), "mv -f") || strings.Contains(string(contents), "pkill") {
		t.Fatalf("unexpected commands after failed push:\n%s", contents)
	}
}

func TestDeviceExitCode(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("AGOV_TEST_ADB", "exit")
	err = runDeviceProcess(exec.Command(executable))
	var exit *remoteExitError
	if !errors.As(err, &exit) || exit.code != 37 {
		t.Fatalf("expected remote exit 37, got %v", err)
	}
}
