package main

import (
	_ "embed"
	"log"
	"os"

	"autogov1/agent/motion"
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
	if err := os.WriteFile(motion.UtilsDexPath, utilsDexBytes, 0644); err != nil {
		log.Printf("[assets] 释放内嵌 utils.dex 到 %s 失败(将用现有的): %v", motion.UtilsDexPath, err)
		return
	}
	log.Printf("[assets] 内嵌 utils.dex 已释放到 %s (%d 字节)", motion.UtilsDexPath, len(utilsDexBytes))
}
