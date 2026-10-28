package main

// flow.go —— 录制器 / 回放器:把一串"动作"录成 flow.json,之后【无 LLM、确定性、免费】回放。
//
// 核心思路(和我们的共识一致):
//   - LLM 规划一次(会花 token),或人手写一次 → 把动作序列录下来 → 存成 JSON 模板;
//   - 之后跑同一任务 = 读 JSON 逐步执行,不再调 LLM(零 token),次数/顺序精确;
//   - 盲操作(滑动/按键)不需要边跑边 OCR → 顺带躲开"重App+OCR把非root agent顶爆"的坑。
//
// 录制在"人话方法"层(见 dev.go 每个方法里的 d.记(...)):所以像"随机下滑"录的是语义,
// 回放时【重新随机】(每次回放手势都不一样,更像真人),而不是复刻同一条轨迹。

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
)

// 动作 一步可执行/可录制/可被 LLM 输出的动作。字段名用 ASCII(否则非导出,json 不序列化),
// json tag 给中文,存出来的模板人也读得懂、改得动。
type 动作 struct {
	Do  string  `json:"动作"`
	Val string  `json:"值,omitempty"`
	X   float64 `json:"x,omitempty"`
	Y   float64 `json:"y,omitempty"`
	X2  float64 `json:"x2,omitempty"`
	Y2  float64 `json:"y2,omitempty"`
	Sec float64 `json:"秒,omitempty"`
}

// Flow 一个流程模板:目标 + 步骤列表。
type Flow struct {
	Goal  string `json:"目标"`
	Steps []动作   `json:"步骤"`
}

// 执行动作 把一个动作映射到 dev.go 的人话方法。录制/回放/LLM 三条路都走这里,保证行为一致。
// 同时认识两套词汇:录制产出的具体语义("随机下滑")和 LLM 输出的抽象词("滑动"+值)。
func (d *Dev) 执行动作(a 动作) {
	switch a.Do {
	case "打开App":
		d.打开App(a.Val)
	case "点文字":
		d.点文字(a.Val)
	case "找字点", "找字并点":
		d.找字并点(a.Val)
	case "输入":
		d.输入(a.Val)
	case "点坐标":
		d.点坐标(a.X, a.Y)
	case "滑动坐标":
		d.滑动(a.X, a.Y, a.X2, a.Y2)
	case "滑动": // LLM 词汇:值=下一条/上一条
		if strings.Contains(a.Val, "上") || a.Val == "down" || a.Val == "prev" {
			d.随机上滑()
		} else {
			d.随机下滑()
		}
	case "随机下滑":
		d.随机下滑()
	case "随机上滑":
		d.随机上滑()
	case "按键":
		if a.Val == "home" {
			d.主页()
		} else {
			d.返回()
		}
	case "等":
		d.等(a.Sec)
	default:
		log.Printf("? 未知动作,跳过: %s", a.Do)
	}
}

// 开始录制 之后调用的每个人话方法都会被记进流程缓冲(见 dev.go 的 d.记)。
func (d *Dev) 开始录制() {
	s := []动作{}
	d.流程 = &s
	log.Println("● 开始录制流程")
}

// 保存流程 把录到的步骤写成 flow.json,并停止录制。
func (d *Dev) 保存流程(文件, 目标 string) error {
	if d.流程 == nil {
		return fmt.Errorf("没在录制(先调 开始录制())")
	}
	b, _ := json.MarshalIndent(Flow{Goal: 目标, Steps: *d.流程}, "", "  ")
	if err := os.WriteFile(文件, b, 0644); err != nil {
		return err
	}
	log.Printf("💾 已保存 %d 步 → %s", len(*d.流程), 文件)
	d.流程 = nil
	return nil
}

// 回放 读 flow.json 逐步执行 —— 不调 LLM、确定性、零 token。
func (d *Dev) 回放(文件 string) error {
	b, err := os.ReadFile(文件)
	if err != nil {
		return err
	}
	var f Flow
	if err := json.Unmarshal(b, &f); err != nil {
		return err
	}
	d.流程 = nil // 回放本身不录制
	log.Printf("▶ 回放 %s(%d 步 | 目标:%s)—— 无 LLM、确定性、免费", 文件, len(f.Steps), f.Goal)
	for i, a := range f.Steps {
		log.Printf("  [%d/%d] %s %s", i+1, len(f.Steps), a.Do, a.Val)
		d.执行动作(a)
	}
	log.Println("▶ 回放完成")
	return nil
}
