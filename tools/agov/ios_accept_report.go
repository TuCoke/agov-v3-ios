package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

func reportIOSAcceptance(root, dir string) error {
	data, err := os.ReadFile(filepath.Join(dir, "results.json"))
	if err != nil {
		return err
	}
	var results []iosAcceptanceResult
	if err = json.Unmarshal(data, &results); err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Join(dir, "sdk"), 0755); err != nil {
		return err
	}
	counts := map[string]int{}
	var profiles []string
	pidPattern := regexp.MustCompile(`\[overlay-host\] bootstrap pid=(\d+)`)
	for _, row := range results {
		counts[row.Status]++
		raw, _ := json.Marshal(map[string]string{"case": row.Case, "status": row.Status, "error": row.Error})
		if err = os.WriteFile(filepath.Join(dir, "sdk", row.Case+".json"), raw, 0644); err != nil {
			return err
		}
		log, e := os.ReadFile(filepath.Join(dir, row.Case, "device.log"))
		if e != nil {
			continue
		}
		match := pidPattern.FindSubmatch(log)
		if match == nil {
			continue
		}
		pid := string(match[1])
		cov := filepath.Join(dir, row.Case, "sdk-coverage")
		files, _ := filepath.Glob(filepath.Join(cov, "covcounters.*."+pid+".*"))
		if len(files) == 0 {
			continue
		}
		dest := filepath.Join(dir, "profiles", row.Case+"-"+pid)
		if err = os.MkdirAll(dest, 0755); err != nil {
			return err
		}
		for _, file := range files {
			parts := strings.Split(filepath.Base(file), ".")
			if len(parts) < 4 {
				continue
			}
			meta := filepath.Join(cov, "covmeta."+parts[1])
			if err = copyBuildFile(meta, filepath.Join(dest, filepath.Base(meta))); err != nil {
				return err
			}
			if err = copyBuildFile(file, filepath.Join(dest, filepath.Base(file))); err != nil {
				return err
			}
		}
		profiles = append(profiles, dest)
	}
	goBin := resolveEnv().goBin
	var coverageError string
	if len(profiles) > 0 {
		merged, e := os.MkdirTemp(dir, "coverage-merged-")
		if e != nil {
			return e
		}
		if _, e = buildOutput("", nil, goBin, "tool", "covdata", "merge", "-i="+strings.Join(profiles, ","), "-o="+merged); e != nil {
			coverageError = e.Error()
		} else {
			for _, kind := range []string{"func", "percent"} {
				b, e := buildOutput("", nil, goBin, "tool", "covdata", kind, "-i="+merged)
				if e != nil {
					coverageError += e.Error()
					continue
				}
				name := "sdk-function-coverage.txt"
				if kind == "percent" {
					name = "sdk-package-coverage.txt"
				}
				os.WriteFile(filepath.Join(dir, name), b, 0644)
			}
		}
	} else {
		coverageError = "No device runtime coverage counters were collected"
	}
	inventory := filepath.Join(root, "ios/ci/simulator/api_inventory.go")
	runtimeCSV, err := buildOutput("", nil, goBin, "run", inventory, filepath.Join(root, "ios/sdk"), "all")
	if err != nil {
		return err
	}
	publicCSV, err := buildOutput("", nil, goBin, "run", inventory, filepath.Join(root, "ios/ide-sdk"), "all")
	if err != nil {
		return err
	}
	runtimeRows, err := csv.NewReader(bytes.NewReader(runtimeCSV)).ReadAll()
	if err != nil {
		return err
	}
	publicRows, err := csv.NewReader(bytes.NewReader(publicCSV)).ReadAll()
	if err != nil {
		return err
	}
	wanted := map[string]bool{}
	for _, r := range publicRows[1:] {
		wanted[r[0]+":"+r[3]] = true
	}
	var filtered bytes.Buffer
	writer := csv.NewWriter(&filtered)
	writer.Write(runtimeRows[0])
	mapped := map[string]bool{}
	for _, r := range runtimeRows[1:] {
		key := r[0] + ":" + r[3]
		if wanted[key] {
			writer.Write(r)
			mapped[key] = true
		}
	}
	writer.Flush()
	os.WriteFile(filepath.Join(dir, "sdk-public-api.csv"), filtered.Bytes(), 0644)
	var missing []string
	for key := range wanted {
		if !mapped[key] {
			missing = append(missing, key)
		}
	}
	sort.Strings(missing)
	os.WriteFile(filepath.Join(dir, "sdk-public-api-unmapped.txt"), []byte(strings.Join(missing, "\n")), 0644)
	if err = reportIOSCI(dir); err != nil {
		return err
	}
	// The shared coverage renderer also serves simulator CI; label device evidence accurately.
	if b, e := os.ReadFile(filepath.Join(dir, "sdk-results.md")); e == nil {
		s := strings.Replace(string(b), "# iOS SDK simulator results", "# iOS SDK device results", 1)
		s = strings.Replace(s, "The simulator cannot establish physical-device system permissions, battery, radios, or real cross-app control.", "This device run does not validate unexecuted APIs, other devices, wireless transport, or every system permission.", 1)
		if err = os.WriteFile(filepath.Join(dir, "sdk-results.md"), []byte(s), 0644); err != nil {
			return err
		}
	}
	summary := map[string]any{"cases": len(results), "statusCounts": counts, "publicDeclarations": len(wanted), "mappedDeclarations": len(mapped), "unmappedDeclarations": len(missing), "coverageError": coverageError, "note": "Execution coverage is not proof of behavioral correctness. Windows H264 decoding and phone assertions are recorded separately."}
	raw, _ := json.MarshalIndent(summary, "", "  ")
	os.WriteFile(filepath.Join(dir, "summary.json"), raw, 0644)
	var lines = []string{"# iOS SDK 真机整体验收", "", fmt.Sprintf("共 %d 项：PASS=%d，FAIL=%d，ERROR=%d，SKIP=%d，INCONCLUSIVE=%d。", len(results), counts["PASS"], counts["FAIL"], counts["ERROR"], counts["SKIP"], counts["INCONCLUSIVE"]), "", "| Case | Status | Detail |", "|---|---|---|"}
	for _, r := range results {
		detail := r.Error
		if r.Video != nil {
			detail += fmt.Sprintf(" packets=%d bytes=%d decodedFrames=%d control=%s decoder=%s", r.Video.Packets, r.Video.Bytes, r.Video.DecodedFrames, r.Video.Control, r.Video.DecoderError)
		}
		lines = append(lines, fmt.Sprintf("| %s | %s | %s |", r.Case, r.Status, strings.NewReplacer("|", "/", "\n", " ", "\r", " ").Replace(detail)))
	}
	lines = append(lines, "", fmt.Sprintf("仅打开预览、尚未证明真实 App 画面与操作的项目：%d。", counts["PREVIEW_OPEN"]))
	lines = append(lines, "", fmt.Sprintf("公开 Go 函数/方法声明 %d 项，可映射到运行源码 %d 项，无法映射 %d 项。", len(wanted), len(mapped), len(missing)), "逐方法执行覆盖见 sdk-api-results.csv；命中包括内部调用，不表示每个参数、返回值、平台场景均验证。结构体字段、常量及别名继承方法不由这份函数覆盖表验证。", "", "H.264 原始流、实际解码图片、设备截图和日志在各项目录。系统截图不是 SDK 取帧通过的证据。本轮通过 USB 验收，未验证无线/WAN。iOS 公开 SDK 当前无 video 包；视频测试使用现有运行层编码入口，不能据此宣称公开 video API 已完成。")
	if coverageError != "" {
		lines = append(lines, "", "覆盖率采集问题："+coverageError)
	}
	if err = os.WriteFile(filepath.Join(dir, "results.md"), []byte(strings.Join(lines, "\n")+"\n"), 0644); err != nil {
		return err
	}
	fmt.Printf("验收汇总: %d 项，PASS=%d FAIL=%d ERROR=%d SKIP=%d INCONCLUSIVE=%d\n", len(results), counts["PASS"], counts["FAIL"], counts["ERROR"], counts["SKIP"], counts["INCONCLUSIVE"])
	return nil
}
