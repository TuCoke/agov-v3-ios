package brain

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
)

// autoglm-phone 的对话上下文管理 —— 照官方 Open-AutoGLM 的 agent.py 来。
//
// 为什么非得单独做一套,而不是沿用通用模型那条路(每步开一段全新对话、
// 把历史压成中文摘要塞进 user 文本):
//
// 真机实测 launch → tap → launch → tap 来回震荡 —— 模型每一步都在重新
// "打开小红书",点完搜索按钮下一步又把 App 拉起来一遍。根因是它【看不见
// 自己上一步干了什么】:我们每次只发 system + 一条 user,assistant 的回答
// 从没进过上下文,于是每一步对它来说都是第一次看见这块屏幕。
// 我们那份"第1步 launch_app"的中文摘要也帮不上忙 —— 那不是它训练时
// 见过的形式,官方 prompt 开头写的"根据操作历史"指的就是对话历史本身。
//
// 官方的三条关键动作(agent.py:149-221):
//  1. 上下文【累积】:system → user(图+文) → assistant(原样回答) → user(图+文) → …
//  2. 首步的 user 带总目标,之后每步【只发 screen info】,不重复目标
//     —— 目标靠对话历史记着,反复重申反而像是在下新指令。
//  3. 请求一发完,立刻把刚才那条 user 里的【图片删掉】。
//     全程只有最后一条消息带图,这正是 20K 上下文够用的原因。

// maxPhoneTurns 上下文里最多留多少条消息(不含 system)。
//
// 官方不截断 —— 它的图片发完就删,剩下的纯文本涨得很慢。我们照做,
// 但仍设个上限:周期任务会一直跑下去,没有上限的话迟早顶穿 20K。
// 30 条 ≈ 15 步,和 MaxSteps 默认值同量级。
const maxPhoneTurns = 30

// phoneDialect autoglm-phone:官方多轮对话上下文,模型自己看图定千分制坐标。
// 共享的协议(提示词/解析/动作映射)在 dialect_openautoglm.go。
type phoneDialect struct{}

func (phoneDialect) Name() string { return "autoglm-phone" }

func (phoneDialect) Decide(ctx context.Context, d *Decider, st *State, obs Observation) (Action, error) {
	return d.decidePhone(ctx, st, obs)
}

// decidePhone 走官方多轮上下文,拿到下一个动作。
func (d *Decider) decidePhone(ctx context.Context, st *State, obs Observation) (Action, error) {
	first := len(d.turns) == 0
	if first {
		d.turns = append(d.turns, Msg{Role: "system", Content: d.sysPrompt()})
	}

	text := phoneUserText(st, obs, first)

	// 图在前、文在后 —— 官方 create_user_message 就是这个顺序。
	// 顺序看着无关紧要,但这是模型见过的排布,没有理由自作主张调换。
	var parts []any
	if len(obs.JPEG) > 0 {
		parts = append(parts, ImagePart(jpegDataURL(obs.JPEG)))
	}
	parts = append(parts, TextPart(text))
	d.turns = append(d.turns, Msg{Role: "user", Content: parts})

	// 采样参数照官方 Open-AutoGLM(model/client.py:20-22),三个都不能省:
	//
	//	max_tokens  = 3000   temperature = 0.0   top_p = 0.85
	//
	// max_tokens 曾按【文档】写成 2048("最大输出 2048"),真机上撞了截断:
	// "输出被 max_tokens 截断,动作没写完" —— 思考写到一半额度就没了,整步作废。
	// 官方【源码】用的是 3000,和文档对不上时以源码为准:那是它自己跑的值。
	//
	// temperature=0 尤其关键,而我们之前【根本没传】,走服务端默认(通常 0.7~1.0)。
	// 同一块屏幕每次给出不同决策,表现就是"忽而滑忽而点、来回打转"。
	// 手机操作不是创作,同样的画面就该给同样的动作。
	msg, err := d.model.Chat(ctx, d.turns, nil, ChatOpts{
		MaxTokens:   3000,
		Temperature: 0,
		TopP:        0.85,
	})

	// 不管成没成,这轮的图都要立刻摘掉:失败时更要摘,否则重试会把
	// 两张全尺寸截图一起送上去,越重试越容易顶穿上下文。
	d.turns[len(d.turns)-1] = stripImages(d.turns[len(d.turns)-1])
	if err != nil {
		return Action{}, err
	}

	out := asText(msg.Content)
	if strings.TrimSpace(out) == "" {
		out = msg.Reasoning
	}

	p, perr := parseModelAction(out)

	// 入列的是【重新拼装】的规范格式,不是模型原话 —— 照官方 agent.py:220:
	//
	//	create_assistant_message(f"<think>{thinking}</think><answer>{action}</answer>")
	//
	// 为什么不能存原话:这模型输出【不打标签】,原话是一段大白话混着一个动作调用。
	// 原样入列的话,它下一轮读到的历史就是几段没有结构的自述,分不清哪句是推理、
	// 哪句是自己做过的动作 —— 真机上表现为乱点乱滑、按 HOME 回桌面又点回原坐标。
	// 拼装成固定格式后,历史每一轮都长得一模一样,和它训练时见过的形态一致。
	//
	// 解析失败时存原话保底:那种情况下我们也不知道哪段是思考哪段是动作,
	// 硬拼只会造出一条假的规范记录,不如让模型看见自己当时到底输出了什么。
	hist := out
	if perr == nil {
		hist = "<think>" + p.Think + "</think><answer>" + p.Raw + "</answer>"
	}
	d.turns = append(d.turns, Msg{Role: "assistant", Content: hist})
	d.trimTurns()

	if perr != nil {
		if msg.FinishReason == "length" {
			return Action{Reason: "(输出被 max_tokens 截断,动作没写完)" + truncate(out, 300)}, nil
		}
		return Action{Reason: fmt.Sprintf("(%v)%s", perr, truncate(out, 300))}, nil
	}
	act, aerr := p.toAction()
	if aerr != nil {
		return Action{Reason: fmt.Sprintf("(%v)", aerr)}, nil
	}
	return act, nil
}

// phoneUserText 拼这一轮 user 消息的文字部分。
//
// 首步带总目标,之后只报屏幕状态 —— 官方就这么分的。
func phoneUserText(st *State, obs Observation, first bool) string {
	info := map[string]string{"current_app": obs.FgApp}
	b, _ := json.Marshal(info) // build_screen_info:一行 JSON
	screen := string(b)

	var sb strings.Builder
	if first {
		sb.WriteString(st.Task.Goal)
		sb.WriteString(notesGuide)
		sb.WriteString("\n\n")
		sb.WriteString(screen)
	} else {
		sb.WriteString("** Screen Info **\n\n")
		sb.WriteString(screen)
	}

	// 官方到此为止,让模型自己看图判断上一步生没生效。
	// 我们多给一句执行回执 —— 因为我们的工具会返回明确的失败原因
	// (没有输入焦点、剪贴板写失败、设备离线),这些【看图看不出来】。
	// 官方规则 14 要求模型"检查上一步是否生效",给了它就不用猜。
	if st.LastResult != "" {
		sb.WriteString("\n\n上一步「")
		sb.WriteString(st.LastAction)
		sb.WriteString("」的结果:")
		sb.WriteString(truncate(st.LastResult, 500))
	}
	if st.LastEffect != "" {
		sb.WriteString("\n")
		sb.WriteString(st.LastEffect)
	}
	// 进度清单【放在最后】。这不是排版偏好,位置本身就是机制:
	//
	// 官方协议首步之后不再重复总目标(靠对话历史记着),而二十轮之后那条目标
	// 已经埋在上下文中间 —— 正是 lost-in-the-middle 的靶心。Manus 的做法是
	// 反复重写 todo 把计划"背诵"到注意力最近端,这里就是那一下。
	sb.WriteString(notesBlock(st))
	return sb.String()
}

// notesGuide 只在【首轮】随总目标发一次,告诉模型这条记账通道怎么用。
//
// 【为什么不写进系统提示词】phoneprompt 那段是官方原文,是模型的接口,一字不改
// (改过一版精简的,真机上模型直接不打 <think>/<answer> 标签了)。
// 记账是【我们的任务要求】,属于任务这一侧,写在目标后面才是对的位置。
//
// 【为什么条件写在句子里,而不是我们判断】"这个任务算不算多条目"要看懂任务本身。
// 我们去猜(正则抓"N 个"之类)就又回到了让程序做判断的老路,漏判和误判都很难查。
// 写成一句带条件的话,由模型自己决定用不用 —— 单条目任务它自然不会记。
//
// 【触发条件按"任务里有没有数量"来说,不按"是不是条目"】。
//
// 第一版写的是"要处理多个条目的任务",真机上立刻暴露了太窄:用户说"滑动 10 次",
// 模型不会把"滑一下"当成一个条目,于是一条也不记,继续在心里数 ——
// 日志里连着四步都是同一句「我已经完成了6次滑动,还需要4次」,参数一模一样,
// 永远停在 6。它不是算错,是每一轮都从零重数一遍,而历史里那几次滑动长得完全一样。
//
// 所以触发条件改成模型一眼能认的东西:【目标里出现数量就记账】。
// 举例也横跨"N 个不同对象"和"同一个动作 N 次"两种形态,免得又被理解窄了。
//
// 「不要自己在心里数」这句是直接冲着上面那个现象去的 —— 必须明说,
// 因为模型的默认行为就是在心里数,而它在这件事上不可靠。
const notesGuide = `

【任务里带数量就必须记账】只要目标里出现"N 个""N 次""N 遍"这类数量
(看 10 个视频、滑动 10 次、点赞 5 篇笔记、给 3 个人发消息……),
每完成一个/一次,都先记一条,再做下一个:
  完成了     do(action="Note", message="能认出这一次的一句话｜完成")
  跳过了     do(action="Note", message="能认出这一次的一句话｜跳过:原因")
括号里那句写什么由你定 —— 有标题就写标题(《露营装备开箱》),没有就写能把它
和别的区分开的信息(第几次、店名、人名、金额都行)。

【不要自己在心里数】—— 你数不准。已记录的清单会在每一轮末尾原样回显给你,
数一数清单有几行,就知道做了几次、还差几次。清单里没有的才是还没做的。
【"记录/记下来/记到笔记里"= 用 Note，不要打开笔记 App】用户说要把结果记下来时，
直接用 do(action="Note", message="内容") 把结果记下来 —— 这条记录会随任务结果一起
交回给用户。**不要**去找手机上的"笔记""备忘录"之类的应用：那些应用叫什么、怎么新建，
你只能靠猜，而且抄屏幕上的字再打字本来就容易错。
拿不准算不算数就照实记(比如"｜跳过:是广告"),不要不记 —— 不记的话你下次
还会滑到它面前再纠结一遍。数量够了就 finish,不要多做。`

// notesBlock 拼进度清单。没记过就返回空串,不给短任务添噪声。
func notesBlock(st *State) string {
	if len(st.Notes) == 0 {
		return ""
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "\n\n** 已记录 %d 条 **\n", len(st.Notes))
	for i, n := range st.Notes {
		fmt.Fprintf(&sb, "%d. %s\n", i+1, truncate(n, 80))
	}
	sb.WriteString("以上是你已经处理过的,不要重复。对照总目标看还差几个;够了就 finish。")
	return sb.String()
}

// stripImages 去掉一条消息里的图片,只留文字。
//
// 对应官方 remove_images_from_message。历史里留图没有意义 ——
// 模型要判断的是"现在"这一屏,旧图只会占满 20K 上下文。
func stripImages(m Msg) Msg {
	parts, ok := m.Content.([]any)
	if !ok {
		return m
	}
	var kept []any
	for _, p := range parts {
		if mp, ok := p.(map[string]any); ok && mp["type"] == "image_url" {
			continue
		}
		kept = append(kept, p)
	}
	// 整条只有一张图时会剩下空数组,给个占位,免得发出去一条空 content
	if len(kept) == 0 {
		kept = []any{TextPart("(截图已省略)")}
	}
	m.Content = kept
	return m
}

// trimTurns 掐掉过老的对话,保留 system + 最近若干条。
//
// 从【user 消息】处下刀:留下半截 assistant 开头的历史,会让模型看到
// 一个没有来由的回答,比直接少几轮更容易把它带偏。
func (d *Decider) trimTurns() {
	if len(d.turns)-1 <= maxPhoneTurns {
		return
	}
	cut := len(d.turns) - maxPhoneTurns
	for cut < len(d.turns) && d.turns[cut].Role != "user" {
		cut++
	}
	if cut >= len(d.turns) {
		return
	}
	kept := append([]Msg{d.turns[0]}, d.turns[cut:]...)
	d.turns = kept
}
