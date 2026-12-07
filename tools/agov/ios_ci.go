package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

func cmdIOSCI(args []string) error {
	if len(args) != 2 {
		return fmt.Errorf("usage: agov ci select-simulator|check-bundle|check-corner|report PATH")
	}
	data, err := os.ReadFile(args[1])
	if args[0] == "report" {
		return reportIOSCI(args[1])
	}
	if err != nil {
		return err
	}
	switch args[0] {
	case "select-simulator":
		id, err := selectSimulator(data)
		if err == nil {
			fmt.Println(id)
		}
		return err
	case "check-bundle":
		var result struct{ Bundle string }
		if err = json.Unmarshal(data, &result); err != nil {
			return err
		}
		if result.Bundle != "dev.gomaton.script" {
			return fmt.Errorf("unexpected bundle: %s", result.Bundle)
		}
		return nil
	case "check-corner":
		if len(data) != 24 {
			return fmt.Errorf("expected two 2x2 RGB frames, got %d bytes", len(data))
		}
		for i := 0; i < len(data); i += 3 {
			if data[i] <= 180 || data[i+1] >= 80 || data[i+2] >= 80 {
				return fmt.Errorf("non-red fixture pixel %d: %v", i/3, data[i:i+3])
			}
		}
		return nil
	}
	return fmt.Errorf("unknown CI action %q", args[0])
}

func selectSimulator(data []byte) (string, error) {
	var devices struct {
		Devices map[string][]struct {
			Name, UDID  string
			IsAvailable bool
		}
	}
	if err := json.Unmarshal(data, &devices); err != nil {
		return "", err
	}
	type candidate struct {
		version  []int
		name, id string
	}
	var candidates []candidate
	for platform, list := range devices.Devices {
		_, version, ok := strings.Cut(platform, ".iOS-")
		if !ok {
			continue
		}
		var numbers []int
		for _, part := range strings.Split(version, "-") {
			n, err := strconv.Atoi(part)
			if err != nil {
				return "", fmt.Errorf("invalid iOS runtime %s", platform)
			}
			numbers = append(numbers, n)
		}
		for _, device := range list {
			if device.IsAvailable && strings.HasPrefix(device.Name, "iPhone") {
				candidates = append(candidates, candidate{numbers, device.Name, device.UDID})
			}
		}
	}
	if len(candidates) == 0 {
		return "", fmt.Errorf("no available iPhone simulator")
	}
	sort.Slice(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		for k := 0; k < len(a.version) || k < len(b.version); k++ {
			x, y := 0, 0
			if k < len(a.version) {
				x = a.version[k]
			}
			if k < len(b.version) {
				y = b.version[k]
			}
			if x != y {
				return x < y
			}
		}
		if a.name != b.name {
			return a.name < b.name
		}
		return a.id < b.id
	})
	return candidates[len(candidates)-1].id, nil
}

func reportIOSCI(dir string) error {
	coverage := map[string]string{}
	pattern := regexp.MustCompile(`^\s*(.+?\.go):(\d+):?\s+\S+\s+([\d.]+)%`)
	if raw, err := os.ReadFile(filepath.Join(dir, "sdk-function-coverage.txt")); err == nil {
		for _, line := range strings.Split(string(raw), "\n") {
			if m := pattern.FindStringSubmatch(line); m != nil {
				coverage[m[1]+":"+m[2]] = m[3]
			}
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	in, err := os.Open(filepath.Join(dir, "sdk-public-api.csv"))
	if err != nil {
		return err
	}
	defer in.Close()
	rows, err := csv.NewReader(in).ReadAll()
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return fmt.Errorf("empty API inventory")
	}
	columns := map[string]int{}
	for i, name := range rows[0] {
		columns[name] = i
	}
	for _, name := range []string{"package", "api", "file", "line"} {
		if _, ok := columns[name]; !ok {
			return fmt.Errorf("missing inventory column %s", name)
		}
	}
	out, err := os.Create(filepath.Join(dir, "sdk-api-results.csv"))
	if err != nil {
		return err
	}
	defer out.Close()
	w := csv.NewWriter(out)
	w.Write([]string{"package", "api", "statement_coverage_percent", "runtime_evidence"})
	executed, missing := 0, 0
	for _, row := range rows[1:] {
		if len(row) != len(rows[0]) {
			return fmt.Errorf("invalid inventory row")
		}
		percent := coverage[row[columns["file"]]+":"+row[columns["line"]]]
		n, _ := strconv.ParseFloat(percent, 64)
		state := "no execution recorded"
		if n > 0 {
			state = "executed"
			executed++
		} else {
			missing++
		}
		w.Write([]string{row[columns["package"]], row[columns["api"]], percent, state})
	}
	w.Flush()
	if err = w.Error(); err != nil {
		return err
	}
	lines := []string{"# iOS SDK simulator results", "", "| Case | Status | Detail |", "|---|---|---|"}
	files, err := filepath.Glob(filepath.Join(dir, "sdk", "*.json"))
	if err != nil {
		return err
	}
	sort.Strings(files)
	for _, file := range files {
		data, e := os.ReadFile(file)
		if e != nil {
			return e
		}
		var result struct{ Case, Status, Error, CoverageError string }
		if e = json.Unmarshal(data, &result); e != nil {
			return e
		}
		detail := result.Error
		if detail == "" {
			detail = result.CoverageError
		}
		detail = strings.NewReplacer("|", "/", "\r", " ", "\n", " ").Replace(detail)
		lines = append(lines, fmt.Sprintf("| %s | %s | %s |", result.Case, result.Status, detail))
	}
	lines = append(lines, "", fmt.Sprintf("Public function/method bodies with recorded execution: %d.", executed), fmt.Sprintf("No execution recorded: %d.", missing), "Execution counts include internal calls. A hit alone is not a behavioral assertion.", "See sdk-api-results.csv for individual functions. Generated ImGui bindings are included.", "The simulator cannot establish physical-device system permissions, battery, radios, or real cross-app control.")
	return os.WriteFile(filepath.Join(dir, "sdk-results.md"), []byte(strings.Join(lines, "\n")+"\n"), 0644)
}
