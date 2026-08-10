package flows

import "sort"

// 相册网格里"选中第 N 张图"的定位。
//
// 为什么不能硬编码坐标:之前 expand.go 里写死过一组"真机实测"的网格坐标,
// 复测发现是错的(写 0.205、实际 0.158,x 还整体偏 0.1)。列数、行高、缩略图尺寸,
// 各家 ROM 和 App 版本都不一样,写死必然在下一台机器上错位 —— 我们有跨机型硬性要求。
//
// 也不能用选择器:缩略图【没有任何 text/desc】,id 是混淆的
// 0_resource_name_obfuscated,选择器无从下手。
//
// 可用的不变量是【形状和相对位置】:
//   - 缩略图彼此尺寸相同、面积远大于其它控件 → 由此认出网格布局
//   - 每张缩略图【右上角】压着一个小的可点控件,那是多选勾选圈
//
// 点中心和点勾选圈是两种完全不同的行为(真机实测):
//   点缩略图中心   → 跳进 MaterialPreviewActivity 预览页
//   点右上角勾选圈 → 留在相册页,选中计数 +1  ← 多图发布要的是这个
// 早先版本"取面积最大的一档"直接点中心,单图时因为预览页也有「下一步」而一路蒙混过关,
// 到三图才暴露:点第一张就跳走了,后面两张根本没机会选。

// GridNode 是控件树里参与网格识别的最小信息(坐标均为归一化)。
type GridNode struct {
	CX, CY    float64
	W, H      float64
	Clickable bool
}

// gridMinY 网格区的上边界:顶栏(文件夹名/关闭/草稿箱)和标签栏
// (全部/视频/照片/实况图/全屏图)都在这之上。真机实测标签栏 cy≈0.103、
// 网格首行 cy≈0.205,取 0.12 把两者分开。
const gridMinY = 0.12

// gridMaxY 网格区的下边界。选中第一张后,底部会弹出【已选预览条】,
// 里面那张预览图【比网格缩略图还大】—— 不设下界的话,"最大的一档"当场
// 被它顶掉,第 2 张就点到了 (0.720, 0.866) 那个预览条上,而且三次重试
// 每次都稳定地点在同一个错位置。真机实测预览条在 y≈0.87。
//
// 只看第一屏是安全的:我们的做法是把本次要发的图下到独立文件夹再切过去,
// 文件夹里就那么几张(小红书上限 18 张 = 6 行,y≈0.9 才排满),不需要滚动。
const gridMaxY = 0.80

// sizeTol 认定"同一尺寸"的相对容差。缩略图之间会有 1~2px 的取整差异,
// 要求完全相等在真机上不成立。
const sizeTol = 0.15

// rowTol 归行容差:同一行的 cy 会有微小抖动,差在这个范围内算同一行。
const rowTol = 0.02

// PickGridItem 返回第 i 张图(i 从 0 开始)应该点的位置。
//
// 优先返回该缩略图右上角勾选圈的中心(多选);找不到勾选圈时退回缩略图
// 自身的右上角区域 —— 那里正是勾选圈应该在的地方,即使它没被 dump 出来,
// 点下去命中的也是勾选圈而不是图片中心。
func PickGridItem(nodes []GridNode, i int) (float64, float64, bool) {
	thumbs := gridThumbs(nodes)
	if i < 0 || i >= len(thumbs) {
		return 0, 0, false
	}
	t := thumbs[i]
	if cx, cy, ok := checkboxOf(nodes, t); ok {
		return cx, cy, true
	}
	// 兜底:缩略图右上角。取 0.72/0.22 而不是正角上,免得压到边框外。
	return t.CX + t.W*0.22, t.CY - t.H*0.28, true
}

// gridThumbs 认出缩略图并按阅读顺序(先行后列)排序。
func gridThumbs(nodes []GridNode) []GridNode {
	var cand []GridNode
	for _, n := range nodes {
		if n.Clickable && n.CY > gridMinY && n.CY < gridMaxY && n.W > 0 && n.H > 0 {
			cand = append(cand, n)
		}
	}
	if len(cand) == 0 {
		return nil
	}
	area := func(n GridNode) float64 { return n.W * n.H }

	// 按尺寸分档,取【个数最多】的那一档 —— 而不是"面积最大"的那一档。
	// 网格是页面上唯一成规模重复的同尺寸元素;按面积挑会被任何一个更大的
	// 单独元素带偏(底部预览条就干过这事)。个数相同时才比面积。
	var best []GridNode
	for i := range cand {
		var same []GridNode
		for j := range cand {
			if within(area(cand[j]), area(cand[i]), sizeTol) {
				same = append(same, cand[j])
			}
		}
		if len(same) > len(best) || (len(same) == len(best) && len(same) > 0 && area(same[0]) > area(best[0])) {
			best = same
		}
	}
	thumbs := best
	sort.Slice(thumbs, func(a, b int) bool {
		if d := thumbs[a].CY - thumbs[b].CY; d > rowTol || d < -rowTol {
			return thumbs[a].CY < thumbs[b].CY
		}
		return thumbs[a].CX < thumbs[b].CX
	})
	return thumbs
}

// checkboxOf 在缩略图 t 的右上角象限里找那个小的可点控件(勾选圈)。
//
// 限定"右上象限 + 明显更小"两个条件:只按位置找会把相邻缩略图算进来,
// 只按大小找会挑到别处的小按钮。两个条件一起才能锁定。
func checkboxOf(nodes []GridNode, t GridNode) (float64, float64, bool) {
	tArea := t.W * t.H
	// 右上象限(含一点余量,勾选圈常常压在边框上,中心可能略微超出图外)
	left, right := t.CX, t.CX+t.W*0.62
	top, bottom := t.CY-t.H*0.62, t.CY

	var best GridNode
	found := false
	for _, n := range nodes {
		if !n.Clickable || n.W <= 0 || n.H <= 0 {
			continue
		}
		if n.W*n.H >= tArea*0.5 { // 不能跟缩略图一样大 —— 那就是缩略图本身
			continue
		}
		if n.CX < left || n.CX > right || n.CY < top || n.CY > bottom {
			continue
		}
		// 多个候选取最靠角的(离缩略图中心最远)
		if !found || dist2(n, t) > dist2(best, t) {
			best, found = n, true
		}
	}
	if !found {
		return 0, 0, false
	}
	return best.CX, best.CY, true
}

func dist2(a, b GridNode) float64 {
	dx, dy := a.CX-b.CX, a.CY-b.CY
	return dx*dx + dy*dy
}

// GridCount 返回当前页识别到的缩略图数量。
// 用于在选图前核对"文件夹里确实只有本次要发的 N 张" —— 数量对不上说明
// 文件夹没切过去,继续点下去就是在别人的相册里瞎点。
func GridCount(nodes []GridNode) int { return len(gridThumbs(nodes)) }

// within 判断两个值是否在相对容差内(用于"同一尺寸"判定)。
func within(a, b, tol float64) bool {
	if b == 0 {
		return a == 0
	}
	d := a/b - 1
	return d <= tol && d >= -tol
}
