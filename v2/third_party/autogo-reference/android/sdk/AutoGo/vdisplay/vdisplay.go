package vdisplay

import (
	"image"
	"sync"

	"github.com/Dasongzi1366/AutoGo/core"
	"github.com/Dasongzi1366/AutoGo/imgui"
	"github.com/Dasongzi1366/AutoGo/motion"
)

const (
	ActionDown = 0
	ActionUp   = 1
	ActionMove = 2
)

type Vdisplay struct {
	displayId      int
	showPreview    bool
	img            *image.NRGBA
	texture        *imgui.Texture
	previewWindowW float32
	previewWindowH float32
	previewWindowX float32
	previewWindowY float32
	pkg            string
	imgW           float32
	imgH           float32
	rotated        bool // 是否旋转90度
	title          string
	touchCallback  func(x, y, action, displayId int)
	destroyed      bool
}

var mu sync.Mutex
var vdisplayMap = make(map[int]*Vdisplay)

func init() {
	core.VdisplayImagesSetCallback(imagesProcess)
}

// VdisplayInfo 虚拟屏幕信息
type VdisplayInfo = core.VdisplayInfo

// GetList 获取所有 AutoGo 创建的虚拟屏幕信息
func GetList() []VdisplayInfo {
	return core.VdisplayGetList()
}

func Create(width, height, dpi int) *Vdisplay {
	mu.Lock()
	defer mu.Unlock()
	displayId := core.VdisplayCreate(width, height, dpi)
	if displayId < 1 {
		return nil
	}
	v := &Vdisplay{
		displayId:      displayId,
		previewWindowW: float32(width),  // 初始窗口宽度，会在首次渲染时设置
		previewWindowH: float32(height), // 初始窗口高度，会在首次渲染时设置
		previewWindowX: 50,              // 初始窗口X位置，会在首次渲染时设置
		previewWindowY: 80,              // 初始窗口Y位置，会在首次渲染时设置
		imgW:           float32(width),
		imgH:           float32(height),
	}
	vdisplayMap[v.displayId] = v
	imgui.Init()
	return v
}

func (v *Vdisplay) GetDisplayId() int {
	mu.Lock()
	defer mu.Unlock()
	return v.displayId
}

func (v *Vdisplay) LaunchApp(packageName string) bool {
	mu.Lock()
	defer mu.Unlock()
	if core.AppLaunch(packageName, v.displayId) {
		v.pkg = packageName
		v.title = v.pkg
		return true
	}
	v.pkg = ""
	return false
}

func (v *Vdisplay) SetTitle(title string) {
	mu.Lock()
	defer mu.Unlock()
	v.title = title
}

func (v *Vdisplay) SetTouchCallback(callback func(x, y, action, displayId int)) {
	mu.Lock()
	defer mu.Unlock()
	v.touchCallback = callback
}

// ShowPreviewWindow 显示预览窗口
func (v *Vdisplay) ShowPreviewWindow(rotated bool) {
	mu.Lock()
	defer mu.Unlock()
	if !v.showPreview {
		v.showPreview = true
		imgui.VdisplayRegister(v.displayId, func() {
			renderVdisplay(v.displayId)
		})
		if rotated != v.rotated {
			v.rotated = rotated
			w, h := v.previewWindowW, v.previewWindowH
			v.previewWindowW, v.previewWindowH = h, w
		}
	}
}

// HidePreviewWindow 隐藏预览窗口
func (v *Vdisplay) HidePreviewWindow() {
	mu.Lock()
	defer mu.Unlock()
	if v.showPreview {
		v.showPreview = false
		vdisplayMap[v.displayId] = v
		imgui.VdisplayUnregister(v.displayId)
	}
}

// SetPreviewWindowSize 设置预览窗口大小
// 窗口大小必须大于0才会生效，下次渲染时会应用设置，之后用户可以手动调整
func (v *Vdisplay) SetPreviewWindowSize(width, height int) {
	mu.Lock()
	defer mu.Unlock()
	v.previewWindowW = float32(width)
	v.previewWindowH = float32(height)
}

// SetPreviewWindowPos 设置预览窗口位置
// 下次渲染时会应用设置，之后用户可以手动调整
func (v *Vdisplay) SetPreviewWindowPos(x, y int) {
	mu.Lock()
	defer mu.Unlock()
	v.previewWindowX = float32(x)
	v.previewWindowY = float32(y)
}

func (v *Vdisplay) Destroy() {
	mu.Lock()
	if v.destroyed {
		mu.Unlock()
		return
	}
	v.destroyed = true
	v.showPreview = false
	displayId := v.displayId
	delete(vdisplayMap, displayId)
	mu.Unlock()

	imgui.VdisplayUnregister(displayId)
	core.VdisplayDestroy(displayId)
}

func imagesProcess(img *image.NRGBA, displayId int) {
	mu.Lock()
	defer mu.Unlock()
	v, ok := vdisplayMap[displayId]
	if !ok {
		return
	}
	v.img = img
}

// renderVdisplay 渲染指定Vdisplay（私有函数）- 使用DrawList直接绘制
func renderVdisplay(displayId int) {
	mu.Lock()
	defer mu.Unlock()
	v, ok := vdisplayMap[displayId]
	if !ok {
		return
	}
	if !v.showPreview {
		return
	}
	if v.img != nil {
		if v.texture != nil {
			v.texture.Delete()
		}
		//必须在imgui线程内才能创建纹理
		v.texture = imgui.CreateTextureNrgba(v.img)
		v.img = nil
	}
	if v.texture == nil {
		return
	}

	// 设置窗口大小和位置 - 使用 -100 作为"未设置/已设置"标记
	// 如果值不是 -100，强制设置一次，然后重置为 -100，允许用户手动调整
	if v.previewWindowW != -100 && v.previewWindowH != -100 {
		imgui.SetNextWindowSizeV(imgui.Vec2{X: v.previewWindowW, Y: v.previewWindowH}, imgui.CondAlways)
		// 设置后重置为 -100，表示已设置，后续允许用户手动调整
		v.previewWindowW = -100
		v.previewWindowH = -100
	}

	// 位置检查：只要不是 -100 就可以设置（包括0和负数，因为窗口可以移到屏幕外）
	if v.previewWindowX != -100 && v.previewWindowY != -100 {
		imgui.SetNextWindowPosV(imgui.Vec2{X: v.previewWindowX, Y: v.previewWindowY}, imgui.CondAlways, imgui.Vec2{X: 0, Y: 0})
		// 设置后重置为 -100，表示已设置，后续允许用户手动调整
		v.previewWindowX = -100
		v.previewWindowY = -100
	}

	// 设置窗口padding为0，确保图片完全铺满窗口
	imgui.PushStyleVarVec2(imgui.StyleVarWindowPadding, imgui.Vec2{X: 0, Y: 0})
	// 禁用滚动条，但保留resize grip（拖动按钮）
	windowFlags := imgui.WindowFlagsNoScrollbar
	imgui.BeginV(v.title+"###"+v.pkg, nil, windowFlags)

	// 获取窗口内容区域
	contentPos := imgui.CursorScreenPos()
	availSize := imgui.ContentRegionAvail()

	// 原始图片尺寸
	imgWidth := float32(v.texture.Width)
	imgHeight := float32(v.texture.Height)

	// 计算缩放比例，分别计算X和Y方向，允许拉伸填满窗口
	// 如果旋转了90度，窗口宽高已交换，需要相应调整缩放比例
	var scaleX, scaleY float32
	if v.rotated {
		// 旋转90度：窗口宽度对应原图高度，窗口高度对应原图宽度
		scaleX = availSize.X / imgHeight
		scaleY = availSize.Y / imgWidth
	} else {
		scaleX = availSize.X / imgWidth
		scaleY = availSize.Y / imgHeight
	}

	marginX := (imgWidth-v.imgW)*scaleX + 2
	marginY := (imgHeight - v.imgH) * scaleY
	if marginX < 0 {
		marginX = 0
	}
	if marginY < 0 {
		marginY = 0
	}

	// 绘制图片 - 从contentPos开始，使用完整可用区域，确保完全铺满窗口
	drawList := imgui.WindowDrawList()
	drawEndX := contentPos.X + availSize.X + marginX
	drawEndY := contentPos.Y + availSize.Y + marginY

	// 根据是否旋转绘制图片
	if v.rotated {
		// 旋转90度：四个顶点 右上、右下、左下、左上
		drawList.AddImageQuad(
			v.texture.ID,
			imgui.Vec2{X: drawEndX, Y: contentPos.Y},     // 右上
			imgui.Vec2{X: drawEndX, Y: drawEndY},         // 右下
			imgui.Vec2{X: contentPos.X, Y: drawEndY},     // 左下
			imgui.Vec2{X: contentPos.X, Y: contentPos.Y}, // 左上
		)
	} else {
		// 正常绘制
		drawList.AddImage(
			v.texture.ID,
			contentPos,
			imgui.Vec2{X: drawEndX, Y: drawEndY},
		)
	}

	// 透明按钮占用空间（用于检测触摸）- 使用完整可用区域
	imgui.InvisibleButton("touch_"+v.pkg, availSize)

	// 检测触摸事件
	if imgui.IsItemHovered() {
		mousePos := imgui.MousePos()
		scaledX := mousePos.X - contentPos.X
		scaledY := mousePos.Y - contentPos.Y
		realX := int(scaledX / scaleX)
		realY := int(scaledY / scaleY)

		// 根据是否旋转转换触摸坐标
		// realX, realY 是基于纹理尺寸计算的显示窗口中的坐标
		// 需要根据旋转情况转换回原图的坐标
		originalHeight := int(imgHeight) // 原图的高度（纹理高度）

		displayX := realX
		displayY := realY

		if v.rotated {
			realX = displayY
			realY = originalHeight - displayX
		}

		// 按下
		if imgui.IsMouseClickedBool(imgui.MouseButtonLeft) {
			if v.touchCallback != nil {
				v.touchCallback(realX, realY, ActionDown, displayId)
			}
			motion.TouchDown(realX, realY, 0, displayId)
		}

		// 移动
		if imgui.IsMouseDragging(imgui.MouseButtonLeft) {
			if v.touchCallback != nil {
				v.touchCallback(realX, realY, ActionMove, displayId)
			}
			motion.TouchMove(realX, realY, 0, displayId)
		}

		// 抬起
		if imgui.IsMouseReleased(imgui.MouseButtonLeft) {
			if v.touchCallback != nil {
				v.touchCallback(realX, realY, ActionUp, displayId)
			}
			motion.TouchUp(realX, realY, 0, displayId)
		}
	}

	// 恢复窗口padding（必须在End之前调用，否则样式栈不平衡会导致窗口大小异常）
	imgui.PopStyleVar()
	imgui.End()
}
