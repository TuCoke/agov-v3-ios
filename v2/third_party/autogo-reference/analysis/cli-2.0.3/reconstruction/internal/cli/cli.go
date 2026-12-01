package cli

import (
	"embed"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// The default script and RC were observed in both official init outputs.
//
//go:embed defaults/*
var defaults embed.FS

func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" {
		fmt.Fprintln(stdout, "AutoGo CLI reconstruction: version | init [-t android|ios]")
		return 0
	}
	switch args[0] {
	case "version":
		fmt.Fprintln(stdout, "2.0.3")
	case "init":
		if err := initialize(args[1:], stderr); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		fmt.Fprintln(stdout, "初始化完毕")
	default:
		fmt.Fprintf(stderr, "command outside reconstructed subset: %s\n", args[0])
		return 1
	}
	return 0
}

func initialize(args []string, stderr io.Writer) error {
	flags := flag.NewFlagSet("init", flag.ContinueOnError)
	flags.SetOutput(stderr)
	target := flags.String("t", "android", "android or ios")
	if err := flags.Parse(args); err != nil {
		return err
	}
	platform := strings.ToLower(*target)
	if flags.NArg() != 0 || (platform != "ios" && platform != "android") {
		return fmt.Errorf("expected init -t android or init -t ios")
	}
	root := os.Getenv("AUTOGO_REFERENCE_ROOT")
	if root == "" {
		return fmt.Errorf("set AUTOGO_REFERENCE_ROOT to the local autogo-reference directory")
	}
	entries, err := os.ReadDir(".")
	if err != nil {
		return err
	}
	if len(entries) != 0 {
		return fmt.Errorf("this reconstruction supports initialization in an empty directory")
	}
	template := filepath.Join(root, platform, "project-template")
	if err := os.CopyFS(".", os.DirFS(template)); err != nil {
		return err
	}
	if platform == "android" {
		if err := os.Rename("resources/META-INF/Android.toml", "resources/META-INF/android.toml"); err != nil {
			return err
		}
	}
	for _, file := range [][2]string{{"defaults/main.go.txt", "main.go"}, {"defaults/autogo.rc", "resources/autogo.rc"}} {
		content, err := defaults.ReadFile(file[0])
		if err != nil {
			return err
		}
		if err = os.WriteFile(file[1], content, 0644); err != nil {
			return err
		}
	}
	return nil
}
