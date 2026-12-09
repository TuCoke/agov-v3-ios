//go:build android

package core

import (
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"math/rand"
	"strconv"
	"strings"
	"sync"
	"time"
)

type UiaccBackend struct {
	selector  string
	displayId int
	lease     *uiaccSessionLease
}

// sessionLease is shared by the root selector, its derived selectors and nodes.
type uiaccSessionLease struct{ released bool }

type UiaccNode struct {
	handle    uint64
	displayId int
	lease     *uiaccSessionLease
}

type UiaccRect struct {
	Left    int
	Right   int
	Top     int
	Bottom  int
	CenterX int
	CenterY int
	Width   int
	Height  int
}

//go:embed uiacc_android.js
var uiacc_uiacc_js string

var uiaccMutex sync.Mutex
var uiaccState bool      // 是否已初始化无障碍连接
var uiaccActiveCount int // 当前存活的 Uiacc 实例数量

// New 创建一个新的 Accessibility 对象
// displayId: 可选，默认 0（主屏幕）。
func NewUiaccBackend(displayId ...int) *UiaccBackend {
	RhinoPrepare()
	id := ResolveDisplayID(displayId...)
	if SdkInt < 30 && id > 0 {
		return nil
	}
	uiaccMutex.Lock()
	if !uiaccState {
		Shell("pkill -f assistdir")
		RhingEval("_node", uiacc_uiacc_js)
		RhingEval("_node", "initConnection()")
		uiaccState = true
	}
	if id < 0 {
		id = 0
	}
	node := &UiaccBackend{displayId: id, lease: &uiaccSessionLease{}}
	uiaccActiveCount++
	uiaccMutex.Unlock()
	node.PackageNameContains(".").WaitFor(500)
	return node
}

func (a *UiaccBackend) withSelector(part string) *UiaccBackend {
	next := *a
	next.selector += part + "&&"
	return &next
}

// Text 设置选择器的 text 属性
func (a *UiaccBackend) Text(value string) *UiaccBackend {
	// 保持 displayId 透传，否则在虚拟屏幕上会退回默认 display 0
	return a.withSelector("text@@" + value)
}

// TextContains 设置选择器的 textContains 属性，用于匹配包含指定文本的控件
func (a *UiaccBackend) TextContains(value string) *UiaccBackend {
	return a.withSelector("textContains@@" + value)
}

// TextStartsWith 设置选择器的 textStartsWith 属性，用于匹配以指定文本开头的控件
func (a *UiaccBackend) TextStartsWith(value string) *UiaccBackend {
	return a.withSelector("textStartsWith@@" + value)
}

// TextEndsWith 设置选择器的 textEndsWith 属性，用于匹配以指定文本结尾的控件
func (a *UiaccBackend) TextEndsWith(value string) *UiaccBackend {
	return a.withSelector("textEndsWith@@" + value)
}

// TextMatches 设置选择器的 textMatches 属性，用于匹配符合指定正则表达式的控件
func (a *UiaccBackend) TextMatches(value string) *UiaccBackend {
	return a.withSelector("textMatches@@" + value)
}

// Desc 设置选择器的 desc 属性，用于匹配描述等于指定文本的控件
func (a *UiaccBackend) Desc(value string) *UiaccBackend {
	return a.withSelector("desc@@" + value)
}

// DescContains 设置选择器的 descContains 属性，用于匹配描述包含指定文本的控件
func (a *UiaccBackend) DescContains(value string) *UiaccBackend {
	return a.withSelector("descContains@@" + value)
}

// DescStartsWith 设置选择器的 descStartsWith 属性，用于匹配描述以指定文本开头的控件
func (a *UiaccBackend) DescStartsWith(value string) *UiaccBackend {
	return a.withSelector("descStartsWith@@" + value)
}

// DescEndsWith 设置选择器的 descEndsWith 属性，用于匹配描述以指定文本结尾的控件
func (a *UiaccBackend) DescEndsWith(value string) *UiaccBackend {
	return a.withSelector("descEndsWith@@" + value)
}

// DescMatches 设置选择器的 descMatches 属性，用于匹配描述符合指定正则表达式的控件
func (a *UiaccBackend) DescMatches(value string) *UiaccBackend {
	return a.withSelector("descMatches@@" + value)
}

// Id 设置选择器的 id 属性，用于匹配ID等于指定值的控件
func (a *UiaccBackend) Id(value string) *UiaccBackend {
	return a.withSelector("id@@" + value)
}

// IdContains 设置选择器的 idContains 属性，用于匹配ID包含指定值的控件
func (a *UiaccBackend) IdContains(value string) *UiaccBackend {
	return a.withSelector("idContains@@" + value)
}

// IdStartsWith 设置选择器的 idStartsWith 属性，用于匹配ID以指定值开头的控件
func (a *UiaccBackend) IdStartsWith(value string) *UiaccBackend {
	return a.withSelector("idStartsWith@@" + value)
}

// IdEndsWith 设置选择器的 idEndsWith 属性，用于匹配ID以指定值结尾的控件
func (a *UiaccBackend) IdEndsWith(value string) *UiaccBackend {
	return a.withSelector("idEndsWith@@" + value)
}

// IdMatches 设置选择器的 idMatches 属性，用于匹配ID符合指定正则表达式的控件
func (a *UiaccBackend) IdMatches(value string) *UiaccBackend {
	return a.withSelector("idMatches@@" + value)
}

// ClassName 设置选择器的 className 属性，用于匹配类名等于指定值的控件
func (a *UiaccBackend) ClassName(value string) *UiaccBackend {
	return a.withSelector("className@@" + value)
}

// ClassNameContains 设置选择器的 classNameContains 属性，用于匹配类名包含指定值的控件
func (a *UiaccBackend) ClassNameContains(value string) *UiaccBackend {
	return a.withSelector("classNameContains@@" + value)
}

// ClassNameStartsWith 设置选择器的 classNameStartsWith 属性，用于匹配类名以指定值开头的控件
func (a *UiaccBackend) ClassNameStartsWith(value string) *UiaccBackend {
	return a.withSelector("classNameStartsWith@@" + value)
}

// ClassNameEndsWith 设置选择器的 classNameEndsWith 属性，用于匹配类名以指定值结尾的控件
func (a *UiaccBackend) ClassNameEndsWith(value string) *UiaccBackend {
	return a.withSelector("classNameEndsWith@@" + value)
}

// ClassNameMatches 设置选择器的 classNameMatches 属性，用于匹配类名符合指定正则表达式的控件
func (a *UiaccBackend) ClassNameMatches(value string) *UiaccBackend {
	return a.withSelector("classNameMatches@@" + value)
}

// PackageName 设置选择器的 packageName 属性，用于匹配包名等于指定值的控件
func (a *UiaccBackend) PackageName(value string) *UiaccBackend {
	return a.withSelector("packageName@@" + value)
}

// PackageNameContains 设置选择器的 packageNameContains 属性，用于匹配包名包含指定值的控件
func (a *UiaccBackend) PackageNameContains(value string) *UiaccBackend {
	return a.withSelector("packageNameContains@@" + value)
}

// PackageNameStartsWith 设置选择器的 packageNameStartsWith 属性，用于匹配包名以指定值开头的控件
func (a *UiaccBackend) PackageNameStartsWith(value string) *UiaccBackend {
	return a.withSelector("packageNameStartsWith@@" + value)
}

// PackageNameEndsWith 设置选择器的 packageNameEndsWith 属性，用于匹配包名以指定值结尾的控件
func (a *UiaccBackend) PackageNameEndsWith(value string) *UiaccBackend {
	return a.withSelector("packageNameEndsWith@@" + value)
}

// PackageNameMatches 设置选择器的 packageNameMatches 属性，用于匹配包名符合指定正则表达式的控件
func (a *UiaccBackend) PackageNameMatches(value string) *UiaccBackend {
	return a.withSelector("packageNameMatches@@" + value)
}

// Bounds 设置选择器的 bounds 属性，用于匹配控件在屏幕上的范围
func (a *UiaccBackend) Bounds(left, top, right, bottom int) *UiaccBackend {
	return a.withSelector("bounds@@" + uiaccI2s(left) + "," + uiaccI2s(top) + "," + uiaccI2s(right) + "," + uiaccI2s(bottom))
}

// BoundsInside 设置选择器的 boundsInside 属性，用于匹配控件在屏幕内的范围
func (a *UiaccBackend) BoundsInside(left, top, right, bottom int) *UiaccBackend {
	return a.withSelector("boundsInside@@" + uiaccI2s(left) + "," + uiaccI2s(top) + "," + uiaccI2s(right) + "," + uiaccI2s(bottom))
}

// BoundsContains 设置选择器的 boundsContains 属性，用于匹配控件包含在指定范围内
func (a *UiaccBackend) BoundsContains(left, top, right, bottom int) *UiaccBackend {
	return a.withSelector("boundsContains@@" + uiaccI2s(left) + "," + uiaccI2s(top) + "," + uiaccI2s(right) + "," + uiaccI2s(bottom))
}

// Clickable 设置选择器的 clickable 属性，用于匹配控件是否可点击
func (a *UiaccBackend) Clickable(value bool) *UiaccBackend {
	return a.withSelector("clickAble@@" + uiaccB2s(value))
}

// Checkable 设置选择器的 checkable 属性，用于匹配控件是否可选中
func (a *UiaccBackend) Checkable(value bool) *UiaccBackend {
	return a.withSelector("checkAble@@" + uiaccB2s(value))
}

// Selected 设置选择器的 selected 属性，用于匹配控件是否被选中
func (a *UiaccBackend) Selected(value bool) *UiaccBackend {
	return a.withSelector("selected@@" + uiaccB2s(value))
}

// Enabled 设置选择器的 enabled 属性，用于匹配控件是否启用
func (a *UiaccBackend) Enabled(value bool) *UiaccBackend {
	return a.withSelector("enabled@@" + uiaccB2s(value))
}

// Scrollable 设置选择器的 scrollable 属性，用于匹配控件是否可滚动
func (a *UiaccBackend) Scrollable(value bool) *UiaccBackend {
	return a.withSelector("scrollAble@@" + uiaccB2s(value))
}

// Editable 设置选择器的 editable 属性，用于匹配控件是否可编辑
func (a *UiaccBackend) Editable(value bool) *UiaccBackend {
	return a.withSelector("editable@@" + uiaccB2s(value))
}

// MultiLine 设置选择器的 multiLine 属性，用于匹配控件是否多行
func (a *UiaccBackend) MultiLine(value bool) *UiaccBackend {
	return a.withSelector("multiLine@@" + uiaccB2s(value))
}

// Checked 设置选择器的 checked 属性，用于匹配控件是否被勾选
func (a *UiaccBackend) Checked(value bool) *UiaccBackend {
	return a.withSelector("checked@@" + uiaccB2s(value))
}

// Index 设置选择器的 index 属性，用于匹配控件在父控件中的索引
func (a *UiaccBackend) Index(value int) *UiaccBackend {
	return a.withSelector("indexInParent@@" + uiaccI2s(value))
}

// Visible 设置选择器的 visible 属性，用于匹配控件是否可见
func (a *UiaccBackend) Visible(value bool) *UiaccBackend {
	return a.withSelector("visible@@" + uiaccB2s(value))
}

// Password 设置选择器的 password 属性，用于匹配控件是否为密码字段
func (a *UiaccBackend) Password(value bool) *UiaccBackend {
	return a.withSelector("password@@" + uiaccB2s(value))
}

// Click 点击屏幕上的文本
func (a *UiaccBackend) Click(text string) bool {
	obj := a.Text(text).FindOnce()
	if obj == nil {
		obj = a.Desc(text).FindOnce()
	}
	if obj != nil {
		if obj.Click() {
			return true
		}
		obj = obj.GetParent()
		if obj != nil {
			return obj.Click()
		}
	}
	return false
}

// WaitFor 等待控件出现并返回 UiObject 对象 超时单位为毫秒,写0代表无限等待,超时返回nil
func (a *UiaccBackend) WaitFor(timeout int) *UiaccNode {
	startTime := time.Now()
	for {
		WaitIfPaused()
		uiaccMutex.Lock()
		if !a.sessionOpen() {
			uiaccMutex.Unlock()
			return nil
		}
		obj := a.findOnceLocked()
		uiaccMutex.Unlock()
		if obj != nil {
			return obj
		}
		if timeout > 0 && time.Since(startTime).Milliseconds() >= int64(timeout) {
			break
		}
		uiaccSleep(100)
	}
	return nil
}

// FindOnce 查找单个控件并返回 UiObject 对象
func (a *UiaccBackend) FindOnce() *UiaccNode {
	WaitIfPaused()
	uiaccMutex.Lock()
	defer uiaccMutex.Unlock()
	if !a.sessionOpen() {
		return nil
	}
	return a.findOnceLocked()
}

func (a *UiaccBackend) findOnceLocked() *UiaccNode {
	display := uiaccI2s(a.displayId)
	result := RhingEval("_node", "rememberNode(findOnce("+display+", "+strconv.Quote(a.selector)+"), "+display+")")
	return uiaccParseNode(result, a.displayId, a.lease)
}

// Find 查找所有符合条件的控件并返回 UiObject 对象数组
func (a *UiaccBackend) Find() []*UiaccNode {
	WaitIfPaused()
	uiaccMutex.Lock()
	defer uiaccMutex.Unlock()
	if !a.sessionOpen() {
		return nil
	}
	result := RhingEval("_node", "find("+uiaccI2s(a.displayId)+", "+strconv.Quote(a.selector)+")")
	return uiaccParseNodes(result, a.displayId, a.lease)
}

// Only call while holding mutex.
func (a *UiaccBackend) sessionOpen() bool {
	return a != nil && a.lease != nil && !a.lease.released
}

// Release 释放连接引用，并使该实例及派生的选择器和节点失效。
// 同一个实例重复释放没有副作用；最后一个实例释放时关闭无障碍连接。
func (a *UiaccBackend) Release() {
	uiaccMutex.Lock()
	defer uiaccMutex.Unlock()
	if !a.sessionOpen() {
		return
	}
	a.lease.released = true
	uiaccActiveCount--
	if uiaccActiveCount == 0 && uiaccState {
		RhingEval("_node", "close()")
		uiaccState = false
	}
}

// IsValid 判断节点句柄是否仍可用。缓存被覆盖或所属实例已释放时返回 false。
// 句柄仍有效并不保证对应控件仍然显示在页面上。
func (u *UiaccNode) IsValid() bool {
	return uiaccS2b(u.eval("return true;"))
}

func (u *UiaccNode) eval(body string) string {
	uiaccMutex.Lock()
	defer uiaccMutex.Unlock()
	return u.evalLocked(body)
}

func (u *UiaccNode) evalLocked(body string) string {
	if u == nil || u.handle == 0 || u.lease == nil || u.lease.released {
		return ""
	}
	return RhingEval("_node", "withNode("+strconv.FormatUint(u.handle, 10)+", "+uiaccI2s(u.displayId)+", function(node) {"+body+"})")
}

// Click 点击该控件，并返回是否点击成功
func (u *UiaccNode) Click() bool {
	WaitIfPaused()
	return uiaccS2b(u.eval("return node.performAction(AccessibilityNodeInfo.ACTION_CLICK);"))
}

// ClickCenter 使用坐标点击该控件的中点，相当于click(uiObj.bounds().centerX(), uiObject.bounds().centerY())
func (u *UiaccNode) ClickCenter() bool {
	WaitIfPaused()
	uiaccMutex.Lock()
	defer uiaccMutex.Unlock()
	bounds := uiaccParseBounds(u.evalLocked(boundsInScreen))
	if bounds.CenterX > 0 && bounds.CenterY > 0 {
		MotionTouchDown(bounds.CenterX, bounds.CenterY, 0, u.displayId)
		uiaccSleep(uiaccRandom(10, 20))
		MotionTouchUp(bounds.CenterX, bounds.CenterY, 0, u.displayId)
		return true
	}
	return false
}

// ClickLongClick 长按该控件，并返回是否点击成功
func (u *UiaccNode) ClickLongClick() bool {
	WaitIfPaused()
	return uiaccS2b(u.eval("return node.performAction(AccessibilityNodeInfo.ACTION_LONG_CLICK);"))
}

// Copy 对输入框文本的选中内容进行复制，并返回是否操作成功
func (u *UiaccNode) Copy() bool {
	WaitIfPaused()
	return uiaccS2b(u.eval("return node.performAction(AccessibilityNodeInfo.ACTION_COPY);"))
}

// Cut 对输入框文本的选中内容进行剪切，并返回是否操作成功
func (u *UiaccNode) Cut() bool {
	WaitIfPaused()
	return uiaccS2b(u.eval("return node.performAction(AccessibilityNodeInfo.ACTION_CUT);"))
}

// Paste 对输入框控件进行粘贴操作，把剪贴板内容粘贴到输入框中，并返回是否操作成功
func (u *UiaccNode) Paste() bool {
	WaitIfPaused()
	return uiaccS2b(u.eval("return node.performAction(AccessibilityNodeInfo.ACTION_PASTE);"))
}

// ScrollForward 对控件执行向前滑动的操作，并返回是否操作成功
func (u *UiaccNode) ScrollForward() bool {
	WaitIfPaused()
	return uiaccS2b(u.eval("return node.performAction(AccessibilityNodeInfo.ACTION_SCROLL_FORWARD);"))
}

// ScrollBackward 对控件执行向后滑动的操作，并返回是否操作成功
func (u *UiaccNode) ScrollBackward() bool {
	WaitIfPaused()
	return uiaccS2b(u.eval("return node.performAction(AccessibilityNodeInfo.ACTION_SCROLL_BACKWARD);"))
}

// Show 执行显示操作，并返回是否操作成功
func (u *UiaccNode) Show() bool {
	WaitIfPaused()
	return uiaccS2b(u.eval("return node.performAction(AccessibilityNodeInfo.AccessibilityAction.ACTION_SHOW_ON_SCREEN.getId());"))
}

// SetSelection 对输入框控件设置选中的文字内容，并返回是否操作成功
func (u *UiaccNode) SetSelection(start, end int) bool {
	WaitIfPaused()
	return uiaccS2b(u.eval("return node.setTextSelection(" + uiaccI2s(start) + ", " + uiaccI2s(end) + ")"))
}

// SetText 设置输入框控件的文本内容，并返回是否设置成功
func (u *UiaccNode) SetText(str string) bool {
	WaitIfPaused()
	if str != "" {
		str = base64.StdEncoding.EncodeToString([]byte(str))
	}
	return uiaccS2b(u.eval("var decodedBytes = Base64.decode('" + str + "', Base64.DEFAULT);var javaString = new java.lang.String(decodedBytes, 'UTF-8');var decodedText = String(javaString);var arguments = new Bundle();arguments.putCharSequence(AccessibilityNodeInfo.ACTION_ARGUMENT_SET_TEXT_CHARSEQUENCE, decodedText);return node.performAction(AccessibilityNodeInfo.ACTION_SET_TEXT, arguments);"))
}

// GetClickable 获取控件的 clickable 属性
func (u *UiaccNode) GetClickable() bool {
	return uiaccS2b(u.eval("return node.isClickable();"))
}

// GetCheckable 获取控件的 checkable 属性
func (u *UiaccNode) GetCheckable() bool {
	return uiaccS2b(u.eval("return node.isCheckable();"))
}

// GetSelected 获取控件的 selected 属性
func (u *UiaccNode) GetSelected() bool {
	return uiaccS2b(u.eval("return node.isSelected();"))
}

// GetEnabled 获取控件的 enabled 属性
func (u *UiaccNode) GetEnabled() bool {
	return uiaccS2b(u.eval("return node.isEnabled();"))
}

// GetScrollable 获取控件的 scrollable 属性
func (u *UiaccNode) GetScrollable() bool {
	return uiaccS2b(u.eval("return node.isScrollable();"))
}

// GetEditable 获取控件的 editable 属性
func (u *UiaccNode) GetEditable() bool {
	return uiaccS2b(u.eval("return node.isEditable();"))
}

// GetMultiLine 获取控件的 multiLine 属性
func (u *UiaccNode) GetMultiLine() bool {
	return uiaccS2b(u.eval("return node.isMultiLine();"))
}

// GetChecked 获取控件的 checked 属性
func (u *UiaccNode) GetChecked() bool {
	return uiaccS2b(u.eval("return node.isChecked();"))
}

// GetVisible 获取控件的 visible 属性
func (u *UiaccNode) GetVisible() bool {
	return uiaccS2b(u.eval("return node.isVisibleToUser();"))
}

// GetPassword 获取控件的 password 属性
func (u *UiaccNode) GetPassword() bool {
	return uiaccS2b(u.eval("return node.isPassword();"))
}

// GetAccessibilityFocused 获取控件的 AccessibilityFocused 属性
func (u *UiaccNode) GetAccessibilityFocused() bool {
	return uiaccS2b(u.eval("return node.isAccessibilityFocused();"))
}

// GetChildCount 获取控件的子控件数目
func (u *UiaccNode) GetChildCount() int {
	return uiaccS2i(u.eval("return node.getChildCount();"))
}

// GetIndex 获取控件在父控件中的索引
func (u *UiaccNode) GetIndex() int {
	js := `
    var parent = node.getParent();
    if (!parent) return -1;
    
    var count = parent.getChildCount();
    for (var i = 0; i < count; i++) {
        var child = parent.getChild(i);
        if (child && child.equals(node)) {
            child.recycle();
            return i;
        }
        if (child) child.recycle();
    }
    return -1;
`
	return uiaccS2i(u.eval(js))
}

const boundsInScreen = "var rect = new Rect(); node.getBoundsInScreen(rect); return rect.left + ',' + rect.top + ',' + rect.right + ',' + rect.bottom;"
const boundsInParent = "var rect = new Rect(); node.getBoundsInParent(rect); return rect.left + ',' + rect.top + ',' + rect.right + ',' + rect.bottom;"

// GetBounds 获取控件在屏幕上的范围
func (u *UiaccNode) GetBounds() UiaccRect {
	return uiaccParseBounds(u.eval(boundsInScreen))
}

// GetBoundsInParent 获取控件在父控件中的范围
func (u *UiaccNode) GetBoundsInParent() UiaccRect {
	return uiaccParseBounds(u.eval(boundsInParent))
}

func uiaccParseBounds(value string) UiaccRect {
	arr := strings.Split(value, ",")
	if len(arr) != 4 {
		return UiaccRect{}
	}
	left, top, right, bottom := uiaccS2i(arr[0]), uiaccS2i(arr[1]), uiaccS2i(arr[2]), uiaccS2i(arr[3])
	return UiaccRect{Left: left, Top: top, Right: right, Bottom: bottom, Width: right - left,
		Height: bottom - top, CenterX: left + (right-left)/2, CenterY: top + (bottom-top)/2}
}

// GetId 获取控件的资源ID
func (u *UiaccNode) GetId() string {
	js := `
    var viewId = node.getViewIdResourceName();
    if (viewId != null) {
        var index = viewId.indexOf(":id/");
        if (index != -1) {
            return viewId.substring(index + 4);
        }
    }
    return "";
`
	return uiaccS2s(u.eval(js))
}

// GetText 获取控件的文本内容
func (u *UiaccNode) GetText() string {
	return uiaccS2s(u.eval("return node.getText();"))
}

// GetDesc 获取控件的描述内容
func (u *UiaccNode) GetDesc() string {
	return uiaccS2s(u.eval("return node.getContentDescription();"))
}

// GetPackageName 获取控件的包名
func (u *UiaccNode) GetPackageName() string {
	return uiaccS2s(u.eval("return node.getPackageName();"))
}

// GetClassName 获取控件的类名
func (u *UiaccNode) GetClassName() string {
	return uiaccS2s(u.eval("return node.getClassName();"))
}

// GetParent 获取控件的父控件
func (u *UiaccNode) GetParent() *UiaccNode {
	return u.relatedNode("node.getParent()")
}

// GetChild 获取控件的指定索引的子控件
func (u *UiaccNode) GetChild(index int) *UiaccNode {
	return u.relatedNode("node.getChild(" + uiaccI2s(index) + ")")
}

func (u *UiaccNode) relatedNode(expression string) *UiaccNode {
	if u == nil {
		return nil
	}
	value := u.eval("return rememberNode(" + expression + ", " + uiaccI2s(u.displayId) + ");")
	if value == "" {
		return nil
	}
	return uiaccParseNode(value, u.displayId, u.lease)
}

// GetChildren 获取控件的所有子控件
func (u *UiaccNode) GetChildren() []*UiaccNode {
	if u == nil {
		return nil
	}
	value := u.eval("return getChildren(node, " + uiaccI2s(u.displayId) + ");")
	if value == "" {
		return nil
	}
	return uiaccParseNodes(value, u.displayId, u.lease)
}

func (u *UiaccNode) ToString() string {
	return uiaccS2s(u.eval("return toString(node);"))
}

func uiaccParseNode(result string, displayId int, lease *uiaccSessionLease) *UiaccNode {
	handle, err := strconv.ParseUint(result, 10, 64)
	if err != nil || handle == 0 {
		return nil
	}
	return &UiaccNode{handle: handle, displayId: displayId, lease: lease}
}

func uiaccParseNodes(result string, displayId int, lease *uiaccSessionLease) []*UiaccNode {
	var handles []uint64
	if json.Unmarshal([]byte(result), &handles) != nil || len(handles) == 0 {
		return nil
	}
	nodes := make([]*UiaccNode, 0, len(handles))
	for _, handle := range handles {
		if handle != 0 {
			nodes = append(nodes, &UiaccNode{handle: handle, displayId: displayId, lease: lease})
		}
	}
	return nodes
}

func uiaccB2s(b bool) string {
	if b {
		return "true"
	} else {
		return "false"
	}
}

func uiaccS2b(s string) bool {
	return s == "true"
}

func uiaccI2s(i int) string {
	return strconv.Itoa(i)
}

func uiaccS2i(s string) int {
	i, _ := strconv.Atoi(strings.TrimSpace(s))
	return i
}

func uiaccS2s(s string) string {
	if s == "null" {
		s = ""
	}
	return s
}

func uiaccRandom(min, max int) int {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return r.Intn(max-min+1) + min
}

func uiaccSleep(i int) {
	time.Sleep(time.Duration(i) * time.Millisecond)
}

// GetSiblings 在同一次节点操作中返回同父级的其他节点。
func (u *UiaccNode) GetSiblings() []*UiaccNode {
	if u == nil {
		return nil
	}
	value := u.eval(`var p = node.getParent(); if (!p) return "[]"; var ids = []; try { for (var i=0; i<p.getChildCount(); i++) { var child=p.getChild(i); if (child && !child.equals(node)) ids.push(Number(rememberNode(child, ` + uiaccI2s(u.displayId) + `))); } } finally { p.recycle(); } return JSON.stringify(ids);`)
	return uiaccParseNodes(value, u.displayId, u.lease)
}
