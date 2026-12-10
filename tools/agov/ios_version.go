package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
)

type iosVersionPolicy struct {
	BaselineBuild int `json:"baselineBuild"`
	CIBaselineRun int `json:"ciBaselineRun"`
}

func loadIOSVersionPolicy(root string) (iosVersionPolicy, error) {
	var policy iosVersionPolicy
	raw, err := os.ReadFile(filepath.Join(root, "ios", "build-version.json"))
	if err != nil {
		return policy, fmt.Errorf("read iOS version policy: %w", err)
	}
	if err = json.Unmarshal(raw, &policy); err != nil {
		return policy, err
	}
	if policy.BaselineBuild < 2 || policy.CIBaselineRun < 1 {
		return policy, fmt.Errorf("invalid iOS version policy")
	}
	return policy, nil
}

func (p iosVersionPolicy) ciBuild(run int) (int, error) {
	if run < p.CIBaselineRun {
		return 0, fmt.Errorf("CI run %d precedes configured baseline %d; configure ios/build-version.json for this repository", run, p.CIBaselineRun)
	}
	return p.BaselineBuild + run - p.CIBaselineRun, nil
}

// No device access or toolchain initialization: CI reads version metadata only.
func printIOSCIVersion() error {
	root := os.Getenv("AGOV_V3_ROOT")
	if root == "" {
		return fmt.Errorf("set AGOV_V3_ROOT to the v4 repository for ios version")
	}
	p, err := loadIOSVersionPolicy(root)
	if err != nil {
		return err
	}
	run, err := strconv.Atoi(os.Getenv("GITHUB_RUN_NUMBER"))
	if err != nil {
		return fmt.Errorf("GITHUB_RUN_NUMBER must be an integer")
	}
	build, err := p.ciBuild(run)
	if err != nil {
		return err
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{"build": build, "version": fmt.Sprintf("%d.%d", build/10, build%10)})
}
