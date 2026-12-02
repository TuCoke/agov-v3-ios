importClass(android.os.HandlerThread);
importClass(android.os.SystemClock);
importClass(android.app.UiAutomation);
importClass(android.app.UiAutomationConnection);
importClass(android.accessibilityservice.AccessibilityServiceInfo);
importClass(android.view.accessibility.AccessibilityEvent);
importClass(android.view.accessibility.AccessibilityNodeInfo);
importClass(android.graphics.Rect);
importClass(android.os.Build);
importClass(java.util.HashMap);
importClass(java.util.ArrayList);
importClass(java.util.regex.Pattern);
importClass(android.os.Bundle);
importClass(android.util.Base64);
importClass(java.util.concurrent.locks.ReentrantLock);

var HANDLER_THREAD_NAME = "AutoGo-UiDumpHandlerThread-" + SystemClock.uptimeMillis();
var mHandlerThread = new HandlerThread(HANDLER_THREAD_NAME);
var mUiAutomation = null;
var selectorMap = new HashMap();
var mInternalListener = null;
var lock = new ReentrantLock();
var displayCaches = {};  // 按 displayId 分开的节点缓存
var nodeCache = new Array(2000);
var nextNodeHandle = 0;

// The handle identifies one generation of a slot, never just its index.
function rememberNode(node, displayId) {
    if (node == null || mUiAutomation == null) {
        return "0";
    }
    var handle = ++nextNodeHandle;
    nodeCache[(handle - 1) % nodeCache.length] = {
        handle: handle, displayId: displayId, node: node
    };
    return String(handle);
}

function withNode(handle, displayId, action) {
    if (mUiAutomation == null || handle <= 0) {
        return "";
    }
    var entry = nodeCache[(handle - 1) % nodeCache.length];
    if (entry == null || entry.handle !== handle || entry.displayId !== displayId) {
        return "";
    }
    return action(entry.node);
}

// 初始化连接方法 (只执行一次)
function initConnection() {
    // 检查是否需要初始化
    if (mUiAutomation != null) {
        return;  // 已经初始化过了
    }

    var needNewThread = false;

    if (mHandlerThread == null) {
        needNewThread = true;
    } else if (!mHandlerThread.isAlive()) {
        needNewThread = true;
    }

    // 如果需要新线程，创建并启动
    if (needNewThread) {
        var newThreadName = "AutoGo-UiDumpHandlerThread-" + SystemClock.uptimeMillis();
        mHandlerThread = new HandlerThread(newThreadName);

        mHandlerThread.start();
        mHandlerThread.getLooper();
        mUiAutomation = new UiAutomation(mHandlerThread.getLooper(), new UiAutomationConnection());

        try {
            mUiAutomation.connect();
        } catch (e) {
            throw new Error("设备中有其他无障碍服务正在运行导致出现冲突");
        }
    }

    // 确保其他组件正确初始化
    if (selectorMap == null) {
        selectorMap = new HashMap();
    } else {
        selectorMap.clear();
    }

    // 配置UiAutomation服务信息
    if (mUiAutomation != null) {
        var info = mUiAutomation.getServiceInfo();
        info.eventTypes = AccessibilityEvent.TYPES_ALL_MASK;
        info.feedbackType = AccessibilityServiceInfo.FEEDBACK_ALL_MASK;
        info.notificationTimeout = 100;
        info.flags = 122;
        info.packageNames = null;
        mUiAutomation.setServiceInfo(info);

        // 设置事件监听器
        setupEventListener();
    }
}

// 设置事件监听器
function setupEventListener() {
    mInternalListener = new UiAutomation.OnAccessibilityEventListener({
        onAccessibilityEvent: function (event) {
            var eventType = event.getEventType();
            var shouldInvalidate =
                eventType == AccessibilityEvent.TYPE_WINDOW_CONTENT_CHANGED ||
                eventType == AccessibilityEvent.TYPE_WINDOW_STATE_CHANGED ||
                eventType == AccessibilityEvent.TYPE_VIEW_SCROLLED ||
                (Build.VERSION.SDK_INT >= 21 && eventType == AccessibilityEvent.TYPE_WINDOWS_CHANGED);

            if (shouldInvalidate) {
                synchronized(lock, function () {
                    // Android 11+ 可以获取 displayId
                    var changedDisplayId = -1;
                    if (Build.VERSION.SDK_INT >= 30) {
                        try {
                            changedDisplayId = event.getDisplayId();
                        } catch (e) {
                            // 忽略
                        }
                    }
                    // 清空对应 display 的缓存，或者如果无法确定则清空所有
                    if (changedDisplayId > 0 && displayCaches[changedDisplayId]) {
                        clearCacheIfPossible(displayCaches[changedDisplayId]);
                    } else {
                        clearAllDisplayCaches();
                    }
                });
            }
        }
    });

    mUiAutomation.setOnAccessibilityEventListener(mInternalListener);
}

// 使用Java ReentrantLock 实现真正的线程同步
function synchronized(lockObj, func) {
    lockObj.lock();
    try {
        return func();
    } finally {
        lockObj.unlock();
    }
}

function clearCacheIfPossible(cache) {
    if (cache == null) {
        return;
    }

    try {
        if (cache.clear != null) {
            cache.clear();
        }
    } catch (e) {
        // 缓存可能已经被释放或替换，忽略这次失效清理
    }
}

function clearAllDisplayCaches() {
    var caches = displayCaches;
    if (caches == null) {
        return;
    }

    for (var key in caches) {
        clearCacheIfPossible(caches[key]);
    }
}

// 查找单个匹配节点
// displayId: 目标显示器ID，<=0表示默认显示器，>0表示虚拟屏
function findOnce(displayId, selectorStr) {
    // 检查是否已经关闭
    if (mUiAutomation == null) {
        return null;
    }

    if (selectorStr) {
        selector(selectorStr);
    }

    var node = null;

    synchronized(lock, function () {
        // 获取对应 display 的缓存
        var cache = getDisplayCache(displayId);

        // 如果缓存为空，才进行遍历（懒加载）
        if (cache.size() == 0) {
            updateAllWindowsCache(displayId);
        }

        try {
            for (var i = 0; i < cache.size(); i++) {
                var currentNode = cache.get(i);
                if (hasNode(currentNode)) {
                    node = currentNode;
                    break;
                }
            }
        } catch (e) {
            // 静默处理错误
        }
    });

    // 清理选择器状态
    selectorMap.clear();
    return node;
}

// 查找所有匹配节点
// displayId: 目标显示器ID，<=0表示默认显示器，>0表示虚拟屏
function find(displayId, selectorStr) {
    if (mUiAutomation == null) {
        return "[]";
    }

    if (selectorStr) {
        selector(selectorStr);
    }

    var handles = [];
    synchronized(lock, function () {
        var cache = getDisplayCache(displayId);
        if (cache.size() == 0) {
            updateAllWindowsCache(displayId);
        }

        try {
            for (var i = 0; i < cache.size() && handles.length < nodeCache.length; i++) {
                var node = cache.get(i);
                if (hasNode(node)) {
                    handles.push(Number(rememberNode(node, displayId)));
                }
            }
        } catch (e) {
            // 保留已获取的节点。
        }
    });

    selectorMap.clear();
    return JSON.stringify(handles);
}

// 获取指定控件的所有子控件，继承父节点的 displayId。
function getChildren(parentNode, displayId) {
    var handles = [];
    try {
        var childCount = parentNode.getChildCount();
        for (var i = 0; i < childCount && handles.length < nodeCache.length; i++) {
            var childNode = parentNode.getChild(i);
            if (childNode != null) {
                handles.push(Number(rememberNode(childNode, displayId)));
            }
        }
    } catch (e) {
        // 保留已获取的节点。
    }
    return JSON.stringify(handles);
}

// 获取或创建指定 displayId 的缓存
function getDisplayCache(displayId) {
    if (!displayCaches[displayId]) {
        displayCaches[displayId] = new ArrayList();
    }
    return displayCaches[displayId];
}

// 更新指定显示器的窗口节点缓存
// displayId: 0 表示主屏，非 0 表示虚拟屏（由 Go 侧保证版本合法性）
function updateAllWindowsCache(displayId) {
    // 获取对应 display 的缓存并清理
    var cache = getDisplayCache(displayId);
    cache.clear();

    try {
        // displayId == 0：主屏，使用传统 getWindows()
        if (displayId == 0) {
            var windows = mUiAutomation.getWindows();
            // 遍历所有窗口，包括悬浮窗
            for (var i = 0; i < windows.size(); i++) {
                var windowInfo = windows.get(i);
                if (windowInfo != null) {
                    var windowRoot = windowInfo.getRoot();
                    if (windowRoot != null) {
                        traverseNodeToCache(windowRoot, cache);
                    }
                }
            }
        } else {
            // displayId != 0：虚拟屏，由 Go 侧保证仅在支持的 Android 版本调用
            var windowsOnAllDisplays = mUiAutomation.getWindowsOnAllDisplays();
            var windows = windowsOnAllDisplays.get(displayId);

            if (windows != null) {
                for (var i = 0; i < windows.size(); i++) {
                    var windowInfo = windows.get(i);
                    if (windowInfo != null) {
                        var windowRoot = windowInfo.getRoot();
                        if (windowRoot != null) {
                            traverseNodeToCache(windowRoot, cache);
                        }
                    }
                }
            }
        }
    } catch (e) {
        // 静默处理错误
    }
}

// 遍历节点到指定缓存
function traverseNodeToCache(nodeInfo, cache) {
    if (nodeInfo == null) {
        return;
    }
    cache.add(nodeInfo);
    var size = nodeInfo.getChildCount();
    for (var i = 0; i < size; i++) {
        traverseNodeToCache(nodeInfo.getChild(i), cache);
    }
}

// 关闭连接并释放所有资源
function close() {
    synchronized(lock, function () {
        try {
            // 1. 移除事件监听器
            if (mUiAutomation != null && mInternalListener != null) {
                mUiAutomation.setOnAccessibilityEventListener(null);
            }

            // 2. 断开UiAutomation连接
            if (mUiAutomation != null) {
                mUiAutomation.disconnect();
            }

            // 3. 清理所有 display 的节点缓存
            clearAllDisplayCaches();
            displayCaches = {};

            // 4. 清理节点缓存数组
            if (nodeCache != null) {
                for (var i = 0; i < nodeCache.length; i++) {
                    nodeCache[i] = null;
                }
            }

            // 5. 清理选择器映射
            if (selectorMap != null) {
                selectorMap.clear();
            }

            // 6. 停止HandlerThread
            if (mHandlerThread != null && mHandlerThread.isAlive()) {
                mHandlerThread.quitSafely();
            }

            // 7. 重置状态标记和对象引用
            mInternalListener = null;
            mUiAutomation = null;
            mHandlerThread = null;  // 重置为null，确保下次init()能正确创建新线程

        } catch (e) {
            // 静默处理错误
        }
    });
}

// 设置选择器
function selector(str) {
    var arr = str.split("&&");
    for (var i = 0; i < arr.length; i++) {
        var s = arr[i].trim(); // 去掉首尾空格
        if (s == "") {
            continue;
        }

        var arrs = s.split("@@");
        if (arrs.length == 2 && arrs[0] != "") {
            var key = arrs[0].trim();
            var value = arrs[1].trim();
            selectorMap.put(key, value);
        }
    }
}

// 检查节点是否匹配选择器
function hasNode(nodeInfo) {
    if (nodeInfo == null) return false;

    var rect;
    var pattern;
    var list = []; // 使用JavaScript数组
    var entrySet = selectorMap.entrySet();
    var iterator = entrySet.iterator();

    while (iterator.hasNext()) {
        var entry = iterator.next();
        var key = String(entry.getKey()); // 转换为JavaScript字符串
        var value = String(entry.getValue()); // 转换为JavaScript字符串

        switch (key) {
            case "text":
                var nodeText = safeCharSeqToString(nodeInfo.getText());
                list.push(nodeText == value);
                break;
            case "textContains":
                var nodeText = safeCharSeqToString(nodeInfo.getText());
                list.push(nodeText.indexOf(value) != -1);
                break;
            case "textStartsWith":
                var nodeText = safeCharSeqToString(nodeInfo.getText());
                list.push(nodeText.indexOf(value) == 0);
                break;
            case "textEndsWith":
                var nodeText = safeCharSeqToString(nodeInfo.getText());
                list.push(nodeText.length >= value.length &&
                    nodeText.substring(nodeText.length - value.length) == value);
                break;
            case "textMatches":
                pattern = Pattern.compile(value);
                list.push(pattern.matcher(safeCharSeqToString(nodeInfo.getText())).matches());
                break;
            case "desc":
                var nodeDesc = safeCharSeqToString(nodeInfo.getContentDescription());
                list.push(nodeDesc == value);
                break;
            case "descContains":
                var nodeDesc = safeCharSeqToString(nodeInfo.getContentDescription());
                list.push(nodeDesc.indexOf(value) != -1);
                break;
            case "descStartsWith":
                var nodeDesc = safeCharSeqToString(nodeInfo.getContentDescription());
                list.push(nodeDesc.indexOf(value) == 0);
                break;
            case "descEndsWith":
                var nodeDesc = safeCharSeqToString(nodeInfo.getContentDescription());
                list.push(nodeDesc.length >= value.length &&
                    nodeDesc.substring(nodeDesc.length - value.length) == value);
                break;
            case "descMatches":
                pattern = Pattern.compile(value);
                list.push(pattern.matcher(safeCharSeqToString(nodeInfo.getContentDescription())).matches());
                break;
            case "id":
                var nodeId = getId(nodeInfo);
                list.push(nodeId == value);
                break;
            case "idContains":
                var nodeId = getId(nodeInfo);
                list.push(nodeId.indexOf(value) != -1);
                break;
            case "idStartsWith":
                var nodeId = getId(nodeInfo);
                list.push(nodeId.indexOf(value) == 0);
                break;
            case "idEndsWith":
                var nodeId = getId(nodeInfo);
                list.push(nodeId.length >= value.length &&
                    nodeId.substring(nodeId.length - value.length) == value);
                break;
            case "idMatches":
                pattern = Pattern.compile(value);
                list.push(pattern.matcher(getId(nodeInfo)).matches());
                break;
            case "className":
                var nodeClassName = safeCharSeqToString(nodeInfo.getClassName());
                list.push(nodeClassName == value);
                break;
            case "classNameContains":
                var nodeClassName = safeCharSeqToString(nodeInfo.getClassName());
                list.push(nodeClassName.indexOf(value) != -1);
                break;
            case "classNameStartsWith":
                var nodeClassName = safeCharSeqToString(nodeInfo.getClassName());
                list.push(nodeClassName.indexOf(value) == 0);
                break;
            case "classNameEndsWith":
                var nodeClassName = safeCharSeqToString(nodeInfo.getClassName());
                list.push(nodeClassName.length >= value.length &&
                    nodeClassName.substring(nodeClassName.length - value.length) == value);
                break;
            case "classNameMatches":
                pattern = Pattern.compile(value);
                list.push(pattern.matcher(safeCharSeqToString(nodeInfo.getClassName())).matches());
                break;
            case "packageName":
                var nodePackageName = safeCharSeqToString(nodeInfo.getPackageName());
                list.push(nodePackageName == value);
                break;
            case "packageNameContains":
                var nodePackageName = safeCharSeqToString(nodeInfo.getPackageName());
                list.push(nodePackageName.indexOf(value) != -1);
                break;
            case "packageNameStartsWith":
                var nodePackageName = safeCharSeqToString(nodeInfo.getPackageName());
                list.push(nodePackageName.indexOf(value) == 0);
                break;
            case "packageNameEndsWith":
                var nodePackageName = safeCharSeqToString(nodeInfo.getPackageName());
                list.push(nodePackageName.length >= value.length &&
                    nodePackageName.substring(nodePackageName.length - value.length) == value);
                break;
            case "packageNameMatches":
                pattern = Pattern.compile(value);
                list.push(pattern.matcher(safeCharSeqToString(nodeInfo.getPackageName())).matches());
                break;
            case "bounds":
                rect = new Rect();
                nodeInfo.getBoundsInScreen(rect);
                var rectStr = rect.left + "," + rect.top + "," + rect.right + "," + rect.bottom;
                list.push(rectStr == value);
                break;
            case "boundsInside":
                rect = new Rect();
                nodeInfo.getBoundsInScreen(rect);
                var parts = value.split(",");
                if (parts.length == 4) {
                    var left = parseInt(parts[0]);
                    var top = parseInt(parts[1]);
                    var right = parseInt(parts[2]);
                    var bottom = parseInt(parts[3]);
                    var isInside = rect.left < rect.right && rect.top < rect.bottom &&
                        rect.left >= left && rect.top >= top &&
                        rect.right <= right && rect.bottom <= bottom;
                    list.push(isInside);
                } else {
                    list.push(false);
                }
                break;
            case "boundsContains":
                rect = new Rect();
                nodeInfo.getBoundsInScreen(rect);
                var containsParts = value.split(",");
                if (containsParts.length == 4) {
                    var containsLeft = parseInt(containsParts[0]);
                    var containsTop = parseInt(containsParts[1]);
                    var containsRight = parseInt(containsParts[2]);
                    var containsBottom = parseInt(containsParts[3]);
                    var contains = rect.left < rect.right && rect.top < rect.bottom &&
                        rect.left <= containsLeft && rect.top <= containsTop &&
                        rect.right >= containsRight && rect.bottom >= containsBottom;
                    list.push(contains);
                } else {
                    list.push(false);
                }
                break;
            case "drawingOrder":
                list.push(Build.VERSION.SDK_INT >= Build.VERSION_CODES.N &&
                    nodeInfo.getDrawingOrder() == s2i(value));
                break;
            case "clickAble":
                list.push(nodeInfo.isClickable() == parseBoolean(value));
                break;
            case "longClickAble":
                list.push(nodeInfo.isLongClickable() == parseBoolean(value));
                break;
            case "checkAble":
                list.push(nodeInfo.isCheckable() == parseBoolean(value));
                break;
            case "selected":
                list.push(nodeInfo.isSelected() == parseBoolean(value));
                break;
            case "enabled":
                list.push(nodeInfo.isEnabled() == parseBoolean(value));
                break;
            case "scrollAble":
                list.push(nodeInfo.isScrollable() == parseBoolean(value));
                break;
            case "editable":
                list.push(nodeInfo.isEditable() == parseBoolean(value));
                break;
            case "multiLine":
                list.push(nodeInfo.isMultiLine() == parseBoolean(value));
                break;
            case "checked":
                list.push(nodeInfo.isChecked() == parseBoolean(value));
                break;
            case "focusable":
                list.push(nodeInfo.isFocusable() == parseBoolean(value));
                break;
            case "dismissable":
                list.push(nodeInfo.isDismissable() == parseBoolean(value));
                break;
            case "contextClickable":
                list.push(Build.VERSION.SDK_INT >= Build.VERSION_CODES.M &&
                    nodeInfo.isContextClickable() == parseBoolean(value));
                break;
            case "focused":
                list.push(nodeInfo.isAccessibilityFocused() == parseBoolean(value));
                break;
            case "indexInParent":
                if (nodeInfo.getParent() != null) {
                    var parentNode = nodeInfo.getParent();
                    var found = false;
                    var indexInParent = -1;
                    var childCount = parentNode.getChildCount();
                    for (var j = 0; j < childCount; j++) {
                        var childNode = parentNode.getChild(j);
                        if (childNode != null && childNode.equals(nodeInfo)) {
                            indexInParent = j;
                            found = true;
                            childNode.recycle();
                            break;
                        }
                        if (childNode != null) {
                            childNode.recycle();
                        }
                    }
                    list.push(found && indexInParent == s2i(value));
                } else {
                    list.push(false);
                }
                break;
            case "visible":
                list.push(nodeInfo.isVisibleToUser() == parseBoolean(value));
                break;
            case "password":
                list.push(nodeInfo.isPassword() == parseBoolean(value));
                break;
            default:
                // 未知的选择器类型，静默忽略
                break;
        }
    }

    // 如果list为空但selectorMap不为空，说明没有匹配到任何条件
    if (list.length == 0 && selectorMap.size() > 0) {
        return false;
    }

    // 检查条件数量是否匹配
    if (selectorMap.size() != list.length) {
        return false;
    }

    for (var i = 0; i < list.length; i++) {
        if (!list[i]) {
            return false;
        }
    }

    return true;
}

// 工具方法：获取ID
function getId(nodeInfo) {
    var viewId = nodeInfo.getViewIdResourceName();
    if (viewId != null) {
        var index = viewId.indexOf(":id/");
        if (index != -1) {
            return viewId.substring(index + 4);
        } else {
            return viewId;
        }
    }
    return "";
}

// 工具方法：字符串转整数
function s2i(s) {
    if (s != null && s.length > 0) {
        try {
            return parseInt(s);
        } catch (e) {
            // 忽略异常
        }
    }
    return 0;
}

// 工具方法：安全地将CharSequence转换为JavaScript字符串
function safeCharSeqToString(charSequence) {
    return charSequence == null ? "" : String(charSequence);
}

// 节点对象转字符串方法
function toString(nodeInfo) {
    if (nodeInfo == null) {
        return "";
    }

    var sb = "";
    sb += "text=" + safeCharSeqToString(nodeInfo.getText()) + " ";
    sb += "desc=" + safeCharSeqToString(nodeInfo.getContentDescription()) + " ";

    var id = safeCharSeqToString(nodeInfo.getViewIdResourceName());
    var index = id.indexOf(":id/");
    if (index != -1) {
        id = id.substring(index + 4);
    }
    sb += "id=" + id + " ";

    sb += "className=" + safeCharSeqToString(nodeInfo.getClassName()) + " ";
    sb += "packageName=" + safeCharSeqToString(nodeInfo.getPackageName()) + " ";
    sb += "clickAble=" + nodeInfo.isClickable() + " ";
    sb += "longClickAble=" + nodeInfo.isLongClickable() + " ";
    sb += "checkAble=" + nodeInfo.isCheckable() + " ";
    sb += "selected=" + nodeInfo.isSelected() + " ";
    sb += "enabled=" + nodeInfo.isEnabled() + " ";
    sb += "scrollAble=" + nodeInfo.isScrollable() + " ";
    sb += "editable=" + nodeInfo.isEditable() + " ";
    sb += "multiLine=" + nodeInfo.isMultiLine() + " ";
    sb += "checked=" + nodeInfo.isChecked() + " ";
    sb += "focusable=" + nodeInfo.isFocusable() + " ";
    sb += "dismissable=" + nodeInfo.isDismissable() + " ";
    sb += "accessibilityFocused=" + nodeInfo.isAccessibilityFocused() + " ";

    var rect = new Rect();
    nodeInfo.getBoundsInScreen(rect);
    var rectStr = rect.left + "," + rect.top + "," + rect.right + "," + rect.bottom;
    sb += "bounds=" + rectStr;

    return sb;
}

function parseBoolean(str) {
    return str === "true";
}
