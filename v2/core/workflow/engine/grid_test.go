package flows

import (
	"math"
	"testing"
)

// 真机(2206122SC / 小红书相册)dump 的实际结构:
//
//	缩略图 = 大 ImageView,w=0.328 h=0.148,中心 x=0.164/0.499/0.835,行距 0.151
//	勾选圈 = 小 FrameLayout,压在每张缩略图的右上角
//
// 这两个数字是量出来的。上一版凭"面积最大"选中了缩略图中心,真机上点下去
// 直接跳进预览页,三图发布的第 2、3 张根本没机会选。
func realAlbumNodes() []GridNode {
	var out []GridNode
	xs := []float64{0.164, 0.499, 0.835}
	ys := []float64{0.205, 0.355, 0.506}
	for _, y := range ys {
		for _, x := range xs {
			out = append(out, GridNode{CX: x, CY: y, W: 0.328, H: 0.148, Clickable: true}) // 缩略图
			// 勾选圈:右上角(真机上第一张的勾选圈实测在 0.267,0.158)
			out = append(out, GridNode{CX: x + 0.103, CY: y - 0.047, W: 0.06, H: 0.028, Clickable: true})
		}
	}
	// 标签栏(全部/视频/照片),在网格区之上,不能被当成图
	out = append(out,
		GridNode{CX: 0.1, CY: 0.103, W: 0.12, H: 0.03, Clickable: true},
		GridNode{CX: 0.3, CY: 0.103, W: 0.12, H: 0.03, Clickable: true},
	)
	return out
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6 }

// 核心:必须点【勾选圈】而不是缩略图中心。点中心=进预览页,多图就废了。
func TestPickGridItemTapsCheckboxNotCenter(t *testing.T) {
	nodes := realAlbumNodes()

	x, y, ok := PickGridItem(nodes, 0)
	if !ok {
		t.Fatal("第 1 张没取到")
	}
	if near(x, 0.164) && near(y, 0.205) {
		t.Fatal("点到了缩略图中心 —— 真机上这会跳进预览页,而不是多选勾选")
	}
	if !near(x, 0.267) || !near(y, 0.158) {
		t.Errorf("第 1 张应点右上角勾选圈 (0.267,0.158),实际 (%v,%v)", x, y)
	}
}

// 三张图要按顺序落在三个【不同】的勾选圈上 —— 多图发布的最基本要求。
func TestPickGridItemThreeDistinct(t *testing.T) {
	nodes := realAlbumNodes()
	seen := map[[2]float64]bool{}
	for i := 0; i < 3; i++ {
		x, y, ok := PickGridItem(nodes, i)
		if !ok {
			t.Fatalf("第 %d 张没取到", i+1)
		}
		key := [2]float64{x, y}
		if seen[key] {
			t.Fatalf("第 %d 张和之前某张点在同一个位置 (%v,%v) —— 会重复勾选/取消勾选", i+1, x, y)
		}
		seen[key] = true
	}
	// 前三张在同一行,y 应当一致、x 递增
	x1, _, _ := PickGridItem(nodes, 0)
	x2, _, _ := PickGridItem(nodes, 1)
	x3, _, _ := PickGridItem(nodes, 2)
	if !(x1 < x2 && x2 < x3) {
		t.Errorf("同一行三张的 x 应递增: %v %v %v", x1, x2, x3)
	}
}

// 第 4 张要换行:阅读顺序必须是先行后列。
func TestPickGridItemWrapsToNextRow(t *testing.T) {
	nodes := realAlbumNodes()
	_, y1, _ := PickGridItem(nodes, 0)
	x4, y4, ok := PickGridItem(nodes, 3)
	if !ok {
		t.Fatal("第 4 张没取到")
	}
	if y4 <= y1 {
		t.Errorf("第 4 张应换到下一行,y=%v 应大于首行 %v", y4, y1)
	}
	x1, _, _ := PickGridItem(nodes, 0)
	if !near(x4, x1) {
		t.Errorf("第 4 张应回到第 1 列 x=%v,实际 %v", x1, x4)
	}
}

// 标签栏(全部/视频/照片)离网格首行只差 0.1,滤错就会把它当成图点下去。
func TestPickGridItemSkipsTabBar(t *testing.T) {
	nodes := realAlbumNodes()
	for i := 0; i < 9; i++ {
		_, y, ok := PickGridItem(nodes, i)
		if ok && y < gridMinY {
			t.Errorf("第 %d 张点到了网格区之上(y=%v),那是标签栏", i+1, y)
		}
	}
}

// dump 里没抓到勾选圈时(不同版本可能不暴露这个节点),
// 也不能退化成点中心 —— 那会进预览页。应落在右上角区域。
func TestPickGridItemFallsBackToCorner(t *testing.T) {
	nodes := []GridNode{{CX: 0.164, CY: 0.205, W: 0.328, H: 0.148, Clickable: true}}
	x, y, ok := PickGridItem(nodes, 0)
	if !ok {
		t.Fatal("单张图应能取到")
	}
	if near(x, 0.164) && near(y, 0.205) {
		t.Fatal("退回到了中心 —— 会进预览页")
	}
	if x <= 0.164 || y >= 0.205 {
		t.Errorf("兜底应落在右上角,实际 (%v,%v)", x, y)
	}
}

// 越界必须明确返回 false,不能给个 (0,0) 让调用方点到屏幕左上角。
func TestPickGridItemOutOfRange(t *testing.T) {
	nodes := realAlbumNodes()
	if _, _, ok := PickGridItem(nodes, 99); ok {
		t.Error("超出图片数量时应返回 false")
	}
	if _, _, ok := PickGridItem(nil, 0); ok {
		t.Error("空控件树应返回 false")
	}
}

// 数量核对:切错文件夹时图片数对不上,应该能一眼看出来。
func TestGridCount(t *testing.T) {
	if got := GridCount(realAlbumNodes()); got != 9 {
		t.Errorf("应识别出 9 张缩略图,实际 %d", got)
	}
}

// 真机复现:选中第 1 张后,底部弹出【已选预览条】,里面那张预览图比网格缩略图【更大】。
// 旧逻辑"取面积最大的一档"当场被它顶掉,第 2 张点到了 (0.720, 0.866) 的预览条上,
// 三次重试每次都稳定点在同一个错位置 —— 这条就是钉死那个 bug 的。
func TestPickGridItemIgnoresSelectedPreviewBar(t *testing.T) {
	var nodes []GridNode
	xs := []float64{0.164, 0.499, 0.835}
	for _, x := range xs {
		nodes = append(nodes,
			GridNode{CX: x, CY: 0.205, W: 0.328, H: 0.148, Clickable: true},         // 缩略图
			GridNode{CX: x + 0.103, CY: 0.158, W: 0.122, H: 0.055, Clickable: true}, // 勾选圈
		)
	}
	// 底部已选预览条:比缩略图更大,且是可点的
	nodes = append(nodes, GridNode{CX: 0.720, CY: 0.866, W: 0.42, H: 0.19, Clickable: true})

	if got := GridCount(nodes); got != 3 {
		t.Fatalf("应识别出 3 张缩略图,实际 %d —— 预览条被算进网格了", got)
	}
	x, y, ok := PickGridItem(nodes, 1)
	if !ok {
		t.Fatal("第 2 张没取到")
	}
	if y > gridMaxY {
		t.Fatalf("点到了底部预览条 (%v,%v) —— 真机上就是这么点空的", x, y)
	}
	if !near(x, 0.602) || !near(y, 0.158) {
		t.Errorf("第 2 张应点 (0.602,0.158),实际 (%v,%v)", x, y)
	}
}
