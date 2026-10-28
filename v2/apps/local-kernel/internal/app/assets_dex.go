package app

import (
	_ "embed"
	"log"
	"os"

	"autogov1/v2/device/android/input"
)

// utils.dex(Java 框架桥)内嵌进内核二进制。
//
// 【为什么内嵌而不是单独推】dex 与二进制必须配套:桥协议对不上时的表现是
// "控件树拿不到 / 粘贴无效",而两边日志都正常 —— 极难查。内嵌让它们永远同版本。
//
// 这份文件由 build.ps1 从 agent/resources 拷来(go:embed 不能引用模块外的路径)。
//
//go:embed resources/utils.dex
var utilsDexBytes []byte

// ensureUtilsDex 把内嵌 dex 释放到桥期望的路径。总是覆盖,确保配套。
func ensureUtilsDex() {
	if len(utilsDexBytes) == 0 {
		return
	}
	err := os.WriteFile(motion.UtilsDexPath, utilsDexBytes, 0644)
	if err != nil {
		// 覆盖失败几乎都是【旧文件属主不是本进程】:上一轮以 root 跑时释放的 dex 是
		// root:root 0640,本轮以 shell 跑时既改不动又读不了 → 桥加载不了 → 没画面。
		// /data/local/tmp/autogov2 目录归 shell,删文件只看目录写权限 —— 先删再写。
		_ = os.Remove(motion.UtilsDexPath)
		if err2 := os.WriteFile(motion.UtilsDexPath, utilsDexBytes, 0644); err2 != nil {
			log.Printf("[assets] 释放 utils.dex 到 %s 失败(将用现有的): 首次=%v 重试=%v",
				motion.UtilsDexPath, err, err2)
			return
		}
		log.Printf("[assets] utils.dex 旧文件属主不符,已删除并重写")
	}
	log.Printf("[assets] utils.dex 已释放到 %s (%d 字节)", motion.UtilsDexPath, len(utilsDexBytes))
}
