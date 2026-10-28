package app

import (
	_ "embed"
	"log"
	"os"

	"autogov1/v2/device/android/input"
)

// utils.dex(Java 框架桥)内嵌进 agent 二进制(对标 AutoGo 的 //go:embed ags.dex)。
// 好处:dex 与二进制永远配套,彻底消除"单独推送 utils.dex 导致新 agent 配旧 dex、桥协议对不上"的坑。
//
//go:embed resources/utils.dex
var utilsDexBytes []byte

// ensureUtilsDex 启动时把内嵌 dex 释放到桥期望的路径(motion.UtilsDexPath)。
// 总是覆盖写,确保是与本二进制配套的那一份。写失败不致命(可能外部已推好,桥会用现有的)。
func ensureUtilsDex() {
	if len(utilsDexBytes) == 0 {
		return // 构建时未内嵌(理论不会),交给外部部署
	}
	err := os.WriteFile(motion.UtilsDexPath, utilsDexBytes, 0644)
	if err != nil {
		// 覆盖失败几乎都是【旧文件属主不是本进程】:上一轮 agent 以 root 跑时释放的
		// utils.dex 是 root:root 0640,本轮以 shell(装机免root)跑时既改不动、又读不了
		// (others 无权限)→ 桥加载不了 dex → no_bridge → 没画面。root/shell 混用装机踩过。
		//
		// /data/local/tmp/autogov2 目录归 shell,删文件只看【目录】写权限、不看文件属主 —— 所以
		// 先删掉旧的再重写,拿到一个本进程属主、0644 全可读的新文件(root 后来跑也能覆盖)。
		_ = os.Remove(motion.UtilsDexPath)
		if err2 := os.WriteFile(motion.UtilsDexPath, utilsDexBytes, 0644); err2 != nil {
			log.Printf("[assets] 释放内嵌 utils.dex 到 %s 失败(删旧重写仍失败,将用现有的): 首次=%v 重试=%v",
				motion.UtilsDexPath, err, err2)
			return
		}
		log.Printf("[assets] utils.dex 旧文件属主不符,已删除并重写为可读版")
	}
	log.Printf("[assets] 内嵌 utils.dex 已释放到 %s (%d 字节)", motion.UtilsDexPath, len(utilsDexBytes))
}
