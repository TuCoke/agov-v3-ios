package flows

import (
	"fmt"
	"strings"
)

// 素材 → 可执行动作的展开。
//
// 为什么在服务端展开、而不是让 flow 引擎支持循环:
// 派发时素材有几张图是【已知】的,直接展开成线性步骤即可 —— 引擎的
// `for range Steps` 一行都不用改,也不用发明循环/条件语法。
// 代价是流程 JSON 变长,但那是机器读的,不是人写的。
//
// 图片的定位方式(真机验证得出):
//   - 系统文件选择器有文件名 → 控件点 by=text 直接点文件名,百分百确定
//   - App 内相册网格没有文件名 → 只能靠"最新的排最前",所以下发时文件名带序号,
//     并按顺序点网格的前 N 个位置(见 PickBy 的说明)
type ImageRef struct {
	URL  string // 服务端可访问的图片 URL
	Name string // 落到设备上的文件名(我们自己起,便于后面按名字点)
}

// ExpandSpec 描述一次派发要展开什么。
type ExpandSpec struct {
	Images   []ImageRef // 要下发的素材图,顺序即发布顺序
	Dir      string     // 设备上的落地目录,默认 /sdcard/Pictures/flowImage
	PickBy   string     // 选图定位方式:"文件名"(文件选择器)| "顺序"(App 相册网格)
	PickText string     // PickBy=顺序 时,网格项的选择器值(如 desc 前缀),留空则不生成选图步
}

// ExpandImages 把素材图展开成【下载】+【选中】两段步骤。
//
// 返回的步骤直接拼进 flow 的 Steps 里即可执行,不需要引擎理解"素材"这个概念 ——
// 素材是业务概念,引擎只认动作。
func ExpandImages(spec ExpandSpec) []Step {
	if len(spec.Images) == 0 {
		return nil
	}
	dir := strings.TrimSuffix(spec.Dir, "/")
	if dir == "" {
		dir = "/sdcard/Pictures/flowImage"
	}

	var out []Step
	// ① 下载。带入库(媒体扫描),否则相册里看不到,后面的选图必然找不到。
	for _, img := range spec.Images {
		out = append(out, Step{
			Do:   "下载文件",
			URL:  img.URL,
			Path: dir + "/" + img.Name,
			Scan: true,
			// 下载受网络影响大,给比默认更多的重试
			Tries: 4,
		})
	}

	// ② 选中。两种界面形态,定位方式完全不同。
	switch spec.PickBy {
	case "文件名":
		// 系统文件选择器:控件树里就有文件名,按名字点最确定 —— 名字是我们自己起的,
		// 不像相册里的原始文件名那样不可控。真机验证过这条。
		for _, img := range spec.Images {
			out = append(out, Step{Do: "控件点", By: "text", Val: img.Name})
		}

	case "相册":
		// App 内相册网格(小红书就是这种):缩略图【没有任何 text/desc】,
		// id 还是混淆的 0_resource_name_obfuscated —— 选择器完全无从下手,
		// 硬找只能退化成在几百张图里瞎点。
		//
		// 解法照搬 test.js:把图下到【独立文件夹】,先切进那个文件夹,
		// 里面就只剩本次要发的图,顺序和数量都由我们决定,这时按位置点才是确定的。
		//   ① 点顶部下拉(默认显示"全部")
		//   ② 点我们的文件夹名(文件夹名 = 下载目录名,自己起的)
		//   ③ 按网格位置依次点前 N 张
		//
		// ① 为什么按坐标而不是 by=text 点"全部":页面上有【两个】"全部" ——
		// 顶部的文件夹下拉,和标签栏的内容类型筛选(全部/视频/照片/…)。
		// 按文字点会命中标签栏那个,下拉根本没打开,后面就在"全部"里瞎点了。
		// 更坑的是不会报错:ui_click 找不到目标时会向上找可点祖先,照样返回 ok。
		// 真机上就是这么发出一张陌生截图的。
		out = append(out,
			// ① 顶部文件夹下拉。同页有两个「全部」——这个下拉(TextView)和标签栏的
			// 内容类型筛选(Button),只按文字找必点错,而 id 是混淆的用不了,
			// class 是唯一能区分两者的属性。
			// 之前这里用的是硬编码坐标,换分辨率/字号就偏,不满足跨机型要求。
			Step{Do: "控件点坐标", By: "text", Val: "全部", Class: "TextView"},
			Step{Do: "等", Sec: 1.5},
			// ② 用【控件点坐标】而不是【控件点】:文件夹名节点 clickable=false,
			// performAction 会爬到列表容器,返回 true 但根本没切 —— 真机上因此发错过图。
			Step{Do: "控件点坐标", By: "text", Val: folderOf(dir)},
			Step{Do: "等", Sec: 1.5},
		)
		// ③ 按【形状】认网格项再点第 N 个(见 grid.go);不用硬编码坐标,
		// 那玩意换台机器、换个 App 版本就错位。
		for i := range spec.Images {
			out = append(out, Step{Do: "点网格图", X: float64(i + 1)}, Step{Do: "等", Sec: 0.8})
		}
	}
	return out
}

// 本文件已【不含任何硬编码坐标】。曾经有两处,都在真机上出过事:
//   - 网格项坐标:写 0.205、实际 0.158,x 还整体偏 0.1 → 选错图。改为按形状识别(grid.go)
//   - 文件夹下拉:0.207/0.058,换分辨率或系统字号就偏 → 改为 text+class 选择器
//
// 定位一律走控件属性。坐标只在控件树里确实拿不到目标时才考虑,并且必须写清依据。

// folderOf 从落地目录取最后一段作为相册里显示的文件夹名。
// /sdcard/Pictures/m123 → "m123"(相册按目录名分组,这就是我们要点的那一项)
func folderOf(dir string) string {
	if i := strings.LastIndex(dir, "/"); i >= 0 && i+1 < len(dir) {
		return dir[i+1:]
	}
	return dir
}

// ImageNames 按素材 ID 生成设备上的文件名(带序号,保证顺序和唯一)。
// 用素材 ID 而不是原始文件名:原始名可能重复、可能含中文或特殊字符,
// 而这个名字后面要当选择器用,必须可控。
func ImageNames(materialID string, n int, ext string) []string {
	if ext == "" {
		ext = ".jpg"
	}
	out := make([]string, n)
	for i := 0; i < n; i++ {
		out[i] = fmt.Sprintf("%s_%d%s", materialID, i+1, ext)
	}
	return out
}
