package main

// llm.go —— 可行性 PoC:DeepSeek 驱动的"观察→决策→执行"循环。
// 观察=OCR(本地免费)把屏幕变文字;决策=DeepSeek 只输出一个动作 JSON;执行=走 biz 的中文方法(底层 MCP)。
// 这是"首次编译"那一次(会花 token);跑通后可把动作序列录成模板,之后免费回放(见讨论)。
// key 从 gitignored 的 llm.env 读,不写进代码/不入库。

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

// loadEnv 读 KEY=VALUE 文件(如 llm.env)注入环境变量。忽略 # 注释与空行。
func loadEnv(path string) {
	b, err := os.ReadFile(path)
	if err != nil {
		log.Printf("(未读到 %s: %v;需 DEEPSEEK_KEY 环境变量)", path, err)
		return
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if i := strings.IndexByte(line, '='); i > 0 {
			_ = os.Setenv(strings.TrimSpace(line[:i]), strings.TrimSpace(line[i+1:]))
		}
	}
}

// deepseek 调 DeepSeek(OpenAI 兼容)chat completions,强制 JSON 输出,返回 content。
func deepseek(messages []map[string]string) (string, error) {
	key := os.Getenv("DEEPSEEK_KEY")
	if key == "" {
		return "", fmt.Errorf("DEEPSEEK_KEY 未设置")
	}
	body, _ := json.Marshal(map[string]any{
		"model":           "deepseek-chat",
		"messages":        messages,
		"temperature":     0,
		"response_format": map[string]string{"type": "json_object"},
	})
	req, _ := http.NewRequest("POST", "https://api.deepseek.com/chat/completions", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)
	resp, err := (&http.Client{Timeout: 60 * time.Second}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("deepseek HTTP %d: %s", resp.StatusCode, string(raw))
	}
	var r struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		return "", err
	}
	if len(r.Choices) == 0 {
		return "", fmt.Errorf("deepseek 无返回")
	}
	return r.Choices[0].Message.Content, nil
}

// 屏幕文字 OCR 当前屏,返回所有文字(用 | 连),给 LLM 当"眼睛"。省 token:只给文字不给坐标。
func (d *Dev) 屏幕文字() string {
	var blks []文字块
	_ = json.Unmarshal([]byte(d.rawCall("ocr", args{})), &blks)
	var ts []string
	for _, b := range blks {
		if s := strings.TrimSpace(b.Text); s != "" {
			ts = append(ts, s)
		}
	}
	return strings.Join(ts, " | ")
}

// 智能执行 目标驱动的观察-决策-执行循环。LLM 每步只回一个动作 JSON。
func (d *Dev) 智能执行(目标 string, 最多步 int) {
	系统 := "你是安卓手机自动化助手。总目标:" + 目标 + "\n" +
		"我每步给你【当前屏幕上的文字】和【已执行过的动作】,你只回一个 JSON 决定下一步:\n" +
		`{"动作":"打开App|点文字|输入|按键|滑动|完成|失败","值":"..."}` + "\n" +
		`说明:点文字=点屏上写着该文字的控件;按键值=home或back;滑动值填"下一条"(刷视频/看下面内容)或"上一条";` +
		"当目标已达成回{\"动作\":\"完成\"};实在做不到回{\"动作\":\"失败\",\"值\":\"原因\"}。" +
		"只输出 JSON,不要任何多余文字。"

	var 历史 []string
	for i := 0; i < 最多步; i++ {
		屏 := d.屏幕文字()
		用户 := "已执行:\n" + strings.Join(历史, "\n") + "\n\n当前屏幕文字:\n" + 屏 + "\n\n下一步动作 JSON:"
		content, err := deepseek([]map[string]string{
			{"role": "system", "content": 系统},
			{"role": "user", "content": 用户},
		})
		if err != nil {
			log.Printf("✗ LLM 出错: %v", err)
			return
		}
		var act 动作
		if json.Unmarshal([]byte(content), &act) != nil {
			log.Printf("✗ 解析动作失败: %s", content)
			return
		}
		log.Printf("🧠 第%d步决策: %s %q", i+1, act.Do, act.Val)
		历史 = append(历史, fmt.Sprintf("%d.%s %s", i+1, act.Do, act.Val))

		if act.Do == "完成" {
			log.Printf("✔ LLM 判定目标达成:%s", act.Val)
			return
		}
		if act.Do == "失败" {
			log.Printf("✗ LLM 判定失败:%s", act.Val)
			return
		}
		d.执行动作(act) // 与录制/回放同一执行器;若正在录制,动作自动记进流程(见 flow.go)
		d.等(2)         // 等界面稳定再观察下一步
	}
	log.Printf("达到最多步数 %d,停止", 最多步)
}
