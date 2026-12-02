package uiacc

import (
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"math/rand"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Dasongzi1366/AutoGo/core"

	"github.com/Dasongzi1366/AutoGo/rhino"
)

type Uiacc struct {
	selector  string
	displayId int
	lease     *sessionLease
}

// sessionLease is shared by the root selector, its derived selectors and nodes.
type sessionLease struct{ released bool }

type UiObject struct {
	handle    uint64
	displayId int
	lease     *sessionLease
}

type Rect struct {
	Left    int
	Right   int
	Top     int
	Bottom  int
	CenterX int
	CenterY int
	Width   int
	Height  int
}

//go:embed uiacc.js
var _uiacc_js string

var mutex sync.Mutex
var state bool      // 是否已初始化无障碍连接
var activeCount int // 当前存活的 Uiacc 实例数量

// New 创建一个新的 Accessibility 对象
// displayId: <=0 表示默认显示器，>0 表示指定的虚拟屏幕ID (Android 11+ 支持虚拟屏)
func New(displayId int) *Uiacc {
	if core.SdkInt < 30 && displayId > 0 {
		return nil
	}
	mutex.Lock()
	if !state {
		core.Shell("pkill -f assistdir")
		rhino.Eval("_node", _uiacc_js)
		rhino.Eval("_node", "initConnection()")
		/*if os.Getenv("APPPID") != "" && apkctl.Eval("uiacc", "try{run}catch(e){}") != "true" {
			apkctl.Eval("uiacc", _autoRefresh_js)
		}*/
		state = true
	}
	if displayId < 0 {
		displayId = 0
	}
	node := &Uiacc{displayId: displayId, lease: &sessionLease{}}
	activeCount++
	mutex.Unlock()
	node.PackageNameContains(".").WaitFor(500)
	return node
}

func (a *Uiacc) withSelector(part string) *Uiacc {
	next := *a
	next.selector += part + "&&"
	return &next
}

// Text 设置选择器的 text 属性
func (a *Uiacc) Text(value string) *Uiacc {
	// 保持 displayId 透传，否则在虚拟屏幕上会退回默认 display 0
	return a.withSelector("text@@" + value)
}

// TextContains 设置选择器的 textContains 属性，用于匹配包含指定文本的控件
func (a *Uiacc) TextContains(value string) *Uiacc {
	return a.withSelector("textContains@@" + value)
}

// TextStartsWith 设置选择器的 textStartsWith 属性，用于匹配以指定文本开头的控件
func (a *Uiacc) TextStartsWith(value string) *Uiacc {
	return a.withSelector("textStartsWith@@" + value)
}

// TextEndsWith 设置选择器的 textEndsWith 属性，用于匹配以指定文本结尾的控件
func (a *Uiacc) TextEndsWith(value string) *Uiacc {
	return a.withSelector("textEndsWith@@" + value)
}

// TextMatches 设置选择器的 textMatches 属性，用于匹配符合指定正则表达式的控件
func (a *Uiacc) TextMatches(value string) *Uiacc {
	return a.withSelector("textMatches@@" + value)
}

// Desc 设置选择器的 desc 属性，用于匹配描述等于指定文本的控件
func (a *Uiacc) Desc(value string) *Uiacc {
	return a.withSelector("desc@@" + value)
}

// DescContains 设置选择器的 descContains 属性，用于匹配描述包含指定文本的控件
func (a *Uiacc) DescContains(value string) *Uiacc {
	return a.withSelector("descContains@@" + value)
}

// DescStartsWith 设置选择器的 descStartsWith 属性，用于匹配描述以指定文本开头的控件
func (a *Uiacc) DescStartsWith(value string) *Uiacc {
	return a.withSelector("descStartsWith@@" + value)
}

// DescEndsWith 设置选择器的 descEndsWith 属性，用于匹配描述以指定文本结尾的控件
func (a *Uiacc) DescEndsWith(value string) *Uiacc {
	return a.withSelector("descEndsWith@@" + value)
}

// DescMatches 设置选择器的 descMatches 属性，用于匹配描述符合指定正则表达式的控件
func (a *Uiacc) DescMatches(value string) *Uiacc {
	return a.withSelector("descMatches@@" + value)
}

// Id 设置选择器的 id 属性，用于匹配ID等于指定值的控件
func (a *Uiacc) Id(value string) *Uiacc {
	return a.withSelector("id@@" + value)
}

// IdContains 设置选择器的 idContains 属性，用于匹配ID包含指定值的控件
func (a *Uiacc) IdContains(value string) *Uiacc {
	return a.withSelector("idContains@@" + value)
}

// IdStartsWith 设置选择器的 idStartsWith 属性，用于匹配ID以指定值开头的控件
func (a *Uiacc) IdStartsWith(value string) *Uiacc {
	return a.withSelector("idStartsWith@@" + value)
}

// IdEndsWith 设置选择器的 idEndsWith 属性，用于匹配ID以指定值结尾的控件
func (a *Uiacc) IdEndsWith(value string) *Uiacc {
	return a.withSelector("idEndsWith@@" + value)
}

// IdMatches 设置选择器的 idMatches 属性，用于匹配ID符合指定正则表达式的控件
func (a *Uiacc) IdMatches(value string) *Uiacc {
	return a.withSelector("idMatches@@" + value)
}

// ClassName 设置选择器的 className 属性，用于匹配类名等于指定值的控件
func (a *Uiacc) ClassName(value string) *Uiacc {
	return a.withSelector("className@@" + value)
}

// ClassNameContains 设置选择器的 classNameContains 属性，用于匹配类名包含指定值的控件
func (a *Uiacc) ClassNameContains(value string) *Uiacc {
	return a.withSelector("classNameContains@@" + value)
}

// ClassNameStartsWith 设置选择器的 classNameStartsWith 属性，用于匹配类名以指定值开头的控件
func (a *Uiacc) ClassNameStartsWith(value string) *Uiacc {
	return a.withSelector("classNameStartsWith@@" + value)
}

// ClassNameEndsWith 设置选择器的 classNameEndsWith 属性，用于匹配类名以指定值结尾的控件
func (a *Uiacc) ClassNameEndsWith(value string) *Uiacc {
	return a.withSelector("classNameEndsWith@@" + value)
}

// ClassNameMatches 设置选择器的 classNameMatches 属性，用于匹配类名符合指定正则表达式的控件
func (a *Uiacc) ClassNameMatches(value string) *Uiacc {
	return a.withSelector("classNameMatches@@" + value)
}

// PackageName 设置选择器的 packageName 属性，用于匹配包名等于指定值的控件
func (a *Uiacc) PackageName(value string) *Uiacc {
	return a.withSelector("packageName@@" + value)
}

// PackageNameContains 设置选择器的 packageNameContains 属性，用于匹配包名包含指定值的控件
func (a *Uiacc) PackageNameContains(value string) *Uiacc {
	return a.withSelector("packageNameContains@@" + value)
}

// PackageNameStartsWith 设置选择器的 packageNameStartsWith 属性，用于匹配包名以指定值开头的控件
func (a *Uiacc) PackageNameStartsWith(value string) *Uiacc {
	return a.withSelector("packageNameStartsWith@@" + value)
}

// PackageNameEndsWith 设置选择器的 packageNameEndsWith 属性，用于匹配包名以指定值结尾的控件
func (a *Uiacc) PackageNameEndsWith(value string) *Uiacc {
	return a.withSelector("packageNameEndsWith@@" + value)
}

// PackageNameMatches 设置选择器的 packageNameMatches 属性，用于匹配包名符合指定正则表达式的控件
func (a *Uiacc) PackageNameMatches(value string) *Uiacc {
	return a.withSelector("packageNameMatches@@" + value)
}

// Bounds 设置选择器的 bounds 属性，用于匹配控件在屏幕上的范围
func (a *Uiacc) Bounds(left, top, right, bottom int) *Uiacc {
	return a.withSelector("bounds@@" + i2s(left) + "," + i2s(top) + "," + i2s(right) + "," + i2s(bottom))
}

// BoundsInside 设置选择器的 boundsInside 属性，用于匹配控件在屏幕内的范围
func (a *Uiacc) BoundsInside(left, top, right, bottom int) *Uiacc {
	return a.withSelector("boundsInside@@" + i2s(left) + "," + i2s(top) + "," + i2s(right) + "," + i2s(bottom))
}

// BoundsContains 设置选择器的 boundsContains 属性，用于匹配控件包含在指定范围内
func (a *Uiacc) BoundsContains(left, top, right, bottom int) *Uiacc {
	return a.withSelector("boundsContains@@" + i2s(left) + "," + i2s(top) + "," + i2s(right) + "," + i2s(bottom))
}

// DrawingOrder 设置选择器的 drawingOrder 属性，用于匹配控件在父控件中的绘制顺序
func (a *Uiacc) DrawingOrder(value int) *Uiacc {
	return a.withSelector("drawingOrder@@" + i2s(value))
}

// Clickable 设置选择器的 clickable 属性，用于匹配控件是否可点击
func (a *Uiacc) Clickable(value bool) *Uiacc {
	return a.withSelector("clickAble@@" + b2s(value))
}

// LongClickable 设置选择器的 longClickable 属性，用于匹配控件是否可长按
func (a *Uiacc) LongClickable(value bool) *Uiacc {
	return a.withSelector("longClickAble@@" + b2s(value))
}

// Checkable 设置选择器的 checkable 属性，用于匹配控件是否可选中
func (a *Uiacc) Checkable(value bool) *Uiacc {
	return a.withSelector("checkAble@@" + b2s(value))
}

// Selected 设置选择器的 selected 属性，用于匹配控件是否被选中
func (a *Uiacc) Selected(value bool) *Uiacc {
	return a.withSelector("selected@@" + b2s(value))
}

// Enabled 设置选择器的 enabled 属性，用于匹配控件是否启用
func (a *Uiacc) Enabled(value bool) *Uiacc {
	return a.withSelector("enabled@@" + b2s(value))
}

// Scrollable 设置选择器的 scrollable 属性，用于匹配控件是否可滚动
func (a *Uiacc) Scrollable(value bool) *Uiacc {
	return a.withSelector("scrollAble@@" + b2s(value))
}

// Editable 设置选择器的 editable 属性，用于匹配控件是否可编辑
func (a *Uiacc) Editable(value bool) *Uiacc {
	return a.withSelector("editable@@" + b2s(value))
}

// MultiLine 设置选择器的 multiLine 属性，用于匹配控件是否多行
func (a *Uiacc) MultiLine(value bool) *Uiacc {
	return a.withSelector("multiLine@@" + b2s(value))
}

// Checked 设置选择器的 checked 属性，用于匹配控件是否被勾选
func (a *Uiacc) Checked(value bool) *Uiacc {
	return a.withSelector("checked@@" + b2s(value))
}

// Focusable 设置选择器的 focusable 属性，用于匹配控件是否可聚焦
func (a *Uiacc) Focusable(value bool) *Uiacc {
	return a.withSelector("focusable@@" + b2s(value))
}

// Dismissable 设置选择器的 dismissable 属性，用于匹配控件是否可解散
func (a *Uiacc) Dismissable(value bool) *Uiacc {
	return a.withSelector("dismissable@@" + b2s(value))
}

// Focused 设置选择器的 UiaccFocused 属性，用于匹配控件是否是辅助功能焦点
func (a *Uiacc) Focused(value bool) *Uiacc {
	return a.withSelector("focused@@" + b2s(value))
}

// ContextClickable 设置选择器的 contextClickable 属性，用于匹配控件是否是上下文点击
func (a *Uiacc) ContextClickable(value bool) *Uiacc {
	return a.withSelector("contextClickable@@" + b2s(value))
}

// Index 设置选择器的 index 属性，用于匹配控件在父控件中的索引
func (a *Uiacc) Index(value int) *Uiacc {
	return a.withSelector("indexInParent@@" + i2s(value))
}

// Visible 设置选择器的 visible 属性，用于匹配控件是否可见
func (a *Uiacc) Visible(value bool) *Uiacc {
	return a.withSelector("visible@@" + b2s(value))
}

// Password 设置选择器的 password 属性，用于匹配控件是否为密码字段
func (a *Uiacc) Password(value bool) *Uiacc {
	return a.withSelector("password@@" + b2s(value))
}

// Click 点击屏幕上的文本
func (a *Uiacc) Click(text string) bool {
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
func (a *Uiacc) WaitFor(timeout int) *UiObject {
	startTime := time.Now()
	for {
		mutex.Lock()
		if !a.sessionOpen() {
			mutex.Unlock()
			return nil
		}
		obj := a.findOnceLocked()
		mutex.Unlock()
		if obj != nil {
			return obj
		}
		if timeout > 0 && time.Since(startTime).Milliseconds() >= int64(timeout) {
			break
		}
		sleep(100)
	}
	return nil
}

// FindOnce 查找单个控件并返回 UiObject 对象
func (a *Uiacc) FindOnce() *UiObject {
	mutex.Lock()
	defer mutex.Unlock()
	if !a.sessionOpen() {
		return nil
	}
	return a.findOnceLocked()
}

func (a *Uiacc) findOnceLocked() *UiObject {
	display := i2s(a.displayId)
	result := rhino.Eval("_node", "rememberNode(findOnce("+display+", "+strconv.Quote(a.selector)+"), "+display+")")
	return parseNode(result, a.displayId, a.lease)
}

// Find 查找所有符合条件的控件并返回 UiObject 对象数组
func (a *Uiacc) Find() []*UiObject {
	mutex.Lock()
	defer mutex.Unlock()
	if !a.sessionOpen() {
		return nil
	}
	result := rhino.Eval("_node", "find("+i2s(a.displayId)+", "+strconv.Quote(a.selector)+")")
	return parseNodes(result, a.displayId, a.lease)
}

// Only call while holding mutex.
func (a *Uiacc) sessionOpen() bool {
	return a != nil && a.lease != nil && !a.lease.released
}

// Release 释放连接引用，并使该实例及派生的选择器和节点失效。
// 同一个实例重复释放没有副作用；最后一个实例释放时关闭无障碍连接。
func (a *Uiacc) Release() {
	mutex.Lock()
	defer mutex.Unlock()
	if !a.sessionOpen() {
		return
	}
	a.lease.released = true
	activeCount--
	if activeCount == 0 && state {
		rhino.Eval("_node", "close()")
		state = false
	}
}

// IsValid 判断节点句柄是否仍可用。缓存被覆盖或所属实例已释放时返回 false。
// 句柄仍有效并不保证对应控件仍然显示在页面上。
func (u *UiObject) IsValid() bool {
	return s2b(u.eval("return true;"))
}

func (u *UiObject) eval(body string) string {
	mutex.Lock()
	defer mutex.Unlock()
	return u.evalLocked(body)
}

func (u *UiObject) evalLocked(body string) string {
	if u == nil || u.handle == 0 || u.lease == nil || u.lease.released {
		return ""
	}
	return rhino.Eval("_node", "withNode("+strconv.FormatUint(u.handle, 10)+", "+i2s(u.displayId)+", function(node) {"+body+"})")
}

// Click 点击该控件，并返回是否点击成功
func (u *UiObject) Click() bool {
	return s2b(u.eval("return node.performAction(AccessibilityNodeInfo.ACTION_CLICK);"))
}

// ClickCenter 使用坐标点击该控件的中点，相当于click(uiObj.bounds().centerX(), uiObject.bounds().centerY())
func (u *UiObject) ClickCenter() bool {
	mutex.Lock()
	defer mutex.Unlock()
	bounds := parseBounds(u.evalLocked(boundsInScreen))
	if bounds.CenterX > 0 && bounds.CenterY > 0 {
		core.MotionTouchDown(bounds.CenterX, bounds.CenterY, 0, u.displayId)
		sleep(random(10, 20))
		core.MotionTouchUp(bounds.CenterX, bounds.CenterY, 0, u.displayId)
		return true
	}
	return false
}

// ClickLongClick 长按该控件，并返回是否点击成功
func (u *UiObject) ClickLongClick() bool {
	return s2b(u.eval("return node.performAction(AccessibilityNodeInfo.ACTION_LONG_CLICK);"))
}

// Copy 对输入框文本的选中内容进行复制，并返回是否操作成功
func (u *UiObject) Copy() bool {
	return s2b(u.eval("return node.performAction(AccessibilityNodeInfo.ACTION_COPY);"))
}

// Cut 对输入框文本的选中内容进行剪切，并返回是否操作成功
func (u *UiObject) Cut() bool {
	return s2b(u.eval("return node.performAction(AccessibilityNodeInfo.ACTION_CUT);"))
}

// Paste 对输入框控件进行粘贴操作，把剪贴板内容粘贴到输入框中，并返回是否操作成功
func (u *UiObject) Paste() bool {
	return s2b(u.eval("return node.performAction(AccessibilityNodeInfo.ACTION_PASTE);"))
}

// ScrollForward 对控件执行向前滑动的操作，并返回是否操作成功
func (u *UiObject) ScrollForward() bool {
	return s2b(u.eval("return node.performAction(AccessibilityNodeInfo.ACTION_SCROLL_FORWARD);"))
}

// ScrollBackward 对控件执行向后滑动的操作，并返回是否操作成功
func (u *UiObject) ScrollBackward() bool {
	return s2b(u.eval("return node.performAction(AccessibilityNodeInfo.ACTION_SCROLL_BACKWARD);"))
}

// Collapse 对控件执行折叠操作，并返回是否操作成功
func (u *UiObject) Collapse() bool {
	return s2b(u.eval("return node.performAction(AccessibilityNodeInfo.AccessibilityAction.ACTION_COLLAPSE.getId());"))
}

// Expand 对控件执行展开操作，并返回是否操作成功
func (u *UiObject) Expand() bool {
	return s2b(u.eval("return node.performAction(AccessibilityNodeInfo.AccessibilityAction.ACTION_EXPAND.getId());"))
}

// Show 执行显示操作，并返回是否操作成功
func (u *UiObject) Show() bool {
	return s2b(u.eval("return node.performAction(AccessibilityNodeInfo.AccessibilityAction.ACTION_SHOW_ON_SCREEN.getId());"))
}

// Select 对控件执行"选中"操作，并返回是否操作成功
func (u *UiObject) Select() bool {
	return s2b(u.eval("return node.performAction(AccessibilityNodeInfo.ACTION_SELECT);"))
}

// ClearSelect 清除控件的选中状态，并返回是否操作成功
func (u *UiObject) ClearSelect() bool {
	return s2b(u.eval("return node.performAction(AccessibilityNodeInfo.ACTION_CLEAR_SELECTION);"))
}

// SetSelection 对输入框控件设置选中的文字内容，并返回是否操作成功
func (u *UiObject) SetSelection(start, end int) bool {
	return s2b(u.eval("return node.setTextSelection(" + i2s(start) + ", " + i2s(end) + ")"))
}

// SetVisibleToUser 设置控件是否可见
func (u *UiObject) SetVisibleToUser(isVisible bool) bool {
	return s2b(u.eval("return node.setVisibleToUser(" + b2s(isVisible) + ")"))
}

// SetText 设置输入框控件的文本内容，并返回是否设置成功
func (u *UiObject) SetText(str string) bool {
	if str != "" {
		str = base64.StdEncoding.EncodeToString([]byte(str))
	}
	return s2b(u.eval("var decodedBytes = Base64.decode('" + str + "', Base64.DEFAULT);var javaString = new java.lang.String(decodedBytes, 'UTF-8');var decodedText = String(javaString);var arguments = new Bundle();arguments.putCharSequence(AccessibilityNodeInfo.ACTION_ARGUMENT_SET_TEXT_CHARSEQUENCE, decodedText);return node.performAction(AccessibilityNodeInfo.ACTION_SET_TEXT, arguments);"))
}

// GetClickable 获取控件的 clickable 属性
func (u *UiObject) GetClickable() bool {
	return s2b(u.eval("return node.isClickable();"))
}

// GetLongClickable 获取控件的 longClickable 属性
func (u *UiObject) GetLongClickable() bool {
	return s2b(u.eval("return node.isLongClickable();"))
}

// GetCheckable 获取控件的 checkable 属性
func (u *UiObject) GetCheckable() bool {
	return s2b(u.eval("return node.isCheckable();"))
}

// GetSelected 获取控件的 selected 属性
func (u *UiObject) GetSelected() bool {
	return s2b(u.eval("return node.isSelected();"))
}

// GetEnabled 获取控件的 enabled 属性
func (u *UiObject) GetEnabled() bool {
	return s2b(u.eval("return node.isEnabled();"))
}

// GetScrollable 获取控件的 scrollable 属性
func (u *UiObject) GetScrollable() bool {
	return s2b(u.eval("return node.isScrollable();"))
}

// GetEditable 获取控件的 editable 属性
func (u *UiObject) GetEditable() bool {
	return s2b(u.eval("return node.isEditable();"))
}

// GetMultiLine 获取控件的 multiLine 属性
func (u *UiObject) GetMultiLine() bool {
	return s2b(u.eval("return node.isMultiLine();"))
}

// GetChecked 获取控件的 checked 属性
func (u *UiObject) GetChecked() bool {
	return s2b(u.eval("return node.isChecked();"))
}

// GetFocused 获取控件的 focused 属性
func (u *UiObject) GetFocused() bool {
	return s2b(u.eval("return node.isFocused();"))
}

// GetFocusable 获取控件的 focusable 属性
func (u *UiObject) GetFocusable() bool {
	return s2b(u.eval("return node.isFocusable();"))
}

// GetDismissable 获取控件的 dismissable 属性
func (u *UiObject) GetDismissable() bool {
	return s2b(u.eval("return node.isDismissable();"))
}

// GetContextClickable 获取控件的 contextClickable 属性
func (u *UiObject) GetContextClickable() bool {
	return s2b(u.eval("return node.isContextClickable();"))
}

// GetVisible 获取控件的 visible 属性
func (u *UiObject) GetVisible() bool {
	return s2b(u.eval("return node.isVisibleToUser();"))
}

// GetPassword 获取控件的 password 属性
func (u *UiObject) GetPassword() bool {
	return s2b(u.eval("return node.isPassword();"))
}

// GetAccessibilityFocused 获取控件的 AccessibilityFocused 属性
func (u *UiObject) GetAccessibilityFocused() bool {
	return s2b(u.eval("return node.isAccessibilityFocused();"))
}

// GetChildCount 获取控件的子控件数目
func (u *UiObject) GetChildCount() int {
	return s2i(u.eval("return node.getChildCount();"))
}

// GetDrawingOrder 获取控件在父控件中的绘制次序
func (u *UiObject) GetDrawingOrder() int {
	return s2i(u.eval("return node.getDrawingOrder();"))
}

// GetIndex 获取控件在父控件中的索引
func (u *UiObject) GetIndex() int {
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
	return s2i(u.eval(js))
}

const boundsInScreen = "var rect = new Rect(); node.getBoundsInScreen(rect); return rect.left + ',' + rect.top + ',' + rect.right + ',' + rect.bottom;"
const boundsInParent = "var rect = new Rect(); node.getBoundsInParent(rect); return rect.left + ',' + rect.top + ',' + rect.right + ',' + rect.bottom;"

// GetBounds 获取控件在屏幕上的范围
func (u *UiObject) GetBounds() Rect {
	return parseBounds(u.eval(boundsInScreen))
}

// GetBoundsInParent 获取控件在父控件中的范围
func (u *UiObject) GetBoundsInParent() Rect {
	return parseBounds(u.eval(boundsInParent))
}

func parseBounds(value string) Rect {
	arr := strings.Split(value, ",")
	if len(arr) != 4 {
		return Rect{}
	}
	left, top, right, bottom := s2i(arr[0]), s2i(arr[1]), s2i(arr[2]), s2i(arr[3])
	return Rect{Left: left, Top: top, Right: right, Bottom: bottom, Width: right - left,
		Height: bottom - top, CenterX: left + (right-left)/2, CenterY: top + (bottom-top)/2}
}

// GetId 获取控件的资源ID
func (u *UiObject) GetId() string {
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
	return s2s(u.eval(js))
}

// GetText 获取控件的文本内容
func (u *UiObject) GetText() string {
	return s2s(u.eval("return node.getText();"))
}

// GetDesc 获取控件的描述内容
func (u *UiObject) GetDesc() string {
	return s2s(u.eval("return node.getContentDescription();"))
}

// GetPackageName 获取控件的包名
func (u *UiObject) GetPackageName() string {
	return s2s(u.eval("return node.getPackageName();"))
}

// GetClassName 获取控件的类名
func (u *UiObject) GetClassName() string {
	return s2s(u.eval("return node.getClassName();"))
}

// GetParent 获取控件的父控件
func (u *UiObject) GetParent() *UiObject {
	return u.relatedNode("node.getParent()")
}

// GetChild 获取控件的指定索引的子控件
func (u *UiObject) GetChild(index int) *UiObject {
	return u.relatedNode("node.getChild(" + i2s(index) + ")")
}

func (u *UiObject) relatedNode(expression string) *UiObject {
	if u == nil {
		return nil
	}
	value := u.eval("return rememberNode(" + expression + ", " + i2s(u.displayId) + ");")
	if value == "" {
		return nil
	}
	return parseNode(value, u.displayId, u.lease)
}

// GetChildren 获取控件的所有子控件
func (u *UiObject) GetChildren() []*UiObject {
	if u == nil {
		return nil
	}
	value := u.eval("return getChildren(node, " + i2s(u.displayId) + ");")
	if value == "" {
		return nil
	}
	return parseNodes(value, u.displayId, u.lease)
}

func (u *UiObject) ToString() string {
	return s2s(u.eval("return toString(node);"))
}

func parseNode(result string, displayId int, lease *sessionLease) *UiObject {
	handle, err := strconv.ParseUint(result, 10, 64)
	if err != nil || handle == 0 {
		return nil
	}
	return &UiObject{handle: handle, displayId: displayId, lease: lease}
}

func parseNodes(result string, displayId int, lease *sessionLease) []*UiObject {
	var handles []uint64
	if json.Unmarshal([]byte(result), &handles) != nil || len(handles) == 0 {
		return nil
	}
	nodes := make([]*UiObject, 0, len(handles))
	for _, handle := range handles {
		if handle != 0 {
			nodes = append(nodes, &UiObject{handle: handle, displayId: displayId, lease: lease})
		}
	}
	return nodes
}

func b2s(b bool) string {
	if b {
		return "true"
	} else {
		return "false"
	}
}

func s2b(s string) bool {
	return s == "true"
}

func i2s(i int) string {
	return strconv.Itoa(i)
}

func s2i(s string) int {
	i, _ := strconv.Atoi(strings.TrimSpace(s))
	return i
}

func s2s(s string) string {
	if s == "null" {
		s = ""
	}
	return s
}

func random(min, max int) int {
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	return r.Intn(max-min+1) + min
}

func sleep(i int) {
	time.Sleep(time.Duration(i) * time.Millisecond)
}
