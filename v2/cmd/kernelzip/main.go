// kernelzip —— 设备端内核 zip 更新包工具（对标 AutoGo 的"导入 zip 更新、可切版本"）。
//
// 用法（在设备上跑，或用 adb shell 调）：
//
//	kernelzip -root /data/local/tmp/autogov2 list
//	kernelzip -root /data/local/tmp/autogov2 install <zip> <version> [sha256] [-abi arm64-v8a]
//	kernelzip -root /data/local/tmp/autogov2 switch a|b
//	kernelzip -root /data/local/tmp/autogov2 rollback
//	kernelzip -root /data/local/tmp/autogov2 confirm
package main

import (
	"flag"
	"fmt"
	"os"

	"autogov1/v2/agent/selfupdate"
)

func main() {
	root := flag.String("root", selfupdate.LayoutRoot, "内核根目录（含 active/slot_a/slot_b）")
	abi := flag.String("abi", "", "目标 ABI（包内 libs 必须匹配）")
	flag.Parse()

	selfupdate.Root = *root

	if flag.NArg() < 1 {
		usage()
		os.Exit(2)
	}
	switch flag.Arg(0) {
	case "list":
		vers := selfupdate.InstalledVersions()
		if len(vers) == 0 {
			fmt.Println("（没有已安装版本）")
			return
		}
		for _, v := range vers {
			mark := " "
			if v.Active {
				mark = "*"
			}
			fmt.Printf("%s slot_%s  version=%s  size=%d\n", mark, v.Slot, v.Version, v.Size)
		}
	case "install":
		if flag.NArg() < 3 {
			fmt.Fprintln(os.Stderr, "install 需要 <zip> <version> [sha256]")
			os.Exit(2)
		}
		sha := ""
		if flag.NArg() >= 4 {
			sha = flag.Arg(3)
		}
		ver, err := selfupdate.ApplyZip(selfupdate.ZipPkg{
			Path: flag.Arg(1), Version: flag.Arg(2), SHA256: sha, Require: *abi,
		})
		if err != nil {
			fmt.Fprintln(os.Stderr, "安装失败:", err)
			os.Exit(1)
		}
		fmt.Println("已安装并切换:", ver)
	case "switch":
		if flag.NArg() < 2 {
			fmt.Fprintln(os.Stderr, "switch 需要 a 或 b")
			os.Exit(2)
		}
		if err := selfupdate.SwitchSlot(flag.Arg(1)); err != nil {
			fmt.Fprintln(os.Stderr, "切换失败:", err)
			os.Exit(1)
		}
		fmt.Println("已切换到槽", flag.Arg(1))
	case "rollback":
		ver, err := selfupdate.RollbackZip()
		if err != nil {
			fmt.Fprintln(os.Stderr, "回滚失败:", err)
			os.Exit(1)
		}
		fmt.Println("已回滚到:", ver)
	case "confirm":
		if err := selfupdate.ConfirmZip(); err != nil {
			fmt.Fprintln(os.Stderr, "确认失败:", err)
			os.Exit(1)
		}
		fmt.Println("已确认")
	default:
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "用法: kernelzip [-root DIR] [-abi ABI] list|install|switch|rollback|confirm ...")
}
