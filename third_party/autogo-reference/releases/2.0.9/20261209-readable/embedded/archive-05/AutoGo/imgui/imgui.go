package imgui

import (
	vectors "github.com/Dasongzi1366/AutoGo/imgui/utils/vectors"
	image "image"
	color "image/color"
	unsafe "unsafe"
)

type native_ImBitArrayForNamedKeys struct{}
type native_ImBitArrayPtr struct{}
type native_ImBitVector struct{}
type native_ImColor struct{}
type native_ImDrawCallback struct{}
type native_ImDrawChannel struct{}
type native_ImDrawCmd struct{}
type native_ImDrawCmdHeader struct{}
type native_ImDrawData struct{}
type native_ImDrawDataBuilder struct{}
type native_ImDrawIdx struct{}
type native_ImDrawList struct{}
type native_ImDrawListSharedData struct{}
type native_ImDrawListSplitter struct{}
type native_ImDrawVert struct{}
type native_ImFont struct{}
type native_ImFontAtlas struct{}
type native_ImFontAtlasBuilder struct{}
type native_ImFontAtlasPostProcessData struct{}
type native_ImFontAtlasRect struct{}
type native_ImFontAtlasRectEntry struct{}
type native_ImFontAtlasRectId struct{}
type native_ImFontBaked struct{}
type native_ImFontConfig struct{}
type native_ImFontGlyph struct{}
type native_ImFontGlyphRangesBuilder struct{}
type native_ImFontLoader struct{}
type native_ImFontStackData struct{}
type native_ImGuiBoxSelectState struct{}
type native_ImGuiColorMod struct{}
type native_ImGuiComboPreviewData struct{}
type native_ImGuiContext struct{}
type native_ImGuiContextHook struct{}
type native_ImGuiContextHookCallback struct{}
type native_ImGuiDataTypeInfo struct{}
type native_ImGuiDataTypeStorage struct{}
type native_ImGuiDeactivatedItemData struct{}
type native_ImGuiDebugAllocEntry struct{}
type native_ImGuiDebugAllocInfo struct{}
type native_ImGuiDockContext struct{}
type native_ImGuiDockNode struct{}
type native_ImGuiDockNodeSettings struct{}
type native_ImGuiDockRequest struct{}
type native_ImGuiErrorCallback struct{}
type native_ImGuiErrorRecoveryState struct{}
type native_ImGuiFocusScopeData struct{}
type native_ImGuiGroupData struct{}
type native_ImGuiID struct{}
type native_ImGuiIDStackTool struct{}
type native_ImGuiIO struct{}
type native_ImGuiInputEvent struct{}
type native_ImGuiInputEventAppFocused struct{}
type native_ImGuiInputEventKey struct{}
type native_ImGuiInputEventMouseButton struct{}
type native_ImGuiInputEventMousePos struct{}
type native_ImGuiInputEventMouseViewport struct{}
type native_ImGuiInputEventMouseWheel struct{}
type native_ImGuiInputEventText struct{}
type native_ImGuiInputTextCallbackData struct{}
type native_ImGuiInputTextDeactivateData struct{}
type native_ImGuiInputTextDeactivatedState struct{}
type native_ImGuiInputTextState struct{}
type native_ImGuiKeyChord struct{}
type native_ImGuiKeyData struct{}
type native_ImGuiKeyOwnerData struct{}
type native_ImGuiKeyRoutingData struct{}
type native_ImGuiKeyRoutingIndex struct{}
type native_ImGuiKeyRoutingTable struct{}
type native_ImGuiLastItemData struct{}
type native_ImGuiListClipper struct{}
type native_ImGuiListClipperData struct{}
type native_ImGuiListClipperRange struct{}
type native_ImGuiLocEntry struct{}
type native_ImGuiMemAllocFunc struct{}
type native_ImGuiMemFreeFunc struct{}
type native_ImGuiMenuColumns struct{}
type native_ImGuiMetricsConfig struct{}
type native_ImGuiMultiSelectIO struct{}
type native_ImGuiMultiSelectState struct{}
type native_ImGuiMultiSelectTempData struct{}
type native_ImGuiNavItemData struct{}
type native_ImGuiNextItemData struct{}
type native_ImGuiNextWindowData struct{}
type native_ImGuiOldColumnData struct{}
type native_ImGuiOldColumns struct{}
type native_ImGuiOnceUponAFrame struct{}
type native_ImGuiPayload struct{}
type native_ImGuiPlatformIO struct{}
type native_ImGuiPlatformImeData struct{}
type native_ImGuiPlatformMonitor struct{}
type native_ImGuiPopupData struct{}
type native_ImGuiPtrOrIndex struct{}
type native_ImGuiSelectionBasicStorage struct{}
type native_ImGuiSelectionExternalStorage struct{}
type native_ImGuiSelectionRequest struct{}
type native_ImGuiSelectionUserData struct{}
type native_ImGuiSettingsHandler struct{}
type native_ImGuiShrinkWidthItem struct{}
type native_ImGuiSizeCallback struct{}
type native_ImGuiSizeCallbackData struct{}
type native_ImGuiStackLevelInfo struct{}
type native_ImGuiStorage struct{}
type native_ImGuiStoragePair struct{}
type native_ImGuiStyle struct{}
type native_ImGuiStyleMod struct{}
type native_ImGuiStyleVarInfo struct{}
type native_ImGuiTabBar struct{}
type native_ImGuiTabItem struct{}
type native_ImGuiTable struct{}
type native_ImGuiTableCellData struct{}
type native_ImGuiTableColumn struct{}
type native_ImGuiTableColumnIdx struct{}
type native_ImGuiTableColumnSettings struct{}
type native_ImGuiTableColumnSortSpecs struct{}
type native_ImGuiTableColumnsSettings struct{}
type native_ImGuiTableDrawChannelIdx struct{}
type native_ImGuiTableHeaderData struct{}
type native_ImGuiTableInstanceData struct{}
type native_ImGuiTableSettings struct{}
type native_ImGuiTableSortSpecs struct{}
type native_ImGuiTableTempData struct{}
type native_ImGuiTextBuffer struct{}
type native_ImGuiTextFilter struct{}
type native_ImGuiTextIndex struct{}
type native_ImGuiTextRange struct{}
type native_ImGuiTreeNodeStackData struct{}
type native_ImGuiTypingSelectRequest struct{}
type native_ImGuiTypingSelectState struct{}
type native_ImGuiViewport struct{}
type native_ImGuiViewportP struct{}
type native_ImGuiWindow struct{}
type native_ImGuiWindowClass struct{}
type native_ImGuiWindowDockStyle struct{}
type native_ImGuiWindowSettings struct{}
type native_ImGuiWindowStackData struct{}
type native_ImGuiWindowTempData struct{}
type native_ImPoolIdx struct{}
type native_ImRect struct{}
type native_ImTextureData struct{}
type native_ImTextureID struct{}
type native_ImTextureRect struct{}
type native_ImTextureRef struct{}
type native_ImVec1 struct{}
type native_ImVec2 struct{}
type native_ImVec2i struct{}
type native_ImVec4 struct{}
type native_ImVector_ImWchar struct{}
type native_ImWchar16 struct{}
type native_ImWchar32 struct{}
type native_STB_TexteditState struct{}
type native_stbrp_context_opaque struct{}
type native_stbrp_node struct{}
type AssertHandler func(expression string, file string, line int)

type AssertionError struct {
	Expression string
	File       string
	Line       int
}

func (err AssertionError) Error() (r0 string) { return }

func SetAssertHandler(handler AssertHandler) {}

func Init() (r0 error) { return }

func Run(loop func()) {}

func Close() {}

func ConsoleRegister(id int, callback func()) {}

func ConsoleUnregister(id int) {}

func HudRegister(id int, callback func()) {}

func HudUnregister(id int) {}

func VdisplayRegister(id int, callback func()) {}

func VdisplayUnregister(id int) {}

type (
	DrawCallback  func(parent_list *DrawList, cmd *DrawCmd)
	cDrawCallback func(parent_list *native_ImDrawList, cmd *native_ImDrawCmd)
)

func NewDrawCallbackFromC(cvalue *native_ImDrawCallback) (r0 *DrawCallback) { return }

func (c DrawCallback) C() (r0 native_ImDrawCallback, r1 func()) { return }

func ClearDrawCallbackPool() {}

type (
	ContextHookCallback  func(ctx *Context, hook *ContextHook)
	cContextHookCallback func(ctx *native_ImGuiContext, hook *native_ImGuiContextHook)
)

func NewContextHookCallbackFromC(cvalue *native_ImGuiContextHookCallback) (r0 *ContextHookCallback) {
	return
}

func (c ContextHookCallback) C() (r0 native_ImGuiContextHookCallback, r1 func()) { return }

func ClearContextHookCallbackPool() {}

type (
	ErrorCallback  func(ctx *Context, user_data unsafe.Pointer, msg string)
	cErrorCallback func(ctx *native_ImGuiContext, user_data unsafe.Pointer, msg *int8)
)

func NewErrorCallbackFromC(cvalue *native_ImGuiErrorCallback) (r0 *ErrorCallback) { return }

func (c ErrorCallback) C() (r0 native_ImGuiErrorCallback, r1 func()) { return }

func ClearErrorCallbackPool() {}

type (
	MemAllocFunc  func(sz uint64, user_data unsafe.Pointer) unsafe.Pointer
	cMemAllocFunc func(sz uintptr, user_data unsafe.Pointer) unsafe.Pointer
)

func NewMemAllocFuncFromC(cvalue *native_ImGuiMemAllocFunc) (r0 *MemAllocFunc) { return }

func (c MemAllocFunc) C() (r0 native_ImGuiMemAllocFunc, r1 func()) { return }

func ClearMemAllocFuncPool() {}

type (
	MemFreeFunc  func(ptr, user_data unsafe.Pointer)
	cMemFreeFunc func(ptr, user_data unsafe.Pointer)
)

func NewMemFreeFuncFromC(cvalue *native_ImGuiMemFreeFunc) (r0 *MemFreeFunc) { return }

func (c MemFreeFunc) C() (r0 native_ImGuiMemFreeFunc, r1 func()) { return }

func ClearMemFreeFuncPool() {}

type (
	SizeCallback  func(data *SizeCallbackData)
	cSizeCallback func(data *native_ImGuiSizeCallbackData)
)

func NewSizeCallbackFromC(cvalue *native_ImGuiSizeCallback) (r0 *SizeCallback) { return }

func (c SizeCallback) C() (r0 native_ImGuiSizeCallback, r1 func()) { return }

func ClearSizeCallbackPool() {}

type DrawFlags int32

const (
	DrawFlagsNone DrawFlags = 0

	DrawFlagsClosed DrawFlags = 1

	DrawFlagsRoundCornersTopLeft DrawFlags = 16

	DrawFlagsRoundCornersTopRight DrawFlags = 32

	DrawFlagsRoundCornersBottomLeft DrawFlags = 64

	DrawFlagsRoundCornersBottomRight DrawFlags = 128

	DrawFlagsRoundCornersNone   DrawFlags = 256
	DrawFlagsRoundCornersTop    DrawFlags = 48
	DrawFlagsRoundCornersBottom DrawFlags = 192
	DrawFlagsRoundCornersLeft   DrawFlags = 80
	DrawFlagsRoundCornersRight  DrawFlags = 160
	DrawFlagsRoundCornersAll    DrawFlags = 240

	DrawFlagsRoundCornersDefault DrawFlags = 240
	DrawFlagsRoundCornersMask    DrawFlags = 496
)

type DrawListFlags int32

const (
	DrawListFlagsNone DrawListFlags = 0

	DrawListFlagsAntiAliasedLines DrawListFlags = 1

	DrawListFlagsAntiAliasedLinesUseTex DrawListFlags = 2

	DrawListFlagsAntiAliasedFill DrawListFlags = 4

	DrawListFlagsAllowVtxOffset DrawListFlags = 8
)

type DrawTextFlags int32

const (
	DrawTextFlagsNone DrawTextFlags = 0

	DrawTextFlagsCpuFineClip    DrawTextFlags = 1
	DrawTextFlagsWrapKeepBlanks DrawTextFlags = 2
	DrawTextFlagsStopOnNewLine  DrawTextFlags = 4
)

type FontAtlasFlags int32

const (
	FontAtlasFlagsNone FontAtlasFlags = 0

	FontAtlasFlagsNoPowerOfTwoHeight FontAtlasFlags = 1

	FontAtlasFlagsNoMouseCursors FontAtlasFlags = 2

	FontAtlasFlagsNoBakedLines FontAtlasFlags = 4
)

type FontFlags int32

const (
	FontFlagsNone FontFlags = 0

	FontFlagsNoLoadError FontFlags = 2

	FontFlagsNoLoadGlyphs FontFlags = 4

	FontFlagsLockBakedSizes FontFlags = 8
)

type ActivateFlags int32

const (
	ActivateFlagsNone ActivateFlags = 0

	ActivateFlagsPreferInput ActivateFlags = 1

	ActivateFlagsPreferTweak ActivateFlags = 2

	ActivateFlagsTryToPreserveState ActivateFlags = 4

	ActivateFlagsFromTabbing ActivateFlags = 8

	ActivateFlagsFromShortcut ActivateFlags = 16

	ActivateFlagsFromFocusApi ActivateFlags = 32
)

type Axis int32

const (
	AxisNone Axis = -1
	AxisX    Axis = 0
	AxisY    Axis = 1
)

type BackendFlags int32

const (
	BackendFlagsNone BackendFlags = 0

	BackendFlagsHasGamepad BackendFlags = 1

	BackendFlagsHasMouseCursors BackendFlags = 2

	BackendFlagsHasSetMousePos BackendFlags = 4

	BackendFlagsRendererHasVtxOffset BackendFlags = 8

	BackendFlagsRendererHasTextures BackendFlags = 16

	BackendFlagsRendererHasViewports BackendFlags = 1024

	BackendFlagsPlatformHasViewports BackendFlags = 2048

	BackendFlagsHasMouseHoveredViewport BackendFlags = 4096

	BackendFlagsHasParentViewport BackendFlags = 8192
)

type ButtonFlagsPrivate int32

const (
	ButtonFlagsPressedOnClick ButtonFlagsPrivate = 16

	ButtonFlagsPressedOnClickRelease ButtonFlagsPrivate = 32

	ButtonFlagsPressedOnClickReleaseAnywhere ButtonFlagsPrivate = 64

	ButtonFlagsPressedOnRelease ButtonFlagsPrivate = 128

	ButtonFlagsPressedOnDoubleClick ButtonFlagsPrivate = 256

	ButtonFlagsPressedOnDragDropHold ButtonFlagsPrivate = 512

	ButtonFlagsFlattenChildren ButtonFlagsPrivate = 2048

	ButtonFlagsAllowOverlap ButtonFlagsPrivate = 4096

	ButtonFlagsAlignTextBaseLine ButtonFlagsPrivate = 32768

	ButtonFlagsNoKeyModsAllowed ButtonFlagsPrivate = 65536

	ButtonFlagsNoHoldingActiveId ButtonFlagsPrivate = 131072

	ButtonFlagsNoNavFocus ButtonFlagsPrivate = 262144

	ButtonFlagsNoHoveredOnFocus ButtonFlagsPrivate = 524288

	ButtonFlagsNoSetKeyOwner ButtonFlagsPrivate = 1048576

	ButtonFlagsNoTestKeyOwner ButtonFlagsPrivate = 2097152

	ButtonFlagsNoFocus          ButtonFlagsPrivate = 4194304
	ButtonFlagsPressedOnMask    ButtonFlagsPrivate = 1008
	ButtonFlagsPressedOnDefault ButtonFlagsPrivate = 32
)

type ButtonFlags int32

const (
	ButtonFlagsNone ButtonFlags = 0

	ButtonFlagsMouseButtonLeft ButtonFlags = 1

	ButtonFlagsMouseButtonRight ButtonFlags = 2

	ButtonFlagsMouseButtonMiddle ButtonFlags = 4

	ButtonFlagsMouseButtonMask ButtonFlags = 7

	ButtonFlagsEnableNav ButtonFlags = 8
)

type ChildFlags int32

const (
	ChildFlagsNone ChildFlags = 0

	ChildFlagsBorders ChildFlags = 1

	ChildFlagsAlwaysUseWindowPadding ChildFlags = 2

	ChildFlagsResizeX ChildFlags = 4

	ChildFlagsResizeY ChildFlags = 8

	ChildFlagsAutoResizeX ChildFlags = 16

	ChildFlagsAutoResizeY ChildFlags = 32

	ChildFlagsAlwaysAutoResize ChildFlags = 64

	ChildFlagsFrameStyle ChildFlags = 128

	ChildFlagsNavFlattened ChildFlags = 256
)

type Col int32

const (
	ColText         Col = 0
	ColTextDisabled Col = 1

	ColWindowBg Col = 2

	ColChildBg Col = 3

	ColPopupBg      Col = 4
	ColBorder       Col = 5
	ColBorderShadow Col = 6

	ColFrameBg        Col = 7
	ColFrameBgHovered Col = 8
	ColFrameBgActive  Col = 9

	ColTitleBg Col = 10

	ColTitleBgActive Col = 11

	ColTitleBgCollapsed     Col = 12
	ColMenuBarBg            Col = 13
	ColScrollbarBg          Col = 14
	ColScrollbarGrab        Col = 15
	ColScrollbarGrabHovered Col = 16
	ColScrollbarGrabActive  Col = 17

	ColCheckMark        Col = 18
	ColSliderGrab       Col = 19
	ColSliderGrabActive Col = 20
	ColButton           Col = 21
	ColButtonHovered    Col = 22
	ColButtonActive     Col = 23

	ColHeader           Col = 24
	ColHeaderHovered    Col = 25
	ColHeaderActive     Col = 26
	ColSeparator        Col = 27
	ColSeparatorHovered Col = 28
	ColSeparatorActive  Col = 29

	ColResizeGrip        Col = 30
	ColResizeGripHovered Col = 31
	ColResizeGripActive  Col = 32

	ColInputTextCursor Col = 33

	ColTabHovered Col = 34

	ColTab Col = 35

	ColTabSelected Col = 36

	ColTabSelectedOverline Col = 37

	ColTabDimmed Col = 38

	ColTabDimmedSelected Col = 39

	ColTabDimmedSelectedOverline Col = 40

	ColDockingPreview Col = 41

	ColDockingEmptyBg       Col = 42
	ColPlotLines            Col = 43
	ColPlotLinesHovered     Col = 44
	ColPlotHistogram        Col = 45
	ColPlotHistogramHovered Col = 46

	ColTableHeaderBg Col = 47

	ColTableBorderStrong Col = 48

	ColTableBorderLight Col = 49

	ColTableRowBg Col = 50

	ColTableRowBgAlt Col = 51

	ColTextLink Col = 52

	ColTextSelectedBg Col = 53

	ColTreeLines Col = 54

	ColDragDropTarget Col = 55

	ColUnsavedMarker Col = 56

	ColNavCursor Col = 57

	ColNavWindowingHighlight Col = 58

	ColNavWindowingDimBg Col = 59

	ColModalWindowDimBg Col = 60
	ColCOUNT            Col = 61
)

type ColorEditFlags int32

const (
	ColorEditFlagsNone ColorEditFlags = 0

	ColorEditFlagsNoAlpha ColorEditFlags = 2

	ColorEditFlagsNoPicker ColorEditFlags = 4

	ColorEditFlagsNoOptions ColorEditFlags = 8

	ColorEditFlagsNoSmallPreview ColorEditFlags = 16

	ColorEditFlagsNoInputs ColorEditFlags = 32

	ColorEditFlagsNoTooltip ColorEditFlags = 64

	ColorEditFlagsNoLabel ColorEditFlags = 128

	ColorEditFlagsNoSidePreview ColorEditFlags = 256

	ColorEditFlagsNoDragDrop ColorEditFlags = 512

	ColorEditFlagsNoBorder ColorEditFlags = 1024

	ColorEditFlagsAlphaOpaque ColorEditFlags = 2048

	ColorEditFlagsAlphaNoBg ColorEditFlags = 4096

	ColorEditFlagsAlphaPreviewHalf ColorEditFlags = 8192

	ColorEditFlagsAlphaBar ColorEditFlags = 65536

	ColorEditFlagsHDR ColorEditFlags = 524288

	ColorEditFlagsDisplayRGB ColorEditFlags = 1048576

	ColorEditFlagsDisplayHSV ColorEditFlags = 2097152

	ColorEditFlagsDisplayHex ColorEditFlags = 4194304

	ColorEditFlagsUint8 ColorEditFlags = 8388608

	ColorEditFlagsFloat ColorEditFlags = 16777216

	ColorEditFlagsPickerHueBar ColorEditFlags = 33554432

	ColorEditFlagsPickerHueWheel ColorEditFlags = 67108864

	ColorEditFlagsInputRGB ColorEditFlags = 134217728

	ColorEditFlagsInputHSV       ColorEditFlags = 268435456
	ColorEditFlagsDefaultOptions ColorEditFlags = 177209344
	ColorEditFlagsAlphaMask      ColorEditFlags = 14338
	ColorEditFlagsDisplayMask    ColorEditFlags = 7340032
	ColorEditFlagsDataTypeMask   ColorEditFlags = 25165824
	ColorEditFlagsPickerMask     ColorEditFlags = 100663296
	ColorEditFlagsInputMask      ColorEditFlags = 402653184
)

type ComboFlagsPrivate int32

const (
	ComboFlagsCustomPreview ComboFlagsPrivate = 1048576
)

type ComboFlags int32

const (
	ComboFlagsNone ComboFlags = 0

	ComboFlagsPopupAlignLeft ComboFlags = 1

	ComboFlagsHeightSmall ComboFlags = 2

	ComboFlagsHeightRegular ComboFlags = 4

	ComboFlagsHeightLarge ComboFlags = 8

	ComboFlagsHeightLargest ComboFlags = 16

	ComboFlagsNoArrowButton ComboFlags = 32

	ComboFlagsNoPreview ComboFlags = 64

	ComboFlagsWidthFitPreview ComboFlags = 128
	ComboFlagsHeightMask      ComboFlags = 30
)

type Cond int32

const (
	CondNone Cond = 0

	CondAlways Cond = 1

	CondOnce Cond = 2

	CondFirstUseEver Cond = 4

	CondAppearing Cond = 8
)

type ConfigFlags int32

const (
	ConfigFlagsNone ConfigFlags = 0

	ConfigFlagsNavEnableKeyboard ConfigFlags = 1

	ConfigFlagsNavEnableGamepad ConfigFlags = 2

	ConfigFlagsNoMouse ConfigFlags = 16

	ConfigFlagsNoMouseCursorChange ConfigFlags = 32

	ConfigFlagsNoKeyboard ConfigFlags = 64

	ConfigFlagsDockingEnable ConfigFlags = 128

	ConfigFlagsViewportsEnable ConfigFlags = 1024

	ConfigFlagsIsSRGB ConfigFlags = 1048576

	ConfigFlagsIsTouchScreen ConfigFlags = 2097152
)

type ContextHookType int32

const (
	ContextHookTypeNewFramePre    ContextHookType = 0
	ContextHookTypeNewFramePost   ContextHookType = 1
	ContextHookTypeEndFramePre    ContextHookType = 2
	ContextHookTypeEndFramePost   ContextHookType = 3
	ContextHookTypeRenderPre      ContextHookType = 4
	ContextHookTypeRenderPost     ContextHookType = 5
	ContextHookTypeShutdown       ContextHookType = 6
	ContextHookTypePendingRemoval ContextHookType = 7
)

type DataAuthority int32

const (
	DataAuthorityAuto     DataAuthority = 0
	DataAuthorityDockNode DataAuthority = 1
	DataAuthorityWindow   DataAuthority = 2
)

type DataTypePrivate int32

const (
	DataTypePointer DataTypePrivate = 12
	DataTypeID      DataTypePrivate = 13
)

type DataType int32

const (
	DataTypeS8 DataType = 0

	DataTypeU8 DataType = 1

	DataTypeS16 DataType = 2

	DataTypeU16 DataType = 3

	DataTypeS32 DataType = 4

	DataTypeU32 DataType = 5

	DataTypeS64 DataType = 6

	DataTypeU64 DataType = 7

	DataTypeFloat DataType = 8

	DataTypeDouble DataType = 9

	DataTypeBool DataType = 10

	DataTypeString DataType = 11
	DataTypeCOUNT  DataType = 12
)

type DebugLogFlags int32

const (
	DebugLogFlagsNone DebugLogFlags = 0

	DebugLogFlagsEventError        DebugLogFlags = 1
	DebugLogFlagsEventActiveId     DebugLogFlags = 2
	DebugLogFlagsEventFocus        DebugLogFlags = 4
	DebugLogFlagsEventPopup        DebugLogFlags = 8
	DebugLogFlagsEventNav          DebugLogFlags = 16
	DebugLogFlagsEventClipper      DebugLogFlags = 32
	DebugLogFlagsEventSelection    DebugLogFlags = 64
	DebugLogFlagsEventIO           DebugLogFlags = 128
	DebugLogFlagsEventFont         DebugLogFlags = 256
	DebugLogFlagsEventInputRouting DebugLogFlags = 512
	DebugLogFlagsEventDocking      DebugLogFlags = 1024
	DebugLogFlagsEventViewport     DebugLogFlags = 2048
	DebugLogFlagsEventMask         DebugLogFlags = 4095

	DebugLogFlagsOutputToTTY DebugLogFlags = 1048576

	DebugLogFlagsOutputToTestEngine DebugLogFlags = 2097152
)

type Dir int32

const (
	DirNone  Dir = -1
	DirLeft  Dir = 0
	DirRight Dir = 1
	DirUp    Dir = 2
	DirDown  Dir = 3
	DirCOUNT Dir = 4
)

type DockNodeFlagsPrivate int32

const (
	DockNodeFlagsDockSpace DockNodeFlagsPrivate = 1024

	DockNodeFlagsCentralNode DockNodeFlagsPrivate = 2048

	DockNodeFlagsNoTabBar DockNodeFlagsPrivate = 4096

	DockNodeFlagsHiddenTabBar DockNodeFlagsPrivate = 8192

	DockNodeFlagsNoWindowMenuButton DockNodeFlagsPrivate = 16384

	DockNodeFlagsNoCloseButton DockNodeFlagsPrivate = 32768

	DockNodeFlagsNoResizeX DockNodeFlagsPrivate = 65536

	DockNodeFlagsNoResizeY DockNodeFlagsPrivate = 131072

	DockNodeFlagsDockedWindowsInFocusRoute DockNodeFlagsPrivate = 262144

	DockNodeFlagsNoDockingSplitOther DockNodeFlagsPrivate = 524288

	DockNodeFlagsNoDockingOverMe DockNodeFlagsPrivate = 1048576

	DockNodeFlagsNoDockingOverOther DockNodeFlagsPrivate = 2097152

	DockNodeFlagsNoDockingOverEmpty     DockNodeFlagsPrivate = 4194304
	DockNodeFlagsNoDocking              DockNodeFlagsPrivate = 7864336
	DockNodeFlagsSharedFlagsInheritMask DockNodeFlagsPrivate = -1
	DockNodeFlagsNoResizeFlagsMask      DockNodeFlagsPrivate = 196640
	DockNodeFlagsLocalFlagsTransferMask DockNodeFlagsPrivate = 260208
	DockNodeFlagsSavedFlagsMask         DockNodeFlagsPrivate = 261152
)

type DockNodeFlags int32

const (
	DockNodeFlagsNone DockNodeFlags = 0

	DockNodeFlagsKeepAliveOnly DockNodeFlags = 1

	DockNodeFlagsNoDockingOverCentralNode DockNodeFlags = 4

	DockNodeFlagsPassthruCentralNode DockNodeFlags = 8

	DockNodeFlagsNoDockingSplit DockNodeFlags = 16

	DockNodeFlagsNoResize DockNodeFlags = 32

	DockNodeFlagsAutoHideTabBar DockNodeFlags = 64

	DockNodeFlagsNoUndocking DockNodeFlags = 128
)

type DockNodeState int32

const (
	DockNodeStateUnknown                                   DockNodeState = 0
	DockNodeStateHostWindowHiddenBecauseSingleWindow       DockNodeState = 1
	DockNodeStateHostWindowHiddenBecauseWindowsAreResizing DockNodeState = 2
	DockNodeStateHostWindowVisible                         DockNodeState = 3
)

type DragDropFlags int32

const (
	DragDropFlagsNone DragDropFlags = 0

	DragDropFlagsSourceNoPreviewTooltip DragDropFlags = 1

	DragDropFlagsSourceNoDisableHover DragDropFlags = 2

	DragDropFlagsSourceNoHoldToOpenOthers DragDropFlags = 4

	DragDropFlagsSourceAllowNullID DragDropFlags = 8

	DragDropFlagsSourceExtern DragDropFlags = 16

	DragDropFlagsPayloadAutoExpire DragDropFlags = 32

	DragDropFlagsPayloadNoCrossContext DragDropFlags = 64

	DragDropFlagsPayloadNoCrossProcess DragDropFlags = 128

	DragDropFlagsAcceptBeforeDelivery DragDropFlags = 1024

	DragDropFlagsAcceptNoDrawDefaultRect DragDropFlags = 2048

	DragDropFlagsAcceptNoPreviewTooltip DragDropFlags = 4096

	DragDropFlagsAcceptPeekOnly DragDropFlags = 3072
)

type FocusRequestFlags int32

const (
	FocusRequestFlagsNone FocusRequestFlags = 0

	FocusRequestFlagsRestoreFocusedChild FocusRequestFlags = 1

	FocusRequestFlagsUnlessBelowModal FocusRequestFlags = 2
)

type FocusedFlags int32

const (
	FocusedFlagsNone FocusedFlags = 0

	FocusedFlagsChildWindows FocusedFlags = 1

	FocusedFlagsRootWindow FocusedFlags = 2

	FocusedFlagsAnyWindow FocusedFlags = 4

	FocusedFlagsNoPopupHierarchy FocusedFlags = 8

	FocusedFlagsDockHierarchy       FocusedFlags = 16
	FocusedFlagsRootAndChildWindows FocusedFlags = 3
)

type FreeTypeLoaderFlags int32

const (
	FreeTypeLoaderFlagsNoHinting FreeTypeLoaderFlags = 1

	FreeTypeLoaderFlagsNoAutoHint FreeTypeLoaderFlags = 2

	FreeTypeLoaderFlagsForceAutoHint FreeTypeLoaderFlags = 4

	FreeTypeLoaderFlagsLightHinting FreeTypeLoaderFlags = 8

	FreeTypeLoaderFlagsMonoHinting FreeTypeLoaderFlags = 16

	FreeTypeLoaderFlagsBold FreeTypeLoaderFlags = 32

	FreeTypeLoaderFlagsOblique FreeTypeLoaderFlags = 64

	FreeTypeLoaderFlagsMonochrome FreeTypeLoaderFlags = 128

	FreeTypeLoaderFlagsLoadColor FreeTypeLoaderFlags = 256

	FreeTypeLoaderFlagsBitmap FreeTypeLoaderFlags = 512
)

type HoveredFlagsPrivate int32

const (
	HoveredFlagsDelayMask                     HoveredFlagsPrivate = 245760
	HoveredFlagsAllowedMaskForIsWindowHovered HoveredFlagsPrivate = 12479
	HoveredFlagsAllowedMaskForIsItemHovered   HoveredFlagsPrivate = 262048
)

type HoveredFlags int32

const (
	HoveredFlagsNone HoveredFlags = 0

	HoveredFlagsChildWindows HoveredFlags = 1

	HoveredFlagsRootWindow HoveredFlags = 2

	HoveredFlagsAnyWindow HoveredFlags = 4

	HoveredFlagsNoPopupHierarchy HoveredFlags = 8

	HoveredFlagsDockHierarchy HoveredFlags = 16

	HoveredFlagsAllowWhenBlockedByPopup HoveredFlags = 32

	HoveredFlagsAllowWhenBlockedByActiveItem HoveredFlags = 128

	HoveredFlagsAllowWhenOverlappedByItem HoveredFlags = 256

	HoveredFlagsAllowWhenOverlappedByWindow HoveredFlags = 512

	HoveredFlagsAllowWhenDisabled HoveredFlags = 1024

	HoveredFlagsNoNavOverride       HoveredFlags = 2048
	HoveredFlagsAllowWhenOverlapped HoveredFlags = 768
	HoveredFlagsRectOnly            HoveredFlags = 928
	HoveredFlagsRootAndChildWindows HoveredFlags = 3

	HoveredFlagsForTooltip HoveredFlags = 4096

	HoveredFlagsStationary HoveredFlags = 8192

	HoveredFlagsDelayNone HoveredFlags = 16384

	HoveredFlagsDelayShort HoveredFlags = 32768

	HoveredFlagsDelayNormal HoveredFlags = 65536

	HoveredFlagsNoSharedDelay HoveredFlags = 131072
)

type InputEventType int32

const (
	InputEventTypeNone          InputEventType = 0
	InputEventTypeMousePos      InputEventType = 1
	InputEventTypeMouseWheel    InputEventType = 2
	InputEventTypeMouseButton   InputEventType = 3
	InputEventTypeMouseViewport InputEventType = 4
	InputEventTypeKey           InputEventType = 5
	InputEventTypeText          InputEventType = 6
	InputEventTypeFocus         InputEventType = 7
	InputEventTypeCOUNT         InputEventType = 8
)

type InputFlagsPrivate int32

const (
	InputFlagsRepeatRateDefault InputFlagsPrivate = 2

	InputFlagsRepeatRateNavMove InputFlagsPrivate = 4

	InputFlagsRepeatRateNavTweak InputFlagsPrivate = 8

	InputFlagsRepeatUntilRelease InputFlagsPrivate = 16

	InputFlagsRepeatUntilKeyModsChange InputFlagsPrivate = 32

	InputFlagsRepeatUntilKeyModsChangeFromNone InputFlagsPrivate = 64

	InputFlagsRepeatUntilOtherKeyPress InputFlagsPrivate = 128

	InputFlagsLockThisFrame InputFlagsPrivate = 1048576

	InputFlagsLockUntilRelease InputFlagsPrivate = 2097152

	InputFlagsCondHovered InputFlagsPrivate = 4194304

	InputFlagsCondActive                     InputFlagsPrivate = 8388608
	InputFlagsCondDefault                    InputFlagsPrivate = 12582912
	InputFlagsRepeatRateMask                 InputFlagsPrivate = 14
	InputFlagsRepeatUntilMask                InputFlagsPrivate = 240
	InputFlagsRepeatMask                     InputFlagsPrivate = 255
	InputFlagsCondMask                       InputFlagsPrivate = 12582912
	InputFlagsRouteTypeMask                  InputFlagsPrivate = 15360
	InputFlagsRouteOptionsMask               InputFlagsPrivate = 245760
	InputFlagsSupportedByIsKeyPressed        InputFlagsPrivate = 255
	InputFlagsSupportedByIsMouseClicked      InputFlagsPrivate = 1
	InputFlagsSupportedByShortcut            InputFlagsPrivate = 261375
	InputFlagsSupportedBySetNextItemShortcut InputFlagsPrivate = 523519
	InputFlagsSupportedBySetKeyOwner         InputFlagsPrivate = 3145728
	InputFlagsSupportedBySetItemKeyOwner     InputFlagsPrivate = 15728640
)

type InputFlags int32

const (
	InputFlagsNone InputFlags = 0

	InputFlagsRepeat InputFlags = 1

	InputFlagsRouteActive InputFlags = 1024

	InputFlagsRouteFocused InputFlags = 2048

	InputFlagsRouteGlobal InputFlags = 4096

	InputFlagsRouteAlways InputFlags = 8192

	InputFlagsRouteOverFocused InputFlags = 16384

	InputFlagsRouteOverActive InputFlags = 32768

	InputFlagsRouteUnlessBgFocused InputFlags = 65536

	InputFlagsRouteFromRootWindow InputFlags = 131072

	InputFlagsTooltip InputFlags = 262144
)

type InputSource int32

const (
	InputSourceNone InputSource = 0

	InputSourceMouse    InputSource = 1
	InputSourceKeyboard InputSource = 2
	InputSourceGamepad  InputSource = 3
	InputSourceCOUNT    InputSource = 4
)

type InputTextFlagsPrivate int32

const (
	InputTextFlagsMultiline InputTextFlagsPrivate = 67108864

	InputTextFlagsMergedItem InputTextFlagsPrivate = 134217728

	InputTextFlagsLocalizeDecimalPoint InputTextFlagsPrivate = 268435456
)

type InputTextFlags int32

const (
	InputTextFlagsNone InputTextFlags = 0

	InputTextFlagsCharsDecimal InputTextFlags = 1

	InputTextFlagsCharsHexadecimal InputTextFlags = 2

	InputTextFlagsCharsScientific InputTextFlags = 4

	InputTextFlagsCharsUppercase InputTextFlags = 8

	InputTextFlagsCharsNoBlank InputTextFlags = 16

	InputTextFlagsAllowTabInput InputTextFlags = 32

	InputTextFlagsEnterReturnsTrue InputTextFlags = 64

	InputTextFlagsEscapeClearsAll InputTextFlags = 128

	InputTextFlagsCtrlEnterForNewLine InputTextFlags = 256

	InputTextFlagsReadOnly InputTextFlags = 512

	InputTextFlagsPassword InputTextFlags = 1024

	InputTextFlagsAlwaysOverwrite InputTextFlags = 2048

	InputTextFlagsAutoSelectAll InputTextFlags = 4096

	InputTextFlagsParseEmptyRefVal InputTextFlags = 8192

	InputTextFlagsDisplayEmptyRefVal InputTextFlags = 16384

	InputTextFlagsNoHorizontalScroll InputTextFlags = 32768

	InputTextFlagsNoUndoRedo InputTextFlags = 65536

	InputTextFlagsElideLeft InputTextFlags = 131072

	InputTextFlagsCallbackCompletion InputTextFlags = 262144

	InputTextFlagsCallbackHistory InputTextFlags = 524288

	InputTextFlagsCallbackAlways InputTextFlags = 1048576

	InputTextFlagsCallbackCharFilter InputTextFlags = 2097152

	InputTextFlagsCallbackResize InputTextFlags = 4194304

	InputTextFlagsCallbackEdit InputTextFlags = 8388608

	InputTextFlagsWordWrap InputTextFlags = 16777216
)

type ItemFlagsPrivate int32

const (
	ItemFlagsDisabled ItemFlagsPrivate = 1024

	ItemFlagsReadOnly ItemFlagsPrivate = 2048

	ItemFlagsMixedValue ItemFlagsPrivate = 4096

	ItemFlagsNoWindowHoverableCheck ItemFlagsPrivate = 8192

	ItemFlagsAllowOverlap ItemFlagsPrivate = 16384

	ItemFlagsNoNavDisableMouseHover ItemFlagsPrivate = 32768

	ItemFlagsNoMarkEdited ItemFlagsPrivate = 65536

	ItemFlagsNoFocus ItemFlagsPrivate = 131072

	ItemFlagsInputable ItemFlagsPrivate = 1048576

	ItemFlagsHasSelectionUserData ItemFlagsPrivate = 2097152

	ItemFlagsIsMultiSelect ItemFlagsPrivate = 4194304

	ItemFlagsDefault ItemFlagsPrivate = 16
)

type ItemFlags int32

const (
	ItemFlagsNone ItemFlags = 0

	ItemFlagsNoTabStop ItemFlags = 1

	ItemFlagsNoNav ItemFlags = 2

	ItemFlagsNoNavDefaultFocus ItemFlags = 4

	ItemFlagsButtonRepeat ItemFlags = 8

	ItemFlagsAutoClosePopups ItemFlags = 16

	ItemFlagsAllowDuplicateId ItemFlags = 32
)

type ItemStatusFlags int32

const (
	ItemStatusFlagsNone ItemStatusFlags = 0

	ItemStatusFlagsHoveredRect ItemStatusFlags = 1

	ItemStatusFlagsHasDisplayRect ItemStatusFlags = 2

	ItemStatusFlagsEdited ItemStatusFlags = 4

	ItemStatusFlagsToggledSelection ItemStatusFlags = 8

	ItemStatusFlagsToggledOpen ItemStatusFlags = 16

	ItemStatusFlagsHasDeactivated ItemStatusFlags = 32

	ItemStatusFlagsDeactivated ItemStatusFlags = 64

	ItemStatusFlagsHoveredWindow ItemStatusFlags = 128

	ItemStatusFlagsVisible ItemStatusFlags = 256

	ItemStatusFlagsHasClipRect ItemStatusFlags = 512

	ItemStatusFlagsHasShortcut ItemStatusFlags = 1024
)

type Key int32

const (
	KeyNone Key = 0

	KeyNamedKeyBEGIN Key = 512

	KeyTab        Key = 512
	KeyLeftArrow  Key = 513
	KeyRightArrow Key = 514
	KeyUpArrow    Key = 515
	KeyDownArrow  Key = 516
	KeyPageUp     Key = 517
	KeyPageDown   Key = 518
	KeyHome       Key = 519
	KeyEnd        Key = 520
	KeyInsert     Key = 521
	KeyDelete     Key = 522
	KeyBackspace  Key = 523
	KeySpace      Key = 524
	KeyEnter      Key = 525
	KeyEscape     Key = 526
	KeyLeftCtrl   Key = 527
	KeyLeftShift  Key = 528
	KeyLeftAlt    Key = 529

	KeyLeftSuper  Key = 530
	KeyRightCtrl  Key = 531
	KeyRightShift Key = 532
	KeyRightAlt   Key = 533
	KeyRightSuper Key = 534
	KeyMenu       Key = 535
	Key0          Key = 536
	Key1          Key = 537
	Key2          Key = 538
	Key3          Key = 539
	Key4          Key = 540
	Key5          Key = 541
	Key6          Key = 542
	Key7          Key = 543
	Key8          Key = 544
	Key9          Key = 545
	KeyA          Key = 546
	KeyB          Key = 547
	KeyC          Key = 548
	KeyD          Key = 549
	KeyE          Key = 550
	KeyF          Key = 551
	KeyG          Key = 552
	KeyH          Key = 553
	KeyI          Key = 554
	KeyJ          Key = 555
	KeyK          Key = 556
	KeyL          Key = 557
	KeyM          Key = 558
	KeyN          Key = 559
	KeyO          Key = 560
	KeyP          Key = 561
	KeyQ          Key = 562
	KeyR          Key = 563
	KeyS          Key = 564
	KeyT          Key = 565
	KeyU          Key = 566
	KeyV          Key = 567
	KeyW          Key = 568
	KeyX          Key = 569
	KeyY          Key = 570
	KeyZ          Key = 571
	KeyF1         Key = 572
	KeyF2         Key = 573
	KeyF3         Key = 574
	KeyF4         Key = 575
	KeyF5         Key = 576
	KeyF6         Key = 577
	KeyF7         Key = 578
	KeyF8         Key = 579
	KeyF9         Key = 580
	KeyF10        Key = 581
	KeyF11        Key = 582
	KeyF12        Key = 583
	KeyF13        Key = 584
	KeyF14        Key = 585
	KeyF15        Key = 586
	KeyF16        Key = 587
	KeyF17        Key = 588
	KeyF18        Key = 589
	KeyF19        Key = 590
	KeyF20        Key = 591
	KeyF21        Key = 592
	KeyF22        Key = 593
	KeyF23        Key = 594
	KeyF24        Key = 595

	KeyApostrophe Key = 596

	KeyComma Key = 597

	KeyMinus Key = 598

	KeyPeriod Key = 599

	KeySlash Key = 600

	KeySemicolon Key = 601

	KeyEqual Key = 602

	KeyLeftBracket Key = 603

	KeyBackslash Key = 604

	KeyRightBracket Key = 605

	KeyGraveAccent    Key = 606
	KeyCapsLock       Key = 607
	KeyScrollLock     Key = 608
	KeyNumLock        Key = 609
	KeyPrintScreen    Key = 610
	KeyPause          Key = 611
	KeyKeypad0        Key = 612
	KeyKeypad1        Key = 613
	KeyKeypad2        Key = 614
	KeyKeypad3        Key = 615
	KeyKeypad4        Key = 616
	KeyKeypad5        Key = 617
	KeyKeypad6        Key = 618
	KeyKeypad7        Key = 619
	KeyKeypad8        Key = 620
	KeyKeypad9        Key = 621
	KeyKeypadDecimal  Key = 622
	KeyKeypadDivide   Key = 623
	KeyKeypadMultiply Key = 624
	KeyKeypadSubtract Key = 625
	KeyKeypadAdd      Key = 626
	KeyKeypadEnter    Key = 627
	KeyKeypadEqual    Key = 628

	KeyAppBack    Key = 629
	KeyAppForward Key = 630

	KeyOem102 Key = 631

	KeyGamepadStart Key = 632

	KeyGamepadBack Key = 633

	KeyGamepadFaceLeft Key = 634

	KeyGamepadFaceRight Key = 635

	KeyGamepadFaceUp Key = 636

	KeyGamepadFaceDown Key = 637

	KeyGamepadDpadLeft Key = 638

	KeyGamepadDpadRight Key = 639

	KeyGamepadDpadUp Key = 640

	KeyGamepadDpadDown Key = 641

	KeyGamepadL1 Key = 642

	KeyGamepadR1 Key = 643

	KeyGamepadL2 Key = 644

	KeyGamepadR2 Key = 645

	KeyGamepadL3 Key = 646

	KeyGamepadR3 Key = 647

	KeyGamepadLStickLeft Key = 648

	KeyGamepadLStickRight Key = 649

	KeyGamepadLStickUp Key = 650

	KeyGamepadLStickDown Key = 651

	KeyGamepadRStickLeft Key = 652

	KeyGamepadRStickRight Key = 653

	KeyGamepadRStickUp Key = 654

	KeyGamepadRStickDown   Key = 655
	KeyMouseLeft           Key = 656
	KeyMouseRight          Key = 657
	KeyMouseMiddle         Key = 658
	KeyMouseX1             Key = 659
	KeyMouseX2             Key = 660
	KeyMouseWheelX         Key = 661
	KeyMouseWheelY         Key = 662
	KeyReservedForModCtrl  Key = 663
	KeyReservedForModShift Key = 664
	KeyReservedForModAlt   Key = 665
	KeyReservedForModSuper Key = 666
	KeyNamedKeyEND         Key = 667
	KeyNamedKeyCOUNT       Key = 155
	ModNone                Key = 0

	ModCtrl Key = 4096

	ModShift Key = 8192

	ModAlt Key = 16384

	ModSuper Key = 32768

	ModMask Key = 61440
)

type LayoutType int32

const (
	LayoutTypeHorizontal LayoutType = 0
	LayoutTypeVertical   LayoutType = 1
)

type ListClipperFlags int32

const (
	ListClipperFlagsNone ListClipperFlags = 0

	ListClipperFlagsNoSetTableRowCounters ListClipperFlags = 1
)

type LocKey int32

const (
	LocKeyVersionStr                    LocKey = 0
	LocKeyTableSizeOne                  LocKey = 1
	LocKeyTableSizeAllFit               LocKey = 2
	LocKeyTableSizeAllDefault           LocKey = 3
	LocKeyTableResetOrder               LocKey = 4
	LocKeyWindowingMainMenuBar          LocKey = 5
	LocKeyWindowingPopup                LocKey = 6
	LocKeyWindowingUntitled             LocKey = 7
	LocKeyOpenLinks                     LocKey = 8
	LocKeyCopyLink                      LocKey = 9
	LocKeyDockingHideTabBar             LocKey = 10
	LocKeyDockingHoldShiftToDock        LocKey = 11
	LocKeyDockingDragToUndockOrMoveNode LocKey = 12
	LocKeyCOUNT                         LocKey = 13
)

type LogFlags int32

const (
	LogFlagsNone            LogFlags = 0
	LogFlagsOutputTTY       LogFlags = 1
	LogFlagsOutputFile      LogFlags = 2
	LogFlagsOutputBuffer    LogFlags = 4
	LogFlagsOutputClipboard LogFlags = 8
	LogFlagsOutputMask      LogFlags = 15
)

type MouseButton int32

const (
	MouseButtonLeft   MouseButton = 0
	MouseButtonRight  MouseButton = 1
	MouseButtonMiddle MouseButton = 2
	MouseButtonCOUNT  MouseButton = 5
)

type MouseCursor int32

const (
	MouseCursorNone  MouseCursor = -1
	MouseCursorArrow MouseCursor = 0

	MouseCursorTextInput MouseCursor = 1

	MouseCursorResizeAll MouseCursor = 2

	MouseCursorResizeNS MouseCursor = 3

	MouseCursorResizeEW MouseCursor = 4

	MouseCursorResizeNESW MouseCursor = 5

	MouseCursorResizeNWSE MouseCursor = 6

	MouseCursorHand MouseCursor = 7

	MouseCursorWait MouseCursor = 8

	MouseCursorProgress MouseCursor = 9

	MouseCursorNotAllowed MouseCursor = 10
	MouseCursorCOUNT      MouseCursor = 11
)

type MouseSource int32

const (
	MouseSourceMouse MouseSource = 0

	MouseSourceTouchScreen MouseSource = 1

	MouseSourcePen   MouseSource = 2
	MouseSourceCOUNT MouseSource = 3
)

type MultiSelectFlags int32

const (
	MultiSelectFlagsNone MultiSelectFlags = 0

	MultiSelectFlagsSingleSelect MultiSelectFlags = 1

	MultiSelectFlagsNoSelectAll MultiSelectFlags = 2

	MultiSelectFlagsNoRangeSelect MultiSelectFlags = 4

	MultiSelectFlagsNoAutoSelect MultiSelectFlags = 8

	MultiSelectFlagsNoAutoClear MultiSelectFlags = 16

	MultiSelectFlagsNoAutoClearOnReselect MultiSelectFlags = 32

	MultiSelectFlagsBoxSelect1d MultiSelectFlags = 64

	MultiSelectFlagsBoxSelect2d MultiSelectFlags = 128

	MultiSelectFlagsBoxSelectNoScroll MultiSelectFlags = 256

	MultiSelectFlagsClearOnEscape MultiSelectFlags = 512

	MultiSelectFlagsClearOnClickVoid MultiSelectFlags = 1024

	MultiSelectFlagsScopeWindow MultiSelectFlags = 2048

	MultiSelectFlagsScopeRect MultiSelectFlags = 4096

	MultiSelectFlagsSelectOnClick MultiSelectFlags = 8192

	MultiSelectFlagsSelectOnClickRelease MultiSelectFlags = 16384

	MultiSelectFlagsNavWrapX MultiSelectFlags = 65536
)

type NavLayer int32

const (
	NavLayerMain NavLayer = 0

	NavLayerMenu  NavLayer = 1
	NavLayerCOUNT NavLayer = 2
)

type NavMoveFlags int32

const (
	NavMoveFlagsNone NavMoveFlags = 0

	NavMoveFlagsLoopX NavMoveFlags = 1
	NavMoveFlagsLoopY NavMoveFlags = 2

	NavMoveFlagsWrapX NavMoveFlags = 4

	NavMoveFlagsWrapY    NavMoveFlags = 8
	NavMoveFlagsWrapMask NavMoveFlags = 15

	NavMoveFlagsAllowCurrentNavId NavMoveFlags = 16

	NavMoveFlagsAlsoScoreVisibleSet NavMoveFlags = 32

	NavMoveFlagsScrollToEdgeY NavMoveFlags = 64
	NavMoveFlagsForwarded     NavMoveFlags = 128

	NavMoveFlagsDebugNoResult NavMoveFlags = 256

	NavMoveFlagsFocusApi NavMoveFlags = 512

	NavMoveFlagsIsTabbing NavMoveFlags = 1024

	NavMoveFlagsIsPageMove NavMoveFlags = 2048

	NavMoveFlagsActivate NavMoveFlags = 4096

	NavMoveFlagsNoSelect NavMoveFlags = 8192

	NavMoveFlagsNoSetNavCursorVisible NavMoveFlags = 16384

	NavMoveFlagsNoClearActiveId NavMoveFlags = 32768
)

type NavRenderCursorFlags int32

const (
	NavRenderCursorFlagsNone NavRenderCursorFlags = 0

	NavRenderCursorFlagsCompact NavRenderCursorFlags = 2

	NavRenderCursorFlagsAlwaysDraw NavRenderCursorFlags = 4
	NavRenderCursorFlagsNoRounding NavRenderCursorFlags = 8
)

type NextItemDataFlags int32

const (
	NextItemDataFlagsNone         NextItemDataFlags = 0
	NextItemDataFlagsHasWidth     NextItemDataFlags = 1
	NextItemDataFlagsHasOpen      NextItemDataFlags = 2
	NextItemDataFlagsHasShortcut  NextItemDataFlags = 4
	NextItemDataFlagsHasRefVal    NextItemDataFlags = 8
	NextItemDataFlagsHasStorageID NextItemDataFlags = 16
)

type NextWindowDataFlags int32

const (
	NextWindowDataFlagsNone              NextWindowDataFlags = 0
	NextWindowDataFlagsHasPos            NextWindowDataFlags = 1
	NextWindowDataFlagsHasSize           NextWindowDataFlags = 2
	NextWindowDataFlagsHasContentSize    NextWindowDataFlags = 4
	NextWindowDataFlagsHasCollapsed      NextWindowDataFlags = 8
	NextWindowDataFlagsHasSizeConstraint NextWindowDataFlags = 16
	NextWindowDataFlagsHasFocus          NextWindowDataFlags = 32
	NextWindowDataFlagsHasBgAlpha        NextWindowDataFlags = 64
	NextWindowDataFlagsHasScroll         NextWindowDataFlags = 128
	NextWindowDataFlagsHasWindowFlags    NextWindowDataFlags = 256
	NextWindowDataFlagsHasChildFlags     NextWindowDataFlags = 512
	NextWindowDataFlagsHasRefreshPolicy  NextWindowDataFlags = 1024
	NextWindowDataFlagsHasViewport       NextWindowDataFlags = 2048
	NextWindowDataFlagsHasDock           NextWindowDataFlags = 4096
	NextWindowDataFlagsHasWindowClass    NextWindowDataFlags = 8192
)

type OldColumnFlags int32

const (
	OldColumnFlagsNone OldColumnFlags = 0

	OldColumnFlagsNoBorder OldColumnFlags = 1

	OldColumnFlagsNoResize OldColumnFlags = 2

	OldColumnFlagsNoPreserveWidths OldColumnFlags = 4

	OldColumnFlagsNoForceWithinWindow OldColumnFlags = 8

	OldColumnFlagsGrowParentContentsSize OldColumnFlags = 16
)

type PlotType int32

const (
	PlotTypeLines     PlotType = 0
	PlotTypeHistogram PlotType = 1
)

type PopupFlags int32

const (
	PopupFlagsNone PopupFlags = 0

	PopupFlagsMouseButtonLeft PopupFlags = 0

	PopupFlagsMouseButtonRight PopupFlags = 1

	PopupFlagsMouseButtonMiddle  PopupFlags = 2
	PopupFlagsMouseButtonMask    PopupFlags = 31
	PopupFlagsMouseButtonDefault PopupFlags = 1

	PopupFlagsNoReopen PopupFlags = 32

	PopupFlagsNoOpenOverExistingPopup PopupFlags = 128

	PopupFlagsNoOpenOverItems PopupFlags = 256

	PopupFlagsAnyPopupId PopupFlags = 1024

	PopupFlagsAnyPopupLevel PopupFlags = 2048
	PopupFlagsAnyPopup      PopupFlags = 3072
)

type PopupPositionPolicy int32

const (
	PopupPositionPolicyDefault  PopupPositionPolicy = 0
	PopupPositionPolicyComboBox PopupPositionPolicy = 1
	PopupPositionPolicyTooltip  PopupPositionPolicy = 2
)

type ScrollFlags int32

const (
	ScrollFlagsNone ScrollFlags = 0

	ScrollFlagsKeepVisibleEdgeX ScrollFlags = 1

	ScrollFlagsKeepVisibleEdgeY ScrollFlags = 2

	ScrollFlagsKeepVisibleCenterX ScrollFlags = 4

	ScrollFlagsKeepVisibleCenterY ScrollFlags = 8

	ScrollFlagsAlwaysCenterX ScrollFlags = 16

	ScrollFlagsAlwaysCenterY ScrollFlags = 32

	ScrollFlagsNoScrollParent ScrollFlags = 64
	ScrollFlagsMaskX          ScrollFlags = 21
	ScrollFlagsMaskY          ScrollFlags = 42
)

type SelectableFlagsPrivate int32

const (
	SelectableFlagsNoHoldingActiveID SelectableFlagsPrivate = 1048576

	SelectableFlagsSelectOnClick SelectableFlagsPrivate = 4194304

	SelectableFlagsSelectOnRelease SelectableFlagsPrivate = 8388608

	SelectableFlagsSpanAvailWidth SelectableFlagsPrivate = 16777216

	SelectableFlagsSetNavIdOnHover SelectableFlagsPrivate = 33554432

	SelectableFlagsNoPadWithHalfSpacing SelectableFlagsPrivate = 67108864

	SelectableFlagsNoSetKeyOwner SelectableFlagsPrivate = 134217728
)

type SelectableFlags int32

const (
	SelectableFlagsNone SelectableFlags = 0

	SelectableFlagsNoAutoClosePopups SelectableFlags = 1

	SelectableFlagsSpanAllColumns SelectableFlags = 2

	SelectableFlagsAllowDoubleClick SelectableFlags = 4

	SelectableFlagsDisabled SelectableFlags = 8

	SelectableFlagsAllowOverlap SelectableFlags = 16

	SelectableFlagsHighlight SelectableFlags = 32

	SelectableFlagsSelectOnNav SelectableFlags = 64
)

type SelectionRequestType int32

const (
	SelectionRequestTypeNone SelectionRequestType = 0

	SelectionRequestTypeSetAll SelectionRequestType = 1

	SelectionRequestTypeSetRange SelectionRequestType = 2
)

type SeparatorFlags int32

const (
	SeparatorFlagsNone SeparatorFlags = 0

	SeparatorFlagsHorizontal SeparatorFlags = 1
	SeparatorFlagsVertical   SeparatorFlags = 2

	SeparatorFlagsSpanAllColumns SeparatorFlags = 4
)

type SliderFlagsPrivate int32

const (
	SliderFlagsVertical SliderFlagsPrivate = 1048576

	SliderFlagsReadOnly SliderFlagsPrivate = 2097152
)

type SliderFlags int32

const (
	SliderFlagsNone SliderFlags = 0

	SliderFlagsLogarithmic SliderFlags = 32

	SliderFlagsNoRoundToFormat SliderFlags = 64

	SliderFlagsNoInput SliderFlags = 128

	SliderFlagsWrapAround SliderFlags = 256

	SliderFlagsClampOnInput SliderFlags = 512

	SliderFlagsClampZeroRange SliderFlags = 1024

	SliderFlagsNoSpeedTweaks SliderFlags = 2048
	SliderFlagsAlwaysClamp   SliderFlags = 1536

	SliderFlagsInvalidMask SliderFlags = 1879048207
)

type SortDirection int32

const (
	SortDirectionNone SortDirection = 0

	SortDirectionAscending SortDirection = 1

	SortDirectionDescending SortDirection = 2
)

type StyleVar int32

const (
	StyleVarAlpha StyleVar = 0

	StyleVarDisabledAlpha StyleVar = 1

	StyleVarWindowPadding StyleVar = 2

	StyleVarWindowRounding StyleVar = 3

	StyleVarWindowBorderSize StyleVar = 4

	StyleVarWindowMinSize StyleVar = 5

	StyleVarWindowTitleAlign StyleVar = 6

	StyleVarChildRounding StyleVar = 7

	StyleVarChildBorderSize StyleVar = 8

	StyleVarPopupRounding StyleVar = 9

	StyleVarPopupBorderSize StyleVar = 10

	StyleVarFramePadding StyleVar = 11

	StyleVarFrameRounding StyleVar = 12

	StyleVarFrameBorderSize StyleVar = 13

	StyleVarItemSpacing StyleVar = 14

	StyleVarItemInnerSpacing StyleVar = 15

	StyleVarIndentSpacing StyleVar = 16

	StyleVarCellPadding StyleVar = 17

	StyleVarScrollbarSize StyleVar = 18

	StyleVarScrollbarRounding StyleVar = 19

	StyleVarScrollbarPadding StyleVar = 20

	StyleVarGrabMinSize StyleVar = 21

	StyleVarGrabRounding StyleVar = 22

	StyleVarImageBorderSize StyleVar = 23

	StyleVarTabRounding StyleVar = 24

	StyleVarTabBorderSize StyleVar = 25

	StyleVarTabMinWidthBase StyleVar = 26

	StyleVarTabMinWidthShrink StyleVar = 27

	StyleVarTabBarBorderSize StyleVar = 28

	StyleVarTabBarOverlineSize StyleVar = 29

	StyleVarTableAngledHeadersAngle StyleVar = 30

	StyleVarTableAngledHeadersTextAlign StyleVar = 31

	StyleVarTreeLinesSize StyleVar = 32

	StyleVarTreeLinesRounding StyleVar = 33

	StyleVarButtonTextAlign StyleVar = 34

	StyleVarSelectableTextAlign StyleVar = 35

	StyleVarSeparatorTextBorderSize StyleVar = 36

	StyleVarSeparatorTextAlign StyleVar = 37

	StyleVarSeparatorTextPadding StyleVar = 38

	StyleVarDockingSeparatorSize StyleVar = 39
	StyleVarCOUNT                StyleVar = 40
)

type TabBarFlagsPrivate int32

const (
	TabBarFlagsDockNode  TabBarFlagsPrivate = 1048576
	TabBarFlagsIsFocused TabBarFlagsPrivate = 2097152

	TabBarFlagsSaveSettings TabBarFlagsPrivate = 4194304
)

type TabBarFlags int32

const (
	TabBarFlagsNone TabBarFlags = 0

	TabBarFlagsReorderable TabBarFlags = 1

	TabBarFlagsAutoSelectNewTabs TabBarFlags = 2

	TabBarFlagsTabListPopupButton TabBarFlags = 4

	TabBarFlagsNoCloseWithMiddleMouseButton TabBarFlags = 8

	TabBarFlagsNoTabListScrollingButtons TabBarFlags = 16

	TabBarFlagsNoTooltip TabBarFlags = 32

	TabBarFlagsDrawSelectedOverline TabBarFlags = 64

	TabBarFlagsFittingPolicyMixed TabBarFlags = 128

	TabBarFlagsFittingPolicyShrink TabBarFlags = 256

	TabBarFlagsFittingPolicyScroll  TabBarFlags = 512
	TabBarFlagsFittingPolicyMask    TabBarFlags = 896
	TabBarFlagsFittingPolicyDefault TabBarFlags = 128
)

type TabItemFlagsPrivate int32

const (
	TabItemFlagsSectionMask TabItemFlagsPrivate = 192

	TabItemFlagsNoCloseButton TabItemFlagsPrivate = 1048576

	TabItemFlagsButton TabItemFlagsPrivate = 2097152

	TabItemFlagsInvisible TabItemFlagsPrivate = 4194304

	TabItemFlagsUnsorted TabItemFlagsPrivate = 8388608
)

type TabItemFlags int32

const (
	TabItemFlagsNone TabItemFlags = 0

	TabItemFlagsUnsavedDocument TabItemFlags = 1

	TabItemFlagsSetSelected TabItemFlags = 2

	TabItemFlagsNoCloseWithMiddleMouseButton TabItemFlags = 4

	TabItemFlagsNoPushId TabItemFlags = 8

	TabItemFlagsNoTooltip TabItemFlags = 16

	TabItemFlagsNoReorder TabItemFlags = 32

	TabItemFlagsLeading TabItemFlags = 64

	TabItemFlagsTrailing TabItemFlags = 128

	TabItemFlagsNoAssumedClosure TabItemFlags = 256
)

type TableBgTarget int32

const (
	TableBgTargetNone TableBgTarget = 0

	TableBgTargetRowBg0 TableBgTarget = 1

	TableBgTargetRowBg1 TableBgTarget = 2

	TableBgTargetCellBg TableBgTarget = 3
)

type TableColumnFlags int32

const (
	TableColumnFlagsNone TableColumnFlags = 0

	TableColumnFlagsDisabled TableColumnFlags = 1

	TableColumnFlagsDefaultHide TableColumnFlags = 2

	TableColumnFlagsDefaultSort TableColumnFlags = 4

	TableColumnFlagsWidthStretch TableColumnFlags = 8

	TableColumnFlagsWidthFixed TableColumnFlags = 16

	TableColumnFlagsNoResize TableColumnFlags = 32

	TableColumnFlagsNoReorder TableColumnFlags = 64

	TableColumnFlagsNoHide TableColumnFlags = 128

	TableColumnFlagsNoClip TableColumnFlags = 256

	TableColumnFlagsNoSort TableColumnFlags = 512

	TableColumnFlagsNoSortAscending TableColumnFlags = 1024

	TableColumnFlagsNoSortDescending TableColumnFlags = 2048

	TableColumnFlagsNoHeaderLabel TableColumnFlags = 4096

	TableColumnFlagsNoHeaderWidth TableColumnFlags = 8192

	TableColumnFlagsPreferSortAscending TableColumnFlags = 16384

	TableColumnFlagsPreferSortDescending TableColumnFlags = 32768

	TableColumnFlagsIndentEnable TableColumnFlags = 65536

	TableColumnFlagsIndentDisable TableColumnFlags = 131072

	TableColumnFlagsAngledHeader TableColumnFlags = 262144

	TableColumnFlagsIsEnabled TableColumnFlags = 16777216

	TableColumnFlagsIsVisible TableColumnFlags = 33554432

	TableColumnFlagsIsSorted TableColumnFlags = 67108864

	TableColumnFlagsIsHovered  TableColumnFlags = 134217728
	TableColumnFlagsWidthMask  TableColumnFlags = 24
	TableColumnFlagsIndentMask TableColumnFlags = 196608
	TableColumnFlagsStatusMask TableColumnFlags = 251658240

	TableColumnFlagsNoDirectResize TableColumnFlags = 1073741824
)

type TableFlags int32

const (
	TableFlagsNone TableFlags = 0

	TableFlagsResizable TableFlags = 1

	TableFlagsReorderable TableFlags = 2

	TableFlagsHideable TableFlags = 4

	TableFlagsSortable TableFlags = 8

	TableFlagsNoSavedSettings TableFlags = 16

	TableFlagsContextMenuInBody TableFlags = 32

	TableFlagsRowBg TableFlags = 64

	TableFlagsBordersInnerH TableFlags = 128

	TableFlagsBordersOuterH TableFlags = 256

	TableFlagsBordersInnerV TableFlags = 512

	TableFlagsBordersOuterV TableFlags = 1024

	TableFlagsBordersH TableFlags = 384

	TableFlagsBordersV TableFlags = 1536

	TableFlagsBordersInner TableFlags = 640

	TableFlagsBordersOuter TableFlags = 1280

	TableFlagsBorders TableFlags = 1920

	TableFlagsNoBordersInBody TableFlags = 2048

	TableFlagsNoBordersInBodyUntilResize TableFlags = 4096

	TableFlagsSizingFixedFit TableFlags = 8192

	TableFlagsSizingFixedSame TableFlags = 16384

	TableFlagsSizingStretchProp TableFlags = 24576

	TableFlagsSizingStretchSame TableFlags = 32768

	TableFlagsNoHostExtendX TableFlags = 65536

	TableFlagsNoHostExtendY TableFlags = 131072

	TableFlagsNoKeepColumnsVisible TableFlags = 262144

	TableFlagsPreciseWidths TableFlags = 524288

	TableFlagsNoClip TableFlags = 1048576

	TableFlagsPadOuterX TableFlags = 2097152

	TableFlagsNoPadOuterX TableFlags = 4194304

	TableFlagsNoPadInnerX TableFlags = 8388608

	TableFlagsScrollX TableFlags = 16777216

	TableFlagsScrollY TableFlags = 33554432

	TableFlagsSortMulti TableFlags = 67108864

	TableFlagsSortTristate TableFlags = 134217728

	TableFlagsHighlightHoveredColumn TableFlags = 268435456
	TableFlagsSizingMask             TableFlags = 57344
)

type TableRowFlags int32

const (
	TableRowFlagsNone TableRowFlags = 0

	TableRowFlagsHeaders TableRowFlags = 1
)

type TextFlags int32

const (
	TextFlagsNone                       TextFlags = 0
	TextFlagsNoWidthForLargeClippedText TextFlags = 1
)

type TooltipFlags int32

const (
	TooltipFlagsNone TooltipFlags = 0

	TooltipFlagsOverridePrevious TooltipFlags = 2
)

type TreeNodeFlagsPrivate int32

const (
	TreeNodeFlagsNoNavFocus TreeNodeFlagsPrivate = 134217728

	TreeNodeFlagsClipLabelForTrailingButton TreeNodeFlagsPrivate = 268435456

	TreeNodeFlagsUpsideDownArrow TreeNodeFlagsPrivate = 536870912
	TreeNodeFlagsOpenOnMask      TreeNodeFlagsPrivate = 192
	TreeNodeFlagsDrawLinesMask   TreeNodeFlagsPrivate = 1835008
)

type TreeNodeFlags int32

const (
	TreeNodeFlagsNone TreeNodeFlags = 0

	TreeNodeFlagsSelected TreeNodeFlags = 1

	TreeNodeFlagsFramed TreeNodeFlags = 2

	TreeNodeFlagsAllowOverlap TreeNodeFlags = 4

	TreeNodeFlagsNoTreePushOnOpen TreeNodeFlags = 8

	TreeNodeFlagsNoAutoOpenOnLog TreeNodeFlags = 16

	TreeNodeFlagsDefaultOpen TreeNodeFlags = 32

	TreeNodeFlagsOpenOnDoubleClick TreeNodeFlags = 64

	TreeNodeFlagsOpenOnArrow TreeNodeFlags = 128

	TreeNodeFlagsLeaf TreeNodeFlags = 256

	TreeNodeFlagsBullet TreeNodeFlags = 512

	TreeNodeFlagsFramePadding TreeNodeFlags = 1024

	TreeNodeFlagsSpanAvailWidth TreeNodeFlags = 2048

	TreeNodeFlagsSpanFullWidth TreeNodeFlags = 4096

	TreeNodeFlagsSpanLabelWidth TreeNodeFlags = 8192

	TreeNodeFlagsSpanAllColumns TreeNodeFlags = 16384

	TreeNodeFlagsLabelSpanAllColumns TreeNodeFlags = 32768

	TreeNodeFlagsNavLeftJumpsToParent TreeNodeFlags = 131072
	TreeNodeFlagsCollapsingHeader     TreeNodeFlags = 26

	TreeNodeFlagsDrawLinesNone TreeNodeFlags = 262144

	TreeNodeFlagsDrawLinesFull TreeNodeFlags = 524288

	TreeNodeFlagsDrawLinesToNodes TreeNodeFlags = 1048576
)

type TypingSelectFlags int32

const (
	TypingSelectFlagsNone TypingSelectFlags = 0

	TypingSelectFlagsAllowBackspace TypingSelectFlags = 1

	TypingSelectFlagsAllowSingleCharMode TypingSelectFlags = 2
)

type ViewportFlags int32

const (
	ViewportFlagsNone ViewportFlags = 0

	ViewportFlagsIsPlatformWindow ViewportFlags = 1

	ViewportFlagsIsPlatformMonitor ViewportFlags = 2

	ViewportFlagsOwnedByApp ViewportFlags = 4

	ViewportFlagsNoDecoration ViewportFlags = 8

	ViewportFlagsNoTaskBarIcon ViewportFlags = 16

	ViewportFlagsNoFocusOnAppearing ViewportFlags = 32

	ViewportFlagsNoFocusOnClick ViewportFlags = 64

	ViewportFlagsNoInputs ViewportFlags = 128

	ViewportFlagsNoRendererClear ViewportFlags = 256

	ViewportFlagsNoAutoMerge ViewportFlags = 512

	ViewportFlagsTopMost ViewportFlags = 1024

	ViewportFlagsCanHostOtherWindows ViewportFlags = 2048

	ViewportFlagsIsMinimized ViewportFlags = 4096

	ViewportFlagsIsFocused ViewportFlags = 8192
)

type WindowDockStyleCol int32

const (
	WindowDockStyleColText                      WindowDockStyleCol = 0
	WindowDockStyleColTabHovered                WindowDockStyleCol = 1
	WindowDockStyleColTabFocused                WindowDockStyleCol = 2
	WindowDockStyleColTabSelected               WindowDockStyleCol = 3
	WindowDockStyleColTabSelectedOverline       WindowDockStyleCol = 4
	WindowDockStyleColTabDimmed                 WindowDockStyleCol = 5
	WindowDockStyleColTabDimmedSelected         WindowDockStyleCol = 6
	WindowDockStyleColTabDimmedSelectedOverline WindowDockStyleCol = 7
	WindowDockStyleColCOUNT                     WindowDockStyleCol = 8
)

type WindowFlags int32

const (
	WindowFlagsNone WindowFlags = 0

	WindowFlagsNoTitleBar WindowFlags = 1

	WindowFlagsNoResize WindowFlags = 2

	WindowFlagsNoMove WindowFlags = 4

	WindowFlagsNoScrollbar WindowFlags = 8

	WindowFlagsNoScrollWithMouse WindowFlags = 16

	WindowFlagsNoCollapse WindowFlags = 32

	WindowFlagsAlwaysAutoResize WindowFlags = 64

	WindowFlagsNoBackground WindowFlags = 128

	WindowFlagsNoSavedSettings WindowFlags = 256

	WindowFlagsNoMouseInputs WindowFlags = 512

	WindowFlagsMenuBar WindowFlags = 1024

	WindowFlagsHorizontalScrollbar WindowFlags = 2048

	WindowFlagsNoFocusOnAppearing WindowFlags = 4096

	WindowFlagsNoBringToFrontOnFocus WindowFlags = 8192

	WindowFlagsAlwaysVerticalScrollbar WindowFlags = 16384

	WindowFlagsAlwaysHorizontalScrollbar WindowFlags = 32768

	WindowFlagsNoNavInputs WindowFlags = 65536

	WindowFlagsNoNavFocus WindowFlags = 131072

	WindowFlagsUnsavedDocument WindowFlags = 262144

	WindowFlagsNoDocking    WindowFlags = 524288
	WindowFlagsNoNav        WindowFlags = 196608
	WindowFlagsNoDecoration WindowFlags = 43
	WindowFlagsNoInputs     WindowFlags = 197120

	WindowFlagsDockNodeHost WindowFlags = 8388608

	WindowFlagsChildWindow WindowFlags = 16777216

	WindowFlagsTooltip WindowFlags = 33554432

	WindowFlagsPopup WindowFlags = 67108864

	WindowFlagsModal WindowFlags = 134217728

	WindowFlagsChildMenu WindowFlags = 268435456
)

type WindowRefreshFlags int32

const (
	WindowRefreshFlagsNone WindowRefreshFlags = 0

	WindowRefreshFlagsTryToAvoidRefresh WindowRefreshFlags = 1

	WindowRefreshFlagsRefreshOnHover WindowRefreshFlags = 2

	WindowRefreshFlagsRefreshOnFocus WindowRefreshFlags = 4
)

type TextureFormat int32

const (
	TextureFormatRGBA32 TextureFormat = 0

	TextureFormatAlpha8 TextureFormat = 1
)

type TextureStatus int32

const (
	TextureStatusOK TextureStatus = 0

	TextureStatusDestroyed TextureStatus = 1

	TextureStatusWantCreate TextureStatus = 2

	TextureStatusWantUpdates TextureStatus = 3

	TextureStatusWantDestroy TextureStatus = 4
)

type (
	Wchar uint32
)

type Vec2 struct {
	X float32
	Y float32
}

func NewVec2(x, y float32) (r0 Vec2) { return }

func (i *Vec2) FromC(vec2Any unsafe.Pointer) (r0 *Vec2) { return }

func (i Vec2) ToC() (r0 native_ImVec2) { return }

type Vec4 struct {
	X float32
	Y float32
	Z float32
	W float32
}

func NewVec4(r, g, b, a float32) (r0 Vec4) { return }

func (i *Vec4) FromC(vec4Any unsafe.Pointer) (r0 *Vec4) { return }

func (i Vec4) ToC() (r0 native_ImVec4) { return }

type Color struct {
	FieldValue Vec4
}

func NewColor(r, g, b, a float32) (r0 Color) { return }

func NewColorFromPacked(v uint32) (r0 Color) { return }

func NewColorFromColor(c color.Color) (r0 Color) { return }

func (i *Color) FromC(colAny unsafe.Pointer) (r0 *Color) { return }

func (i Color) ToC() (r0 native_ImColor) { return }

func (i Color) Pack() (r0 uint32) { return }

func (i Color) Color() (r0 color.Color) { return }

type Rect struct {
	Min Vec2
	Max Vec2
}

func (i *Rect) FromC(rectAny unsafe.Pointer) (r0 *Rect) { return }

func (r *Rect) ToC() (r0 native_ImRect) { return }

func (self *BitVector) InternalClear() {}

func (self *BitVector) InternalClearBit(n int32) {}

func (self *BitVector) InternalCreate(sz int32) {}

func (self *BitVector) InternalSetBit(n int32) {}

func (self *BitVector) InternalTestBit(n int32) (r0 bool) { return }

func ColorHSVV(h, s, v, a float32) (r0 Color) { return }

func (self *Color) SetHSVV(h, s, v, a float32) {}

func (self *Color) Destroy() {}

func (self *DrawCmd) TexID() (r0 TextureID) { return }

func NewDrawCmd() (r0 *DrawCmd) { return }

func (self *DrawCmd) Destroy() {}

func InternalNewDrawDataBuilder() (r0 *DrawDataBuilder) { return }

func (self *DrawDataBuilder) InternalDestroy() {}

func (self *DrawData) AddDrawList(draw_list *DrawList) {}

func (self *DrawData) Clear() {}

func (self *DrawData) DeIndexAllBuffers() {}

func NewDrawData() (r0 *DrawData) { return }

func (self *DrawData) ScaleClipRects(fb_scale Vec2) {}

func (self *DrawData) Destroy() {}

func InternalNewDrawListSharedData() (r0 *DrawListSharedData) { return }

func (self *DrawListSharedData) InternalSetCircleTessellationMaxError(max_error float32) {}

func (self *DrawListSharedData) InternalDestroy() {}

func (self *DrawListSplitter) Clear() {}

func (self *DrawListSplitter) ClearFreeMemory() {}

func NewDrawListSplitter() (r0 *DrawListSplitter) { return }

func (self *DrawListSplitter) Merge(draw_list *DrawList) {}

func (self *DrawListSplitter) SetCurrentChannel(draw_list *DrawList, channel_idx int32) {}

func (self *DrawListSplitter) Split(draw_list *DrawList, count int32) {}

func (self *DrawListSplitter) Destroy() {}

func (self *DrawList) AddBezierCubicV(p1, p2, p3, p4 Vec2, col uint32, thickness float32, num_segments int32) {
}

func (self *DrawList) AddBezierQuadraticV(p1, p2, p3 Vec2, col uint32, thickness float32, num_segments int32) {
}

func (self *DrawList) AddCallbackV(callback DrawCallback, userdata uintptr, userdata_size uint64) {}

func (self *DrawList) AddCircleV(center Vec2, radius float32, col uint32, num_segments int32, thickness float32) {
}

func (self *DrawList) AddCircleFilledV(center Vec2, radius float32, col uint32, num_segments int32) {}

func (self *DrawList) AddConcavePolyFilled(points *Vec2, num_points int32, col uint32) {}

func (self *DrawList) AddConvexPolyFilled(points *Vec2, num_points int32, col uint32) {}

func (self *DrawList) AddDrawCmd() {}

func (self *DrawList) AddEllipseV(center, radius Vec2, col uint32, rot float32, num_segments int32, thickness float32) {
}

func (self *DrawList) AddEllipseFilledV(center, radius Vec2, col uint32, rot float32, num_segments int32) {
}

func (self *DrawList) AddImageV(tex_ref TextureRef, p_min, p_max, uv_min, uv_max Vec2, col uint32) {}

func (self *DrawList) AddImageQuadV(tex_ref TextureRef, p1, p2, p3, p4, uv1, uv2, uv3, uv4 Vec2, col uint32) {
}

func (self *DrawList) AddImageRoundedV(tex_ref TextureRef, p_min, p_max, uv_min, uv_max Vec2, col uint32, rounding float32, flags DrawFlags) {
}

func (self *DrawList) AddLineV(p1, p2 Vec2, col uint32, thickness float32) {}

func (self *DrawList) AddNgonV(center Vec2, radius float32, col uint32, num_segments int32, thickness float32) {
}

func (self *DrawList) AddNgonFilled(center Vec2, radius float32, col uint32, num_segments int32) {}

func (self *DrawList) AddPolyline(points *Vec2, num_points int32, col uint32, flags DrawFlags, thickness float32) {
}

func (self *DrawList) AddQuadV(p1, p2, p3, p4 Vec2, col uint32, thickness float32) {}

func (self *DrawList) AddQuadFilled(p1, p2, p3, p4 Vec2, col uint32) {}

func (self *DrawList) AddRectV(p_min, p_max Vec2, col uint32, rounding float32, flags DrawFlags, thickness float32) {
}

func (self *DrawList) AddRectFilledV(p_min, p_max Vec2, col uint32, rounding float32, flags DrawFlags) {
}

func (self *DrawList) AddRectFilledMultiColor(p_min, p_max Vec2, col_upr_left, col_upr_right, col_bot_right, col_bot_left uint32) {
}

func (self *DrawList) AddTextFontPtrV(font *Font, font_size float32, pos Vec2, col uint32, text_begin string, wrap_width float32, cpu_fine_clip_rect *Vec4) {
}

func (self *DrawList) AddTextVec2V(pos Vec2, col uint32, text_begin string) {}

func (self *DrawList) AddTriangleV(p1, p2, p3 Vec2, col uint32, thickness float32) {}

func (self *DrawList) AddTriangleFilled(p1, p2, p3 Vec2, col uint32) {}

func (self *DrawList) ChannelsMerge() {}

func (self *DrawList) ChannelsSetCurrent(n int32) {}

func (self *DrawList) ChannelsSplit(count int32) {}

func (self *DrawList) CloneOutput() (r0 *DrawList) { return }

func (self *DrawList) ClipRectMax() (r0 Vec2) { return }

func (self *DrawList) ClipRectMin() (r0 Vec2) { return }

func NewDrawList(shared_data *DrawListSharedData) (r0 *DrawList) { return }

func (self *DrawList) PathArcToV(center Vec2, radius, a_min, a_max float32, num_segments int32) {}

func (self *DrawList) PathArcToFast(center Vec2, radius float32, a_min_of_12, a_max_of_12 int32) {}

func (self *DrawList) PathBezierCubicCurveToV(p2, p3, p4 Vec2, num_segments int32) {}

func (self *DrawList) PathBezierQuadraticCurveToV(p2, p3 Vec2, num_segments int32) {}

func (self *DrawList) PathClear() {}

func (self *DrawList) PathEllipticalArcToV(center, radius Vec2, rot, a_min, a_max float32, num_segments int32) {
}

func (self *DrawList) PathFillConcave(col uint32) {}

func (self *DrawList) PathFillConvex(col uint32) {}

func (self *DrawList) PathLineTo(pos Vec2) {}

func (self *DrawList) PathLineToMergeDuplicate(pos Vec2) {}

func (self *DrawList) PathRectV(rect_min, rect_max Vec2, rounding float32, flags DrawFlags) {}

func (self *DrawList) PathStrokeV(col uint32, flags DrawFlags, thickness float32) {}

func (self *DrawList) PopClipRect() {}

func (self *DrawList) PopTexture() {}

func (self *DrawList) PrimQuadUV(a, b, c, d, uv_a, uv_b, uv_c, uv_d Vec2, col uint32) {}

func (self *DrawList) PrimRect(a, b Vec2, col uint32) {}

func (self *DrawList) PrimRectUV(a, b, uv_a, uv_b Vec2, col uint32) {}

func (self *DrawList) PrimReserve(idx_count, vtx_count int32) {}

func (self *DrawList) PrimUnreserve(idx_count, vtx_count int32) {}

func (self *DrawList) PrimVtx(pos, uv Vec2, col uint32) {}

func (self *DrawList) PrimWriteIdx(idx DrawIdx) {}

func (self *DrawList) PrimWriteVtx(pos, uv Vec2, col uint32) {}

func (self *DrawList) PushClipRectV(clip_rect_min, clip_rect_max Vec2, intersect_with_current_clip_rect bool) {
}

func (self *DrawList) PushClipRectFullScreen() {}

func (self *DrawList) PushTexture(tex_ref TextureRef) {}

func (self *DrawList) CalcCircleAutoSegmentCount(radius float32) (r0 int32) { return }

func (self *DrawList) ClearFreeMemory() {}

func (self *DrawList) OnChangedClipRect() {}

func (self *DrawList) OnChangedTexture() {}

func (self *DrawList) OnChangedVtxOffset() {}

func (self *DrawList) PathArcToFastEx(center Vec2, radius float32, a_min_sample, a_max_sample, a_step int32) {
}

func (self *DrawList) PathArcToN(center Vec2, radius, a_min, a_max float32, num_segments int32) {}

func (self *DrawList) PopUnusedDrawCmd() {}

func (self *DrawList) ResetForNewFrame() {}

func (self *DrawList) SetDrawListSharedData(data *DrawListSharedData) {}

func (self *DrawList) SetTexture(tex_ref TextureRef) {}

func (self *DrawList) TryMergeDrawCmds() {}

func (self *DrawList) Destroy() {}

func InternalNewFontAtlasBuilder() (r0 *FontAtlasBuilder) { return }

func (self *FontAtlasBuilder) InternalDestroy() {}

func NewFontAtlasRect() (r0 *FontAtlasRect) { return }

func (self *FontAtlasRect) Destroy() {}

func (self *FontAtlas) AddCustomRectV(width, height int32, out_r *FontAtlasRect) (r0 FontAtlasRectId) {
	return
}

func (self *FontAtlas) AddFont(font_cfg *FontConfig) (r0 *Font) { return }

func (self *FontAtlas) AddFontDefaultV(font_cfg *FontConfig) (r0 *Font) { return }

func (self *FontAtlas) AddFontFromFileTTFV(filename string, size_pixels float32, font_cfg *FontConfig, glyph_ranges *Wchar) (r0 *Font) {
	return
}

func (self *FontAtlas) AddFontFromMemoryCompressedBase85TTFV(compressed_font_data_base85 string, size_pixels float32, font_cfg *FontConfig, glyph_ranges *Wchar) (r0 *Font) {
	return
}

func (self *FontAtlas) AddFontFromMemoryCompressedTTFV(compressed_font_data uintptr, compressed_font_data_size int32, size_pixels float32, font_cfg *FontConfig, glyph_ranges *Wchar) (r0 *Font) {
	return
}

func (self *FontAtlas) AddFontFromMemoryTTFV(font_data uintptr, font_data_size int32, size_pixels float32, font_cfg *FontConfig, glyph_ranges *Wchar) (r0 *Font) {
	return
}

func (self *FontAtlas) Clear() {}

func (self *FontAtlas) ClearFonts() {}

func (self *FontAtlas) ClearInputData() {}

func (self *FontAtlas) ClearTexData() {}

func (self *FontAtlas) CompactCache() {}

func (self *FontAtlas) CustomRect(id FontAtlasRectId, out_r *FontAtlasRect) (r0 bool) { return }

func (self *FontAtlas) GlyphRangesDefault() (r0 *Wchar) { return }

func NewFontAtlas() (r0 *FontAtlas) { return }

func (self *FontAtlas) RemoveCustomRect(id FontAtlasRectId) {}

func (self *FontAtlas) RemoveFont(font *Font) {}

func (self *FontAtlas) SetFontLoader(font_loader *FontLoader) {}

func (self *FontAtlas) Destroy() {}

func (self *FontBaked) ClearOutputData() {}

func (self *FontBaked) FindGlyph(c Wchar) (r0 *FontGlyph) { return }

func (self *FontBaked) FindGlyphNoFallback(c Wchar) (r0 *FontGlyph) { return }

func (self *FontBaked) CharAdvance(c Wchar) (r0 float32) { return }

func NewFontBaked() (r0 *FontBaked) { return }

func (self *FontBaked) IsGlyphLoaded(c Wchar) (r0 bool) { return }

func (self *FontBaked) Destroy() {}

func NewFontConfig() (r0 *FontConfig) { return }

func (self *FontConfig) Destroy() {}

func (self *FontGlyphRangesBuilder) AddChar(c Wchar) {}

func (self *FontGlyphRangesBuilder) AddRanges(ranges *Wchar) {}

func (self *FontGlyphRangesBuilder) AddTextV(text string) {}

func (self *FontGlyphRangesBuilder) Clear() {}

func (self *FontGlyphRangesBuilder) Bit(n uint64) (r0 bool) { return }

func NewFontGlyphRangesBuilder() (r0 *FontGlyphRangesBuilder) { return }

func (self *FontGlyphRangesBuilder) SetBit(n uint64) {}

func (self *FontGlyphRangesBuilder) Destroy() {}

func NewFontGlyph() (r0 *FontGlyph) { return }

func (self *FontGlyph) Destroy() {}

func InternalNewFontLoader() (r0 *FontLoader) { return }

func (self *FontLoader) InternalDestroy() {}

func (self *Font) AddRemapChar(from_codepoint, to_codepoint Wchar) {}

func (self *Font) CalcTextSizeAV(size, max_width, wrap_width float32, text_begin string, out_remaining []string) (r0 Vec2) {
	return
}

func (self *Font) CalcWordWrapPosition(size float32, text string, wrap_width float32) (r0 string) {
	return
}

func (self *Font) ClearOutputData() {}

func (self *Font) DebugName() (r0 string) { return }

func (self *Font) FontBakedV(font_size, density float32) (r0 *FontBaked) { return }

func NewFont() (r0 *Font) { return }

func (self *Font) IsGlyphInFont(c Wchar) (r0 bool) { return }

func (self *Font) IsGlyphRangeUnused(c_begin, c_last uint32) (r0 bool) { return }

func (self *Font) IsLoaded() (r0 bool) { return }

func (self *Font) RenderCharV(draw_list *DrawList, size float32, pos Vec2, col uint32, c Wchar, cpu_fine_clip *Vec4) {
}

func (self *Font) RenderTextV(draw_list *DrawList, size float32, pos Vec2, col uint32, clip_rect Vec4, text_begin string, wrap_width float32, flags DrawTextFlags) {
}

func (self *Font) Destroy() {}

func InternalNewBoxSelectState() (r0 *BoxSelectState) { return }

func (self *BoxSelectState) InternalDestroy() {}

func InternalNewComboPreviewData() (r0 *ComboPreviewData) { return }

func (self *ComboPreviewData) InternalDestroy() {}

func InternalNewContextHook() (r0 *ContextHook) { return }

func (self *ContextHook) InternalDestroy() {}

func InternalNewContext(shared_font_atlas *FontAtlas) (r0 *Context) { return }

func (self *Context) InternalDestroy() {}

func InternalNewDebugAllocInfo() (r0 *DebugAllocInfo) { return }

func (self *DebugAllocInfo) InternalDestroy() {}

func InternalNewDockContext() (r0 *DockContext) { return }

func (self *DockContext) InternalDestroy() {}

func InternalNewDockNode(id ID) (r0 *DockNode) { return }

func (self *DockNode) InternalIsCentralNode() (r0 bool) { return }

func (self *DockNode) InternalIsDockSpace() (r0 bool) { return }

func (self *DockNode) InternalIsEmpty() (r0 bool) { return }

func (self *DockNode) InternalIsFloatingNode() (r0 bool) { return }

func (self *DockNode) InternalIsHiddenTabBar() (r0 bool) { return }

func (self *DockNode) InternalIsLeafNode() (r0 bool) { return }

func (self *DockNode) InternalIsNoTabBar() (r0 bool) { return }

func (self *DockNode) InternalIsRootNode() (r0 bool) { return }

func (self *DockNode) InternalIsSplitNode() (r0 bool) { return }

func (self *DockNode) InternalRect() (r0 Rect) { return }

func (self *DockNode) InternalSetLocalFlags(flags DockNodeFlags) {}

func (self *DockNode) InternalUpdateMergedFlags() {}

func (self *DockNode) InternalDestroy() {}

func InternalNewErrorRecoveryState() (r0 *ErrorRecoveryState) { return }

func (self *ErrorRecoveryState) InternalDestroy() {}

func InternalNewIDStackTool() (r0 *IDStackTool) { return }

func (self *IDStackTool) InternalDestroy() {}

func (self *IO) AddFocusEvent(focused bool) {}

func (self *IO) AddInputCharacter(c uint32) {}

func (self *IO) AddInputCharacterUTF16(c uint16) {}

func (self *IO) AddInputCharactersUTF8(str string) {}

func (self *IO) AddKeyAnalogEvent(key Key, down bool, v float32) {}

func (self *IO) AddKeyEvent(key Key, down bool) {}

func (self *IO) AddMouseButtonEvent(button int32, down bool) {}

func (self *IO) AddMousePosEvent(x, y float32) {}

func (self *IO) AddMouseSourceEvent(source MouseSource) {}

func (self *IO) AddMouseViewportEvent(id ID) {}

func (self *IO) AddMouseWheelEvent(wheel_x, wheel_y float32) {}

func (self *IO) ClearEventsQueue() {}

func (self *IO) ClearInputKeys() {}

func (self *IO) ClearInputMouse() {}

func NewIO() (r0 *IO) { return }

func (self *IO) SetAppAcceptingEvents(accepting_events bool) {}

func (self *IO) SetKeyEventNativeDataV(key Key, native_keycode, native_scancode, native_legacy_index int32) {
}

func (self *IO) Destroy() {}

func InternalNewInputEvent() (r0 *InputEvent) { return }

func (self *InputEvent) InternalDestroy() {}

func (self *InputTextCallbackData) ClearSelection() {}

func (self *InputTextCallbackData) DeleteChars(pos, bytes_count int32) {}

func (self *InputTextCallbackData) HasSelection() (r0 bool) { return }

func NewInputTextCallbackData() (r0 *InputTextCallbackData) { return }

func (self *InputTextCallbackData) InsertCharsV(pos int32, text string) {}

func (self *InputTextCallbackData) SelectAll() {}

func (self *InputTextCallbackData) Destroy() {}

func (self *InputTextDeactivatedState) InternalClearFreeMemory() {}

func InternalNewInputTextDeactivatedState() (r0 *InputTextDeactivatedState) { return }

func (self *InputTextDeactivatedState) InternalDestroy() {}

func (self *InputTextState) InternalClearFreeMemory() {}

func (self *InputTextState) InternalClearSelection() {}

func (self *InputTextState) InternalClearText() {}

func (self *InputTextState) InternalCursorAnimReset() {}

func (self *InputTextState) InternalCursorClamp() {}

func (self *InputTextState) InternalCursorPos() (r0 int32) { return }

func (self *InputTextState) InternalPreferredOffsetX() (r0 float32) { return }

func (self *InputTextState) InternalSelectionEnd() (r0 int32) { return }

func (self *InputTextState) InternalSelectionStart() (r0 int32) { return }

func (self *InputTextState) InternalHasSelection() (r0 bool) { return }

func InternalNewInputTextState() (r0 *InputTextState) { return }

func (self *InputTextState) InternalOnCharPressed(c uint32) {}

func (self *InputTextState) InternalOnKeyPressed(key int32) {}

func (self *InputTextState) InternalReloadUserBufAndKeepSelection() {}

func (self *InputTextState) InternalReloadUserBufAndMoveToEnd() {}

func (self *InputTextState) InternalReloadUserBufAndSelectAll() {}

func (self *InputTextState) InternalSelectAll() {}

func (self *InputTextState) InternalDestroy() {}

func InternalNewKeyOwnerData() (r0 *KeyOwnerData) { return }

func (self *KeyOwnerData) InternalDestroy() {}

func InternalNewKeyRoutingData() (r0 *KeyRoutingData) { return }

func (self *KeyRoutingData) InternalDestroy() {}

func (self *KeyRoutingTable) InternalClear() {}

func InternalNewKeyRoutingTable() (r0 *KeyRoutingTable) { return }

func (self *KeyRoutingTable) InternalDestroy() {}

func InternalNewLastItemData() (r0 *LastItemData) { return }

func (self *LastItemData) InternalDestroy() {}

func InternalNewListClipperData() (r0 *ListClipperData) { return }

func (self *ListClipperData) InternalReset(clipper *ListClipper) {}

func (self *ListClipperData) InternalDestroy() {}

func InternalListClipperRangeFromIndices(min, max int32) (r0 ListClipperRange) { return }

func InternalListClipperRangeFromPositions(y1, y2 float32, off_min, off_max int32) (r0 ListClipperRange) {
	return
}

func (self *ListClipper) BeginV(items_count int32, items_height float32) {}

func (self *ListClipper) End() {}

func NewListClipper() (r0 *ListClipper) { return }

func (self *ListClipper) IncludeItemByIndex(item_index int32) {}

func (self *ListClipper) IncludeItemsByIndex(item_begin, item_end int32) {}

func (self *ListClipper) SeekCursorForItem(item_index int32) {}

func (self *ListClipper) Step() (r0 bool) { return }

func (self *ListClipper) Destroy() {}

func (self *MenuColumns) InternalCalcNextTotalWidth(update_offsets bool) {}

func (self *MenuColumns) InternalDeclColumns(w_icon, w_label, w_shortcut, w_mark float32) (r0 float32) {
	return
}

func InternalNewMenuColumns() (r0 *MenuColumns) { return }

func (self *MenuColumns) InternalUpdate(spacing float32, window_reappearing bool) {}

func (self *MenuColumns) InternalDestroy() {}

func InternalNewMultiSelectState() (r0 *MultiSelectState) { return }

func (self *MultiSelectState) InternalDestroy() {}

func (self *MultiSelectTempData) InternalClear() {}

func (self *MultiSelectTempData) InternalClearIO() {}

func InternalNewMultiSelectTempData() (r0 *MultiSelectTempData) { return }

func (self *MultiSelectTempData) InternalDestroy() {}

func (self *NavItemData) InternalClear() {}

func InternalNewNavItemData() (r0 *NavItemData) { return }

func (self *NavItemData) InternalDestroy() {}

func (self *NextItemData) InternalClearFlags() {}

func InternalNewNextItemData() (r0 *NextItemData) { return }

func (self *NextItemData) InternalDestroy() {}

func (self *NextWindowData) InternalClearFlags() {}

func InternalNewNextWindowData() (r0 *NextWindowData) { return }

func (self *NextWindowData) InternalDestroy() {}

func InternalNewOldColumnData() (r0 *OldColumnData) { return }

func (self *OldColumnData) InternalDestroy() {}

func InternalNewOldColumns() (r0 *OldColumns) { return }

func (self *OldColumns) InternalDestroy() {}

func NewOnceUponAFrame() (r0 *OnceUponAFrame) { return }

func (self *OnceUponAFrame) Destroy() {}

func (self *Payload) Clear() {}

func NewPayload() (r0 *Payload) { return }

func (self *Payload) IsDataType(typeArg string) (r0 bool) { return }

func (self *Payload) IsDelivery() (r0 bool) { return }

func (self *Payload) IsPreview() (r0 bool) { return }

func (self *Payload) Destroy() {}

func (self *PlatformIO) ClearPlatformHandlers() {}

func (self *PlatformIO) ClearRendererHandlers() {}

func NewPlatformIO() (r0 *PlatformIO) { return }

func (self *PlatformIO) Destroy() {}

func NewPlatformImeData() (r0 *PlatformImeData) { return }

func (self *PlatformImeData) Destroy() {}

func NewPlatformMonitor() (r0 *PlatformMonitor) { return }

func (self *PlatformMonitor) Destroy() {}

func InternalNewPopupData() (r0 *PopupData) { return }

func (self *PopupData) InternalDestroy() {}

func InternalNewPtrOrIndexInt(index int32) (r0 *PtrOrIndex) { return }

func InternalNewPtrOrIndexPtr(ptr uintptr) (r0 *PtrOrIndex) { return }

func (self *PtrOrIndex) InternalDestroy() {}

func (self *SelectionBasicStorage) ApplyRequests(ms_io *MultiSelectIO) {}

func (self *SelectionBasicStorage) Clear() {}

func (self *SelectionBasicStorage) Contains(id ID) (r0 bool) { return }

func (self *SelectionBasicStorage) StorageIdFromIndex(idx int32) (r0 ID) { return }

func NewSelectionBasicStorage() (r0 *SelectionBasicStorage) { return }

func (self *SelectionBasicStorage) SetItemSelected(id ID, selected bool) {}

func (self *SelectionBasicStorage) Swap(r *SelectionBasicStorage) {}

func (self *SelectionBasicStorage) Destroy() {}

func (self *SelectionExternalStorage) ApplyRequests(ms_io *MultiSelectIO) {}

func NewSelectionExternalStorage() (r0 *SelectionExternalStorage) { return }

func (self *SelectionExternalStorage) Destroy() {}

func InternalNewSettingsHandler() (r0 *SettingsHandler) { return }

func (self *SettingsHandler) InternalDestroy() {}

func InternalNewStackLevelInfo() (r0 *StackLevelInfo) { return }

func (self *StackLevelInfo) InternalDestroy() {}

func NewStoragePairFloat(_key ID, _val float32) (r0 *StoragePair) { return }

func NewStoragePairInt(_key ID, _val int32) (r0 *StoragePair) { return }

func NewStoragePairPtr(_key ID, _val uintptr) (r0 *StoragePair) { return }

func (self *StoragePair) Destroy() {}

func (self *Storage) BuildSortByKey() {}

func (self *Storage) Clear() {}

func (self *Storage) BoolV(key ID, default_val bool) (r0 bool) { return }

func (self *Storage) BoolRefV(key ID, default_val bool) (r0 *bool) { return }

func (self *Storage) FloatV(key ID, default_val float32) (r0 float32) { return }

func (self *Storage) FloatRefV(key ID, default_val float32) (r0 *float32) { return }

func (self *Storage) IntV(key ID, default_val int32) (r0 int32) { return }

func (self *Storage) IntRefV(key ID, default_val int32) (r0 *int32) { return }

func (self *Storage) VoidPtr(key ID) (r0 uintptr) { return }

func (self *Storage) SetAllInt(val int32) {}

func (self *Storage) SetBool(key ID, val bool) {}

func (self *Storage) SetFloat(key ID, val float32) {}

func (self *Storage) SetInt(key ID, val int32) {}

func (self *Storage) SetVoidPtr(key ID, val uintptr) {}

func InternalNewStyleModFloat(idx StyleVar, v float32) (r0 *StyleMod) { return }

func InternalNewStyleModInt(idx StyleVar, v int32) (r0 *StyleMod) { return }

func InternalNewStyleModVec2(idx StyleVar, v Vec2) (r0 *StyleMod) { return }

func (self *StyleMod) InternalDestroy() {}

func (self *StyleVarInfo) InternalVarPtr(parent uintptr) (r0 uintptr) { return }

func NewStyle() (r0 *Style) { return }

func (self *Style) ScaleAllSizes(scale_factor float32) {}

func (self *Style) Destroy() {}

func InternalNewTabBar() (r0 *TabBar) { return }

func (self *TabBar) InternalDestroy() {}

func InternalNewTabItem() (r0 *TabItem) { return }

func (self *TabItem) InternalDestroy() {}

func InternalNewTableColumnSettings() (r0 *TableColumnSettings) { return }

func (self *TableColumnSettings) InternalDestroy() {}

func NewTableColumnSortSpecs() (r0 *TableColumnSortSpecs) { return }

func (self *TableColumnSortSpecs) Destroy() {}

func InternalNewTableColumn() (r0 *TableColumn) { return }

func (self *TableColumn) InternalDestroy() {}

func InternalNewTableInstanceData() (r0 *TableInstanceData) { return }

func (self *TableInstanceData) InternalDestroy() {}

func (self *TableSettings) InternalColumnSettings() (r0 *TableColumnSettings) { return }

func InternalNewTableSettings() (r0 *TableSettings) { return }

func (self *TableSettings) InternalDestroy() {}

func NewTableSortSpecs() (r0 *TableSortSpecs) { return }

func (self *TableSortSpecs) Destroy() {}

func InternalNewTableTempData() (r0 *TableTempData) { return }

func (self *TableTempData) InternalDestroy() {}

func InternalNewTable() (r0 *Table) { return }

func (self *Table) InternalDestroy() {}

func NewTextBuffer() (r0 *TextBuffer) { return }

func (self *TextBuffer) AppendV(str, str_end string) {}

func (self *TextBuffer) Begin() (r0 string) { return }

func (self *TextBuffer) Cstr() (r0 string) { return }

func (self *TextBuffer) Clear() {}

func (self *TextBuffer) Destroy() {}

func (self *TextBuffer) Empty() (r0 bool) { return }

func (self *TextBuffer) End() (r0 string) { return }

func (self *TextBuffer) Reserve(capacity int32) {}

func (self *TextBuffer) Resize(size int32) {}

func (self *TextBuffer) Size() (r0 int32) { return }

func (self *TextFilter) Build() {}

func (self *TextFilter) Clear() {}

func (self *TextFilter) DrawV(label string, width float32) (r0 bool) { return }

func NewTextFilter(default_filter string) (r0 *TextFilter) { return }

func (self *TextFilter) IsActive() (r0 bool) { return }

func (self *TextFilter) PassFilterV(text string) (r0 bool) { return }

func (self *TextFilter) Destroy() {}

func (self *TextIndex) InternalAppend(base string, old_size, new_size int32) {}

func (self *TextIndex) InternalClear() {}

func (self *TextIndex) InternalGetlinebegin(base string, n int32) (r0 string) { return }

func (self *TextIndex) InternalGetlineend(base string, n int32) (r0 string) { return }

func (self *TextIndex) InternalSize() (r0 int32) { return }

func NewTextRangeNil() (r0 *TextRange) { return }

func NewTextRangeStr(_b, _e string) (r0 *TextRange) { return }

func (self *TextRange) Destroy() {}

func (self *TextRange) Empty() (r0 bool) { return }

func (self *TypingSelectState) InternalClear() {}

func InternalNewTypingSelectState() (r0 *TypingSelectState) { return }

func (self *TypingSelectState) InternalDestroy() {}

func (self *ViewportP) InternalCalcWorkRectPos(inset_min Vec2) (r0 Vec2) { return }

func (self *ViewportP) InternalCalcWorkRectSize(inset_min, inset_max Vec2) (r0 Vec2) { return }

func (self *ViewportP) InternalClearRequestFlags() {}

func (self *ViewportP) InternalBuildWorkRect() (r0 Rect) { return }

func (self *ViewportP) InternalMainRect() (r0 Rect) { return }

func (self *ViewportP) InternalWorkRect() (r0 Rect) { return }

func InternalNewViewportP() (r0 *ViewportP) { return }

func (self *ViewportP) InternalUpdateWorkRect() {}

func (self *ViewportP) InternalDestroy() {}

func (self *Viewport) Center() (r0 Vec2) { return }

func (self *Viewport) WorkCenter() (r0 Vec2) { return }

func NewViewport() (r0 *Viewport) { return }

func (self *Viewport) Destroy() {}

func NewWindowClass() (r0 *WindowClass) { return }

func (self *WindowClass) Destroy() {}

func (self *WindowSettings) InternalName() (r0 string) { return }

func InternalNewWindowSettings() (r0 *WindowSettings) { return }

func (self *WindowSettings) InternalDestroy() {}

func (self *Window) InternalIDFromPos(p_abs Vec2) (r0 ID) { return }

func (self *Window) InternalIDFromRectangle(r_abs Rect) (r0 ID) { return }

func (self *Window) InternalIDInt(n int32) (r0 ID) { return }

func (self *Window) InternalIDPtr(ptr uintptr) (r0 ID) { return }

func (self *Window) InternalIDStrV(str, str_end string) (r0 ID) { return }

func InternalNewWindow(context *Context, name string) (r0 *Window) { return }

func (self *Window) InternalMenuBarRect() (r0 Rect) { return }

func (self *Window) InternalRect() (r0 Rect) { return }

func (self *Window) InternalTitleBarRect() (r0 Rect) { return }

func (self *Window) InternalDestroy() {}

func (self *Rect) InternalAddRect(r Rect) {}

func (self *Rect) InternalAddVec2(p Vec2) {}

func (self *Rect) InternalAsVec4() (r0 *Vec4) { return }

func (self *Rect) InternalClipWith(r Rect) {}

func (self *Rect) InternalClipWithFull(r Rect) {}

func (self *Rect) InternalContainsWithPad(p, pad Vec2) (r0 bool) { return }

func (self *Rect) InternalContainsRect(r Rect) (r0 bool) { return }

func (self *Rect) InternalContainsVec2(p Vec2) (r0 bool) { return }

func (self *Rect) InternalExpandFloat(amount float32) {}

func (self *Rect) InternalExpandVec2(amount Vec2) {}

func (self *Rect) InternalFloor() {}

func (self *Rect) InternalArea() (r0 float32) { return }

func (self *Rect) InternalBL() (r0 Vec2) { return }

func (self *Rect) InternalBR() (r0 Vec2) { return }

func (self *Rect) InternalCenter() (r0 Vec2) { return }

func (self *Rect) InternalHeight() (r0 float32) { return }

func (self *Rect) InternalSize() (r0 Vec2) { return }

func (self *Rect) InternalTL() (r0 Vec2) { return }

func (self *Rect) InternalTR() (r0 Vec2) { return }

func (self *Rect) InternalWidth() (r0 float32) { return }

func (self *Rect) InternalIsInverted() (r0 bool) { return }

func (self *Rect) InternalOverlaps(r Rect) (r0 bool) { return }

func (self *Rect) InternalToVec4() (r0 Vec4) { return }

func (self *Rect) InternalTranslate(d Vec2) {}

func (self *Rect) InternalTranslateX(dx float32) {}

func (self *Rect) InternalTranslateY(dy float32) {}

func (self *Rect) InternalDestroy() {}

func (self *TextureData) Create(format TextureFormat, w, h int32) {}

func (self *TextureData) DestroyPixels() {}

func (self *TextureData) Pitch() (r0 int32) { return }

func (self *TextureData) Pixels() (r0 uintptr) { return }

func (self *TextureData) PixelsAt(x, y int32) (r0 uintptr) { return }

func (self *TextureData) SizeInBytes() (r0 int32) { return }

func (self *TextureData) TexID() (r0 TextureID) { return }

func (self *TextureData) TexRef() (r0 TextureRef) { return }

func NewTextureData() (r0 *TextureData) { return }

func (self *TextureData) SetStatus(status TextureStatus) {}

func (self *TextureData) SetTexID(tex_id TextureID) {}

func (self *TextureData) Destroy() {}

func (self *TextureRef) TexID() (r0 TextureID) { return }

func NewTextureRefNil() (r0 *TextureRef) { return }

func NewTextureRefTextureID(tex_id TextureID) (r0 *TextureRef) { return }

func (self *TextureRef) Destroy() {}

func InternalNewVec1Float(_x float32) (r0 *Vec1) { return }

func InternalNewVec1Nil() (r0 *Vec1) { return }

func (self *Vec1) InternalDestroy() {}

func (self *Vec2) Destroy() {}

func InternalNewVec2iInt(_x, _y int32) (r0 *Vec2i) { return }

func InternalNewVec2iNil() (r0 *Vec2i) { return }

func (self *Vec2i) InternalDestroy() {}

func NewVec4Float(_x, _y, _z, _w float32) (r0 *Vec4) { return }

func NewVec4Nil() (r0 *Vec4) { return }

func (self *Vec4) Destroy() {}

func AcceptDragDropPayloadV(typeArg string, flags DragDropFlags) (r0 *Payload) { return }

func InternalActivateItemByID(id ID) {}

func InternalAddContextHook(context *Context, hook *ContextHook) (r0 ID) { return }

func InternalAddSettingsHandler(handler *SettingsHandler) {}

func AlignTextToFramePadding() {}

func ArrowButton(str_id string, dir Dir) (r0 bool) { return }

func InternalArrowButtonExV(str_id string, dir Dir, size_arg Vec2, flags ButtonFlags) (r0 bool) {
	return
}

func BeginV(name string, p_open *bool, flags WindowFlags) (r0 bool) { return }

func InternalBeginBoxSelect(scope_rect Rect, window *Window, box_select_id ID, ms_flags MultiSelectFlags) (r0 bool) {
	return
}

func InternalBeginChildEx(name string, id ID, size_arg Vec2, child_flags ChildFlags, window_flags WindowFlags) (r0 bool) {
	return
}

func BeginChildIDV(id ID, size Vec2, child_flags ChildFlags, window_flags WindowFlags) (r0 bool) {
	return
}

func BeginChildStrV(str_id string, size Vec2, child_flags ChildFlags, window_flags WindowFlags) (r0 bool) {
	return
}

func InternalBeginColumnsV(str_id string, count int32, flags OldColumnFlags) {}

func BeginComboV(label, preview_value string, flags ComboFlags) (r0 bool) { return }

func InternalBeginComboPopup(popup_id ID, bb Rect, flags ComboFlags) (r0 bool) { return }

func InternalBeginComboPreview() (r0 bool) { return }

func BeginDisabledV(disabled bool) {}

func InternalBeginDisabledOverrideReenable() {}

func InternalBeginDockableDragDropSource(window *Window) {}

func InternalBeginDockableDragDropTarget(window *Window) {}

func InternalBeginDocked(window *Window, p_open *bool) {}

func BeginDragDropSourceV(flags DragDropFlags) (r0 bool) { return }

func BeginDragDropTarget() (r0 bool) { return }

func InternalBeginDragDropTargetCustom(bb Rect, id ID) (r0 bool) { return }

func InternalBeginDragDropTargetViewportV(viewport *Viewport, p_bb *Rect) (r0 bool) { return }

func InternalBeginErrorTooltip() (r0 bool) { return }

func BeginGroup() {}

func BeginItemTooltip() (r0 bool) { return }

func BeginListBoxV(label string, size Vec2) (r0 bool) { return }

func BeginMainMenuBar() (r0 bool) { return }

func BeginMenuV(label string, enabled bool) (r0 bool) { return }

func BeginMenuBar() (r0 bool) { return }

func InternalBeginMenuExV(label, icon string, enabled bool) (r0 bool) { return }

func BeginMultiSelectV(flags MultiSelectFlags, selection_size, items_count int32) (r0 *MultiSelectIO) {
	return
}

func BeginPopupV(str_id string, flags WindowFlags) (r0 bool) { return }

func BeginPopupContextItemV(str_id string, popup_flags PopupFlags) (r0 bool) { return }

func BeginPopupContextVoidV(str_id string, popup_flags PopupFlags) (r0 bool) { return }

func BeginPopupContextWindowV(str_id string, popup_flags PopupFlags) (r0 bool) { return }

func InternalBeginPopupEx(id ID, extra_window_flags WindowFlags) (r0 bool) { return }

func InternalBeginPopupMenuEx(id ID, label string, extra_window_flags WindowFlags) (r0 bool) { return }

func BeginPopupModalV(name string, p_open *bool, flags WindowFlags) (r0 bool) { return }

func BeginTabBarV(str_id string, flags TabBarFlags) (r0 bool) { return }

func InternalBeginTabBarEx(tab_bar *TabBar, bb Rect, flags TabBarFlags) (r0 bool) { return }

func BeginTabItemV(label string, p_open *bool, flags TabItemFlags) (r0 bool) { return }

func BeginTableV(str_id string, columns int32, flags TableFlags, outer_size Vec2, inner_width float32) (r0 bool) {
	return
}

func InternalBeginTableExV(name string, id ID, columns_count int32, flags TableFlags, outer_size Vec2, inner_width float32) (r0 bool) {
	return
}

func BeginTooltip() (r0 bool) { return }

func InternalBeginTooltipEx(tooltip_flags TooltipFlags, extra_window_flags WindowFlags) (r0 bool) {
	return
}

func InternalBeginTooltipHidden() (r0 bool) { return }

func InternalBeginViewportSideBar(name string, viewport *Viewport, dir Dir, size float32, window_flags WindowFlags) (r0 bool) {
	return
}

func InternalBringWindowToDisplayBack(window *Window) {}

func InternalBringWindowToDisplayBehind(window, above_window *Window) {}

func InternalBringWindowToDisplayFront(window *Window) {}

func InternalBringWindowToFocusFront(window *Window) {}

func Bullet() {}

func BulletText(fmt string) {}

func ButtonV(label string, size Vec2) (r0 bool) { return }

func InternalButtonBehaviorV(bb Rect, id ID, out_hovered, out_held *bool, flags ButtonFlags) (r0 bool) {
	return
}

func InternalButtonExV(label string, size_arg Vec2, flags ButtonFlags) (r0 bool) { return }

func InternalCalcClipRectVisibleItemsY(clip_rect Rect, pos Vec2, items_height float32, out_visible_start, out_visible_end *int32) {
}

func InternalCalcItemSize(size Vec2, default_w, default_h float32) (r0 Vec2) { return }

func CalcItemWidth() (r0 float32) { return }

func InternalCalcRoundingFlagsForRectInRect(r_in, r_outer Rect, threshold float32) (r0 DrawFlags) {
	return
}

func CalcTextSizeV(text string, hide_text_after_double_hash bool, wrap_width float32) (r0 Vec2) {
	return
}

func InternalCalcTypematicRepeatAmount(t0, t1, repeat_delay, repeat_rate float32) (r0 int32) { return }

func InternalCalcWindowNextAutoFitSize(window *Window) (r0 Vec2) { return }

func InternalCalcWrapWidthForPos(pos Vec2, wrap_pos_x float32) (r0 float32) { return }

func InternalCallContextHooks(context *Context, typeArg ContextHookType) {}

func Checkbox(label string, v *bool) (r0 bool) { return }

func CheckboxFlagsIntPtr(label string, flags *int32, flags_value int32) (r0 bool) { return }

func InternalCheckboxFlagsS64Ptr(label string, flags *int64, flags_value int64) (r0 bool) { return }

func InternalCheckboxFlagsU64Ptr(label string, flags *uint64, flags_value uint64) (r0 bool) { return }

func CheckboxFlagsUintPtr(label string, flags *uint32, flags_value uint32) (r0 bool) { return }

func InternalClearActiveID() {}

func InternalClearDragDrop() {}

func InternalClearIniSettings() {}

func InternalClearWindowSettings(name string) {}

func InternalCloseButton(id ID, pos Vec2) (r0 bool) { return }

func CloseCurrentPopup() {}

func InternalClosePopupToLevel(remaining int32, restore_focus_to_window_under_popup bool) {}

func InternalClosePopupsExceptModals() {}

func InternalClosePopupsOverWindow(ref_window *Window, restore_focus_to_window_under_popup bool) {}

func InternalCollapseButton(id ID, pos Vec2, dock_node *DockNode) (r0 bool) { return }

func CollapsingHeaderBoolPtrV(label string, p_visible *bool, flags TreeNodeFlags) (r0 bool) { return }

func CollapsingHeaderTreeNodeFlagsV(label string, flags TreeNodeFlags) (r0 bool) { return }

func ColorButtonV(desc_id string, col Vec4, flags ColorEditFlags, size Vec2) (r0 bool) { return }

func ColorConvertFloat4ToU32(in Vec4) (r0 uint32) { return }

func ColorConvertHSVtoRGB(h, s, v float32, out_r, out_g, out_b *float32) {}

func ColorConvertRGBtoHSV(r, g, b float32, out_h, out_s, out_v *float32) {}

func ColorConvertU32ToFloat4(in uint32) (r0 Vec4) { return }

func ColorEdit3V(label string, col *[3]float32, flags ColorEditFlags) (r0 bool) { return }

func ColorEdit4V(label string, col *[4]float32, flags ColorEditFlags) (r0 bool) { return }

func InternalColorEditOptionsPopup(col *float32, flags ColorEditFlags) {}

func ColorPicker3V(label string, col *[3]float32, flags ColorEditFlags) (r0 bool) { return }

func ColorPicker4V(label string, col *[4]float32, flags ColorEditFlags, ref_col *float32) (r0 bool) {
	return
}

func InternalColorPickerOptionsPopup(ref_col *float32, flags ColorEditFlags) {}

func InternalColorTooltip(text string, col *float32, flags ColorEditFlags) {}

func ColumnsV(count int32, id string, borders bool) {}

func ComboStrV(label string, current_item *int32, items_separated_by_zeros string, popup_max_height_in_items int32) (r0 bool) {
	return
}

func ComboStrarrV(label string, current_item *int32, items []string, items_count, popup_max_height_in_items int32) (r0 bool) {
	return
}

func InternalConvertSingleModFlagToKey(key Key) (r0 Key) { return }

func CreateContextV(shared_font_atlas *FontAtlas) (r0 *Context) { return }

func InternalCreateNewWindowSettings(name string) (r0 *WindowSettings) { return }

func InternalDataTypeApplyFromTextV(buf string, data_type DataType, p_data uintptr, format string, p_data_when_empty uintptr) (r0 bool) {
	return
}

func InternalDataTypeApplyOp(data_type DataType, op int32, output, arg_1, arg_2 uintptr) {}

func InternalDataTypeClamp(data_type DataType, p_data, p_min, p_max uintptr) (r0 bool) { return }

func InternalDataTypeCompare(data_type DataType, arg_1, arg_2 uintptr) (r0 int32) { return }

func InternalDataTypeFormatString(buf string, buf_size int32, data_type DataType, p_data uintptr, format string) (r0 int32) {
	return
}

func InternalDataTypeGetInfo(data_type DataType) (r0 *DataTypeInfo) { return }

func InternalDataTypeIsZero(data_type DataType, p_data uintptr) (r0 bool) { return }

func InternalDebugAllocHook(info *DebugAllocInfo, frame_count int32, ptr uintptr, size uint64) {}

func InternalDebugBreakButton(label, description_of_location string) (r0 bool) { return }

func InternalDebugBreakButtonTooltip(keyboard_only bool, description_of_location string) {}

func InternalDebugBreakClearData() {}

func DebugCheckVersionAndDataLayout(version_str string, sz_io, sz_style, sz_vec2, sz_vec4, sz_drawvert, sz_drawidx uint64) (r0 bool) {
	return
}

func InternalDebugDrawCursorPosV(col uint32) {}

func InternalDebugDrawItemRectV(col uint32) {}

func InternalDebugDrawLineExtentsV(col uint32) {}

func DebugFlashStyleColor(idx Col) {}

func InternalDebugHookIdInfo(id ID, data_type DataType, data_id, data_id_end uintptr) {}

func InternalDebugLocateItem(target_id ID) {}

func InternalDebugLocateItemOnHover(target_id ID) {}

func InternalDebugLocateItemResolveWithLastItem() {}

func DebugLog(fmt string) {}

func InternalDebugNodeColumns(columns *OldColumns) {}

func InternalDebugNodeDockNode(node *DockNode, label string) {}

func InternalDebugNodeDrawCmdShowMeshAndBoundingBox(out_draw_list, draw_list *DrawList, draw_cmd *DrawCmd, show_mesh, show_aabb bool) {
}

func InternalDebugNodeDrawList(window *Window, viewport *ViewportP, draw_list *DrawList, label string) {
}

func InternalDebugNodeFont(font *Font) {}

func InternalDebugNodeFontGlyph(font *Font, glyph *FontGlyph) {}

func InternalDebugNodeFontGlyphesForSrcMask(font *Font, baked *FontBaked, src_mask int32) {}

func InternalDebugNodeInputTextState(state *InputTextState) {}

func InternalDebugNodeMultiSelectState(state *MultiSelectState) {}

func InternalDebugNodePlatformMonitor(monitor *PlatformMonitor, label string, idx int32) {}

func InternalDebugNodeStorage(storage *Storage, label string) {}

func InternalDebugNodeTabBar(tab_bar *TabBar, label string) {}

func InternalDebugNodeTable(table *Table) {}

func InternalDebugNodeTableSettings(settings *TableSettings) {}

func InternalDebugNodeTextureV(tex *TextureData, int_id int32, highlight_rect *FontAtlasRect) {}

func InternalDebugNodeTypingSelectState(state *TypingSelectState) {}

func InternalDebugNodeViewport(viewport *ViewportP) {}

func InternalDebugNodeWindow(window *Window, label string) {}

func InternalDebugNodeWindowSettings(settings *WindowSettings) {}

func InternalDebugRenderKeyboardPreview(draw_list *DrawList) {}

func InternalDebugRenderViewportThumbnail(draw_list *DrawList, viewport *ViewportP, bb Rect) {}

func DebugStartItemPicker() {}

func DebugTextEncoding(text string) {}

func InternalDebugTextUnformattedWithLocateItem(line_begin, line_end string) {}

func DestroyContextV(ctx *Context) {}

func InternalDestroyPlatformWindow(viewport *ViewportP) {}

func DestroyPlatformWindows() {}

func InternalDockBuilderAddNodeV(node_id ID, flags DockNodeFlags) (r0 ID) { return }

func InternalDockBuilderCopyWindowSettings(src_name, dst_name string) {}

func InternalDockBuilderDockWindow(window_name string, node_id ID) {}

func InternalDockBuilderFinish(node_id ID) {}

func InternalDockBuilderGetCentralNode(node_id ID) (r0 *DockNode) { return }

func InternalDockBuilderGetNode(node_id ID) (r0 *DockNode) { return }

func InternalDockBuilderRemoveNode(node_id ID) {}

func InternalDockBuilderRemoveNodeChildNodes(node_id ID) {}

func InternalDockBuilderRemoveNodeDockedWindowsV(node_id ID, clear_settings_refs bool) {}

func InternalDockBuilderSetNodePos(node_id ID, pos Vec2) {}

func InternalDockBuilderSetNodeSize(node_id ID, size Vec2) {}

func InternalDockBuilderSplitNode(node_id ID, split_dir Dir, size_ratio_for_node_at_dir float32, out_id_at_dir, out_id_at_opposite_dir *ID) (r0 ID) {
	return
}

func InternalDockContextCalcDropPosForDocking(target *Window, target_node *DockNode, payload_window *Window, payload_node *DockNode, split_dir Dir, split_outer bool, out_pos *Vec2) (r0 bool) {
	return
}

func InternalDockContextClearNodes(ctx *Context, root_id ID, clear_settings_refs bool) {}

func InternalDockContextEndFrame(ctx *Context) {}

func InternalDockContextFindNodeByID(ctx *Context, id ID) (r0 *DockNode) { return }

func InternalDockContextGenNodeID(ctx *Context) (r0 ID) { return }

func InternalDockContextInitialize(ctx *Context) {}

func InternalDockContextNewFrameUpdateDocking(ctx *Context) {}

func InternalDockContextNewFrameUpdateUndocking(ctx *Context) {}

func InternalDockContextProcessUndockNode(ctx *Context, node *DockNode) {}

func InternalDockContextProcessUndockWindowV(ctx *Context, window *Window, clear_persistent_docking_ref bool) {
}

func InternalDockContextQueueDock(ctx *Context, target *Window, target_node *DockNode, payload *Window, split_dir Dir, split_ratio float32, split_outer bool) {
}

func InternalDockContextQueueUndockNode(ctx *Context, node *DockNode) {}

func InternalDockContextQueueUndockWindow(ctx *Context, window *Window) {}

func InternalDockContextRebuildNodes(ctx *Context) {}

func InternalDockContextShutdown(ctx *Context) {}

func InternalDockNodeBeginAmendTabBar(node *DockNode) (r0 bool) { return }

func InternalDockNodeEndAmendTabBar() {}

func InternalDockNodeGetDepth(node *DockNode) (r0 int32) { return }

func InternalDockNodeGetRootNode(node *DockNode) (r0 *DockNode) { return }

func InternalDockNodeGetWindowMenuButtonId(node *DockNode) (r0 ID) { return }

func InternalDockNodeIsInHierarchyOf(node, parent *DockNode) (r0 bool) { return }

func InternalDockNodeWindowMenuHandlerDefault(ctx *Context, node *DockNode, tab_bar *TabBar) {}

func DockSpaceV(dockspace_id ID, size Vec2, flags DockNodeFlags, window_class *WindowClass) (r0 ID) {
	return
}

func DockSpaceOverViewportV(dockspace_id ID, viewport *Viewport, flags DockNodeFlags, window_class *WindowClass) (r0 ID) {
	return
}

func InternalDragBehavior(id ID, data_type DataType, p_v uintptr, v_speed float32, p_min, p_max uintptr, format string, flags SliderFlags) (r0 bool) {
	return
}

func DragFloatV(label string, v *float32, v_speed, v_min, v_max float32, format string, flags SliderFlags) (r0 bool) {
	return
}

func DragFloat2V(label string, v *[2]float32, v_speed, v_min, v_max float32, format string, flags SliderFlags) (r0 bool) {
	return
}

func DragFloat3V(label string, v *[3]float32, v_speed, v_min, v_max float32, format string, flags SliderFlags) (r0 bool) {
	return
}

func DragFloat4V(label string, v *[4]float32, v_speed, v_min, v_max float32, format string, flags SliderFlags) (r0 bool) {
	return
}

func DragFloatRange2V(label string, v_current_min, v_current_max *float32, v_speed, v_min, v_max float32, format, format_max string, flags SliderFlags) (r0 bool) {
	return
}

func DragIntV(label string, v *int32, v_speed float32, v_min, v_max int32, format string, flags SliderFlags) (r0 bool) {
	return
}

func DragInt2V(label string, v *[2]int32, v_speed float32, v_min, v_max int32, format string, flags SliderFlags) (r0 bool) {
	return
}

func DragInt3V(label string, v *[3]int32, v_speed float32, v_min, v_max int32, format string, flags SliderFlags) (r0 bool) {
	return
}

func DragInt4V(label string, v *[4]int32, v_speed float32, v_min, v_max int32, format string, flags SliderFlags) (r0 bool) {
	return
}

func DragIntRange2V(label string, v_current_min, v_current_max *int32, v_speed float32, v_min, v_max int32, format, format_max string, flags SliderFlags) (r0 bool) {
	return
}

func DragScalarV(label string, data_type DataType, p_data uintptr, v_speed float32, p_min, p_max uintptr, format string, flags SliderFlags) (r0 bool) {
	return
}

func DragScalarNV(label string, data_type DataType, p_data uintptr, components int32, v_speed float32, p_min, p_max uintptr, format string, flags SliderFlags) (r0 bool) {
	return
}

func Dummy(size Vec2) {}

func End() {}

func InternalEndBoxSelect(scope_rect Rect, ms_flags MultiSelectFlags) {}

func EndChild() {}

func InternalEndColumns() {}

func EndCombo() {}

func InternalEndComboPreview() {}

func EndDisabled() {}

func InternalEndDisabledOverrideReenable() {}

func EndDragDropSource() {}

func EndDragDropTarget() {}

func InternalEndErrorTooltip() {}

func EndFrame() {}

func EndGroup() {}

func EndListBox() {}

func EndMainMenuBar() {}

func EndMenu() {}

func EndMenuBar() {}

func EndMultiSelect() (r0 *MultiSelectIO) { return }

func EndPopup() {}

func EndTabBar() {}

func EndTabItem() {}

func EndTable() {}

func EndTooltip() {}

func InternalErrorCheckEndFrameFinalizeErrorTooltip() {}

func InternalErrorCheckUsingSetCursorPosToExtendParentBoundaries() {}

func InternalErrorLog(msg string) (r0 bool) { return }

func InternalErrorRecoveryStoreState(state_out *ErrorRecoveryState) {}

func InternalErrorRecoveryTryToRecoverState(state_in *ErrorRecoveryState) {}

func InternalErrorRecoveryTryToRecoverWindowState(state_in *ErrorRecoveryState) {}

func InternalFindBestWindowPosForPopup(window *Window) (r0 Vec2) { return }

func InternalFindBestWindowPosForPopupEx(ref_pos, size Vec2, last_dir *Dir, r_outer, r_avoid Rect, policy PopupPositionPolicy) (r0 Vec2) {
	return
}

func InternalFindBlockingModal(window *Window) (r0 *Window) { return }

func InternalFindBottomMostVisibleWindowWithinBeginStack(window *Window) (r0 *Window) { return }

func InternalFindHoveredViewportFromPlatformWindowStack(mouse_platform_pos Vec2) (r0 *ViewportP) {
	return
}

func InternalFindOrCreateColumns(window *Window, id ID) (r0 *OldColumns) { return }

func InternalFindRenderedTextEndV(text string) (r0 string) { return }

func InternalFindSettingsHandler(type_name string) (r0 *SettingsHandler) { return }

func FindViewportByID(id ID) (r0 *Viewport) { return }

func FindViewportByPlatformHandle(platform_handle uintptr) (r0 *Viewport) { return }

func InternalFindWindowByID(id ID) (r0 *Window) { return }

func InternalFindWindowByName(name string) (r0 *Window) { return }

func InternalFindWindowDisplayIndex(window *Window) (r0 int32) { return }

func InternalFindWindowSettingsByID(id ID) (r0 *WindowSettings) { return }

func InternalFindWindowSettingsByWindow(window *Window) (r0 *WindowSettings) { return }

func InternalFixupKeyChord(key_chord KeyChord) (r0 KeyChord) { return }

func InternalFocusItem() {}

func InternalFocusTopMostWindowUnderOne(under_this_window, ignore_window *Window, filter_viewport *Viewport, flags FocusRequestFlags) {
}

func InternalFocusWindowV(window *Window, flags FocusRequestFlags) {}

func InternalGcAwakeTransientWindowBuffers(window *Window) {}

func InternalGcCompactTransientMiscBuffers() {}

func InternalGcCompactTransientWindowBuffers(window *Window) {}

func InternalActiveID() (r0 ID) { return }

func BackgroundDrawListV(viewport *Viewport) (r0 *DrawList) { return }

func InternalBoxSelectState(id ID) (r0 *BoxSelectState) { return }

func ClipboardText() (r0 string) { return }

func ColorU32ColV(idx Col, alpha_mul float32) (r0 uint32) { return }

func ColorU32U32V(col uint32, alpha_mul float32) (r0 uint32) { return }

func ColorU32Vec4(col Vec4) (r0 uint32) { return }

func ColumnIndex() (r0 int32) { return }

func InternalColumnNormFromOffset(columns *OldColumns, offset float32) (r0 float32) { return }

func ColumnOffsetV(column_index int32) (r0 float32) { return }

func InternalColumnOffsetFromNorm(columns *OldColumns, offset_norm float32) (r0 float32) { return }

func ColumnWidthV(column_index int32) (r0 float32) { return }

func ColumnsCount() (r0 int32) { return }

func InternalColumnsID(str_id string, count int32) (r0 ID) { return }

func ContentRegionAvail() (r0 Vec2) { return }

func CurrentContext() (r0 *Context) { return }

func InternalCurrentFocusScope() (r0 ID) { return }

func InternalCurrentTabBar() (r0 *TabBar) { return }

func InternalCurrentTable() (r0 *Table) { return }

func InternalCurrentWindow() (r0 *Window) { return }

func InternalCurrentWindowRead() (r0 *Window) { return }

func CursorPos() (r0 Vec2) { return }

func CursorPosX() (r0 float32) { return }

func CursorPosY() (r0 float32) { return }

func CursorScreenPos() (r0 Vec2) { return }

func CursorStartPos() (r0 Vec2) { return }

func InternalDefaultFont() (r0 *Font) { return }

func DragDropPayload() (r0 *Payload) { return }

func CurrentDrawData() (r0 *DrawData) { return }

func CurrentDrawListSharedData() (r0 *DrawListSharedData) { return }

func InternalFocusID() (r0 ID) { return }

func CurrentFont() (r0 *Font) { return }

func GetFontBaked() (r0 *FontBaked) { return }

func InternalFontRasterizerDensity() (r0 float32) { return }

func FontSize() (r0 float32) { return }

func FontTexUvWhitePixel() (r0 Vec2) { return }

func ForegroundDrawListViewportPtrV(viewport *Viewport) (r0 *DrawList) { return }

func InternalForegroundDrawListWindowPtr(window *Window) (r0 *DrawList) { return }

func FrameCount() (r0 int32) { return }

func FrameHeight() (r0 float32) { return }

func FrameHeightWithSpacing() (r0 float32) { return }

func InternalHoveredID() (r0 ID) { return }

func InternalIDWithSeedInt(n int32, seed ID) (r0 ID) { return }

func InternalIDWithSeedStr(str_id_begin, str_id_end string, seed ID) (r0 ID) { return }

func IDInt(int_id int32) (r0 ID) { return }

func IDPtr(ptr_id uintptr) (r0 ID) { return }

func IDStr(str_id string) (r0 ID) { return }

func IDStrStr(str_id_begin, str_id_end string) (r0 ID) { return }

func InternalIOContextPtr(ctx *Context) (r0 *IO) { return }

func CurrentIO() (r0 *IO) { return }

func InternalInputTextState(id ID) (r0 *InputTextState) { return }

func InternalItemFlags() (r0 ItemFlags) { return }

func ItemID() (r0 ID) { return }

func ItemRectMax() (r0 Vec2) { return }

func ItemRectMin() (r0 Vec2) { return }

func ItemRectSize() (r0 Vec2) { return }

func InternalItemStatusFlags() (r0 ItemStatusFlags) { return }

func InternalKeyChordName(key_chord KeyChord) (r0 string) { return }

func InternalKeyDataContextPtr(ctx *Context, key Key) (r0 *KeyData) { return }

func InternalKeyDataKey(key Key) (r0 *KeyData) { return }

func InternalKeyMagnitude2d(key_left, key_right, key_up, key_down Key) (r0 Vec2) { return }

func KeyName(key Key) (r0 string) { return }

func InternalKeyOwner(key Key) (r0 ID) { return }

func InternalKeyOwnerData(ctx *Context, key Key) (r0 *KeyOwnerData) { return }

func KeyPressedAmount(key Key, repeat_delay, rate float32) (r0 int32) { return }

func MainViewport() (r0 *Viewport) { return }

func MouseClickedCount(button MouseButton) (r0 int32) { return }

func CurrentMouseCursor() (r0 MouseCursor) { return }

func MouseDragDeltaV(button MouseButton, lock_threshold float32) (r0 Vec2) { return }

func MousePos() (r0 Vec2) { return }

func MousePosOnOpeningCurrentPopup() (r0 Vec2) { return }

func InternalMultiSelectState(id ID) (r0 *MultiSelectState) { return }

func InternalNavTweakPressedAmount(axis Axis) (r0 float32) { return }

func InternalPlatformIOContextPtr(ctx *Context) (r0 *PlatformIO) { return }

func CurrentPlatformIO() (r0 *PlatformIO) { return }

func InternalPopupAllowedExtentRect(window *Window) (r0 Rect) { return }

func InternalRoundedFontSize(size float32) (r0 float32) { return }

func ScrollMaxX() (r0 float32) { return }

func ScrollMaxY() (r0 float32) { return }

func ScrollX() (r0 float32) { return }

func ScrollY() (r0 float32) { return }

func InternalShortcutRoutingData(key_chord KeyChord) (r0 *KeyRoutingData) { return }

func StateStorage() (r0 *Storage) { return }

func CurrentStyle() (r0 *Style) { return }

func StyleColorName(idx Col) (r0 string) { return }

func StyleColorVec4(idx Col) (r0 *Vec4) { return }

func InternalStyleVarInfo(idx StyleVar) (r0 *StyleVarInfo) { return }

func TextLineHeight() (r0 float32) { return }

func TextLineHeightWithSpacing() (r0 float32) { return }

func Time() (r0 float64) { return }

func InternalTopMostAndVisiblePopupModal() (r0 *Window) { return }

func InternalTopMostPopupModal() (r0 *Window) { return }

func TreeNodeToLabelSpacing() (r0 float32) { return }

func InternalTypematicRepeatRate(flags InputFlags, repeat_delay, repeat_rate *float32) {}

func InternalTypingSelectRequestV(flags TypingSelectFlags) (r0 *TypingSelectRequest) { return }

func Version() (r0 string) { return }

func InternalViewportPlatformMonitor(viewport *Viewport) (r0 *PlatformMonitor) { return }

func InternalWindowAlwaysWantOwnTabBar(window *Window) (r0 bool) { return }

func WindowDockID() (r0 ID) { return }

func InternalWindowDockNode() (r0 *DockNode) { return }

func WindowDpiScale() (r0 float32) { return }

func WindowDrawList() (r0 *DrawList) { return }

func WindowHeight() (r0 float32) { return }

func WindowPos() (r0 Vec2) { return }

func InternalWindowResizeBorderID(window *Window, dir Dir) (r0 ID) { return }

func InternalWindowResizeCornerID(window *Window, n int32) (r0 ID) { return }

func InternalWindowScrollbarID(window *Window, axis Axis) (r0 ID) { return }

func InternalWindowScrollbarRect(window *Window, axis Axis) (r0 Rect) { return }

func WindowSize() (r0 Vec2) { return }

func WindowViewport() (r0 *Viewport) { return }

func WindowWidth() (r0 float32) { return }

func InternalImAbsFloat(x float32) (r0 float32) { return }

func InternalImAbsInt(x int32) (r0 int32) { return }

func InternalImAbsDouble(x float64) (r0 float64) { return }

func InternalImAlphaBlendColors(col_a, col_b uint32) (r0 uint32) { return }

func InternalImBezierCubicCalc(p1, p2, p3, p4 Vec2, t float32) (r0 Vec2) { return }

func InternalImBezierCubicClosestPoint(p1, p2, p3, p4, p Vec2, num_segments int32) (r0 Vec2) { return }

func InternalImBezierCubicClosestPointCasteljau(p1, p2, p3, p4, p Vec2, tess_tol float32) (r0 Vec2) {
	return
}

func InternalImBezierQuadraticCalc(p1, p2, p3 Vec2, t float32) (r0 Vec2) { return }

func InternalImBitArrayClearAllBits(arr *uint32, bitcount int32) {}

func InternalImBitArrayClearBit(arr *uint32, n int32) {}

func InternalImBitArrayGetStorageSizeInBytes(bitcount int32) (r0 uint64) { return }

func InternalImBitArraySetBit(arr *uint32, n int32) {}

func InternalImBitArraySetBitRange(arr *uint32, n, n2 int32) {}

func InternalImBitArrayTestBit(arr *uint32, n int32) (r0 bool) { return }

func InternalImCharIsBlankA(c rune) (r0 bool) { return }

func InternalImCharIsBlankW(c uint32) (r0 bool) { return }

func InternalImCharIsXdigitA(c rune) (r0 bool) { return }

func InternalImClamp(v, mn, mx Vec2) (r0 Vec2) { return }

func InternalImCountSetBits(v uint32) (r0 uint32) { return }

func InternalImDot(a, b Vec2) (r0 float32) { return }

func InternalImExponentialMovingAverage(avg, sample float32, n int32) (r0 float32) { return }

func InternalImFileLoadToMemoryV(filename, mode string, out_file_size *uint64, padding_bytes int32) (r0 uintptr) {
	return
}

func InternalImFloorFloat(f float32) (r0 float32) { return }

func InternalImFloorVec2(v Vec2) (r0 Vec2) { return }

func InternalImFontAtlasAddDrawListSharedData(atlas *FontAtlas, data *DrawListSharedData) {}

func InternalImFontAtlasBakedAdd(atlas *FontAtlas, font *Font, font_size, font_rasterizer_density float32, baked_id ID) (r0 *FontBaked) {
	return
}

func InternalImFontAtlasBakedAddFontGlyph(atlas *FontAtlas, baked *FontBaked, src *FontConfig, in_glyph *FontGlyph) (r0 *FontGlyph) {
	return
}

func InternalImFontAtlasBakedAddFontGlyphAdvancedX(atlas *FontAtlas, baked *FontBaked, src *FontConfig, codepoint Wchar, advance_x float32) {
}

func InternalImFontAtlasBakedDiscard(atlas *FontAtlas, font *Font, baked *FontBaked) {}

func InternalImFontAtlasBakedDiscardFontGlyph(atlas *FontAtlas, font *Font, baked *FontBaked, glyph *FontGlyph) {
}

func InternalImFontAtlasBakedGetClosestMatch(atlas *FontAtlas, font *Font, font_size, font_rasterizer_density float32) (r0 *FontBaked) {
	return
}

func InternalImFontAtlasBakedGetId(font_id ID, baked_size, rasterizer_density float32) (r0 ID) {
	return
}

func InternalImFontAtlasBakedGetOrAdd(atlas *FontAtlas, font *Font, font_size, font_rasterizer_density float32) (r0 *FontBaked) {
	return
}

func InternalImFontAtlasBakedSetFontGlyphBitmap(atlas *FontAtlas, baked *FontBaked, src *FontConfig, glyph *FontGlyph, r *TextureRect, src_pixels *uint, src_fmt TextureFormat, src_pitch int32) {
}

func InternalImFontAtlasBuildClear(atlas *FontAtlas) {}

func InternalImFontAtlasBuildDestroy(atlas *FontAtlas) {}

func InternalImFontAtlasBuildDiscardBakes(atlas *FontAtlas, unused_frames int32) {}

func InternalImFontAtlasBuildGetOversampleFactors(src *FontConfig, baked *FontBaked, out_oversample_h, out_oversample_v *int32) {
}

func InternalImFontAtlasBuildInit(atlas *FontAtlas) {}

func InternalImFontAtlasBuildLegacyPreloadAllGlyphRanges(atlas *FontAtlas) {}

func InternalImFontAtlasBuildMain(atlas *FontAtlas) {}

func InternalImFontAtlasBuildRenderBitmapFromString(atlas *FontAtlas, x, y, w, h int32, in_str string, in_marker_char rune) {
}

func InternalImFontAtlasBuildSetupFontLoader(atlas *FontAtlas, font_loader *FontLoader) {}

func InternalImFontAtlasBuildSetupFontSpecialGlyphs(atlas *FontAtlas, font *Font, src *FontConfig) {}

func InternalImFontAtlasBuildUpdatePointers(atlas *FontAtlas) {}

func InternalImFontAtlasDebugLogTextureRequests(atlas *FontAtlas) {}

func InternalImFontAtlasFontDestroyOutput(atlas *FontAtlas, font *Font) {}

func InternalImFontAtlasFontDestroySourceData(atlas *FontAtlas, src *FontConfig) {}

func InternalImFontAtlasFontDiscardBakes(atlas *FontAtlas, font *Font, unused_frames int32) {}

func InternalImFontAtlasFontInitOutput(atlas *FontAtlas, font *Font) (r0 bool) { return }

func InternalImFontAtlasFontSourceAddToFont(atlas *FontAtlas, font *Font, src *FontConfig) {}

func InternalImFontAtlasFontSourceInit(atlas *FontAtlas, src *FontConfig) (r0 bool) { return }

func InternalImFontAtlasGetFontLoaderForStbTruetype() (r0 *FontLoader) { return }

func InternalImFontAtlasGetMouseCursorTexData(atlas *FontAtlas, cursor_type MouseCursor, out_offset, out_size *Vec2, out_uv_border, out_uv_fill [2]*Vec2) (r0 bool) {
	return
}

func InternalImFontAtlasPackAddRectV(atlas *FontAtlas, w, h int32, overwrite_entry *FontAtlasRectEntry) (r0 FontAtlasRectId) {
	return
}

func InternalImFontAtlasPackDiscardRect(atlas *FontAtlas, id FontAtlasRectId) {}

func InternalImFontAtlasPackGetRect(atlas *FontAtlas, id FontAtlasRectId) (r0 *TextureRect) { return }

func InternalImFontAtlasPackGetRectSafe(atlas *FontAtlas, id FontAtlasRectId) (r0 *TextureRect) {
	return
}

func InternalImFontAtlasPackInit(atlas *FontAtlas) {}

func InternalImFontAtlasRectIdGetGeneration(id FontAtlasRectId) (r0 uint32) { return }

func InternalImFontAtlasRectIdGetIndex(id FontAtlasRectId) (r0 int32) { return }

func InternalImFontAtlasRectIdMake(index_idx, gen_idx int32) (r0 FontAtlasRectId) { return }

func InternalImFontAtlasRemoveDrawListSharedData(atlas *FontAtlas, data *DrawListSharedData) {}

func InternalImFontAtlasTextureAdd(atlas *FontAtlas, w, h int32) (r0 *TextureData) { return }

func InternalImFontAtlasTextureBlockConvert(src_pixels *uint, src_fmt TextureFormat, src_pitch int32, dst_pixels *uint, dst_fmt TextureFormat, dst_pitch, w, h int32) {
}

func InternalImFontAtlasTextureBlockCopy(src_tex *TextureData, src_x, src_y int32, dst_tex *TextureData, dst_x, dst_y, w, h int32) {
}

func InternalImFontAtlasTextureBlockFill(dst_tex *TextureData, dst_x, dst_y, w, h int32, col uint32) {
}

func InternalImFontAtlasTextureBlockPostProcess(data *FontAtlasPostProcessData) {}

func InternalImFontAtlasTextureBlockPostProcessMultiply(data *FontAtlasPostProcessData, multiply_factor float32) {
}

func InternalImFontAtlasTextureBlockQueueUpload(atlas *FontAtlas, tex *TextureData, x, y, w, h int32) {
}

func InternalImFontAtlasTextureCompact(atlas *FontAtlas) {}

func InternalImFontAtlasTextureGetSizeEstimate(atlas *FontAtlas) (r0 Vec2i) { return }

func InternalImFontAtlasTextureGrowV(atlas *FontAtlas, old_w, old_h int32) {}

func InternalImFontAtlasTextureMakeSpace(atlas *FontAtlas) {}

func InternalImFontAtlasTextureRepack(atlas *FontAtlas, w, h int32) {}

func InternalImFontAtlasUpdateDrawListsSharedData(atlas *FontAtlas) {}

func InternalImFontAtlasUpdateDrawListsTextures(atlas *FontAtlas, old_tex, new_tex TextureRef) {}

func InternalImFontAtlasUpdateNewFrame(atlas *FontAtlas, frame_count int32, renderer_has_textures bool) {
}

func InternalImFontCalcTextSizeEx(font *Font, size, max_width, wrap_width float32, text_begin, text_end_display string, out_remaining []string, out_offset *Vec2, flags DrawTextFlags) (r0 Vec2) {
	return
}

func InternalImFontCalcWordWrapPositionExV(font *Font, size float32, text string, wrap_width float32, flags DrawTextFlags) (r0 string) {
	return
}

func InternalImFormatString(buf string, buf_size uint64, fmt string) (r0 int32) { return }

func InternalImFormatStringToTempBuffer(out_buf, out_buf_end []string, fmt string) {}

func InternalImHashDataV(data uintptr, data_size uint64, seed ID) (r0 ID) { return }

func InternalImHashSkipUncontributingPrefix(label string) (r0 string) { return }

func InternalImHashStrV(data string, data_size uint64, seed ID) (r0 ID) { return }

func InternalImInvLength(lhs Vec2, fail_value float32) (r0 float32) { return }

func InternalImIsFloatAboveGuaranteedIntegerPrecision(f float32) (r0 bool) { return }

func InternalImIsPowerOfTwoInt(v int32) (r0 bool) { return }

func InternalImIsPowerOfTwoU64(v uint64) (r0 bool) { return }

func InternalImLengthSqrVec2(lhs Vec2) (r0 float32) { return }

func InternalImLengthSqrVec4(lhs Vec4) (r0 float32) { return }

func InternalImLerpVec2Float(a, b Vec2, t float32) (r0 Vec2) { return }

func InternalImLerpVec2Vec2(a, b, t Vec2) (r0 Vec2) { return }

func InternalImLerpVec4(a, b Vec4, t float32) (r0 Vec4) { return }

func InternalImLineClosestPoint(a, b, p Vec2) (r0 Vec2) { return }

func InternalImLinearRemapClamp(s0, s1, d0, d1, x float32) (r0 float32) { return }

func InternalImLinearSweep(current, target, speed float32) (r0 float32) { return }

func InternalImLogFloat(x float32) (r0 float32) { return }

func InternalImLogDouble(x float64) (r0 float64) { return }

func InternalImLowerBound(in_begin, in_end *StoragePair, key ID) (r0 *StoragePair) { return }

func InternalImMax(lhs, rhs Vec2) (r0 Vec2) { return }

func InternalImMemdup(src uintptr, size uint64) (r0 uintptr) { return }

func InternalImMin(lhs, rhs Vec2) (r0 Vec2) { return }

func InternalImModPositive(a, b int32) (r0 int32) { return }

func InternalImMul(lhs, rhs Vec2) (r0 Vec2) { return }

func InternalImParseFormatFindEnd(format string) (r0 string) { return }

func InternalImParseFormatFindStart(format string) (r0 string) { return }

func InternalImParseFormatPrecision(format string, default_value int32) (r0 int32) { return }

func InternalImParseFormatSanitizeForPrinting(fmt_in, fmt_out string, fmt_out_size uint64) {}

func InternalImParseFormatSanitizeForScanning(fmt_in, fmt_out string, fmt_out_size uint64) (r0 string) {
	return
}

func InternalImParseFormatTrimDecorations(format, buf string, buf_size uint64) (r0 string) { return }

func InternalImPowFloat(x, y float32) (r0 float32) { return }

func InternalImPowDouble(x, y float64) (r0 float64) { return }

func InternalImRotate(v Vec2, cos_a, sin_a float32) (r0 Vec2) { return }

func InternalImRound64(f float32) (r0 float32) { return }

func InternalImRsqrtFloat(x float32) (r0 float32) { return }

func InternalImRsqrtDouble(x float64) (r0 float64) { return }

func InternalImSaturate(f float32) (r0 float32) { return }

func InternalImSignFloat(x float32) (r0 float32) { return }

func InternalImSignDouble(x float64) (r0 float64) { return }

func InternalImStrSkipBlank(str string) (r0 string) { return }

func InternalImStrTrimBlanks(str string) {}

func InternalImStrbol(buf_mid_line, buf_begin string) (r0 string) { return }

func InternalImStrchrRange(str_begin, str_end string, c rune) (r0 string) { return }

func InternalImStrdup(str string) (r0 string) { return }

func InternalImStrdupcpy(dst string, p_dst_size *uint64, str string) (r0 string) { return }

func InternalImStreolRange(str, str_end string) (r0 string) { return }

func InternalImStricmp(str1, str2 string) (r0 int32) { return }

func InternalImStristr(haystack, haystack_end, needle, needle_end string) (r0 string) { return }

func InternalImStrlenW(str *Wchar) (r0 int32) { return }

func InternalImStrncpy(dst, src string, count uint64) {}

func InternalImStrnicmp(str1, str2 string, count uint64) (r0 int32) { return }

func InternalImTextCalcWordWrapNextLineStartV(text string, flags DrawTextFlags) (r0 string) { return }

func InternalImTextCharFromUtf8(out_char *uint32, in_text, in_text_end string) (r0 int32) { return }

func InternalImTextCharToUtf8(out_buf *[5]rune, c uint32) (r0 int32) { return }

func InternalImTextCountCharsFromUtf8(in_text, in_text_end string) (r0 int32) { return }

func InternalImTextCountLines(in_text, in_text_end string) (r0 int32) { return }

func InternalImTextCountUtf8BytesFromChar(in_text, in_text_end string) (r0 int32) { return }

func InternalImTextCountUtf8BytesFromStr(in_text, in_text_end *Wchar) (r0 int32) { return }

func InternalImTextFindPreviousUtf8Codepoint(in_text_start, in_text_curr string) (r0 string) { return }

func InternalImTextStrFromUtf8V(out_buf *Wchar, out_buf_size int32, in_text, in_text_end string, in_remaining []string) (r0 int32) {
	return
}

func InternalImTextStrToUtf8(out_buf string, out_buf_size int32, in_text, in_text_end *Wchar) (r0 int32) {
	return
}

func InternalImTextureDataGetFormatBytesPerPixel(format TextureFormat) (r0 int32) { return }

func InternalImTextureDataGetFormatName(format TextureFormat) (r0 string) { return }

func InternalImTextureDataGetStatusName(status TextureStatus) (r0 string) { return }

func InternalImToUpper(c rune) (r0 rune) { return }

func InternalImTriangleArea(a, b, c Vec2) (r0 float32) { return }

func InternalImTriangleBarycentricCoords(a, b, c, p Vec2, out_u, out_v, out_w *float32) {}

func InternalImTriangleClosestPoint(a, b, c, p Vec2) (r0 Vec2) { return }

func InternalImTriangleContainsPoint(a, b, c, p Vec2) (r0 bool) { return }

func InternalImTriangleIsClockwise(a, b, c Vec2) (r0 bool) { return }

func InternalImTrunc64(f float32) (r0 float32) { return }

func InternalImTruncFloat(f float32) (r0 float32) { return }

func InternalImTruncVec2(v Vec2) (r0 Vec2) { return }

func InternalImUpperPowerOfTwo(v int32) (r0 int32) { return }

func ImageV(tex_ref TextureRef, image_size, uv0, uv1 Vec2) {}

func ImageButtonV(str_id string, tex_ref TextureRef, image_size, uv0, uv1 Vec2, bg_col, tint_col Vec4) (r0 bool) {
	return
}

func InternalImageButtonExV(id ID, tex_ref TextureRef, image_size, uv0, uv1 Vec2, bg_col, tint_col Vec4, flags ButtonFlags) (r0 bool) {
	return
}

func ImageWithBgV(tex_ref TextureRef, image_size, uv0, uv1 Vec2, bg_col, tint_col Vec4) {}

func IndentV(indent_w float32) {}

func InternalInitialize() {}

func InputDoubleV(label string, v *float64, step, step_fast float64, format string, flags InputTextFlags) (r0 bool) {
	return
}

func InputFloatV(label string, v *float32, step, step_fast float32, format string, flags InputTextFlags) (r0 bool) {
	return
}

func InputFloat2V(label string, v *[2]float32, format string, flags InputTextFlags) (r0 bool) { return }

func InputFloat3V(label string, v *[3]float32, format string, flags InputTextFlags) (r0 bool) { return }

func InputFloat4V(label string, v *[4]float32, format string, flags InputTextFlags) (r0 bool) { return }

func InputIntV(label string, v *int32, step, step_fast int32, flags InputTextFlags) (r0 bool) { return }

func InputInt2V(label string, v *[2]int32, flags InputTextFlags) (r0 bool) { return }

func InputInt3V(label string, v *[3]int32, flags InputTextFlags) (r0 bool) { return }

func InputInt4V(label string, v *[4]int32, flags InputTextFlags) (r0 bool) { return }

func InputScalarV(label string, data_type DataType, p_data, p_step, p_step_fast uintptr, format string, flags InputTextFlags) (r0 bool) {
	return
}

func InputScalarNV(label string, data_type DataType, p_data uintptr, components int32, p_step, p_step_fast uintptr, format string, flags InputTextFlags) (r0 bool) {
	return
}

func InternalInputTextDeactivateHook(id ID) {}

func InvisibleButtonV(str_id string, size Vec2, flags ButtonFlags) (r0 bool) { return }

func InternalIsActiveIdUsingNavDir(dir Dir) (r0 bool) { return }

func InternalIsAliasKey(key Key) (r0 bool) { return }

func IsAnyItemActive() (r0 bool) { return }

func IsAnyItemFocused() (r0 bool) { return }

func IsAnyItemHovered() (r0 bool) { return }

func IsAnyMouseDown() (r0 bool) { return }

func InternalIsClippedEx(bb Rect, id ID) (r0 bool) { return }

func InternalIsDragDropActive() (r0 bool) { return }

func InternalIsDragDropPayloadBeingAccepted() (r0 bool) { return }

func InternalIsGamepadKey(key Key) (r0 bool) { return }

func IsItemActivated() (r0 bool) { return }

func IsItemActive() (r0 bool) { return }

func InternalIsItemActiveAsInputText() (r0 bool) { return }

func IsItemClickedV(mouse_button MouseButton) (r0 bool) { return }

func IsItemDeactivated() (r0 bool) { return }

func IsItemDeactivatedAfterEdit() (r0 bool) { return }

func IsItemEdited() (r0 bool) { return }

func IsItemFocused() (r0 bool) { return }

func IsItemHoveredV(flags HoveredFlags) (r0 bool) { return }

func IsItemToggledOpen() (r0 bool) { return }

func IsItemToggledSelection() (r0 bool) { return }

func IsItemVisible() (r0 bool) { return }

func InternalIsKeyChordPressedInputFlagsV(key_chord KeyChord, flags InputFlags, owner_id ID) (r0 bool) {
	return
}

func IsKeyChordPressed(key_chord KeyChord) (r0 bool) { return }

func InternalIsKeyDownID(key Key, owner_id ID) (r0 bool) { return }

func IsKeyDown(key Key) (r0 bool) { return }

func IsKeyPressedBoolV(key Key, repeat bool) (r0 bool) { return }

func InternalIsKeyPressedInputFlagsV(key Key, flags InputFlags, owner_id ID) (r0 bool) { return }

func InternalIsKeyReleasedID(key Key, owner_id ID) (r0 bool) { return }

func IsKeyReleased(key Key) (r0 bool) { return }

func InternalIsKeyboardKey(key Key) (r0 bool) { return }

func InternalIsLRModKey(key Key) (r0 bool) { return }

func InternalIsLegacyKey(key Key) (r0 bool) { return }

func IsMouseClickedBoolV(button MouseButton, repeat bool) (r0 bool) { return }

func InternalIsMouseClickedInputFlagsV(button MouseButton, flags InputFlags, owner_id ID) (r0 bool) {
	return
}

func InternalIsMouseDoubleClickedID(button MouseButton, owner_id ID) (r0 bool) { return }

func IsMouseDoubleClicked(button MouseButton) (r0 bool) { return }

func InternalIsMouseDownID(button MouseButton, owner_id ID) (r0 bool) { return }

func IsMouseDown(button MouseButton) (r0 bool) { return }

func InternalIsMouseDragPastThresholdV(button MouseButton, lock_threshold float32) (r0 bool) { return }

func IsMouseDraggingV(button MouseButton, lock_threshold float32) (r0 bool) { return }

func IsMouseHoveringRectV(r_min, r_max Vec2, clip bool) (r0 bool) { return }

func InternalIsMouseKey(key Key) (r0 bool) { return }

func IsMousePosValidV(mouse_pos *Vec2) (r0 bool) { return }

func IsMouseReleasedWithDelay(button MouseButton, delay float32) (r0 bool) { return }

func InternalIsMouseReleasedID(button MouseButton, owner_id ID) (r0 bool) { return }

func IsMouseReleased(button MouseButton) (r0 bool) { return }

func InternalIsNamedKey(key Key) (r0 bool) { return }

func InternalIsNamedKeyOrMod(key Key) (r0 bool) { return }

func InternalIsPopupOpenID(id ID, popup_flags PopupFlags) (r0 bool) { return }

func IsPopupOpenStrV(str_id string, flags PopupFlags) (r0 bool) { return }

func IsRectVisible(size Vec2) (r0 bool) { return }

func IsRectVisibleVec2(rect_min, rect_max Vec2) (r0 bool) { return }

func InternalIsWindowAbove(potential_above, potential_below *Window) (r0 bool) { return }

func IsWindowAppearing() (r0 bool) { return }

func InternalIsWindowChildOf(window, potential_parent *Window, popup_hierarchy, dock_hierarchy bool) (r0 bool) {
	return
}

func IsWindowCollapsed() (r0 bool) { return }

func InternalIsWindowContentHoverableV(window *Window, flags HoveredFlags) (r0 bool) { return }

func IsWindowDocked() (r0 bool) { return }

func IsWindowFocusedV(flags FocusedFlags) (r0 bool) { return }

func IsWindowHoveredV(flags HoveredFlags) (r0 bool) { return }

func InternalIsWindowNavFocusable(window *Window) (r0 bool) { return }

func InternalIsWindowWithinBeginStackOf(window, potential_parent *Window) (r0 bool) { return }

func InternalItemAddV(bb Rect, id ID, nav_bb *Rect, extra_flags ItemFlags) (r0 bool) { return }

func InternalItemHoverable(bb Rect, id ID, item_flags ItemFlags) (r0 bool) { return }

func InternalItemSizeRectV(bb Rect, text_baseline_y float32) {}

func InternalItemSizeVec2V(size Vec2, text_baseline_y float32) {}

func InternalKeepAliveID(id ID) {}

func LabelText(label, fmt string) {}

func ListBoxStrarrV(label string, current_item *int32, items []string, items_count, height_in_items int32) (r0 bool) {
	return
}

func LoadIniSettingsFromDisk(ini_filename string) {}

func LoadIniSettingsFromMemoryV(ini_data string, ini_size uint64) {}

func InternalLocalizeGetMsg(key LocKey) (r0 string) { return }

func InternalLocalizeRegisterEntries(entries *LocEntry, count int32) {}

func InternalLogBegin(flags LogFlags, auto_open_depth int32) {}

func LogButtons() {}

func LogFinish() {}

func InternalLogRenderedTextV(ref_pos *Vec2, text string) {}

func InternalLogSetNextTextDecoration(prefix, suffix string) {}

func LogText(fmt string) {}

func InternalLogToBufferV(auto_open_depth int32) {}

func LogToClipboardV(auto_open_depth int32) {}

func LogToFileV(auto_open_depth int32, filename string) {}

func LogToTTYV(auto_open_depth int32) {}

func InternalMarkIniSettingsDirty() {}

func InternalMarkIniSettingsDirtyWindowPtr(window *Window) {}

func InternalMarkItemEdited(id ID) {}

func MemAlloc(size uint64) (r0 uintptr) { return }

func MemFree(ptr uintptr) {}

func InternalMenuItemExV(label, icon, shortcut string, selected, enabled bool) (r0 bool) { return }

func MenuItemBoolV(label, shortcut string, selected, enabled bool) (r0 bool) { return }

func MenuItemBoolPtrV(label, shortcut string, p_selected *bool, enabled bool) (r0 bool) { return }

func InternalMouseButtonToKey(button MouseButton) (r0 Key) { return }

func InternalMultiSelectAddSetAll(ms *MultiSelectTempData, selected bool) {}

func InternalMultiSelectAddSetRange(ms *MultiSelectTempData, selected bool, range_dir int32, first_item, last_item SelectionUserData) {
}

func InternalMultiSelectItemFooter(id ID, p_selected, p_pressed *bool) {}

func InternalMultiSelectItemHeader(id ID, p_selected *bool, p_button_flags *ButtonFlags) {}

func InternalNavClearPreferredPosForAxis(axis Axis) {}

func InternalNavHighlightActivated(id ID) {}

func InternalNavInitRequestApplyResult() {}

func InternalNavInitWindow(window *Window, force_reinit bool) {}

func InternalNavMoveRequestApplyResult() {}

func InternalNavMoveRequestButNoResultYet() (r0 bool) { return }

func InternalNavMoveRequestCancel() {}

func InternalNavMoveRequestForward(move_dir, clip_dir Dir, move_flags NavMoveFlags, scroll_flags ScrollFlags) {
}

func InternalNavMoveRequestResolveWithLastItem(result *NavItemData) {}

func InternalNavMoveRequestResolveWithPastTreeNode(result *NavItemData, tree_node_data *TreeNodeStackData) {
}

func InternalNavMoveRequestSubmit(move_dir, clip_dir Dir, move_flags NavMoveFlags, scroll_flags ScrollFlags) {
}

func InternalNavMoveRequestTryWrapping(window *Window, move_flags NavMoveFlags) {}

func InternalNavUpdateCurrentWindowIsScrollPushableX() {}

func NewFrame() {}

func NewLine() {}

func NextColumn() {}

func InternalOpenPopupExV(id ID, popup_flags PopupFlags) {}

func OpenPopupOnItemClickV(str_id string, popup_flags PopupFlags) {}

func OpenPopupIDV(id ID, popup_flags PopupFlags) {}

func OpenPopupStrV(str_id string, popup_flags PopupFlags) {}

func PlotHistogramFloatPtrV(label string, values *float32, values_count, values_offset int32, overlay_text string, scale_min, scale_max float32, graph_size Vec2, stride int32) {
}

func PlotLinesFloatPtrV(label string, values *float32, values_count, values_offset int32, overlay_text string, scale_min, scale_max float32, graph_size Vec2, stride int32) {
}

func PopClipRect() {}

func InternalPopColumnsBackground() {}

func InternalPopFocusScope() {}

func PopFont() {}

func PopID() {}

func PopItemFlag() {}

func PopItemWidth() {}

func InternalPopPasswordFont() {}

func PopStyleColorV(count int32) {}

func PopStyleVarV(count int32) {}

func PopTextWrapPos() {}

func ProgressBarV(fraction float32, size_arg Vec2, overlay string) {}

func PushClipRect(clip_rect_min, clip_rect_max Vec2, intersect_with_current_clip_rect bool) {}

func InternalPushColumnClipRect(column_index int32) {}

func InternalPushColumnsBackground() {}

func InternalPushFocusScope(id ID) {}

func PushFont(font *Font, font_size_base_unscaled float32) {}

func PushIDInt(int_id int32) {}

func PushIDPtr(ptr_id uintptr) {}

func PushIDStr(str_id string) {}

func PushIDStrStr(str_id_begin, str_id_end string) {}

func PushItemFlag(option ItemFlags, enabled bool) {}

func PushItemWidth(item_width float32) {}

func InternalPushMultiItemsWidths(components int32, width_full float32) {}

func InternalPushOverrideID(id ID) {}

func InternalPushPasswordFont() {}

func PushStyleColorU32(idx Col, col uint32) {}

func PushStyleColorVec4(idx Col, col Vec4) {}

func PushStyleVarX(idx StyleVar, val_x float32) {}

func PushStyleVarY(idx StyleVar, val_y float32) {}

func PushStyleVarFloat(idx StyleVar, val float32) {}

func PushStyleVarVec2(idx StyleVar, val Vec2) {}

func PushTextWrapPosV(wrap_local_pos_x float32) {}

func RadioButtonBool(label string, active bool) (r0 bool) { return }

func RadioButtonIntPtr(label string, v *int32, v_button int32) (r0 bool) { return }

func InternalRegisterFontAtlas(atlas *FontAtlas) {}

func InternalRegisterUserTexture(tex *TextureData) {}

func InternalRemoveContextHook(context *Context, hook_to_remove ID) {}

func InternalRemoveSettingsHandler(type_name string) {}

func Render() {}

func InternalRenderArrowV(draw_list *DrawList, pos Vec2, col uint32, dir Dir, scale float32) {}

func InternalRenderArrowDockMenu(draw_list *DrawList, p_min Vec2, sz float32, col uint32) {}

func InternalRenderArrowPointingAt(draw_list *DrawList, pos, half_sz Vec2, direction Dir, col uint32) {
}

func InternalRenderBullet(draw_list *DrawList, pos Vec2, col uint32) {}

func InternalRenderCheckMark(draw_list *DrawList, pos Vec2, col uint32, sz float32) {}

func InternalRenderColorRectWithAlphaCheckerboardV(draw_list *DrawList, p_min, p_max Vec2, fill_col uint32, grid_step float32, grid_off Vec2, rounding float32, flags DrawFlags) {
}

func InternalRenderDragDropTargetRectEx(draw_list *DrawList, bb Rect) {}

func InternalRenderDragDropTargetRectForItem(bb Rect) {}

func InternalRenderFrameV(p_min, p_max Vec2, fill_col uint32, borders bool, rounding float32) {}

func InternalRenderFrameBorderV(p_min, p_max Vec2, rounding float32) {}

func InternalRenderMouseCursor(pos Vec2, scale float32, mouse_cursor MouseCursor, col_fill, col_border, col_shadow uint32) {
}

func InternalRenderNavCursorV(bb Rect, id ID, flags NavRenderCursorFlags) {}

func RenderPlatformWindowsDefaultV(platform_render_arg, renderer_render_arg uintptr) {}

func InternalRenderRectFilledRangeH(draw_list *DrawList, rect Rect, col uint32, x_start_norm, x_end_norm, rounding float32) {
}

func InternalRenderRectFilledWithHole(draw_list *DrawList, outer, inner Rect, col uint32, rounding float32) {
}

func InternalRenderTextV(pos Vec2, text string, hide_text_after_hash bool) {}

func InternalRenderTextClippedV(pos_min, pos_max Vec2, text string, text_size_if_known *Vec2, align Vec2, clip_rect *Rect) {
}

func InternalRenderTextClippedExV(draw_list *DrawList, pos_min, pos_max Vec2, text string, text_size_if_known *Vec2, align Vec2, clip_rect *Rect) {
}

func InternalRenderTextEllipsis(draw_list *DrawList, pos_min, pos_max Vec2, ellipsis_max_x float32, text string, text_size_if_known *Vec2) {
}

func InternalRenderTextWrapped(pos Vec2, text string, wrap_width float32) {}

func ResetMouseDragDeltaV(button MouseButton) {}

func SameLineV(offset_from_start_x, spacing float32) {}

func SaveIniSettingsToDisk(ini_filename string) {}

func SaveIniSettingsToMemoryV(out_ini_size *uint64) (r0 string) { return }

func InternalScaleWindowsInViewport(viewport *ViewportP, scale float32) {}

func InternalScrollToBringRectIntoView(window *Window, rect Rect) {}

func InternalScrollToItemV(flags ScrollFlags) {}

func InternalScrollToRectV(window *Window, rect Rect, flags ScrollFlags) {}

func InternalScrollToRectExV(window *Window, rect Rect, flags ScrollFlags) (r0 Vec2) { return }

func InternalScrollbar(axis Axis) {}

func InternalScrollbarExV(bb Rect, id ID, axis Axis, p_scroll_v *int64, avail_v, contents_v int64, draw_rounding_flags DrawFlags) (r0 bool) {
	return
}

func SelectableBoolV(label string, selected bool, flags SelectableFlags, size Vec2) (r0 bool) { return }

func SelectableBoolPtrV(label string, p_selected *bool, flags SelectableFlags, size Vec2) (r0 bool) {
	return
}

func Separator() {}

func InternalSeparatorExV(flags SeparatorFlags, thickness float32) {}

func SeparatorText(label string) {}

func DrawRect(x1, y1, x2, y2 int, color uint32, thickness float32) {}

func InternalSeparatorTextEx(id ID, label, label_end string, extra_width float32) {}

func InternalSetActiveID(id ID, window *Window) {}

func InternalSetActiveIdUsingAllKeyboardKeys() {}

func SetAllocatorFunctionsV(alloc_func MemAllocFunc, free_func MemFreeFunc, user_data uintptr) {}

func SetClipboardText(text string) {}

func SetColorEditOptions(flags ColorEditFlags) {}

func SetColumnOffset(column_index int32, offset_x float32) {}

func SetColumnWidth(column_index int32, width float32) {}

func SetCurrentContext(ctx *Context) {}

func InternalSetCurrentFont(font *Font, font_size_before_scaling, font_size_after_scaling float32) {}

func InternalSetCurrentViewport(window *Window, viewport *ViewportP) {}

func SetCursorPos(local_pos Vec2) {}

func SetCursorPosX(local_x float32) {}

func SetCursorPosY(local_y float32) {}

func SetCursorScreenPos(pos Vec2) {}

func SetDragDropPayloadV(typeArg string, data uintptr, sz uint64, cond Cond) (r0 bool) { return }

func InternalSetFocusID(id ID, window *Window) {}

func InternalSetFontRasterizerDensity(rasterizer_density float32) {}

func InternalSetHoveredID(id ID) {}

func SetItemDefaultFocus() {}

func InternalSetItemKeyOwnerInputFlags(key Key, flags InputFlags) {}

func SetItemKeyOwner(key Key) {}

func SetItemTooltip(fmt string) {}

func InternalSetKeyOwnerV(key Key, owner_id ID, flags InputFlags) {}

func InternalSetKeyOwnersForKeyChordV(key KeyChord, owner_id ID, flags InputFlags) {}

func SetKeyboardFocusHereV(offset int32) {}

func InternalSetLastItemData(item_id ID, item_flags ItemFlags, status_flags ItemStatusFlags, item_rect Rect) {
}

func SetMouseCursor(cursor_type MouseCursor) {}

func SetNavCursorVisible(visible bool) {}

func InternalSetNavCursorVisibleAfterMove() {}

func InternalSetNavFocusScope(focus_scope_id ID) {}

func InternalSetNavID(id ID, nav_layer NavLayer, focus_scope_id ID, rect_rel Rect) {}

func InternalSetNavWindow(window *Window) {}

func SetNextFrameWantCaptureKeyboard(want_capture_keyboard bool) {}

func SetNextFrameWantCaptureMouse(want_capture_mouse bool) {}

func SetNextItemAllowOverlap() {}

func SetNextItemOpenV(is_open bool, cond Cond) {}

func InternalSetNextItemRefVal(data_type DataType, p_data uintptr) {}

func SetNextItemSelectionUserData(selection_user_data SelectionUserData) {}

func SetNextItemShortcutV(key_chord KeyChord, flags InputFlags) {}

func SetNextItemStorageID(storage_id ID) {}

func SetNextItemWidth(item_width float32) {}

func SetNextWindowBgAlpha(alpha float32) {}

func SetNextWindowClass(window_class *WindowClass) {}

func SetNextWindowCollapsedV(collapsed bool, cond Cond) {}

func SetNextWindowContentSize(size Vec2) {}

func SetNextWindowDockIDV(dock_id ID, cond Cond) {}

func SetNextWindowFocus() {}

func SetNextWindowPosV(pos Vec2, cond Cond, pivot Vec2) {}

func InternalSetNextWindowRefreshPolicy(flags WindowRefreshFlags) {}

func SetNextWindowScroll(scroll Vec2) {}

func SetNextWindowSizeV(size Vec2, cond Cond) {}

func SetNextWindowSizeConstraintsV(size_min, size_max Vec2, custom_callback SizeCallback, custom_callback_data uintptr) {
}

func SetNextWindowViewport(viewport_id ID) {}

func SetScrollFromPosXFloatV(local_x, center_x_ratio float32) {}

func InternalSetScrollFromPosXWindowPtr(window *Window, local_x, center_x_ratio float32) {}

func SetScrollFromPosYFloatV(local_y, center_y_ratio float32) {}

func InternalSetScrollFromPosYWindowPtr(window *Window, local_y, center_y_ratio float32) {}

func SetScrollHereXV(center_x_ratio float32) {}

func SetScrollHereYV(center_y_ratio float32) {}

func SetScrollXFloat(scroll_x float32) {}

func InternalSetScrollXWindowPtr(window *Window, scroll_x float32) {}

func SetScrollYFloat(scroll_y float32) {}

func InternalSetScrollYWindowPtr(window *Window, scroll_y float32) {}

func InternalSetShortcutRouting(key_chord KeyChord, flags InputFlags, owner_id ID) (r0 bool) { return }

func SetStateStorage(storage *Storage) {}

func SetTabItemClosed(tab_or_docked_window_label string) {}

func SetTooltip(fmt string) {}

func InternalSetWindowClipRectBeforeSetChannel(window *Window, clip_rect Rect) {}

func SetWindowCollapsedBoolV(collapsed bool, cond Cond) {}

func SetWindowCollapsedStrV(name string, collapsed bool, cond Cond) {}

func InternalSetWindowCollapsedWindowPtrV(window *Window, collapsed bool, cond Cond) {}

func InternalSetWindowDock(window *Window, dock_id ID, cond Cond) {}

func SetWindowFocus() {}

func SetWindowFocusStr(name string) {}

func SetWindowFontScale(scale float32) {}

func InternalSetWindowHiddenAndSkipItemsForCurrentFrame(window *Window) {}

func InternalSetWindowHitTestHole(window *Window, pos, size Vec2) {}

func InternalSetWindowParentWindowForFocusRoute(window, parent_window *Window) {}

func SetWindowPosStrV(name string, pos Vec2, cond Cond) {}

func SetWindowPosVec2V(pos Vec2, cond Cond) {}

func InternalSetWindowPosWindowPtrV(window *Window, pos Vec2, cond Cond) {}

func SetWindowSizeStrV(name string, size Vec2, cond Cond) {}

func SetWindowSizeVec2V(size Vec2, cond Cond) {}

func InternalSetWindowSizeWindowPtrV(window *Window, size Vec2, cond Cond) {}

func InternalSetWindowViewport(window *Window, viewport *ViewportP) {}

func InternalShadeVertsLinearColorGradientKeepAlpha(draw_list *DrawList, vert_start_idx, vert_end_idx int32, gradient_p0, gradient_p1 Vec2, col0, col1 uint32) {
}

func InternalShadeVertsLinearUV(draw_list *DrawList, vert_start_idx, vert_end_idx int32, a, b, uv_a, uv_b Vec2, clamp bool) {
}

func InternalShadeVertsTransformPos(draw_list *DrawList, vert_start_idx, vert_end_idx int32, pivot_in Vec2, cos_a, sin_a float32, pivot_out Vec2) {
}

func InternalShortcutID(key_chord KeyChord, flags InputFlags, owner_id ID) (r0 bool) { return }

func ShortcutNilV(key_chord KeyChord, flags InputFlags) (r0 bool) { return }

func ShowAboutWindowV(p_open *bool) {}

func ShowDebugLogWindowV(p_open *bool) {}

func ShowDemoWindowV(p_open *bool) {}

func InternalShowFontAtlas(atlas *FontAtlas) {}

func ShowFontSelector(label string) {}

func ShowIDStackToolWindowV(p_open *bool) {}

func ShowMetricsWindowV(p_open *bool) {}

func ShowStyleEditorV(ref *Style) {}

func ShowStyleSelector(label string) (r0 bool) { return }

func ShowUserGuide() {}

func InternalShrinkWidths(items *ShrinkWidthItem, count int32, width_excess, width_min float32) {}

func InternalShutdown() {}

func SliderAngleV(label string, v_rad *float32, v_degrees_min, v_degrees_max float32, format string, flags SliderFlags) (r0 bool) {
	return
}

func InternalSliderBehavior(bb Rect, id ID, data_type DataType, p_v, p_min, p_max uintptr, format string, flags SliderFlags, out_grab_bb *Rect) (r0 bool) {
	return
}

func SliderFloatV(label string, v *float32, v_min, v_max float32, format string, flags SliderFlags) (r0 bool) {
	return
}

func SliderFloat2V(label string, v *[2]float32, v_min, v_max float32, format string, flags SliderFlags) (r0 bool) {
	return
}

func SliderFloat3V(label string, v *[3]float32, v_min, v_max float32, format string, flags SliderFlags) (r0 bool) {
	return
}

func SliderFloat4V(label string, v *[4]float32, v_min, v_max float32, format string, flags SliderFlags) (r0 bool) {
	return
}

func SliderIntV(label string, v *int32, v_min, v_max int32, format string, flags SliderFlags) (r0 bool) {
	return
}

func SliderInt2V(label string, v *[2]int32, v_min, v_max int32, format string, flags SliderFlags) (r0 bool) {
	return
}

func SliderInt3V(label string, v *[3]int32, v_min, v_max int32, format string, flags SliderFlags) (r0 bool) {
	return
}

func SliderInt4V(label string, v *[4]int32, v_min, v_max int32, format string, flags SliderFlags) (r0 bool) {
	return
}

func SliderScalarV(label string, data_type DataType, p_data, p_min, p_max uintptr, format string, flags SliderFlags) (r0 bool) {
	return
}

func SliderScalarNV(label string, data_type DataType, p_data uintptr, components int32, p_min, p_max uintptr, format string, flags SliderFlags) (r0 bool) {
	return
}

func SmallButton(label string) (r0 bool) { return }

func Spacing() {}

func InternalSplitterBehaviorV(bb Rect, id ID, axis Axis, size1, size2 *float32, min_size1, min_size2, hover_extend, hover_visibility_delay float32, bg_col uint32) (r0 bool) {
	return
}

func InternalStartMouseMovingWindow(window *Window) {}

func InternalStartMouseMovingWindowOrNode(window *Window, node *DockNode, undock bool) {}

func InternalStopMouseMovingWindow() {}

func StyleColorsClassicV(dst *Style) {}

func StyleColorsDarkV(dst *Style) {}

func StyleColorsLightV(dst *Style) {}

func InternalTabBarAddTab(tab_bar *TabBar, tab_flags TabItemFlags, window *Window) {}

func InternalTabBarCloseTab(tab_bar *TabBar, tab *TabItem) {}

func InternalTabBarFindByID(id ID) (r0 *TabBar) { return }

func InternalTabBarFindMostRecentlySelectedTabForActiveWindow(tab_bar *TabBar) (r0 *TabItem) { return }

func InternalTabBarFindTabByID(tab_bar *TabBar, tab_id ID) (r0 *TabItem) { return }

func InternalTabBarFindTabByOrder(tab_bar *TabBar, order int32) (r0 *TabItem) { return }

func InternalTabBarGetCurrentTab(tab_bar *TabBar) (r0 *TabItem) { return }

func InternalTabBarGetTabName(tab_bar *TabBar, tab *TabItem) (r0 string) { return }

func InternalTabBarGetTabOrder(tab_bar *TabBar, tab *TabItem) (r0 int32) { return }

func InternalTabBarProcessReorder(tab_bar *TabBar) (r0 bool) { return }

func InternalTabBarQueueFocusStr(tab_bar *TabBar, tab_name string) {}

func InternalTabBarQueueFocusTabItemPtr(tab_bar *TabBar, tab *TabItem) {}

func InternalTabBarQueueReorder(tab_bar *TabBar, tab *TabItem, offset int32) {}

func InternalTabBarQueueReorderFromMousePos(tab_bar *TabBar, tab *TabItem, mouse_pos Vec2) {}

func InternalTabBarRemove(tab_bar *TabBar) {}

func InternalTabBarRemoveTab(tab_bar *TabBar, tab_id ID) {}

func InternalTabItemBackground(draw_list *DrawList, bb Rect, flags TabItemFlags, col uint32) {}

func TabItemButtonV(label string, flags TabItemFlags) (r0 bool) { return }

func InternalTabItemCalcSizeStr(label string, has_close_button_or_unsaved_marker bool) (r0 Vec2) {
	return
}

func InternalTabItemCalcSizeWindowPtr(window *Window) (r0 Vec2) { return }

func InternalTabItemEx(tab_bar *TabBar, label string, p_open *bool, flags TabItemFlags, docked_window *Window) (r0 bool) {
	return
}

func InternalTabItemLabelAndCloseButton(draw_list *DrawList, bb Rect, flags TabItemFlags, frame_padding Vec2, label string, tab_id, close_button_id ID, is_contents_visible bool, out_just_closed, out_text_clipped *bool) {
}

func InternalTabItemSpacing(str_id string, flags TabItemFlags, width float32) {}

func TableAngledHeadersRow() {}

func InternalTableAngledHeadersRowEx(row_id ID, angle, max_label_width float32, data *TableHeaderData, data_count int32) {
}

func InternalTableBeginApplyRequests(table *Table) {}

func InternalTableBeginCell(table *Table, column_n int32) {}

func InternalTableBeginContextMenuPopup(table *Table) (r0 bool) { return }

func InternalTableBeginInitMemory(table *Table, columns_count int32) {}

func InternalTableBeginRow(table *Table) {}

func InternalTableCalcMaxColumnWidth(table *Table, column_n int32) (r0 float32) { return }

func InternalTableDrawBorders(table *Table) {}

func InternalTableDrawDefaultContextMenu(table *Table, flags_for_section_to_display TableFlags) {}

func InternalTableEndCell(table *Table) {}

func InternalTableEndRow(table *Table) {}

func InternalTableFindByID(id ID) (r0 *Table) { return }

func InternalTableFixColumnSortDirection(table *Table, column *TableColumn) {}

func InternalTableGcCompactSettings() {}

func InternalTableGcCompactTransientBuffersTablePtr(table *Table) {}

func InternalTableGcCompactTransientBuffersTableTempDataPtr(table *TableTempData) {}

func InternalTableGetBoundSettings(table *Table) (r0 *TableSettings) { return }

func InternalTableGetCellBgRect(table *Table, column_n int32) (r0 Rect) { return }

func TableGetColumnCount() (r0 int32) { return }

func TableGetColumnFlagsV(column_n int32) (r0 TableColumnFlags) { return }

func TableGetColumnIndex() (r0 int32) { return }

func TableGetColumnNameIntV(column_n int32) (r0 string) { return }

func InternalTableGetColumnNameTablePtr(table *Table, column_n int32) (r0 string) { return }

func InternalTableGetColumnNextSortDirection(column *TableColumn) (r0 SortDirection) { return }

func InternalTableGetColumnResizeIDV(table *Table, column_n, instance_no int32) (r0 ID) { return }

func InternalTableGetColumnWidthAuto(table *Table, column *TableColumn) (r0 float32) { return }

func InternalTableGetHeaderAngledMaxLabelWidth() (r0 float32) { return }

func InternalTableGetHeaderRowHeight() (r0 float32) { return }

func TableGetHoveredColumn() (r0 int32) { return }

func InternalTableGetHoveredRow() (r0 int32) { return }

func InternalTableGetInstanceData(table *Table, instance_no int32) (r0 *TableInstanceData) { return }

func InternalTableGetInstanceID(table *Table, instance_no int32) (r0 ID) { return }

func TableGetRowIndex() (r0 int32) { return }

func TableGetSortSpecs() (r0 *TableSortSpecs) { return }

func TableHeader(label string) {}

func TableHeadersRow() {}

func InternalTableLoadSettings(table *Table) {}

func InternalTableMergeDrawChannels(table *Table) {}

func TableNextColumn() (r0 bool) { return }

func TableNextRowV(row_flags TableRowFlags, min_row_height float32) {}

func InternalTableOpenContextMenuV(column_n int32) {}

func InternalTablePopBackgroundChannel() {}

func InternalTablePopColumnChannel() {}

func InternalTablePushBackgroundChannel() {}

func InternalTablePushColumnChannel(column_n int32) {}

func InternalTableRemove(table *Table) {}

func InternalTableResetSettings(table *Table) {}

func InternalTableSaveSettings(table *Table) {}

func TableSetBgColorV(target TableBgTarget, color uint32, column_n int32) {}

func TableSetColumnEnabled(column_n int32, v bool) {}

func TableSetColumnIndex(column_n int32) (r0 bool) { return }

func InternalTableSetColumnSortDirection(column_n int32, sort_direction SortDirection, append_to_sort_specs bool) {
}

func InternalTableSetColumnWidth(column_n int32, width float32) {}

func InternalTableSetColumnWidthAutoAll(table *Table) {}

func InternalTableSetColumnWidthAutoSingle(table *Table, column_n int32) {}

func InternalTableSettingsAddSettingsHandler() {}

func InternalTableSettingsCreate(id ID, columns_count int32) (r0 *TableSettings) { return }

func InternalTableSettingsFindByID(id ID) (r0 *TableSettings) { return }

func TableSetupColumnV(label string, flags TableColumnFlags, init_width_or_weight float32, user_id ID) {
}

func InternalTableSetupDrawChannels(table *Table) {}

func TableSetupScrollFreeze(cols, rows int32) {}

func InternalTableSortSpecsBuild(table *Table) {}

func InternalTableSortSpecsSanitize(table *Table) {}

func InternalTableUpdateBorders(table *Table) {}

func InternalTableUpdateColumnsWeightFromWidth(table *Table) {}

func InternalTableUpdateLayout(table *Table) {}

func InternalTeleportMousePos(pos Vec2) {}

func InternalTempInputIsActive(id ID) (r0 bool) { return }

func InternalTempInputScalarV(bb Rect, id ID, label string, data_type DataType, p_data uintptr, format string, p_clamp_min, p_clamp_max uintptr) (r0 bool) {
	return
}

func InternalTempInputText(bb Rect, id ID, label, buf string, buf_size int32, flags InputTextFlags) (r0 bool) {
	return
}

func InternalTestKeyOwner(key Key, owner_id ID) (r0 bool) { return }

func InternalTestShortcutRouting(key_chord KeyChord, owner_id ID) (r0 bool) { return }

func Text(fmt string) {}

func InternalTextAligned(align_x, size_x float32, fmt string) {}

func TextColored(col Vec4, fmt string) {}

func TextDisabled(fmt string) {}

func InternalTextExV(text string, flags TextFlags) {}

func TextLink(label string) (r0 bool) { return }

func TextLinkOpenURLV(label, url string) (r0 bool) { return }

func TextUnformattedV(text string) {}

func TextWrapped(fmt string) {}

func InternalTranslateWindowsInViewport(viewport *ViewportP, old_pos, new_pos, old_size, new_size Vec2) {
}

func InternalTreeNodeBehaviorV(id ID, flags TreeNodeFlags, label, label_end string) (r0 bool) { return }

func InternalTreeNodeDrawLineToChildNode(target_pos Vec2) {}

func InternalTreeNodeDrawLineToTreePop(data *TreeNodeStackData) {}

func TreeNodeExPtr(ptr_id uintptr, flags TreeNodeFlags, fmt string) (r0 bool) { return }

func TreeNodeExStrV(label string, flags TreeNodeFlags) (r0 bool) { return }

func TreeNodeExStrStr(str_id string, flags TreeNodeFlags, fmt string) (r0 bool) { return }

func InternalTreeNodeGetOpen(storage_id ID) (r0 bool) { return }

func InternalTreeNodeSetOpen(storage_id ID, open bool) {}

func InternalTreeNodeUpdateNextOpen(storage_id ID, flags TreeNodeFlags) (r0 bool) { return }

func TreeNodePtr(ptr_id uintptr, fmt string) (r0 bool) { return }

func TreeNodeStr(label string) (r0 bool) { return }

func TreeNodeStrStr(str_id, fmt string) (r0 bool) { return }

func TreePop() {}

func InternalTreePushOverrideID(id ID) {}

func TreePushPtr(ptr_id uintptr) {}

func TreePushStr(str_id string) {}

func UnindentV(indent_w float32) {}

func InternalUnregisterFontAtlas(atlas *FontAtlas) {}

func InternalUnregisterUserTexture(tex *TextureData) {}

func InternalUpdateCurrentFontSize(restore_font_size_after_scaling float32) {}

func InternalUpdateHoveredWindowAndCaptureFlags(mouse_pos Vec2) {}

func InternalUpdateInputEvents(trickle_fast_inputs bool) {}

func InternalUpdateMouseMovingWindowEndFrame() {}

func InternalUpdateMouseMovingWindowNewFrame() {}

func UpdatePlatformWindows() {}

func InternalUpdateWindowParentAndRootLinks(window *Window, flags WindowFlags, parent_window *Window) {
}

func InternalUpdateWindowSkipRefresh(window *Window) {}

func VSliderFloatV(label string, size Vec2, v *float32, v_min, v_max float32, format string, flags SliderFlags) (r0 bool) {
	return
}

func VSliderIntV(label string, size Vec2, v *int32, v_min, v_max int32, format string, flags SliderFlags) (r0 bool) {
	return
}

func VSliderScalarV(label string, size Vec2, data_type DataType, p_data, p_min, p_max uintptr, format string, flags SliderFlags) (r0 bool) {
	return
}

func ValueBool(prefix string, b bool) {}

func ValueFloatV(prefix string, v float32, float_format string) {}

func ValueInt(prefix string, v int32) {}

func ValueUint(prefix string, v uint32) {}

func InternalWindowPosAbsToRel(window *Window, p Vec2) (r0 Vec2) { return }

func InternalWindowPosRelToAbs(window *Window, p Vec2) (r0 Vec2) { return }

func InternalWindowRectAbsToRel(window *Window, r Rect) (r0 Rect) { return }

func InternalWindowRectRelToAbs(window *Window, r Rect) (r0 Rect) { return }

func ColorHSV(h, s, v float32) (r0 Color) { return }

func (self *Color) SetHSV(h, s, v float32) {}

func (self *DrawList) AddBezierCubic(p1, p2, p3, p4 Vec2, col uint32, thickness float32) {}

func (self *DrawList) AddBezierQuadratic(p1, p2, p3 Vec2, col uint32, thickness float32) {}

func (self *DrawList) AddCallback(callback DrawCallback, userdata uintptr) {}

func (self *DrawList) AddCircle(center Vec2, radius float32, col uint32) {}

func (self *DrawList) AddCircleFilled(center Vec2, radius float32, col uint32) {}

func (self *DrawList) AddEllipse(center, radius Vec2, col uint32) {}

func (self *DrawList) AddEllipseFilled(center, radius Vec2, col uint32) {}

func (self *DrawList) AddImage(tex_ref TextureRef, p_min, p_max Vec2) {}

func (self *DrawList) AddImageQuad(tex_ref TextureRef, p1, p2, p3, p4 Vec2) {}

func (self *DrawList) AddImageRounded(tex_ref TextureRef, p_min, p_max, uv_min, uv_max Vec2, col uint32, rounding float32) {
}

func (self *DrawList) AddLine(p1, p2 Vec2, col uint32) {}

func (self *DrawList) AddNgon(center Vec2, radius float32, col uint32, num_segments int32) {}

func (self *DrawList) AddQuad(p1, p2, p3, p4 Vec2, col uint32) {}

func (self *DrawList) AddRect(p_min, p_max Vec2, col uint32) {}

func (self *DrawList) AddRectFilled(p_min, p_max Vec2, col uint32) {}

func (self *DrawList) AddTextFontPtr(font *Font, font_size float32, pos Vec2, col uint32, text_begin string) {
}

func (self *DrawList) AddTextVec2(pos Vec2, col uint32, text_begin string) {}

func (self *DrawList) AddTriangle(p1, p2, p3 Vec2, col uint32) {}

func (self *DrawList) PathArcTo(center Vec2, radius, a_min, a_max float32) {}

func (self *DrawList) PathBezierCubicCurveTo(p2, p3, p4 Vec2) {}

func (self *DrawList) PathBezierQuadraticCurveTo(p2, p3 Vec2) {}

func (self *DrawList) PathEllipticalArcTo(center, radius Vec2, rot, a_min, a_max float32) {}

func (self *DrawList) PathRect(rect_min, rect_max Vec2) {}

func (self *DrawList) PathStroke(col uint32) {}

func (self *DrawList) PushClipRect(clip_rect_min, clip_rect_max Vec2) {}

func (self *FontAtlas) AddCustomRect(width, height int32) (r0 FontAtlasRectId) { return }

func (self *FontAtlas) AddFontDefault() (r0 *Font) { return }

func (self *FontAtlas) AddFontFromFileTTF(filename string) (r0 *Font) { return }

func (self *FontAtlas) AddFontFromMemoryCompressedBase85TTF(compressed_font_data_base85 string) (r0 *Font) {
	return
}

func (self *FontAtlas) AddFontFromMemoryCompressedTTF(compressed_font_data uintptr, compressed_font_data_size int32) (r0 *Font) {
	return
}

func (self *FontAtlas) AddFontFromMemoryTTF(font_data uintptr, font_data_size int32) (r0 *Font) {
	return
}

func (self *FontGlyphRangesBuilder) AddText(text string) {}

func (self *Font) CalcTextSizeA(size, max_width, wrap_width float32, text_begin string) (r0 Vec2) {
	return
}

func (self *Font) FontBaked(font_size float32) (r0 *FontBaked) { return }

func (self *Font) RenderChar(draw_list *DrawList, size float32, pos Vec2, col uint32, c Wchar) {}

func (self *Font) RenderText(draw_list *DrawList, size float32, pos Vec2, col uint32, clip_rect Vec4, text_begin string) {
}

func (self *IO) SetKeyEventNativeData(key Key, native_keycode, native_scancode int32) {}

func (self *InputTextCallbackData) InsertChars(pos int32, text string) {}

func (self *ListClipper) Begin(items_count int32) {}

func (self *Storage) Bool(key ID) (r0 bool) { return }

func (self *Storage) BoolRef(key ID) (r0 *bool) { return }

func (self *Storage) Float(key ID) (r0 float32) { return }

func (self *Storage) FloatRef(key ID) (r0 *float32) { return }

func (self *Storage) Int(key ID) (r0 int32) { return }

func (self *Storage) IntRef(key ID) (r0 *int32) { return }

func (self *TextBuffer) Append(str string) {}

func (self *TextFilter) Draw() (r0 bool) { return }

func (self *TextFilter) PassFilter(text string) (r0 bool) { return }

func (self *Window) InternalIDStr(str string) (r0 ID) { return }

func AcceptDragDropPayload(typeArg string) (r0 *Payload) { return }

func InternalArrowButtonEx(str_id string, dir Dir, size_arg Vec2) (r0 bool) { return }

func Begin(name string) (r0 bool) { return }

func BeginChildID(id ID) (r0 bool) { return }

func BeginChildStr(str_id string) (r0 bool) { return }

func InternalBeginColumns(str_id string, count int32) {}

func BeginCombo(label, preview_value string) (r0 bool) { return }

func BeginDisabled() {}

func BeginDragDropSource() (r0 bool) { return }

func InternalBeginDragDropTargetViewport(viewport *Viewport) (r0 bool) { return }

func BeginListBox(label string) (r0 bool) { return }

func BeginMenu(label string) (r0 bool) { return }

func InternalBeginMenuEx(label, icon string) (r0 bool) { return }

func BeginMultiSelect(flags MultiSelectFlags) (r0 *MultiSelectIO) { return }

func BeginPopup(str_id string) (r0 bool) { return }

func BeginPopupContextItem() (r0 bool) { return }

func BeginPopupContextVoid() (r0 bool) { return }

func BeginPopupContextWindow() (r0 bool) { return }

func BeginPopupModal(name string) (r0 bool) { return }

func BeginTabBar(str_id string) (r0 bool) { return }

func BeginTabItem(label string) (r0 bool) { return }

func BeginTable(str_id string, columns int32) (r0 bool) { return }

func InternalBeginTableEx(name string, id ID, columns_count int32) (r0 bool) { return }

func Button(label string) (r0 bool) { return }

func InternalButtonBehavior(bb Rect, id ID, out_hovered, out_held *bool) (r0 bool) { return }

func InternalButtonEx(label string) (r0 bool) { return }

func CalcTextSize(text string) (r0 Vec2) { return }

func CollapsingHeaderBoolPtr(label string, p_visible *bool) (r0 bool) { return }

func CollapsingHeaderTreeNodeFlags(label string) (r0 bool) { return }

func ColorButton(desc_id string, col Vec4) (r0 bool) { return }

func ColorEdit3(label string, col *[3]float32) (r0 bool) { return }

func ColorEdit4(label string, col *[4]float32) (r0 bool) { return }

func ColorPicker3(label string, col *[3]float32) (r0 bool) { return }

func ColorPicker4(label string, col *[4]float32) (r0 bool) { return }

func Columns() {}

func ComboStr(label string, current_item *int32, items_separated_by_zeros string) (r0 bool) { return }

func ComboStrarr(label string, current_item *int32, items []string, items_count int32) (r0 bool) {
	return
}

func CreateContext() (r0 *Context) { return }

func InternalDataTypeApplyFromText(buf string, data_type DataType, p_data uintptr, format string) (r0 bool) {
	return
}

func InternalDebugDrawCursorPos() {}

func InternalDebugDrawItemRect() {}

func InternalDebugDrawLineExtents() {}

func InternalDebugNodeTexture(tex *TextureData, int_id int32) {}

func DestroyContext() {}

func InternalDockBuilderAddNode() (r0 ID) { return }

func InternalDockBuilderRemoveNodeDockedWindows(node_id ID) {}

func InternalDockContextProcessUndockWindow(ctx *Context, window *Window) {}

func DockSpace(dockspace_id ID) (r0 ID) { return }

func DockSpaceOverViewport() (r0 ID) { return }

func DragFloat(label string, v *float32) (r0 bool) { return }

func DragFloat2(label string, v *[2]float32) (r0 bool) { return }

func DragFloat3(label string, v *[3]float32) (r0 bool) { return }

func DragFloat4(label string, v *[4]float32) (r0 bool) { return }

func DragFloatRange2(label string, v_current_min, v_current_max *float32) (r0 bool) { return }

func DragInt(label string, v *int32) (r0 bool) { return }

func DragInt2(label string, v *[2]int32) (r0 bool) { return }

func DragInt3(label string, v *[3]int32) (r0 bool) { return }

func DragInt4(label string, v *[4]int32) (r0 bool) { return }

func DragIntRange2(label string, v_current_min, v_current_max *int32) (r0 bool) { return }

func DragScalar(label string, data_type DataType, p_data uintptr) (r0 bool) { return }

func DragScalarN(label string, data_type DataType, p_data uintptr, components int32) (r0 bool) {
	return
}

func InternalFindRenderedTextEnd(text string) (r0 string) { return }

func InternalFocusWindow(window *Window) {}

func BackgroundDrawList() (r0 *DrawList) { return }

func ColorU32Col(idx Col) (r0 uint32) { return }

func ColorU32U32(col uint32) (r0 uint32) { return }

func ColumnOffset() (r0 float32) { return }

func ColumnWidth() (r0 float32) { return }

func ForegroundDrawListViewportPtr() (r0 *DrawList) { return }

func MouseDragDelta() (r0 Vec2) { return }

func InternalTypingSelectRequest() (r0 *TypingSelectRequest) { return }

func InternalImFileLoadToMemory(filename, mode string) (r0 uintptr) { return }

func InternalImFontAtlasPackAddRect(atlas *FontAtlas, w, h int32) (r0 FontAtlasRectId) { return }

func InternalImFontAtlasTextureGrow(atlas *FontAtlas) {}

func InternalImFontCalcWordWrapPositionEx(font *Font, size float32, text string, wrap_width float32) (r0 string) {
	return
}

func InternalImHashData(data uintptr, data_size uint64) (r0 ID) { return }

func InternalImHashStr(data string) (r0 ID) { return }

func InternalImTextCalcWordWrapNextLineStart(text string) (r0 string) { return }

func InternalImTextStrFromUtf8(out_buf *Wchar, out_buf_size int32, in_text, in_text_end string) (r0 int32) {
	return
}

func Image(tex_ref TextureRef, image_size Vec2) {}

func ImageButton(str_id string, tex_ref TextureRef, image_size Vec2) (r0 bool) { return }

func InternalImageButtonEx(id ID, tex_ref TextureRef, image_size, uv0, uv1 Vec2, bg_col, tint_col Vec4) (r0 bool) {
	return
}

func ImageWithBg(tex_ref TextureRef, image_size Vec2) {}

func Indent() {}

func InputDouble(label string, v *float64) (r0 bool) { return }

func InputFloat(label string, v *float32) (r0 bool) { return }

func InputFloat2(label string, v *[2]float32) (r0 bool) { return }

func InputFloat3(label string, v *[3]float32) (r0 bool) { return }

func InputFloat4(label string, v *[4]float32) (r0 bool) { return }

func InputInt(label string, v *int32) (r0 bool) { return }

func InputInt2(label string, v *[2]int32) (r0 bool) { return }

func InputInt3(label string, v *[3]int32) (r0 bool) { return }

func InputInt4(label string, v *[4]int32) (r0 bool) { return }

func InputScalar(label string, data_type DataType, p_data uintptr) (r0 bool) { return }

func InputScalarN(label string, data_type DataType, p_data uintptr, components int32) (r0 bool) {
	return
}

func InternalInputTextEx(label, hint, buf string, buf_size int32, size_arg Vec2, flags InputTextFlags) (r0 bool) {
	return
}

func InvisibleButton(str_id string, size Vec2) (r0 bool) { return }

func IsItemClicked() (r0 bool) { return }

func IsItemHovered() (r0 bool) { return }

func InternalIsKeyChordPressedInputFlags(key_chord KeyChord, flags InputFlags) (r0 bool) { return }

func IsKeyPressedBool(key Key) (r0 bool) { return }

func InternalIsKeyPressedInputFlags(key Key, flags InputFlags) (r0 bool) { return }

func IsMouseClickedBool(button MouseButton) (r0 bool) { return }

func InternalIsMouseClickedInputFlags(button MouseButton, flags InputFlags) (r0 bool) { return }

func InternalIsMouseDragPastThreshold(button MouseButton) (r0 bool) { return }

func IsMouseDragging(button MouseButton) (r0 bool) { return }

func IsMouseHoveringRect(r_min, r_max Vec2) (r0 bool) { return }

func IsMousePosValid() (r0 bool) { return }

func IsPopupOpenStr(str_id string) (r0 bool) { return }

func InternalIsWindowContentHoverable(window *Window) (r0 bool) { return }

func IsWindowFocused() (r0 bool) { return }

func IsWindowHovered() (r0 bool) { return }

func InternalItemAdd(bb Rect, id ID) (r0 bool) { return }

func InternalItemSizeRect(bb Rect) {}

func InternalItemSizeVec2(size Vec2) {}

func ListBoxStrarr(label string, current_item *int32, items []string, items_count int32) (r0 bool) {
	return
}

func LoadIniSettingsFromMemory(ini_data string) {}

func InternalLogRenderedText(ref_pos *Vec2, text string) {}

func InternalLogToBuffer() {}

func LogToClipboard() {}

func LogToFile() {}

func LogToTTY() {}

func InternalMenuItemEx(label, icon string) (r0 bool) { return }

func MenuItemBool(label string) (r0 bool) { return }

func MenuItemBoolPtr(label, shortcut string, p_selected *bool) (r0 bool) { return }

func InternalOpenPopupEx(id ID) {}

func OpenPopupOnItemClick() {}

func OpenPopupID(id ID) {}

func OpenPopupStr(str_id string) {}

func PlotHistogramFloatPtr(label string, values *float32, values_count int32) {}

func PlotLinesFloatPtr(label string, values *float32, values_count int32) {}

func PopStyleColor() {}

func PopStyleVar() {}

func ProgressBar(fraction float32) {}

func PushTextWrapPos() {}

func InternalRenderArrow(draw_list *DrawList, pos Vec2, col uint32, dir Dir) {}

func InternalRenderColorRectWithAlphaCheckerboard(draw_list *DrawList, p_min, p_max Vec2, fill_col uint32, grid_step float32, grid_off Vec2) {
}

func InternalRenderFrame(p_min, p_max Vec2, fill_col uint32) {}

func InternalRenderFrameBorder(p_min, p_max Vec2) {}

func InternalRenderNavCursor(bb Rect, id ID) {}

func RenderPlatformWindowsDefault() {}

func InternalRenderText(pos Vec2, text string) {}

func InternalRenderTextClipped(pos_min, pos_max Vec2, text string, text_size_if_known *Vec2) {}

func InternalRenderTextClippedEx(draw_list *DrawList, pos_min, pos_max Vec2, text string, text_size_if_known *Vec2) {
}

func ResetMouseDragDelta() {}

func SameLine() {}

func SaveIniSettingsToMemory() (r0 string) { return }

func InternalScrollToItem() {}

func InternalScrollToRect(window *Window, rect Rect) {}

func InternalScrollToRectEx(window *Window, rect Rect) (r0 Vec2) { return }

func InternalScrollbarEx(bb Rect, id ID, axis Axis, p_scroll_v *int64, avail_v, contents_v int64) (r0 bool) {
	return
}

func SelectableBool(label string) (r0 bool) { return }

func SelectableBoolPtr(label string, p_selected *bool) (r0 bool) { return }

func InternalSeparatorEx(flags SeparatorFlags) {}

func SetAllocatorFunctions(alloc_func MemAllocFunc, free_func MemFreeFunc) {}

func SetDragDropPayload(typeArg string, data uintptr, sz uint64) (r0 bool) { return }

func InternalSetKeyOwner(key Key, owner_id ID) {}

func InternalSetKeyOwnersForKeyChord(key KeyChord, owner_id ID) {}

func SetKeyboardFocusHere() {}

func SetNextItemOpen(is_open bool) {}

func SetNextItemShortcut(key_chord KeyChord) {}

func SetNextWindowCollapsed(collapsed bool) {}

func SetNextWindowDockID(dock_id ID) {}

func SetNextWindowPos(pos Vec2) {}

func SetNextWindowSize(size Vec2) {}

func SetNextWindowSizeConstraints(size_min, size_max Vec2) {}

func SetScrollFromPosXFloat(local_x float32) {}

func SetScrollFromPosYFloat(local_y float32) {}

func SetScrollHereX() {}

func SetScrollHereY() {}

func SetWindowCollapsedBool(collapsed bool) {}

func SetWindowCollapsedStr(name string, collapsed bool) {}

func InternalSetWindowCollapsedWindowPtr(window *Window, collapsed bool) {}

func SetWindowPosStr(name string, pos Vec2) {}

func SetWindowPosVec2(pos Vec2) {}

func InternalSetWindowPosWindowPtr(window *Window, pos Vec2) {}

func SetWindowSizeStr(name string, size Vec2) {}

func SetWindowSizeVec2(size Vec2) {}

func InternalSetWindowSizeWindowPtr(window *Window, size Vec2) {}

func Shortcut(key_chord KeyChord) (r0 bool) { return }

func ShowAboutWindow() {}

func ShowDebugLogWindow() {}

func ShowDemoWindow() {}

func ShowIDStackToolWindow() {}

func ShowMetricsWindow() {}

func ShowStyleEditor() {}

func SliderAngle(label string, v_rad *float32) (r0 bool) { return }

func SliderFloat(label string, v *float32, v_min, v_max float32) (r0 bool) { return }

func SliderFloat2(label string, v *[2]float32, v_min, v_max float32) (r0 bool) { return }

func SliderFloat3(label string, v *[3]float32, v_min, v_max float32) (r0 bool) { return }

func SliderFloat4(label string, v *[4]float32, v_min, v_max float32) (r0 bool) { return }

func SliderInt(label string, v *int32, v_min, v_max int32) (r0 bool) { return }

func SliderInt2(label string, v *[2]int32, v_min, v_max int32) (r0 bool) { return }

func SliderInt3(label string, v *[3]int32, v_min, v_max int32) (r0 bool) { return }

func SliderInt4(label string, v *[4]int32, v_min, v_max int32) (r0 bool) { return }

func SliderScalar(label string, data_type DataType, p_data, p_min, p_max uintptr) (r0 bool) { return }

func SliderScalarN(label string, data_type DataType, p_data uintptr, components int32, p_min, p_max uintptr) (r0 bool) {
	return
}

func InternalSplitterBehavior(bb Rect, id ID, axis Axis, size1, size2 *float32, min_size1, min_size2 float32) (r0 bool) {
	return
}

func StyleColorsClassic() {}

func StyleColorsDark() {}

func StyleColorsLight() {}

func TabItemButton(label string) (r0 bool) { return }

func TableGetColumnFlags() (r0 TableColumnFlags) { return }

func TableGetColumnNameInt() (r0 string) { return }

func InternalTableGetColumnResizeID(table *Table, column_n int32) (r0 ID) { return }

func TableNextRow() {}

func InternalTableOpenContextMenu() {}

func TableSetBgColor(target TableBgTarget, color uint32) {}

func TableSetupColumn(label string) {}

func InternalTempInputScalar(bb Rect, id ID, label string, data_type DataType, p_data uintptr, format string) (r0 bool) {
	return
}

func InternalTextEx(text string) {}

func TextLinkOpenURL(label string) (r0 bool) { return }

func TextUnformatted(text string) {}

func InternalTreeNodeBehavior(id ID, flags TreeNodeFlags, label string) (r0 bool) { return }

func TreeNodeExStr(label string) (r0 bool) { return }

func Unindent() {}

func VSliderFloat(label string, size Vec2, v *float32, v_min, v_max float32) (r0 bool) { return }

func VSliderInt(label string, size Vec2, v *int32, v_min, v_max int32) (r0 bool) { return }

func VSliderScalar(label string, size Vec2, data_type DataType, p_data, p_min, p_max uintptr) (r0 bool) {
	return
}

func ValueFloat(prefix string, v float32) {}

func (self BitVector) SetStorage(v vectors.Vector[uint32]) {}

func (self *BitVector) Storage() (r0 vectors.Vector[uint32]) { return }

func (self *Color) Value() (r0 Vec4) { return }

func (self DrawChannel) SetCmdBuffer(v vectors.Vector[DrawCmd]) {}

func (self DrawChannel) SetIdxBuffer(v vectors.Vector[DrawIdx]) {}

func (self *DrawChannel) CmdBuffer() (r0 vectors.Vector[DrawCmd]) { return }

func (self *DrawChannel) IdxBuffer() (r0 vectors.Vector[DrawIdx]) { return }

func (self DrawCmd) SetClipRect(v Vec4) {}

func (self DrawCmd) SetTexRef(v TextureRef) {}

func (self DrawCmd) SetVtxOffset(v uint32) {}

func (self DrawCmd) SetIdxOffset(v uint32) {}

func (self DrawCmd) SetElemCount(v uint32) {}

func (self DrawCmd) SetUserCallback(v DrawCallback) {}

func (self DrawCmd) SetUserCallbackData(v uintptr) {}

func (self DrawCmd) SetUserCallbackDataSize(v int32) {}

func (self DrawCmd) SetUserCallbackDataOffset(v int32) {}

func (self *DrawCmd) ClipRect() (r0 Vec4) { return }

func (self *DrawCmd) TexRef() (r0 TextureRef) { return }

func (self *DrawCmd) VtxOffset() (r0 uint32) { return }

func (self *DrawCmd) IdxOffset() (r0 uint32) { return }

func (self *DrawCmd) ElemCount() (r0 uint32) { return }

func (self *DrawCmd) UserCallback() (r0 DrawCallback) { return }

func (self *DrawCmd) UserCallbackData() (r0 uintptr) { return }

func (self *DrawCmd) UserCallbackDataSize() (r0 int32) { return }

func (self *DrawCmd) UserCallbackDataOffset() (r0 int32) { return }

func (self DrawCmdHeader) SetClipRect(v Vec4) {}

func (self DrawCmdHeader) SetTexRef(v TextureRef) {}

func (self DrawCmdHeader) SetVtxOffset(v uint32) {}

func (self *DrawCmdHeader) ClipRect() (r0 Vec4) { return }

func (self *DrawCmdHeader) TexRef() (r0 TextureRef) { return }

func (self *DrawCmdHeader) VtxOffset() (r0 uint32) { return }

func (self DrawData) SetValid(v bool) {}

func (self DrawData) SetCmdListsCount(v int32) {}

func (self DrawData) SetTotalIdxCount(v int32) {}

func (self DrawData) SetTotalVtxCount(v int32) {}

func (self DrawData) SetDisplayPos(v Vec2) {}

func (self DrawData) SetDisplaySize(v Vec2) {}

func (self DrawData) SetFramebufferScale(v Vec2) {}

func (self DrawData) SetOwnerViewport(v *Viewport) {}

func (self *DrawData) Valid() (r0 bool) { return }

func (self *DrawData) CmdListsCount() (r0 int32) { return }

func (self *DrawData) TotalIdxCount() (r0 int32) { return }

func (self *DrawData) TotalVtxCount() (r0 int32) { return }

func (self *DrawData) CmdLists() (r0 vectors.Vector[DrawList]) { return }

func (self *DrawData) DisplayPos() (r0 Vec2) { return }

func (self *DrawData) DisplaySize() (r0 Vec2) { return }

func (self *DrawData) FramebufferScale() (r0 Vec2) { return }

func (self *DrawData) OwnerViewport() (r0 *Viewport) { return }

func (self *DrawData) Textures() (r0 vectors.Vector[TextureData]) { return }

func (self *DrawDataBuilder) Layers() (r0 [2]vectors.Vector[DrawList]) { return }

func (self *DrawDataBuilder) LayerData1() (r0 vectors.Vector[DrawList]) { return }

func (self DrawList) SetCmdBuffer(v vectors.Vector[DrawCmd]) {}

func (self DrawList) SetIdxBuffer(v vectors.Vector[DrawIdx]) {}

func (self DrawList) SetVtxBuffer(v vectors.Vector[DrawVert]) {}

func (self DrawList) SetFlags(v DrawListFlags) {}

func (self DrawList) SetVtxCurrentIdx(v uint32) {}

func (self DrawList) SetData(v *DrawListSharedData) {}

func (self DrawList) SetVtxWritePtr(v *DrawVert) {}

func (self DrawList) SetIdxWritePtr(v *DrawIdx) {}

func (self DrawList) SetPath(v vectors.Vector[Vec2]) {}

func (self DrawList) SetCmdHeader(v DrawCmdHeader) {}

func (self DrawList) SetSplitter(v DrawListSplitter) {}

func (self DrawList) SetClipRectStack(v vectors.Vector[Vec4]) {}

func (self DrawList) SetTextureStack(v vectors.Vector[TextureRef]) {}

func (self DrawList) SetCallbacksDataBuf(v vectors.Vector[byte]) {}

func (self DrawList) SetFringeScale(v float32) {}

func (self DrawList) SetOwnerName(v string) {}

func (self *DrawList) CmdBuffer() (r0 vectors.Vector[DrawCmd]) { return }

func (self *DrawList) IdxBuffer() (r0 vectors.Vector[DrawIdx]) { return }

func (self *DrawList) VtxBuffer() (r0 vectors.Vector[DrawVert]) { return }

func (self *DrawList) Flags() (r0 DrawListFlags) { return }

func (self *DrawList) VtxCurrentIdx() (r0 uint32) { return }

func (self *DrawList) Data() (r0 *DrawListSharedData) { return }

func (self *DrawList) VtxWritePtr() (r0 *DrawVert) { return }

func (self *DrawList) IdxWritePtr() (r0 *DrawIdx) { return }

func (self *DrawList) CmdHeader() (r0 DrawCmdHeader) { return }

func (self *DrawList) Splitter() (r0 DrawListSplitter) { return }

func (self *DrawList) ClipRectStack() (r0 vectors.Vector[Vec4]) { return }

func (self *DrawList) TextureStack() (r0 vectors.Vector[TextureRef]) { return }

func (self *DrawList) CallbacksDataBuf() (r0 vectors.Vector[byte]) { return }

func (self *DrawList) FringeScale() (r0 float32) { return }

func (self *DrawList) OwnerName() (r0 string) { return }

func (self DrawListSharedData) SetTexUvWhitePixel(v Vec2) {}

func (self DrawListSharedData) SetTexUvLines(v *Vec4) {}

func (self DrawListSharedData) SetFontAtlas(v *FontAtlas) {}

func (self DrawListSharedData) SetFont(v *Font) {}

func (self DrawListSharedData) SetFontSize(v float32) {}

func (self DrawListSharedData) SetFontScale(v float32) {}

func (self DrawListSharedData) SetCurveTessellationTol(v float32) {}

func (self DrawListSharedData) SetCircleSegmentMaxError(v float32) {}

func (self DrawListSharedData) SetInitialFringeScale(v float32) {}

func (self DrawListSharedData) SetInitialFlags(v DrawListFlags) {}

func (self DrawListSharedData) SetClipRectFullscreen(v Vec4) {}

func (self DrawListSharedData) SetTempBuffer(v vectors.Vector[Vec2]) {}

func (self DrawListSharedData) SetContext(v *Context) {}

func (self DrawListSharedData) SetArcFastVtx(v *[48]Vec2) {}

func (self DrawListSharedData) SetArcFastRadiusCutoff(v float32) {}

func (self DrawListSharedData) SetCircleSegmentCounts(v *[64]byte) {}

func (self *DrawListSharedData) TexUvWhitePixel() (r0 Vec2) { return }

func (self *DrawListSharedData) TexUvLines() (r0 *Vec4) { return }

func (self *DrawListSharedData) FontAtlas() (r0 *FontAtlas) { return }

func (self *DrawListSharedData) Font() (r0 *Font) { return }

func (self *DrawListSharedData) FontSize() (r0 float32) { return }

func (self *DrawListSharedData) FontScale() (r0 float32) { return }

func (self *DrawListSharedData) CurveTessellationTol() (r0 float32) { return }

func (self *DrawListSharedData) CircleSegmentMaxError() (r0 float32) { return }

func (self *DrawListSharedData) InitialFringeScale() (r0 float32) { return }

func (self *DrawListSharedData) InitialFlags() (r0 DrawListFlags) { return }

func (self *DrawListSharedData) ClipRectFullscreen() (r0 Vec4) { return }

func (self *DrawListSharedData) DrawLists() (r0 vectors.Vector[DrawList]) { return }

func (self *DrawListSharedData) Context() (r0 *Context) { return }

func (self *DrawListSharedData) ArcFastVtx() (r0 [48]Vec2) { return }

func (self *DrawListSharedData) ArcFastRadiusCutoff() (r0 float32) { return }

func (self *DrawListSharedData) CircleSegmentCounts() (r0 [64](byte)) { return }

func (self DrawListSplitter) SetCurrent(v int32) {}

func (self DrawListSplitter) SetCount(v int32) {}

func (self DrawListSplitter) SetChannels(v vectors.Vector[DrawChannel]) {}

func (self *DrawListSplitter) Current() (r0 int32) { return }

func (self *DrawListSplitter) Count() (r0 int32) { return }

func (self *DrawListSplitter) Channels() (r0 vectors.Vector[DrawChannel]) { return }

func (self DrawVert) SetPos(v Vec2) {}

func (self DrawVert) SetUv(v Vec2) {}

func (self DrawVert) SetCol(v uint32) {}

func (self *DrawVert) Pos() (r0 Vec2) { return }

func (self *DrawVert) Uv() (r0 Vec2) { return }

func (self *DrawVert) Col() (r0 uint32) { return }

func (self Font) SetLastBaked(v *FontBaked) {}

func (self Font) SetContainerAtlas(v *FontAtlas) {}

func (self Font) SetFlags(v FontFlags) {}

func (self Font) SetCurrentRasterizerDensity(v float32) {}

func (self Font) SetFontId(v ID) {}

func (self Font) SetLegacySize(v float32) {}

func (self Font) SetEllipsisChar(v Wchar) {}

func (self Font) SetFallbackChar(v Wchar) {}

func (self Font) SetUsed8kPagesMap(v *[1]byte) {}

func (self Font) SetEllipsisAutoBake(v bool) {}

func (self Font) SetRemapPairs(v Storage) {}

func (self *Font) LastBaked() (r0 *FontBaked) { return }

func (self *Font) ContainerAtlas() (r0 *FontAtlas) { return }

func (self *Font) Flags() (r0 FontFlags) { return }

func (self *Font) CurrentRasterizerDensity() (r0 float32) { return }

func (self *Font) FontId() (r0 ID) { return }

func (self *Font) LegacySize() (r0 float32) { return }

func (self *Font) Sources() (r0 vectors.Vector[FontConfig]) { return }

func (self *Font) EllipsisChar() (r0 Wchar) { return }

func (self *Font) FallbackChar() (r0 Wchar) { return }

func (self *Font) Used8kPagesMap() (r0 [1](byte)) { return }

func (self *Font) EllipsisAutoBake() (r0 bool) { return }

func (self *Font) RemapPairs() (r0 Storage) { return }

func (self FontAtlas) SetFlags(v FontAtlasFlags) {}

func (self FontAtlas) SetTexDesiredFormat(v TextureFormat) {}

func (self FontAtlas) SetTexGlyphPadding(v int32) {}

func (self FontAtlas) SetTexMinWidth(v int32) {}

func (self FontAtlas) SetTexMinHeight(v int32) {}

func (self FontAtlas) SetTexMaxWidth(v int32) {}

func (self FontAtlas) SetTexMaxHeight(v int32) {}

func (self FontAtlas) SetUserData(v uintptr) {}

func (self FontAtlas) SetTexRef(v TextureRef) {}

func (self FontAtlas) SetTexData(v *TextureData) {}

func (self FontAtlas) SetLocked(v bool) {}

func (self FontAtlas) SetRendererHasTextures(v bool) {}

func (self FontAtlas) SetTexIsBuilt(v bool) {}

func (self FontAtlas) SetTexPixelsUseColors(v bool) {}

func (self FontAtlas) SetTexUvScale(v Vec2) {}

func (self FontAtlas) SetTexUvWhitePixel(v Vec2) {}

func (self FontAtlas) SetSources(v vectors.Vector[FontConfig]) {}

func (self FontAtlas) SetTexUvLines(v *[33]Vec4) {}

func (self FontAtlas) SetTexNextUniqueID(v int32) {}

func (self FontAtlas) SetFontNextUniqueID(v int32) {}

func (self FontAtlas) SetBuilder(v *FontAtlasBuilder) {}

func (self FontAtlas) SetFontLoaderName(v string) {}

func (self FontAtlas) SetFontLoaderData(v uintptr) {}

func (self FontAtlas) SetFontLoaderFlags(v uint32) {}

func (self FontAtlas) SetRefCount(v int32) {}

func (self FontAtlas) SetOwnerContext(v *Context) {}

func (self *FontAtlas) Flags() (r0 FontAtlasFlags) { return }

func (self *FontAtlas) TexDesiredFormat() (r0 TextureFormat) { return }

func (self *FontAtlas) TexGlyphPadding() (r0 int32) { return }

func (self *FontAtlas) TexMinWidth() (r0 int32) { return }

func (self *FontAtlas) TexMinHeight() (r0 int32) { return }

func (self *FontAtlas) TexMaxWidth() (r0 int32) { return }

func (self *FontAtlas) TexMaxHeight() (r0 int32) { return }

func (self *FontAtlas) UserData() (r0 uintptr) { return }

func (self *FontAtlas) TexRef() (r0 TextureRef) { return }

func (self *FontAtlas) TexData() (r0 *TextureData) { return }

func (self *FontAtlas) TexList() (r0 vectors.Vector[TextureData]) { return }

func (self *FontAtlas) Locked() (r0 bool) { return }

func (self *FontAtlas) RendererHasTextures() (r0 bool) { return }

func (self *FontAtlas) TexIsBuilt() (r0 bool) { return }

func (self *FontAtlas) TexPixelsUseColors() (r0 bool) { return }

func (self *FontAtlas) TexUvScale() (r0 Vec2) { return }

func (self *FontAtlas) TexUvWhitePixel() (r0 Vec2) { return }

func (self *FontAtlas) Fonts() (r0 vectors.Vector[Font]) { return }

func (self *FontAtlas) Sources() (r0 vectors.Vector[FontConfig]) { return }

func (self *FontAtlas) TexUvLines() (r0 [33]Vec4) { return }

func (self *FontAtlas) TexNextUniqueID() (r0 int32) { return }

func (self *FontAtlas) FontNextUniqueID() (r0 int32) { return }

func (self *FontAtlas) DrawListSharedDatas() (r0 vectors.Vector[DrawListSharedData]) { return }

func (self *FontAtlas) Builder() (r0 *FontAtlasBuilder) { return }

func (self *FontAtlas) FontLoader() (r0 *FontLoader) { return }

func (self *FontAtlas) FontLoaderName() (r0 string) { return }

func (self *FontAtlas) FontLoaderData() (r0 uintptr) { return }

func (self *FontAtlas) FontLoaderFlags() (r0 uint32) { return }

func (self *FontAtlas) RefCount() (r0 int32) { return }

func (self *FontAtlas) OwnerContext() (r0 *Context) { return }

func (self FontAtlasBuilder) SetPackContext(v stbrpcontextopaque) {}

func (self FontAtlasBuilder) SetRects(v vectors.Vector[TextureRect]) {}

func (self FontAtlasBuilder) SetRectsIndex(v vectors.Vector[FontAtlasRectEntry]) {}

func (self FontAtlasBuilder) SetRectsIndexFreeListStart(v int32) {}

func (self FontAtlasBuilder) SetRectsPackedCount(v int32) {}

func (self FontAtlasBuilder) SetRectsPackedSurface(v int32) {}

func (self FontAtlasBuilder) SetRectsDiscardedCount(v int32) {}

func (self FontAtlasBuilder) SetRectsDiscardedSurface(v int32) {}

func (self FontAtlasBuilder) SetFrameCount(v int32) {}

func (self FontAtlasBuilder) SetMaxRectSize(v Vec2i) {}

func (self FontAtlasBuilder) SetMaxRectBounds(v Vec2i) {}

func (self FontAtlasBuilder) SetLockDisableResize(v bool) {}

func (self FontAtlasBuilder) SetPreloadedAllGlyphsRanges(v bool) {}

func (self FontAtlasBuilder) SetBakedMap(v Storage) {}

func (self FontAtlasBuilder) SetBakedDiscardedCount(v int32) {}

func (self FontAtlasBuilder) SetPackIdMouseCursors(v FontAtlasRectId) {}

func (self FontAtlasBuilder) SetPackIdLinesTexData(v FontAtlasRectId) {}

func (self *FontAtlasBuilder) PackContext() (r0 stbrpcontextopaque) { return }

func (self *FontAtlasBuilder) Rects() (r0 vectors.Vector[TextureRect]) { return }

func (self *FontAtlasBuilder) RectsIndex() (r0 vectors.Vector[FontAtlasRectEntry]) { return }

func (self *FontAtlasBuilder) RectsIndexFreeListStart() (r0 int32) { return }

func (self *FontAtlasBuilder) RectsPackedCount() (r0 int32) { return }

func (self *FontAtlasBuilder) RectsPackedSurface() (r0 int32) { return }

func (self *FontAtlasBuilder) RectsDiscardedCount() (r0 int32) { return }

func (self *FontAtlasBuilder) RectsDiscardedSurface() (r0 int32) { return }

func (self *FontAtlasBuilder) FrameCount() (r0 int32) { return }

func (self *FontAtlasBuilder) MaxRectSize() (r0 Vec2i) { return }

func (self *FontAtlasBuilder) MaxRectBounds() (r0 Vec2i) { return }

func (self *FontAtlasBuilder) LockDisableResize() (r0 bool) { return }

func (self *FontAtlasBuilder) PreloadedAllGlyphsRanges() (r0 bool) { return }

func (self *FontAtlasBuilder) BakedMap() (r0 Storage) { return }

func (self *FontAtlasBuilder) BakedDiscardedCount() (r0 int32) { return }

func (self *FontAtlasBuilder) PackIdMouseCursors() (r0 FontAtlasRectId) { return }

func (self *FontAtlasBuilder) PackIdLinesTexData() (r0 FontAtlasRectId) { return }

func (self FontAtlasPostProcessData) SetFontAtlas(v *FontAtlas) {}

func (self FontAtlasPostProcessData) SetFont(v *Font) {}

func (self FontAtlasPostProcessData) SetFontSrc(v *FontConfig) {}

func (self FontAtlasPostProcessData) SetFontBaked(v *FontBaked) {}

func (self FontAtlasPostProcessData) SetGlyph(v *FontGlyph) {}

func (self FontAtlasPostProcessData) SetPixels(v uintptr) {}

func (self FontAtlasPostProcessData) SetFormat(v TextureFormat) {}

func (self FontAtlasPostProcessData) SetPitch(v int32) {}

func (self FontAtlasPostProcessData) SetWidth(v int32) {}

func (self FontAtlasPostProcessData) SetHeight(v int32) {}

func (self *FontAtlasPostProcessData) FontAtlas() (r0 *FontAtlas) { return }

func (self *FontAtlasPostProcessData) Font() (r0 *Font) { return }

func (self *FontAtlasPostProcessData) FontSrc() (r0 *FontConfig) { return }

func (self *FontAtlasPostProcessData) FontBaked() (r0 *FontBaked) { return }

func (self *FontAtlasPostProcessData) Glyph() (r0 *FontGlyph) { return }

func (self *FontAtlasPostProcessData) Pixels() (r0 uintptr) { return }

func (self *FontAtlasPostProcessData) Format() (r0 TextureFormat) { return }

func (self *FontAtlasPostProcessData) Pitch() (r0 int32) { return }

func (self *FontAtlasPostProcessData) Width() (r0 int32) { return }

func (self *FontAtlasPostProcessData) Height() (r0 int32) { return }

func (self FontAtlasRect) SetX(v uint16) {}

func (self FontAtlasRect) SetY(v uint16) {}

func (self FontAtlasRect) SetW(v uint16) {}

func (self FontAtlasRect) SetH(v uint16) {}

func (self FontAtlasRect) SetUv0(v Vec2) {}

func (self FontAtlasRect) SetUv1(v Vec2) {}

func (self *FontAtlasRect) X() (r0 uint16) { return }

func (self *FontAtlasRect) Y() (r0 uint16) { return }

func (self *FontAtlasRect) W() (r0 uint16) { return }

func (self *FontAtlasRect) H() (r0 uint16) { return }

func (self *FontAtlasRect) Uv0() (r0 Vec2) { return }

func (self *FontAtlasRect) Uv1() (r0 Vec2) { return }

func (self FontAtlasRectEntry) SetTargetIndex(v int32) {}

func (self FontAtlasRectEntry) SetGeneration(v uint32) {}

func (self FontAtlasRectEntry) SetIsUsed(v uint32) {}

func (self *FontAtlasRectEntry) TargetIndex() (r0 int32) { return }

func (self *FontAtlasRectEntry) Generation() (r0 uint32) { return }

func (self *FontAtlasRectEntry) IsUsed() (r0 uint32) { return }

func (self FontBaked) SetIndexAdvanceX(v vectors.Vector[float32]) {}

func (self FontBaked) SetFallbackAdvanceX(v float32) {}

func (self FontBaked) SetSize(v float32) {}

func (self FontBaked) SetRasterizerDensity(v float32) {}

func (self FontBaked) SetIndexLookup(v vectors.Vector[uint16]) {}

func (self FontBaked) SetGlyphs(v vectors.Vector[FontGlyph]) {}

func (self FontBaked) SetFallbackGlyphIndex(v int32) {}

func (self FontBaked) SetAscent(v float32) {}

func (self FontBaked) SetDescent(v float32) {}

func (self FontBaked) SetMetricsTotalSurface(v uint32) {}

func (self FontBaked) SetWantDestroy(v uint32) {}

func (self FontBaked) SetLoadNoFallback(v uint32) {}

func (self FontBaked) SetLoadNoRenderOnLayout(v uint32) {}

func (self FontBaked) SetLastUsedFrame(v int32) {}

func (self FontBaked) SetBakedId(v ID) {}

func (self FontBaked) SetContainerFont(v *Font) {}

func (self FontBaked) SetFontLoaderDatas(v uintptr) {}

func (self *FontBaked) IndexAdvanceX() (r0 vectors.Vector[float32]) { return }

func (self *FontBaked) FallbackAdvanceX() (r0 float32) { return }

func (self *FontBaked) Size() (r0 float32) { return }

func (self *FontBaked) RasterizerDensity() (r0 float32) { return }

func (self *FontBaked) IndexLookup() (r0 vectors.Vector[uint16]) { return }

func (self *FontBaked) Glyphs() (r0 vectors.Vector[FontGlyph]) { return }

func (self *FontBaked) FallbackGlyphIndex() (r0 int32) { return }

func (self *FontBaked) Ascent() (r0 float32) { return }

func (self *FontBaked) Descent() (r0 float32) { return }

func (self *FontBaked) MetricsTotalSurface() (r0 uint32) { return }

func (self *FontBaked) WantDestroy() (r0 uint32) { return }

func (self *FontBaked) LoadNoFallback() (r0 uint32) { return }

func (self *FontBaked) LoadNoRenderOnLayout() (r0 uint32) { return }

func (self *FontBaked) LastUsedFrame() (r0 int32) { return }

func (self *FontBaked) BakedId() (r0 ID) { return }

func (self *FontBaked) ContainerFont() (r0 *Font) { return }

func (self *FontBaked) FontLoaderDatas() (r0 uintptr) { return }

func (self FontConfig) SetName(v *[40]rune) {}

func (self FontConfig) SetFontData(v uintptr) {}

func (self FontConfig) SetFontDataSize(v int32) {}

func (self FontConfig) SetFontDataOwnedByAtlas(v bool) {}

func (self FontConfig) SetMergeMode(v bool) {}

func (self FontConfig) SetPixelSnapH(v bool) {}

func (self FontConfig) SetPixelSnapV(v bool) {}

func (self FontConfig) SetOversampleH(v int) {}

func (self FontConfig) SetOversampleV(v int) {}

func (self FontConfig) SetEllipsisChar(v Wchar) {}

func (self FontConfig) SetSizePixels(v float32) {}

func (self FontConfig) SetGlyphRanges(v *Wchar) {}

func (self FontConfig) SetGlyphExcludeRanges(v *Wchar) {}

func (self FontConfig) SetGlyphOffset(v Vec2) {}

func (self FontConfig) SetGlyphMinAdvanceX(v float32) {}

func (self FontConfig) SetGlyphMaxAdvanceX(v float32) {}

func (self FontConfig) SetGlyphExtraAdvanceX(v float32) {}

func (self FontConfig) SetFontNo(v uint32) {}

func (self FontConfig) SetFontLoaderFlags(v uint32) {}

func (self FontConfig) SetRasterizerMultiply(v float32) {}

func (self FontConfig) SetRasterizerDensity(v float32) {}

func (self FontConfig) SetFlags(v FontFlags) {}

func (self FontConfig) SetDstFont(v *Font) {}

func (self FontConfig) SetFontLoader(v *FontLoader) {}

func (self FontConfig) SetFontLoaderData(v uintptr) {}

func (self *FontConfig) Name() (r0 [40]rune) { return }

func (self *FontConfig) FontData() (r0 uintptr) { return }

func (self *FontConfig) FontDataSize() (r0 int32) { return }

func (self *FontConfig) FontDataOwnedByAtlas() (r0 bool) { return }

func (self *FontConfig) MergeMode() (r0 bool) { return }

func (self *FontConfig) PixelSnapH() (r0 bool) { return }

func (self *FontConfig) PixelSnapV() (r0 bool) { return }

func (self *FontConfig) OversampleH() (r0 int) { return }

func (self *FontConfig) OversampleV() (r0 int) { return }

func (self *FontConfig) EllipsisChar() (r0 Wchar) { return }

func (self *FontConfig) SizePixels() (r0 float32) { return }

func (self *FontConfig) GlyphRanges() (r0 *Wchar) { return }

func (self *FontConfig) GlyphExcludeRanges() (r0 *Wchar) { return }

func (self *FontConfig) GlyphOffset() (r0 Vec2) { return }

func (self *FontConfig) GlyphMinAdvanceX() (r0 float32) { return }

func (self *FontConfig) GlyphMaxAdvanceX() (r0 float32) { return }

func (self *FontConfig) GlyphExtraAdvanceX() (r0 float32) { return }

func (self *FontConfig) FontNo() (r0 uint32) { return }

func (self *FontConfig) FontLoaderFlags() (r0 uint32) { return }

func (self *FontConfig) RasterizerMultiply() (r0 float32) { return }

func (self *FontConfig) RasterizerDensity() (r0 float32) { return }

func (self *FontConfig) Flags() (r0 FontFlags) { return }

func (self *FontConfig) DstFont() (r0 *Font) { return }

func (self *FontConfig) FontLoader() (r0 *FontLoader) { return }

func (self *FontConfig) FontLoaderData() (r0 uintptr) { return }

func (self FontGlyph) SetColored(v uint32) {}

func (self FontGlyph) SetVisible(v uint32) {}

func (self FontGlyph) SetSourceIdx(v uint32) {}

func (self FontGlyph) SetCodepoint(v uint32) {}

func (self FontGlyph) SetAdvanceX(v float32) {}

func (self FontGlyph) SetX0(v float32) {}

func (self FontGlyph) SetY0(v float32) {}

func (self FontGlyph) SetX1(v float32) {}

func (self FontGlyph) SetY1(v float32) {}

func (self FontGlyph) SetU0(v float32) {}

func (self FontGlyph) SetV0(v float32) {}

func (self FontGlyph) SetU1(v float32) {}

func (self FontGlyph) SetV1(v float32) {}

func (self FontGlyph) SetPackId(v int32) {}

func (self *FontGlyph) Colored() (r0 uint32) { return }

func (self *FontGlyph) Visible() (r0 uint32) { return }

func (self *FontGlyph) SourceIdx() (r0 uint32) { return }

func (self *FontGlyph) Codepoint() (r0 uint32) { return }

func (self *FontGlyph) AdvanceX() (r0 float32) { return }

func (self *FontGlyph) X0() (r0 float32) { return }

func (self *FontGlyph) Y0() (r0 float32) { return }

func (self *FontGlyph) X1() (r0 float32) { return }

func (self *FontGlyph) Y1() (r0 float32) { return }

func (self *FontGlyph) U0() (r0 float32) { return }

func (self *FontGlyph) V0() (r0 float32) { return }

func (self *FontGlyph) U1() (r0 float32) { return }

func (self *FontGlyph) V1() (r0 float32) { return }

func (self *FontGlyph) PackId() (r0 int32) { return }

func (self FontGlyphRangesBuilder) SetUsedChars(v vectors.Vector[uint32]) {}

func (self *FontGlyphRangesBuilder) UsedChars() (r0 vectors.Vector[uint32]) { return }

func (self FontLoader) SetName(v string) {}

func (self FontLoader) SetFontBakedSrcLoaderDataSize(v uint64) {}

func (self *FontLoader) Name() (r0 string) { return }

func (self *FontLoader) FontBakedSrcLoaderDataSize() (r0 uint64) { return }

func (self FontStackData) SetFont(v *Font) {}

func (self FontStackData) SetFontSizeBeforeScaling(v float32) {}

func (self FontStackData) SetFontSizeAfterScaling(v float32) {}

func (self *FontStackData) Font() (r0 *Font) { return }

func (self *FontStackData) FontSizeBeforeScaling() (r0 float32) { return }

func (self *FontStackData) FontSizeAfterScaling() (r0 float32) { return }

func (self BoxSelectState) SetID(v ID) {}

func (self BoxSelectState) SetIsActive(v bool) {}

func (self BoxSelectState) SetIsStarting(v bool) {}

func (self BoxSelectState) SetIsStartedFromVoid(v bool) {}

func (self BoxSelectState) SetIsStartedSetNavIdOnce(v bool) {}

func (self BoxSelectState) SetRequestClear(v bool) {}

func (self BoxSelectState) SetKeyMods(v KeyChord) {}

func (self BoxSelectState) SetStartPosRel(v Vec2) {}

func (self BoxSelectState) SetEndPosRel(v Vec2) {}

func (self BoxSelectState) SetScrollAccum(v Vec2) {}

func (self BoxSelectState) SetWindow(v *Window) {}

func (self BoxSelectState) SetUnclipMode(v bool) {}

func (self BoxSelectState) SetUnclipRect(v Rect) {}

func (self BoxSelectState) SetBoxSelectRectPrev(v Rect) {}

func (self BoxSelectState) SetBoxSelectRectCurr(v Rect) {}

func (self *BoxSelectState) ID() (r0 ID) { return }

func (self *BoxSelectState) IsActive() (r0 bool) { return }

func (self *BoxSelectState) IsStarting() (r0 bool) { return }

func (self *BoxSelectState) IsStartedFromVoid() (r0 bool) { return }

func (self *BoxSelectState) IsStartedSetNavIdOnce() (r0 bool) { return }

func (self *BoxSelectState) RequestClear() (r0 bool) { return }

func (self *BoxSelectState) KeyMods() (r0 KeyChord) { return }

func (self *BoxSelectState) StartPosRel() (r0 Vec2) { return }

func (self *BoxSelectState) EndPosRel() (r0 Vec2) { return }

func (self *BoxSelectState) ScrollAccum() (r0 Vec2) { return }

func (self *BoxSelectState) Window() (r0 *Window) { return }

func (self *BoxSelectState) UnclipMode() (r0 bool) { return }

func (self *BoxSelectState) UnclipRect() (r0 Rect) { return }

func (self *BoxSelectState) BoxSelectRectPrev() (r0 Rect) { return }

func (self *BoxSelectState) BoxSelectRectCurr() (r0 Rect) { return }

func (self ColorMod) SetCol(v Col) {}

func (self ColorMod) SetBackupValue(v Vec4) {}

func (self *ColorMod) Col() (r0 Col) { return }

func (self *ColorMod) BackupValue() (r0 Vec4) { return }

func (self ComboPreviewData) SetPreviewRect(v Rect) {}

func (self ComboPreviewData) SetBackupCursorPos(v Vec2) {}

func (self ComboPreviewData) SetBackupCursorMaxPos(v Vec2) {}

func (self ComboPreviewData) SetBackupCursorPosPrevLine(v Vec2) {}

func (self ComboPreviewData) SetBackupPrevLineTextBaseOffset(v float32) {}

func (self ComboPreviewData) SetBackupLayout(v LayoutType) {}

func (self *ComboPreviewData) PreviewRect() (r0 Rect) { return }

func (self *ComboPreviewData) BackupCursorPos() (r0 Vec2) { return }

func (self *ComboPreviewData) BackupCursorMaxPos() (r0 Vec2) { return }

func (self *ComboPreviewData) BackupCursorPosPrevLine() (r0 Vec2) { return }

func (self *ComboPreviewData) BackupPrevLineTextBaseOffset() (r0 float32) { return }

func (self *ComboPreviewData) BackupLayout() (r0 LayoutType) { return }

func (self Context) SetInitialized(v bool) {}

func (self Context) SetIO(v IO) {}

func (self Context) SetPlatformIO(v PlatformIO) {}

func (self Context) SetStyle(v Style) {}

func (self Context) SetConfigFlagsCurrFrame(v ConfigFlags) {}

func (self Context) SetConfigFlagsLastFrame(v ConfigFlags) {}

func (self Context) SetFont(v *Font) {}

func (self Context) SetFontBaked(v *FontBaked) {}

func (self Context) SetFontSize(v float32) {}

func (self Context) SetFontSizeBase(v float32) {}

func (self Context) SetFontBakedScale(v float32) {}

func (self Context) SetFontRasterizerDensity(v float32) {}

func (self Context) SetCurrentDpiScale(v float32) {}

func (self Context) SetDrawListSharedData(v DrawListSharedData) {}

func (self Context) SetTime(v float64) {}

func (self Context) SetFrameCount(v int32) {}

func (self Context) SetFrameCountEnded(v int32) {}

func (self Context) SetFrameCountPlatformEnded(v int32) {}

func (self Context) SetFrameCountRendered(v int32) {}

func (self Context) SetWithinEndChildID(v ID) {}

func (self Context) SetWithinFrameScope(v bool) {}

func (self Context) SetWithinFrameScopeWithImplicitWindow(v bool) {}

func (self Context) SetGcCompactAll(v bool) {}

func (self Context) SetTestEngineHookItems(v bool) {}

func (self Context) SetTestEngine(v uintptr) {}

func (self Context) SetContextName(v *[16]rune) {}

func (self Context) SetInputEventsQueue(v vectors.Vector[InputEvent]) {}

func (self Context) SetInputEventsTrail(v vectors.Vector[InputEvent]) {}

func (self Context) SetInputEventsNextMouseSource(v MouseSource) {}

func (self Context) SetInputEventsNextEventId(v uint32) {}

func (self Context) SetCurrentWindowStack(v vectors.Vector[WindowStackData]) {}

func (self Context) SetWindowsById(v Storage) {}

func (self Context) SetWindowsActiveCount(v int32) {}

func (self Context) SetWindowsBorderHoverPadding(v float32) {}

func (self Context) SetDebugBreakInWindow(v ID) {}

func (self Context) SetCurrentWindow(v *Window) {}

func (self Context) SetHoveredWindow(v *Window) {}

func (self Context) SetHoveredWindowUnderMovingWindow(v *Window) {}

func (self Context) SetHoveredWindowBeforeClear(v *Window) {}

func (self Context) SetMovingWindow(v *Window) {}

func (self Context) SetWheelingWindow(v *Window) {}

func (self Context) SetWheelingWindowRefMousePos(v Vec2) {}

func (self Context) SetWheelingWindowStartFrame(v int32) {}

func (self Context) SetWheelingWindowScrolledFrame(v int32) {}

func (self Context) SetWheelingWindowReleaseTimer(v float32) {}

func (self Context) SetWheelingWindowWheelRemainder(v Vec2) {}

func (self Context) SetWheelingAxisAvg(v Vec2) {}

func (self Context) SetDebugDrawIdConflictsId(v ID) {}

func (self Context) SetDebugHookIdInfoId(v ID) {}

func (self Context) SetHoveredId(v ID) {}

func (self Context) SetHoveredIdPreviousFrame(v ID) {}

func (self Context) SetHoveredIdPreviousFrameItemCount(v int32) {}

func (self Context) SetHoveredIdTimer(v float32) {}

func (self Context) SetHoveredIdNotActiveTimer(v float32) {}

func (self Context) SetHoveredIdAllowOverlap(v bool) {}

func (self Context) SetHoveredIdIsDisabled(v bool) {}

func (self Context) SetItemUnclipByLog(v bool) {}

func (self Context) SetActiveId(v ID) {}

func (self Context) SetActiveIdIsAlive(v ID) {}

func (self Context) SetActiveIdTimer(v float32) {}

func (self Context) SetActiveIdIsJustActivated(v bool) {}

func (self Context) SetActiveIdAllowOverlap(v bool) {}

func (self Context) SetActiveIdNoClearOnFocusLoss(v bool) {}

func (self Context) SetActiveIdHasBeenPressedBefore(v bool) {}

func (self Context) SetActiveIdHasBeenEditedBefore(v bool) {}

func (self Context) SetActiveIdHasBeenEditedThisFrame(v bool) {}

func (self Context) SetActiveIdFromShortcut(v bool) {}

func (self Context) SetActiveIdDisabledId(v ID) {}

func (self Context) SetActiveIdMouseButton(v int32) {}

func (self Context) SetActiveIdClickOffset(v Vec2) {}

func (self Context) SetActiveIdWindow(v *Window) {}

func (self Context) SetActiveIdSource(v InputSource) {}

func (self Context) SetActiveIdPreviousFrame(v ID) {}

func (self Context) SetDeactivatedItemData(v DeactivatedItemData) {}

func (self Context) SetActiveIdValueOnActivation(v DataTypeStorage) {}

func (self Context) SetLastActiveId(v ID) {}

func (self Context) SetLastActiveIdTimer(v float32) {}

func (self Context) SetLastKeyModsChangeTime(v float64) {}

func (self Context) SetLastKeyModsChangeFromNoneTime(v float64) {}

func (self Context) SetLastKeyboardKeyPressTime(v float64) {}

func (self Context) SetKeysMayBeCharInput(v BitArrayForNamedKeys) {}

func (self Context) SetKeysOwnerData(v *[155]KeyOwnerData) {}

func (self Context) SetKeysRoutingTable(v KeyRoutingTable) {}

func (self Context) SetActiveIdUsingNavDirMask(v uint32) {}

func (self Context) SetActiveIdUsingAllKeyboardKeys(v bool) {}

func (self Context) SetDebugBreakInShortcutRouting(v KeyChord) {}

func (self Context) SetCurrentFocusScopeId(v ID) {}

func (self Context) SetCurrentItemFlags(v ItemFlags) {}

func (self Context) SetDebugLocateId(v ID) {}

func (self Context) SetNextItemData(v NextItemData) {}

func (self Context) SetLastItemData(v LastItemData) {}

func (self Context) SetNextWindowData(v NextWindowData) {}

func (self Context) SetDebugShowGroupRects(v bool) {}

func (self Context) SetDebugFlashStyleColorIdx(v Col) {}

func (self Context) SetColorStack(v vectors.Vector[ColorMod]) {}

func (self Context) SetStyleVarStack(v vectors.Vector[StyleMod]) {}

func (self Context) SetFontStack(v vectors.Vector[FontStackData]) {}

func (self Context) SetFocusScopeStack(v vectors.Vector[FocusScopeData]) {}

func (self Context) SetItemFlagsStack(v vectors.Vector[ItemFlags]) {}

func (self Context) SetGroupStack(v vectors.Vector[GroupData]) {}

func (self Context) SetOpenPopupStack(v vectors.Vector[PopupData]) {}

func (self Context) SetBeginPopupStack(v vectors.Vector[PopupData]) {}

func (self Context) SetTreeNodeStack(v vectors.Vector[TreeNodeStackData]) {}

func (self Context) SetCurrentViewport(v *ViewportP) {}

func (self Context) SetMouseViewport(v *ViewportP) {}

func (self Context) SetMouseLastHoveredViewport(v *ViewportP) {}

func (self Context) SetPlatformLastFocusedViewportId(v ID) {}

func (self Context) SetFallbackMonitor(v PlatformMonitor) {}

func (self Context) SetPlatformMonitorsFullWorkRect(v Rect) {}

func (self Context) SetViewportCreatedCount(v int32) {}

func (self Context) SetPlatformWindowsCreatedCount(v int32) {}

func (self Context) SetViewportFocusedStampCount(v int32) {}

func (self Context) SetNavCursorVisible(v bool) {}

func (self Context) SetNavHighlightItemUnderNav(v bool) {}

func (self Context) SetNavMousePosDirty(v bool) {}

func (self Context) SetNavIdIsAlive(v bool) {}

func (self Context) SetNavId(v ID) {}

func (self Context) SetNavWindow(v *Window) {}

func (self Context) SetNavFocusScopeId(v ID) {}

func (self Context) SetNavLayer(v NavLayer) {}

func (self Context) SetNavActivateId(v ID) {}

func (self Context) SetNavActivateDownId(v ID) {}

func (self Context) SetNavActivatePressedId(v ID) {}

func (self Context) SetNavActivateFlags(v ActivateFlags) {}

func (self Context) SetNavFocusRoute(v vectors.Vector[FocusScopeData]) {}

func (self Context) SetNavHighlightActivatedId(v ID) {}

func (self Context) SetNavHighlightActivatedTimer(v float32) {}

func (self Context) SetNavNextActivateId(v ID) {}

func (self Context) SetNavNextActivateFlags(v ActivateFlags) {}

func (self Context) SetNavInputSource(v InputSource) {}

func (self Context) SetNavLastValidSelectionUserData(v SelectionUserData) {}

func (self Context) SetNavCursorHideFrames(v int) {}

func (self Context) SetNavAnyRequest(v bool) {}

func (self Context) SetNavInitRequest(v bool) {}

func (self Context) SetNavInitRequestFromMove(v bool) {}

func (self Context) SetNavInitResult(v NavItemData) {}

func (self Context) SetNavMoveSubmitted(v bool) {}

func (self Context) SetNavMoveScoringItems(v bool) {}

func (self Context) SetNavMoveForwardToNextFrame(v bool) {}

func (self Context) SetNavMoveFlags(v NavMoveFlags) {}

func (self Context) SetNavMoveScrollFlags(v ScrollFlags) {}

func (self Context) SetNavMoveKeyMods(v KeyChord) {}

func (self Context) SetNavMoveDir(v Dir) {}

func (self Context) SetNavMoveDirForDebug(v Dir) {}

func (self Context) SetNavMoveClipDir(v Dir) {}

func (self Context) SetNavScoringRect(v Rect) {}

func (self Context) SetNavScoringNoClipRect(v Rect) {}

func (self Context) SetNavScoringDebugCount(v int32) {}

func (self Context) SetNavTabbingDir(v int32) {}

func (self Context) SetNavTabbingCounter(v int32) {}

func (self Context) SetNavMoveResultLocal(v NavItemData) {}

func (self Context) SetNavMoveResultLocalVisible(v NavItemData) {}

func (self Context) SetNavMoveResultOther(v NavItemData) {}

func (self Context) SetNavTabbingResultFirst(v NavItemData) {}

func (self Context) SetNavJustMovedFromFocusScopeId(v ID) {}

func (self Context) SetNavJustMovedToId(v ID) {}

func (self Context) SetNavJustMovedToFocusScopeId(v ID) {}

func (self Context) SetNavJustMovedToKeyMods(v KeyChord) {}

func (self Context) SetNavJustMovedToIsTabbing(v bool) {}

func (self Context) SetNavJustMovedToHasSelectionData(v bool) {}

func (self Context) SetConfigNavWindowingWithGamepad(v bool) {}

func (self Context) SetConfigNavWindowingKeyNext(v KeyChord) {}

func (self Context) SetConfigNavWindowingKeyPrev(v KeyChord) {}

func (self Context) SetNavWindowingTarget(v *Window) {}

func (self Context) SetNavWindowingTargetAnim(v *Window) {}

func (self Context) SetNavWindowingListWindow(v *Window) {}

func (self Context) SetNavWindowingTimer(v float32) {}

func (self Context) SetNavWindowingHighlightAlpha(v float32) {}

func (self Context) SetNavWindowingInputSource(v InputSource) {}

func (self Context) SetNavWindowingToggleLayer(v bool) {}

func (self Context) SetNavWindowingToggleKey(v Key) {}

func (self Context) SetNavWindowingAccumDeltaPos(v Vec2) {}

func (self Context) SetNavWindowingAccumDeltaSize(v Vec2) {}

func (self Context) SetDimBgRatio(v float32) {}

func (self Context) SetDragDropActive(v bool) {}

func (self Context) SetDragDropWithinSource(v bool) {}

func (self Context) SetDragDropWithinTarget(v bool) {}

func (self Context) SetDragDropSourceFlags(v DragDropFlags) {}

func (self Context) SetDragDropSourceFrameCount(v int32) {}

func (self Context) SetDragDropMouseButton(v int32) {}

func (self Context) SetDragDropPayload(v Payload) {}

func (self Context) SetDragDropTargetRect(v Rect) {}

func (self Context) SetDragDropTargetClipRect(v Rect) {}

func (self Context) SetDragDropTargetId(v ID) {}

func (self Context) SetDragDropTargetFullViewport(v ID) {}

func (self Context) SetDragDropAcceptFlags(v DragDropFlags) {}

func (self Context) SetDragDropAcceptIdCurrRectSurface(v float32) {}

func (self Context) SetDragDropAcceptIdCurr(v ID) {}

func (self Context) SetDragDropAcceptIdPrev(v ID) {}

func (self Context) SetDragDropAcceptFrameCount(v int32) {}

func (self Context) SetDragDropHoldJustPressedId(v ID) {}

func (self Context) SetDragDropPayloadBufLocal(v *[16]uint) {}

func (self Context) SetClipperTempDataStacked(v int32) {}

func (self Context) SetClipperTempData(v vectors.Vector[ListClipperData]) {}

func (self Context) SetCurrentTable(v *Table) {}

func (self Context) SetDebugBreakInTable(v ID) {}

func (self Context) SetTablesTempDataStacked(v int32) {}

func (self Context) SetTablesTempData(v vectors.Vector[TableTempData]) {}

func (self Context) SetTablesLastTimeActive(v vectors.Vector[float32]) {}

func (self Context) SetDrawChannelsTempMergeBuffer(v vectors.Vector[DrawChannel]) {}

func (self Context) SetCurrentTabBar(v *TabBar) {}

func (self Context) SetCurrentTabBarStack(v vectors.Vector[PtrOrIndex]) {}

func (self Context) SetShrinkWidthBuffer(v vectors.Vector[ShrinkWidthItem]) {}

func (self Context) SetBoxSelectState(v BoxSelectState) {}

func (self Context) SetCurrentMultiSelect(v *MultiSelectTempData) {}

func (self Context) SetMultiSelectTempDataStacked(v int32) {}

func (self Context) SetMultiSelectTempData(v vectors.Vector[MultiSelectTempData]) {}

func (self Context) SetHoverItemDelayId(v ID) {}

func (self Context) SetHoverItemDelayIdPreviousFrame(v ID) {}

func (self Context) SetHoverItemDelayTimer(v float32) {}

func (self Context) SetHoverItemDelayClearTimer(v float32) {}

func (self Context) SetHoverItemUnlockedStationaryId(v ID) {}

func (self Context) SetHoverWindowUnlockedStationaryId(v ID) {}

func (self Context) SetMouseCursor(v MouseCursor) {}

func (self Context) SetMouseStationaryTimer(v float32) {}

func (self Context) SetMouseLastValidPos(v Vec2) {}

func (self Context) SetInputTextState(v InputTextState) {}

func (self Context) SetInputTextLineIndex(v TextIndex) {}

func (self Context) SetInputTextDeactivatedState(v InputTextDeactivatedState) {}

func (self Context) SetInputTextPasswordFontBackupBaked(v FontBaked) {}

func (self Context) SetInputTextPasswordFontBackupFlags(v FontFlags) {}

func (self Context) SetTempInputId(v ID) {}

func (self Context) SetDataTypeZeroValue(v DataTypeStorage) {}

func (self Context) SetBeginMenuDepth(v int32) {}

func (self Context) SetBeginComboDepth(v int32) {}

func (self Context) SetColorEditOptions(v ColorEditFlags) {}

func (self Context) SetColorEditCurrentID(v ID) {}

func (self Context) SetColorEditSavedID(v ID) {}

func (self Context) SetColorEditSavedHue(v float32) {}

func (self Context) SetColorEditSavedSat(v float32) {}

func (self Context) SetColorEditSavedColor(v uint32) {}

func (self Context) SetColorPickerRef(v Vec4) {}

func (self Context) SetComboPreviewData(v ComboPreviewData) {}

func (self Context) SetWindowResizeBorderExpectedRect(v Rect) {}

func (self Context) SetWindowResizeRelativeMode(v bool) {}

func (self Context) SetScrollbarSeekMode(v int16) {}

func (self Context) SetScrollbarClickDeltaToGrabCenter(v float32) {}

func (self Context) SetSliderGrabClickOffset(v float32) {}

func (self Context) SetSliderCurrentAccum(v float32) {}

func (self Context) SetSliderCurrentAccumDirty(v bool) {}

func (self Context) SetDragCurrentAccumDirty(v bool) {}

func (self Context) SetDragCurrentAccum(v float32) {}

func (self Context) SetDragSpeedDefaultRatio(v float32) {}

func (self Context) SetDisabledAlphaBackup(v float32) {}

func (self Context) SetDisabledStackSize(v int16) {}

func (self Context) SetTooltipOverrideCount(v int16) {}

func (self Context) SetTooltipPreviousWindow(v *Window) {}

func (self Context) SetClipboardHandlerData(v vectors.Vector[int8]) {}

func (self Context) SetMenusIdSubmittedThisFrame(v vectors.Vector[ID]) {}

func (self Context) SetTypingSelectState(v TypingSelectState) {}

func (self Context) SetPlatformImeData(v PlatformImeData) {}

func (self Context) SetPlatformImeDataPrev(v PlatformImeData) {}

func (self Context) SetDockContext(v DockContext) {}

func (self Context) SetSettingsLoaded(v bool) {}

func (self Context) SetSettingsDirtyTimer(v float32) {}

func (self Context) SetSettingsIniData(v TextBuffer) {}

func (self Context) SetSettingsHandlers(v vectors.Vector[SettingsHandler]) {}

func (self Context) SetHooks(v vectors.Vector[ContextHook]) {}

func (self Context) SetHookIdNext(v ID) {}

func (self Context) SetLocalizationTable(v *[13]string) {}

func (self Context) SetLogEnabled(v bool) {}

func (self Context) SetLogFlags(v LogFlags) {}

func (self Context) SetLogWindow(v *Window) {}

func (self Context) SetLogBuffer(v TextBuffer) {}

func (self Context) SetLogNextPrefix(v string) {}

func (self Context) SetLogNextSuffix(v string) {}

func (self Context) SetLogLinePosY(v float32) {}

func (self Context) SetLogLineFirstItem(v bool) {}

func (self Context) SetLogDepthRef(v int32) {}

func (self Context) SetLogDepthToExpand(v int32) {}

func (self Context) SetLogDepthToExpandDefault(v int32) {}

func (self Context) SetErrorCallback(v ErrorCallback) {}

func (self Context) SetErrorCallbackUserData(v uintptr) {}

func (self Context) SetErrorTooltipLockedPos(v Vec2) {}

func (self Context) SetErrorFirst(v bool) {}

func (self Context) SetErrorCountCurrentFrame(v int32) {}

func (self Context) SetStackSizesInNewFrame(v ErrorRecoveryState) {}

func (self Context) SetStackSizesInBeginForCurrentWindow(v *ErrorRecoveryState) {}

func (self Context) SetDebugDrawIdConflictsCount(v int32) {}

func (self Context) SetDebugLogFlags(v DebugLogFlags) {}

func (self Context) SetDebugLogBuf(v TextBuffer) {}

func (self Context) SetDebugLogIndex(v TextIndex) {}

func (self Context) SetDebugLogSkippedErrors(v int32) {}

func (self Context) SetDebugLogAutoDisableFlags(v DebugLogFlags) {}

func (self Context) SetDebugLogAutoDisableFrames(v byte) {}

func (self Context) SetDebugLocateFrames(v byte) {}

func (self Context) SetDebugBreakInLocateId(v bool) {}

func (self Context) SetDebugBreakKeyChord(v KeyChord) {}

func (self Context) SetDebugBeginReturnValueCullDepth(v int) {}

func (self Context) SetDebugItemPickerActive(v bool) {}

func (self Context) SetDebugItemPickerMouseButton(v byte) {}

func (self Context) SetDebugItemPickerBreakId(v ID) {}

func (self Context) SetDebugFlashStyleColorTime(v float32) {}

func (self Context) SetDebugFlashStyleColorBackup(v Vec4) {}

func (self Context) SetDebugMetricsConfig(v MetricsConfig) {}

func (self Context) SetDebugIDStackTool(v IDStackTool) {}

func (self Context) SetDebugAllocInfo(v DebugAllocInfo) {}

func (self Context) SetDebugHoveredDockNode(v *DockNode) {}

func (self Context) SetFramerateSecPerFrame(v *[60]float32) {}

func (self Context) SetFramerateSecPerFrameIdx(v int32) {}

func (self Context) SetFramerateSecPerFrameCount(v int32) {}

func (self Context) SetFramerateSecPerFrameAccum(v float32) {}

func (self Context) SetWantCaptureMouseNextFrame(v int32) {}

func (self Context) SetWantCaptureKeyboardNextFrame(v int32) {}

func (self Context) SetWantTextInputNextFrame(v int32) {}

func (self Context) SetTempBuffer(v vectors.Vector[int8]) {}

func (self Context) SetTempKeychordName(v *[64]rune) {}

func (self *Context) Initialized() (r0 bool) { return }

func (self *Context) IO() (r0 IO) { return }

func (self *Context) PlatformIO() (r0 PlatformIO) { return }

func (self *Context) Style() (r0 Style) { return }

func (self *Context) ConfigFlagsCurrFrame() (r0 ConfigFlags) { return }

func (self *Context) ConfigFlagsLastFrame() (r0 ConfigFlags) { return }

func (self *Context) FontAtlases() (r0 vectors.Vector[FontAtlas]) { return }

func (self *Context) Font() (r0 *Font) { return }

func (self *Context) FontBaked() (r0 *FontBaked) { return }

func (self *Context) FontSize() (r0 float32) { return }

func (self *Context) FontSizeBase() (r0 float32) { return }

func (self *Context) FontBakedScale() (r0 float32) { return }

func (self *Context) FontRasterizerDensity() (r0 float32) { return }

func (self *Context) CurrentDpiScale() (r0 float32) { return }

func (self *Context) DrawListSharedData() (r0 DrawListSharedData) { return }

func (self *Context) Time() (r0 float64) { return }

func (self *Context) FrameCount() (r0 int32) { return }

func (self *Context) FrameCountEnded() (r0 int32) { return }

func (self *Context) FrameCountPlatformEnded() (r0 int32) { return }

func (self *Context) FrameCountRendered() (r0 int32) { return }

func (self *Context) WithinEndChildID() (r0 ID) { return }

func (self *Context) WithinFrameScope() (r0 bool) { return }

func (self *Context) WithinFrameScopeWithImplicitWindow() (r0 bool) { return }

func (self *Context) GcCompactAll() (r0 bool) { return }

func (self *Context) TestEngineHookItems() (r0 bool) { return }

func (self *Context) TestEngine() (r0 uintptr) { return }

func (self *Context) ContextName() (r0 [16]rune) { return }

func (self *Context) InputEventsQueue() (r0 vectors.Vector[InputEvent]) { return }

func (self *Context) InputEventsTrail() (r0 vectors.Vector[InputEvent]) { return }

func (self *Context) InputEventsNextMouseSource() (r0 MouseSource) { return }

func (self *Context) InputEventsNextEventId() (r0 uint32) { return }

func (self *Context) Windows() (r0 vectors.Vector[Window]) { return }

func (self *Context) WindowsFocusOrder() (r0 vectors.Vector[Window]) { return }

func (self *Context) WindowsTempSortBuffer() (r0 vectors.Vector[Window]) { return }

func (self *Context) CurrentWindowStack() (r0 vectors.Vector[WindowStackData]) { return }

func (self *Context) WindowsById() (r0 Storage) { return }

func (self *Context) WindowsActiveCount() (r0 int32) { return }

func (self *Context) WindowsBorderHoverPadding() (r0 float32) { return }

func (self *Context) DebugBreakInWindow() (r0 ID) { return }

func (self *Context) CurrentWindow() (r0 *Window) { return }

func (self *Context) HoveredWindow() (r0 *Window) { return }

func (self *Context) HoveredWindowUnderMovingWindow() (r0 *Window) { return }

func (self *Context) HoveredWindowBeforeClear() (r0 *Window) { return }

func (self *Context) MovingWindow() (r0 *Window) { return }

func (self *Context) WheelingWindow() (r0 *Window) { return }

func (self *Context) WheelingWindowRefMousePos() (r0 Vec2) { return }

func (self *Context) WheelingWindowStartFrame() (r0 int32) { return }

func (self *Context) WheelingWindowScrolledFrame() (r0 int32) { return }

func (self *Context) WheelingWindowReleaseTimer() (r0 float32) { return }

func (self *Context) WheelingWindowWheelRemainder() (r0 Vec2) { return }

func (self *Context) WheelingAxisAvg() (r0 Vec2) { return }

func (self *Context) DebugDrawIdConflictsId() (r0 ID) { return }

func (self *Context) DebugHookIdInfoId() (r0 ID) { return }

func (self *Context) HoveredId() (r0 ID) { return }

func (self *Context) HoveredIdPreviousFrame() (r0 ID) { return }

func (self *Context) HoveredIdPreviousFrameItemCount() (r0 int32) { return }

func (self *Context) HoveredIdTimer() (r0 float32) { return }

func (self *Context) HoveredIdNotActiveTimer() (r0 float32) { return }

func (self *Context) HoveredIdAllowOverlap() (r0 bool) { return }

func (self *Context) HoveredIdIsDisabled() (r0 bool) { return }

func (self *Context) ItemUnclipByLog() (r0 bool) { return }

func (self *Context) ActiveId() (r0 ID) { return }

func (self *Context) ActiveIdIsAlive() (r0 ID) { return }

func (self *Context) ActiveIdTimer() (r0 float32) { return }

func (self *Context) ActiveIdIsJustActivated() (r0 bool) { return }

func (self *Context) ActiveIdAllowOverlap() (r0 bool) { return }

func (self *Context) ActiveIdNoClearOnFocusLoss() (r0 bool) { return }

func (self *Context) ActiveIdHasBeenPressedBefore() (r0 bool) { return }

func (self *Context) ActiveIdHasBeenEditedBefore() (r0 bool) { return }

func (self *Context) ActiveIdHasBeenEditedThisFrame() (r0 bool) { return }

func (self *Context) ActiveIdFromShortcut() (r0 bool) { return }

func (self *Context) ActiveIdDisabledId() (r0 ID) { return }

func (self *Context) ActiveIdMouseButton() (r0 int32) { return }

func (self *Context) ActiveIdClickOffset() (r0 Vec2) { return }

func (self *Context) ActiveIdWindow() (r0 *Window) { return }

func (self *Context) ActiveIdSource() (r0 InputSource) { return }

func (self *Context) ActiveIdPreviousFrame() (r0 ID) { return }

func (self *Context) DeactivatedItemData() (r0 DeactivatedItemData) { return }

func (self *Context) ActiveIdValueOnActivation() (r0 DataTypeStorage) { return }

func (self *Context) LastActiveId() (r0 ID) { return }

func (self *Context) LastActiveIdTimer() (r0 float32) { return }

func (self *Context) LastKeyModsChangeTime() (r0 float64) { return }

func (self *Context) LastKeyModsChangeFromNoneTime() (r0 float64) { return }

func (self *Context) LastKeyboardKeyPressTime() (r0 float64) { return }

func (self *Context) KeysMayBeCharInput() (r0 BitArrayForNamedKeys) { return }

func (self *Context) KeysOwnerData() (r0 [155]KeyOwnerData) { return }

func (self *Context) KeysRoutingTable() (r0 KeyRoutingTable) { return }

func (self *Context) ActiveIdUsingNavDirMask() (r0 uint32) { return }

func (self *Context) ActiveIdUsingAllKeyboardKeys() (r0 bool) { return }

func (self *Context) DebugBreakInShortcutRouting() (r0 KeyChord) { return }

func (self *Context) CurrentFocusScopeId() (r0 ID) { return }

func (self *Context) CurrentItemFlags() (r0 ItemFlags) { return }

func (self *Context) DebugLocateId() (r0 ID) { return }

func (self *Context) NextItemData() (r0 NextItemData) { return }

func (self *Context) LastItemData() (r0 LastItemData) { return }

func (self *Context) NextWindowData() (r0 NextWindowData) { return }

func (self *Context) DebugShowGroupRects() (r0 bool) { return }

func (self *Context) DebugFlashStyleColorIdx() (r0 Col) { return }

func (self *Context) ColorStack() (r0 vectors.Vector[ColorMod]) { return }

func (self *Context) StyleVarStack() (r0 vectors.Vector[StyleMod]) { return }

func (self *Context) FontStack() (r0 vectors.Vector[FontStackData]) { return }

func (self *Context) FocusScopeStack() (r0 vectors.Vector[FocusScopeData]) { return }

func (self *Context) ItemFlagsStack() (r0 vectors.Vector[ItemFlags]) { return }

func (self *Context) GroupStack() (r0 vectors.Vector[GroupData]) { return }

func (self *Context) OpenPopupStack() (r0 vectors.Vector[PopupData]) { return }

func (self *Context) BeginPopupStack() (r0 vectors.Vector[PopupData]) { return }

func (self *Context) TreeNodeStack() (r0 vectors.Vector[TreeNodeStackData]) { return }

func (self *Context) Viewports() (r0 vectors.Vector[ViewportP]) { return }

func (self *Context) CurrentViewport() (r0 *ViewportP) { return }

func (self *Context) MouseViewport() (r0 *ViewportP) { return }

func (self *Context) MouseLastHoveredViewport() (r0 *ViewportP) { return }

func (self *Context) PlatformLastFocusedViewportId() (r0 ID) { return }

func (self *Context) FallbackMonitor() (r0 PlatformMonitor) { return }

func (self *Context) PlatformMonitorsFullWorkRect() (r0 Rect) { return }

func (self *Context) ViewportCreatedCount() (r0 int32) { return }

func (self *Context) PlatformWindowsCreatedCount() (r0 int32) { return }

func (self *Context) ViewportFocusedStampCount() (r0 int32) { return }

func (self *Context) NavCursorVisible() (r0 bool) { return }

func (self *Context) NavHighlightItemUnderNav() (r0 bool) { return }

func (self *Context) NavMousePosDirty() (r0 bool) { return }

func (self *Context) NavIdIsAlive() (r0 bool) { return }

func (self *Context) NavId() (r0 ID) { return }

func (self *Context) NavWindow() (r0 *Window) { return }

func (self *Context) NavFocusScopeId() (r0 ID) { return }

func (self *Context) NavLayer() (r0 NavLayer) { return }

func (self *Context) NavActivateId() (r0 ID) { return }

func (self *Context) NavActivateDownId() (r0 ID) { return }

func (self *Context) NavActivatePressedId() (r0 ID) { return }

func (self *Context) NavActivateFlags() (r0 ActivateFlags) { return }

func (self *Context) NavFocusRoute() (r0 vectors.Vector[FocusScopeData]) { return }

func (self *Context) NavHighlightActivatedId() (r0 ID) { return }

func (self *Context) NavHighlightActivatedTimer() (r0 float32) { return }

func (self *Context) NavNextActivateId() (r0 ID) { return }

func (self *Context) NavNextActivateFlags() (r0 ActivateFlags) { return }

func (self *Context) NavInputSource() (r0 InputSource) { return }

func (self *Context) NavLastValidSelectionUserData() (r0 SelectionUserData) { return }

func (self *Context) NavCursorHideFrames() (r0 int) { return }

func (self *Context) NavAnyRequest() (r0 bool) { return }

func (self *Context) NavInitRequest() (r0 bool) { return }

func (self *Context) NavInitRequestFromMove() (r0 bool) { return }

func (self *Context) NavInitResult() (r0 NavItemData) { return }

func (self *Context) NavMoveSubmitted() (r0 bool) { return }

func (self *Context) NavMoveScoringItems() (r0 bool) { return }

func (self *Context) NavMoveForwardToNextFrame() (r0 bool) { return }

func (self *Context) NavMoveFlags() (r0 NavMoveFlags) { return }

func (self *Context) NavMoveScrollFlags() (r0 ScrollFlags) { return }

func (self *Context) NavMoveKeyMods() (r0 KeyChord) { return }

func (self *Context) NavMoveDir() (r0 Dir) { return }

func (self *Context) NavMoveDirForDebug() (r0 Dir) { return }

func (self *Context) NavMoveClipDir() (r0 Dir) { return }

func (self *Context) NavScoringRect() (r0 Rect) { return }

func (self *Context) NavScoringNoClipRect() (r0 Rect) { return }

func (self *Context) NavScoringDebugCount() (r0 int32) { return }

func (self *Context) NavTabbingDir() (r0 int32) { return }

func (self *Context) NavTabbingCounter() (r0 int32) { return }

func (self *Context) NavMoveResultLocal() (r0 NavItemData) { return }

func (self *Context) NavMoveResultLocalVisible() (r0 NavItemData) { return }

func (self *Context) NavMoveResultOther() (r0 NavItemData) { return }

func (self *Context) NavTabbingResultFirst() (r0 NavItemData) { return }

func (self *Context) NavJustMovedFromFocusScopeId() (r0 ID) { return }

func (self *Context) NavJustMovedToId() (r0 ID) { return }

func (self *Context) NavJustMovedToFocusScopeId() (r0 ID) { return }

func (self *Context) NavJustMovedToKeyMods() (r0 KeyChord) { return }

func (self *Context) NavJustMovedToIsTabbing() (r0 bool) { return }

func (self *Context) NavJustMovedToHasSelectionData() (r0 bool) { return }

func (self *Context) ConfigNavWindowingWithGamepad() (r0 bool) { return }

func (self *Context) ConfigNavWindowingKeyNext() (r0 KeyChord) { return }

func (self *Context) ConfigNavWindowingKeyPrev() (r0 KeyChord) { return }

func (self *Context) NavWindowingTarget() (r0 *Window) { return }

func (self *Context) NavWindowingTargetAnim() (r0 *Window) { return }

func (self *Context) NavWindowingListWindow() (r0 *Window) { return }

func (self *Context) NavWindowingTimer() (r0 float32) { return }

func (self *Context) NavWindowingHighlightAlpha() (r0 float32) { return }

func (self *Context) NavWindowingInputSource() (r0 InputSource) { return }

func (self *Context) NavWindowingToggleLayer() (r0 bool) { return }

func (self *Context) NavWindowingToggleKey() (r0 Key) { return }

func (self *Context) NavWindowingAccumDeltaPos() (r0 Vec2) { return }

func (self *Context) NavWindowingAccumDeltaSize() (r0 Vec2) { return }

func (self *Context) DimBgRatio() (r0 float32) { return }

func (self *Context) DragDropActive() (r0 bool) { return }

func (self *Context) DragDropWithinSource() (r0 bool) { return }

func (self *Context) DragDropWithinTarget() (r0 bool) { return }

func (self *Context) DragDropSourceFlags() (r0 DragDropFlags) { return }

func (self *Context) DragDropSourceFrameCount() (r0 int32) { return }

func (self *Context) DragDropMouseButton() (r0 int32) { return }

func (self *Context) DragDropPayload() (r0 Payload) { return }

func (self *Context) DragDropTargetRect() (r0 Rect) { return }

func (self *Context) DragDropTargetClipRect() (r0 Rect) { return }

func (self *Context) DragDropTargetId() (r0 ID) { return }

func (self *Context) DragDropTargetFullViewport() (r0 ID) { return }

func (self *Context) DragDropAcceptFlags() (r0 DragDropFlags) { return }

func (self *Context) DragDropAcceptIdCurrRectSurface() (r0 float32) { return }

func (self *Context) DragDropAcceptIdCurr() (r0 ID) { return }

func (self *Context) DragDropAcceptIdPrev() (r0 ID) { return }

func (self *Context) DragDropAcceptFrameCount() (r0 int32) { return }

func (self *Context) DragDropHoldJustPressedId() (r0 ID) { return }

func (self *Context) DragDropPayloadBufLocal() (r0 [16]uint) { return }

func (self *Context) ClipperTempDataStacked() (r0 int32) { return }

func (self *Context) ClipperTempData() (r0 vectors.Vector[ListClipperData]) { return }

func (self *Context) CurrentTable() (r0 *Table) { return }

func (self *Context) DebugBreakInTable() (r0 ID) { return }

func (self *Context) TablesTempDataStacked() (r0 int32) { return }

func (self *Context) TablesTempData() (r0 vectors.Vector[TableTempData]) { return }

func (self *Context) TablesLastTimeActive() (r0 vectors.Vector[float32]) { return }

func (self *Context) DrawChannelsTempMergeBuffer() (r0 vectors.Vector[DrawChannel]) { return }

func (self *Context) CurrentTabBar() (r0 *TabBar) { return }

func (self *Context) CurrentTabBarStack() (r0 vectors.Vector[PtrOrIndex]) { return }

func (self *Context) ShrinkWidthBuffer() (r0 vectors.Vector[ShrinkWidthItem]) { return }

func (self *Context) BoxSelectState() (r0 BoxSelectState) { return }

func (self *Context) CurrentMultiSelect() (r0 *MultiSelectTempData) { return }

func (self *Context) MultiSelectTempDataStacked() (r0 int32) { return }

func (self *Context) MultiSelectTempData() (r0 vectors.Vector[MultiSelectTempData]) { return }

func (self *Context) HoverItemDelayId() (r0 ID) { return }

func (self *Context) HoverItemDelayIdPreviousFrame() (r0 ID) { return }

func (self *Context) HoverItemDelayTimer() (r0 float32) { return }

func (self *Context) HoverItemDelayClearTimer() (r0 float32) { return }

func (self *Context) HoverItemUnlockedStationaryId() (r0 ID) { return }

func (self *Context) HoverWindowUnlockedStationaryId() (r0 ID) { return }

func (self *Context) MouseCursor() (r0 MouseCursor) { return }

func (self *Context) MouseStationaryTimer() (r0 float32) { return }

func (self *Context) MouseLastValidPos() (r0 Vec2) { return }

func (self *Context) InputTextState() (r0 InputTextState) { return }

func (self *Context) InputTextLineIndex() (r0 TextIndex) { return }

func (self *Context) InputTextDeactivatedState() (r0 InputTextDeactivatedState) { return }

func (self *Context) InputTextPasswordFontBackupBaked() (r0 FontBaked) { return }

func (self *Context) InputTextPasswordFontBackupFlags() (r0 FontFlags) { return }

func (self *Context) TempInputId() (r0 ID) { return }

func (self *Context) DataTypeZeroValue() (r0 DataTypeStorage) { return }

func (self *Context) BeginMenuDepth() (r0 int32) { return }

func (self *Context) BeginComboDepth() (r0 int32) { return }

func (self *Context) ColorEditOptions() (r0 ColorEditFlags) { return }

func (self *Context) ColorEditCurrentID() (r0 ID) { return }

func (self *Context) ColorEditSavedID() (r0 ID) { return }

func (self *Context) ColorEditSavedHue() (r0 float32) { return }

func (self *Context) ColorEditSavedSat() (r0 float32) { return }

func (self *Context) ColorEditSavedColor() (r0 uint32) { return }

func (self *Context) ColorPickerRef() (r0 Vec4) { return }

func (self *Context) ComboPreviewData() (r0 ComboPreviewData) { return }

func (self *Context) WindowResizeBorderExpectedRect() (r0 Rect) { return }

func (self *Context) WindowResizeRelativeMode() (r0 bool) { return }

func (self *Context) ScrollbarSeekMode() (r0 int16) { return }

func (self *Context) ScrollbarClickDeltaToGrabCenter() (r0 float32) { return }

func (self *Context) SliderGrabClickOffset() (r0 float32) { return }

func (self *Context) SliderCurrentAccum() (r0 float32) { return }

func (self *Context) SliderCurrentAccumDirty() (r0 bool) { return }

func (self *Context) DragCurrentAccumDirty() (r0 bool) { return }

func (self *Context) DragCurrentAccum() (r0 float32) { return }

func (self *Context) DragSpeedDefaultRatio() (r0 float32) { return }

func (self *Context) DisabledAlphaBackup() (r0 float32) { return }

func (self *Context) DisabledStackSize() (r0 int16) { return }

func (self *Context) TooltipOverrideCount() (r0 int16) { return }

func (self *Context) TooltipPreviousWindow() (r0 *Window) { return }

func (self *Context) ClipboardHandlerData() (r0 vectors.Vector[int8]) { return }

func (self *Context) MenusIdSubmittedThisFrame() (r0 vectors.Vector[ID]) { return }

func (self *Context) TypingSelectState() (r0 TypingSelectState) { return }

func (self *Context) PlatformImeData() (r0 PlatformImeData) { return }

func (self *Context) PlatformImeDataPrev() (r0 PlatformImeData) { return }

func (self *Context) UserTextures() (r0 vectors.Vector[TextureData]) { return }

func (self *Context) DockContext() (r0 DockContext) { return }

func (self *Context) SettingsLoaded() (r0 bool) { return }

func (self *Context) SettingsDirtyTimer() (r0 float32) { return }

func (self *Context) SettingsIniData() (r0 TextBuffer) { return }

func (self *Context) SettingsHandlers() (r0 vectors.Vector[SettingsHandler]) { return }

func (self *Context) Hooks() (r0 vectors.Vector[ContextHook]) { return }

func (self *Context) HookIdNext() (r0 ID) { return }

func (self *Context) LocalizationTable() (r0 [13]string) { return }

func (self *Context) LogEnabled() (r0 bool) { return }

func (self *Context) LogFlags() (r0 LogFlags) { return }

func (self *Context) LogWindow() (r0 *Window) { return }

func (self *Context) LogBuffer() (r0 TextBuffer) { return }

func (self *Context) LogNextPrefix() (r0 string) { return }

func (self *Context) LogNextSuffix() (r0 string) { return }

func (self *Context) LogLinePosY() (r0 float32) { return }

func (self *Context) LogLineFirstItem() (r0 bool) { return }

func (self *Context) LogDepthRef() (r0 int32) { return }

func (self *Context) LogDepthToExpand() (r0 int32) { return }

func (self *Context) LogDepthToExpandDefault() (r0 int32) { return }

func (self *Context) ErrorCallback() (r0 ErrorCallback) { return }

func (self *Context) ErrorCallbackUserData() (r0 uintptr) { return }

func (self *Context) ErrorTooltipLockedPos() (r0 Vec2) { return }

func (self *Context) ErrorFirst() (r0 bool) { return }

func (self *Context) ErrorCountCurrentFrame() (r0 int32) { return }

func (self *Context) StackSizesInNewFrame() (r0 ErrorRecoveryState) { return }

func (self *Context) StackSizesInBeginForCurrentWindow() (r0 *ErrorRecoveryState) { return }

func (self *Context) DebugDrawIdConflictsCount() (r0 int32) { return }

func (self *Context) DebugLogFlags() (r0 DebugLogFlags) { return }

func (self *Context) DebugLogBuf() (r0 TextBuffer) { return }

func (self *Context) DebugLogIndex() (r0 TextIndex) { return }

func (self *Context) DebugLogSkippedErrors() (r0 int32) { return }

func (self *Context) DebugLogAutoDisableFlags() (r0 DebugLogFlags) { return }

func (self *Context) DebugLogAutoDisableFrames() (r0 byte) { return }

func (self *Context) DebugLocateFrames() (r0 byte) { return }

func (self *Context) DebugBreakInLocateId() (r0 bool) { return }

func (self *Context) DebugBreakKeyChord() (r0 KeyChord) { return }

func (self *Context) DebugBeginReturnValueCullDepth() (r0 int) { return }

func (self *Context) DebugItemPickerActive() (r0 bool) { return }

func (self *Context) DebugItemPickerMouseButton() (r0 byte) { return }

func (self *Context) DebugItemPickerBreakId() (r0 ID) { return }

func (self *Context) DebugFlashStyleColorTime() (r0 float32) { return }

func (self *Context) DebugFlashStyleColorBackup() (r0 Vec4) { return }

func (self *Context) DebugMetricsConfig() (r0 MetricsConfig) { return }

func (self *Context) DebugIDStackTool() (r0 IDStackTool) { return }

func (self *Context) DebugAllocInfo() (r0 DebugAllocInfo) { return }

func (self *Context) DebugHoveredDockNode() (r0 *DockNode) { return }

func (self *Context) FramerateSecPerFrame() (r0 [60]float32) { return }

func (self *Context) FramerateSecPerFrameIdx() (r0 int32) { return }

func (self *Context) FramerateSecPerFrameCount() (r0 int32) { return }

func (self *Context) FramerateSecPerFrameAccum() (r0 float32) { return }

func (self *Context) WantCaptureMouseNextFrame() (r0 int32) { return }

func (self *Context) WantCaptureKeyboardNextFrame() (r0 int32) { return }

func (self *Context) WantTextInputNextFrame() (r0 int32) { return }

func (self *Context) TempBuffer() (r0 vectors.Vector[int8]) { return }

func (self *Context) TempKeychordName() (r0 [64]rune) { return }

func (self ContextHook) SetHookId(v ID) {}

func (self ContextHook) SetType(v ContextHookType) {}

func (self ContextHook) SetOwner(v ID) {}

func (self ContextHook) SetCallback(v ContextHookCallback) {}

func (self ContextHook) SetUserData(v uintptr) {}

func (self *ContextHook) HookId() (r0 ID) { return }

func (self *ContextHook) Type() (r0 ContextHookType) { return }

func (self *ContextHook) Owner() (r0 ID) { return }

func (self *ContextHook) Callback() (r0 ContextHookCallback) { return }

func (self *ContextHook) UserData() (r0 uintptr) { return }

func (self DataTypeInfo) SetSize(v uint64) {}

func (self DataTypeInfo) SetName(v string) {}

func (self DataTypeInfo) SetPrintFmt(v string) {}

func (self DataTypeInfo) SetScanFmt(v string) {}

func (self *DataTypeInfo) Size() (r0 uint64) { return }

func (self *DataTypeInfo) Name() (r0 string) { return }

func (self *DataTypeInfo) PrintFmt() (r0 string) { return }

func (self *DataTypeInfo) ScanFmt() (r0 string) { return }

func (self DataTypeStorage) SetData(v *[8]byte) {}

func (self *DataTypeStorage) Data() (r0 [8](byte)) { return }

func (self DeactivatedItemData) SetID(v ID) {}

func (self DeactivatedItemData) SetElapseFrame(v int32) {}

func (self DeactivatedItemData) SetHasBeenEditedBefore(v bool) {}

func (self DeactivatedItemData) SetIsAlive(v bool) {}

func (self *DeactivatedItemData) ID() (r0 ID) { return }

func (self *DeactivatedItemData) ElapseFrame() (r0 int32) { return }

func (self *DeactivatedItemData) HasBeenEditedBefore() (r0 bool) { return }

func (self *DeactivatedItemData) IsAlive() (r0 bool) { return }

func (self DebugAllocEntry) SetFrameCount(v int32) {}

func (self DebugAllocEntry) SetAllocCount(v int16) {}

func (self DebugAllocEntry) SetFreeCount(v int16) {}

func (self *DebugAllocEntry) FrameCount() (r0 int32) { return }

func (self *DebugAllocEntry) AllocCount() (r0 int16) { return }

func (self *DebugAllocEntry) FreeCount() (r0 int16) { return }

func (self DebugAllocInfo) SetTotalAllocCount(v int32) {}

func (self DebugAllocInfo) SetTotalFreeCount(v int32) {}

func (self DebugAllocInfo) SetLastEntriesIdx(v int16) {}

func (self DebugAllocInfo) SetLastEntriesBuf(v *[6]DebugAllocEntry) {}

func (self *DebugAllocInfo) TotalAllocCount() (r0 int32) { return }

func (self *DebugAllocInfo) TotalFreeCount() (r0 int32) { return }

func (self *DebugAllocInfo) LastEntriesIdx() (r0 int16) { return }

func (self *DebugAllocInfo) LastEntriesBuf() (r0 [6]DebugAllocEntry) { return }

func (self DockContext) SetNodes(v Storage) {}

func (self DockContext) SetRequests(v vectors.Vector[DockRequest]) {}

func (self DockContext) SetNodesSettings(v vectors.Vector[DockNodeSettings]) {}

func (self DockContext) SetWantFullRebuild(v bool) {}

func (self *DockContext) Nodes() (r0 Storage) { return }

func (self *DockContext) Requests() (r0 vectors.Vector[DockRequest]) { return }

func (self *DockContext) NodesSettings() (r0 vectors.Vector[DockNodeSettings]) { return }

func (self *DockContext) WantFullRebuild() (r0 bool) { return }

func (self DockNode) SetID(v ID) {}

func (self DockNode) SetSharedFlags(v DockNodeFlags) {}

func (self DockNode) SetLocalFlagsInWindows(v DockNodeFlags) {}

func (self DockNode) SetMergedFlags(v DockNodeFlags) {}

func (self DockNode) SetState(v DockNodeState) {}

func (self DockNode) SetParentNode(v *DockNode) {}

func (self DockNode) SetChildNodes(v *[2]*DockNode) {}

func (self DockNode) SetTabBar(v *TabBar) {}

func (self DockNode) SetPos(v Vec2) {}

func (self DockNode) SetSize(v Vec2) {}

func (self DockNode) SetSizeRef(v Vec2) {}

func (self DockNode) SetSplitAxis(v Axis) {}

func (self DockNode) SetWindowClass(v WindowClass) {}

func (self DockNode) SetLastBgColor(v uint32) {}

func (self DockNode) SetHostWindow(v *Window) {}

func (self DockNode) SetVisibleWindow(v *Window) {}

func (self DockNode) SetCentralNode(v *DockNode) {}

func (self DockNode) SetOnlyNodeWithWindows(v *DockNode) {}

func (self DockNode) SetCountNodeWithWindows(v int32) {}

func (self DockNode) SetLastFrameAlive(v int32) {}

func (self DockNode) SetLastFrameActive(v int32) {}

func (self DockNode) SetLastFrameFocused(v int32) {}

func (self DockNode) SetLastFocusedNodeId(v ID) {}

func (self DockNode) SetSelectedTabId(v ID) {}

func (self DockNode) SetWantCloseTabId(v ID) {}

func (self DockNode) SetRefViewportId(v ID) {}

func (self DockNode) SetAuthorityForPos(v DataAuthority) {}

func (self DockNode) SetAuthorityForSize(v DataAuthority) {}

func (self DockNode) SetAuthorityForViewport(v DataAuthority) {}

func (self DockNode) SetIsVisible(v bool) {}

func (self DockNode) SetIsFocused(v bool) {}

func (self DockNode) SetIsBgDrawnThisFrame(v bool) {}

func (self DockNode) SetHasCloseButton(v bool) {}

func (self DockNode) SetHasWindowMenuButton(v bool) {}

func (self DockNode) SetHasCentralNodeChild(v bool) {}

func (self DockNode) SetWantCloseAll(v bool) {}

func (self DockNode) SetWantLockSizeOnce(v bool) {}

func (self DockNode) SetWantMouseMove(v bool) {}

func (self DockNode) SetWantHiddenTabBarUpdate(v bool) {}

func (self DockNode) SetWantHiddenTabBarToggle(v bool) {}

func (self *DockNode) ID() (r0 ID) { return }

func (self *DockNode) SharedFlags() (r0 DockNodeFlags) { return }

func (self *DockNode) LocalFlags() (r0 DockNodeFlags) { return }

func (self *DockNode) LocalFlagsInWindows() (r0 DockNodeFlags) { return }

func (self *DockNode) MergedFlags() (r0 DockNodeFlags) { return }

func (self *DockNode) State() (r0 DockNodeState) { return }

func (self *DockNode) ParentNode() (r0 *DockNode) { return }

func (self *DockNode) ChildNodes() (r0 [2]*DockNode) { return }

func (self *DockNode) Windows() (r0 vectors.Vector[Window]) { return }

func (self *DockNode) TabBar() (r0 *TabBar) { return }

func (self *DockNode) Pos() (r0 Vec2) { return }

func (self *DockNode) Size() (r0 Vec2) { return }

func (self *DockNode) SizeRef() (r0 Vec2) { return }

func (self *DockNode) SplitAxis() (r0 Axis) { return }

func (self *DockNode) WindowClass() (r0 WindowClass) { return }

func (self *DockNode) LastBgColor() (r0 uint32) { return }

func (self *DockNode) HostWindow() (r0 *Window) { return }

func (self *DockNode) VisibleWindow() (r0 *Window) { return }

func (self *DockNode) CentralNode() (r0 *DockNode) { return }

func (self *DockNode) OnlyNodeWithWindows() (r0 *DockNode) { return }

func (self *DockNode) CountNodeWithWindows() (r0 int32) { return }

func (self *DockNode) LastFrameAlive() (r0 int32) { return }

func (self *DockNode) LastFrameActive() (r0 int32) { return }

func (self *DockNode) LastFrameFocused() (r0 int32) { return }

func (self *DockNode) LastFocusedNodeId() (r0 ID) { return }

func (self *DockNode) SelectedTabId() (r0 ID) { return }

func (self *DockNode) WantCloseTabId() (r0 ID) { return }

func (self *DockNode) RefViewportId() (r0 ID) { return }

func (self *DockNode) AuthorityForPos() (r0 DataAuthority) { return }

func (self *DockNode) AuthorityForSize() (r0 DataAuthority) { return }

func (self *DockNode) AuthorityForViewport() (r0 DataAuthority) { return }

func (self *DockNode) IsVisible() (r0 bool) { return }

func (self *DockNode) IsFocused() (r0 bool) { return }

func (self *DockNode) IsBgDrawnThisFrame() (r0 bool) { return }

func (self *DockNode) HasCloseButton() (r0 bool) { return }

func (self *DockNode) HasWindowMenuButton() (r0 bool) { return }

func (self *DockNode) HasCentralNodeChild() (r0 bool) { return }

func (self *DockNode) WantCloseAll() (r0 bool) { return }

func (self *DockNode) WantLockSizeOnce() (r0 bool) { return }

func (self *DockNode) WantMouseMove() (r0 bool) { return }

func (self *DockNode) WantHiddenTabBarUpdate() (r0 bool) { return }

func (self *DockNode) WantHiddenTabBarToggle() (r0 bool) { return }

func (self ErrorRecoveryState) SetSizeOfWindowStack(v int16) {}

func (self ErrorRecoveryState) SetSizeOfIDStack(v int16) {}

func (self ErrorRecoveryState) SetSizeOfTreeStack(v int16) {}

func (self ErrorRecoveryState) SetSizeOfColorStack(v int16) {}

func (self ErrorRecoveryState) SetSizeOfStyleVarStack(v int16) {}

func (self ErrorRecoveryState) SetSizeOfFontStack(v int16) {}

func (self ErrorRecoveryState) SetSizeOfFocusScopeStack(v int16) {}

func (self ErrorRecoveryState) SetSizeOfGroupStack(v int16) {}

func (self ErrorRecoveryState) SetSizeOfItemFlagsStack(v int16) {}

func (self ErrorRecoveryState) SetSizeOfBeginPopupStack(v int16) {}

func (self ErrorRecoveryState) SetSizeOfDisabledStack(v int16) {}

func (self *ErrorRecoveryState) SizeOfWindowStack() (r0 int16) { return }

func (self *ErrorRecoveryState) SizeOfIDStack() (r0 int16) { return }

func (self *ErrorRecoveryState) SizeOfTreeStack() (r0 int16) { return }

func (self *ErrorRecoveryState) SizeOfColorStack() (r0 int16) { return }

func (self *ErrorRecoveryState) SizeOfStyleVarStack() (r0 int16) { return }

func (self *ErrorRecoveryState) SizeOfFontStack() (r0 int16) { return }

func (self *ErrorRecoveryState) SizeOfFocusScopeStack() (r0 int16) { return }

func (self *ErrorRecoveryState) SizeOfGroupStack() (r0 int16) { return }

func (self *ErrorRecoveryState) SizeOfItemFlagsStack() (r0 int16) { return }

func (self *ErrorRecoveryState) SizeOfBeginPopupStack() (r0 int16) { return }

func (self *ErrorRecoveryState) SizeOfDisabledStack() (r0 int16) { return }

func (self FocusScopeData) SetID(v ID) {}

func (self FocusScopeData) SetWindowID(v ID) {}

func (self *FocusScopeData) ID() (r0 ID) { return }

func (self *FocusScopeData) WindowID() (r0 ID) { return }

func (self GroupData) SetWindowID(v ID) {}

func (self GroupData) SetBackupCursorPos(v Vec2) {}

func (self GroupData) SetBackupCursorMaxPos(v Vec2) {}

func (self GroupData) SetBackupCursorPosPrevLine(v Vec2) {}

func (self GroupData) SetBackupIndent(v Vec1) {}

func (self GroupData) SetBackupGroupOffset(v Vec1) {}

func (self GroupData) SetBackupCurrLineSize(v Vec2) {}

func (self GroupData) SetBackupCurrLineTextBaseOffset(v float32) {}

func (self GroupData) SetBackupActiveIdIsAlive(v ID) {}

func (self GroupData) SetBackupDeactivatedIdIsAlive(v bool) {}

func (self GroupData) SetBackupHoveredIdIsAlive(v bool) {}

func (self GroupData) SetBackupIsSameLine(v bool) {}

func (self GroupData) SetEmitItem(v bool) {}

func (self *GroupData) WindowID() (r0 ID) { return }

func (self *GroupData) BackupCursorPos() (r0 Vec2) { return }

func (self *GroupData) BackupCursorMaxPos() (r0 Vec2) { return }

func (self *GroupData) BackupCursorPosPrevLine() (r0 Vec2) { return }

func (self *GroupData) BackupIndent() (r0 Vec1) { return }

func (self *GroupData) BackupGroupOffset() (r0 Vec1) { return }

func (self *GroupData) BackupCurrLineSize() (r0 Vec2) { return }

func (self *GroupData) BackupCurrLineTextBaseOffset() (r0 float32) { return }

func (self *GroupData) BackupActiveIdIsAlive() (r0 ID) { return }

func (self *GroupData) BackupDeactivatedIdIsAlive() (r0 bool) { return }

func (self *GroupData) BackupHoveredIdIsAlive() (r0 bool) { return }

func (self *GroupData) BackupIsSameLine() (r0 bool) { return }

func (self *GroupData) EmitItem() (r0 bool) { return }

func (self IDStackTool) SetLastActiveFrame(v int32) {}

func (self IDStackTool) SetStackLevel(v int32) {}

func (self IDStackTool) SetQueryMainId(v ID) {}

func (self IDStackTool) SetResults(v vectors.Vector[StackLevelInfo]) {}

func (self IDStackTool) SetQueryHookActive(v bool) {}

func (self IDStackTool) SetOptHexEncodeNonAsciiChars(v bool) {}

func (self IDStackTool) SetOptCopyToClipboardOnCtrlC(v bool) {}

func (self IDStackTool) SetCopyToClipboardLastTime(v float32) {}

func (self IDStackTool) SetResultPathsBuf(v TextBuffer) {}

func (self IDStackTool) SetResultTempBuf(v TextBuffer) {}

func (self *IDStackTool) LastActiveFrame() (r0 int32) { return }

func (self *IDStackTool) StackLevel() (r0 int32) { return }

func (self *IDStackTool) QueryMainId() (r0 ID) { return }

func (self *IDStackTool) Results() (r0 vectors.Vector[StackLevelInfo]) { return }

func (self *IDStackTool) QueryHookActive() (r0 bool) { return }

func (self *IDStackTool) OptHexEncodeNonAsciiChars() (r0 bool) { return }

func (self *IDStackTool) OptCopyToClipboardOnCtrlC() (r0 bool) { return }

func (self *IDStackTool) CopyToClipboardLastTime() (r0 float32) { return }

func (self *IDStackTool) ResultPathsBuf() (r0 TextBuffer) { return }

func (self *IDStackTool) ResultTempBuf() (r0 TextBuffer) { return }

func (self IO) SetConfigFlags(v ConfigFlags) {}

func (self IO) SetBackendFlags(v BackendFlags) {}

func (self IO) SetDisplaySize(v Vec2) {}

func (self IO) SetDisplayFramebufferScale(v Vec2) {}

func (self IO) SetDeltaTime(v float32) {}

func (self IO) SetIniSavingRate(v float32) {}

func (self IO) SetIniFilename(v string) {}

func (self IO) SetLogFilename(v string) {}

func (self IO) SetUserData(v uintptr) {}

func (self IO) SetFonts(v *FontAtlas) {}

func (self IO) SetFontDefault(v *Font) {}

func (self IO) SetFontAllowUserScaling(v bool) {}

func (self IO) SetConfigNavSwapGamepadButtons(v bool) {}

func (self IO) SetConfigNavMoveSetMousePos(v bool) {}

func (self IO) SetConfigNavCaptureKeyboard(v bool) {}

func (self IO) SetConfigNavEscapeClearFocusItem(v bool) {}

func (self IO) SetConfigNavEscapeClearFocusWindow(v bool) {}

func (self IO) SetConfigNavCursorVisibleAuto(v bool) {}

func (self IO) SetConfigNavCursorVisibleAlways(v bool) {}

func (self IO) SetConfigDockingNoSplit(v bool) {}

func (self IO) SetConfigDockingWithShift(v bool) {}

func (self IO) SetConfigDockingAlwaysTabBar(v bool) {}

func (self IO) SetConfigDockingTransparentPayload(v bool) {}

func (self IO) SetConfigViewportsNoAutoMerge(v bool) {}

func (self IO) SetConfigViewportsNoTaskBarIcon(v bool) {}

func (self IO) SetConfigViewportsNoDecoration(v bool) {}

func (self IO) SetConfigViewportsNoDefaultParent(v bool) {}

func (self IO) SetConfigViewportsPlatformFocusSetsImGuiFocus(v bool) {}

func (self IO) SetConfigDpiScaleFonts(v bool) {}

func (self IO) SetConfigDpiScaleViewports(v bool) {}

func (self IO) SetMouseDrawCursor(v bool) {}

func (self IO) SetConfigMacOSXBehaviors(v bool) {}

func (self IO) SetConfigInputTrickleEventQueue(v bool) {}

func (self IO) SetConfigInputTextCursorBlink(v bool) {}

func (self IO) SetConfigInputTextEnterKeepActive(v bool) {}

func (self IO) SetConfigDragClickToInputText(v bool) {}

func (self IO) SetConfigWindowsResizeFromEdges(v bool) {}

func (self IO) SetConfigWindowsMoveFromTitleBarOnly(v bool) {}

func (self IO) SetConfigWindowsCopyContentsWithCtrlC(v bool) {}

func (self IO) SetConfigScrollbarScrollByPage(v bool) {}

func (self IO) SetConfigMemoryCompactTimer(v float32) {}

func (self IO) SetMouseDoubleClickTime(v float32) {}

func (self IO) SetMouseDoubleClickMaxDist(v float32) {}

func (self IO) SetMouseDragThreshold(v float32) {}

func (self IO) SetKeyRepeatDelay(v float32) {}

func (self IO) SetKeyRepeatRate(v float32) {}

func (self IO) SetConfigErrorRecovery(v bool) {}

func (self IO) SetConfigErrorRecoveryEnableAssert(v bool) {}

func (self IO) SetConfigErrorRecoveryEnableDebugLog(v bool) {}

func (self IO) SetConfigErrorRecoveryEnableTooltip(v bool) {}

func (self IO) SetConfigDebugIsDebuggerPresent(v bool) {}

func (self IO) SetConfigDebugHighlightIdConflicts(v bool) {}

func (self IO) SetConfigDebugHighlightIdConflictsShowItemPicker(v bool) {}

func (self IO) SetConfigDebugBeginReturnValueOnce(v bool) {}

func (self IO) SetConfigDebugBeginReturnValueLoop(v bool) {}

func (self IO) SetConfigDebugIgnoreFocusLoss(v bool) {}

func (self IO) SetConfigDebugIniSettings(v bool) {}

func (self IO) SetBackendPlatformName(v string) {}

func (self IO) SetBackendRendererName(v string) {}

func (self IO) SetBackendPlatformUserData(v uintptr) {}

func (self IO) SetBackendRendererUserData(v uintptr) {}

func (self IO) SetBackendLanguageUserData(v uintptr) {}

func (self IO) SetWantCaptureMouse(v bool) {}

func (self IO) SetWantCaptureKeyboard(v bool) {}

func (self IO) SetWantTextInput(v bool) {}

func (self IO) SetWantSetMousePos(v bool) {}

func (self IO) SetWantSaveIniSettings(v bool) {}

func (self IO) SetNavActive(v bool) {}

func (self IO) SetNavVisible(v bool) {}

func (self IO) SetFramerate(v float32) {}

func (self IO) SetMetricsRenderVertices(v int32) {}

func (self IO) SetMetricsRenderIndices(v int32) {}

func (self IO) SetMetricsRenderWindows(v int32) {}

func (self IO) SetMetricsActiveWindows(v int32) {}

func (self IO) SetMouseDelta(v Vec2) {}

func (self IO) SetCtx(v *Context) {}

func (self IO) SetMousePos(v Vec2) {}

func (self IO) SetMouseDown(v *[5]bool) {}

func (self IO) SetMouseWheel(v float32) {}

func (self IO) SetMouseWheelH(v float32) {}

func (self IO) SetMouseSource(v MouseSource) {}

func (self IO) SetMouseHoveredViewport(v ID) {}

func (self IO) SetKeyCtrl(v bool) {}

func (self IO) SetKeyShift(v bool) {}

func (self IO) SetKeyAlt(v bool) {}

func (self IO) SetKeySuper(v bool) {}

func (self IO) SetKeyMods(v KeyChord) {}

func (self IO) SetKeysData(v *[155]KeyData) {}

func (self IO) SetWantCaptureMouseUnlessPopupClose(v bool) {}

func (self IO) SetMousePosPrev(v Vec2) {}

func (self IO) SetMouseClickedPos(v *[5]Vec2) {}

func (self IO) SetMouseClickedTime(v *[5]float64) {}

func (self IO) SetMouseClicked(v *[5]bool) {}

func (self IO) SetMouseDoubleClicked(v *[5]bool) {}

func (self IO) SetMouseClickedCount(v *[5]uint16) {}

func (self IO) SetMouseClickedLastCount(v *[5]uint16) {}

func (self IO) SetMouseReleased(v *[5]bool) {}

func (self IO) SetMouseReleasedTime(v *[5]float64) {}

func (self IO) SetMouseDownOwned(v *[5]bool) {}

func (self IO) SetMouseDownOwnedUnlessPopupClose(v *[5]bool) {}

func (self IO) SetMouseWheelRequestAxisSwap(v bool) {}

func (self IO) SetMouseCtrlLeftAsRightClick(v bool) {}

func (self IO) SetMouseDownDuration(v *[5]float32) {}

func (self IO) SetMouseDownDurationPrev(v *[5]float32) {}

func (self IO) SetMouseDragMaxDistanceAbs(v *[5]Vec2) {}

func (self IO) SetMouseDragMaxDistanceSqr(v *[5]float32) {}

func (self IO) SetPenPressure(v float32) {}

func (self IO) SetAppFocusLost(v bool) {}

func (self IO) SetInputQueueSurrogate(v uint16) {}

func (self IO) SetInputQueueCharacters(v vectors.Vector[Wchar]) {}

func (self *IO) ConfigFlags() (r0 ConfigFlags) { return }

func (self *IO) BackendFlags() (r0 BackendFlags) { return }

func (self *IO) DisplaySize() (r0 Vec2) { return }

func (self *IO) DisplayFramebufferScale() (r0 Vec2) { return }

func (self *IO) DeltaTime() (r0 float32) { return }

func (self *IO) IniSavingRate() (r0 float32) { return }

func (self *IO) IniFilename() (r0 string) { return }

func (self *IO) LogFilename() (r0 string) { return }

func (self *IO) UserData() (r0 uintptr) { return }

func (self *IO) Fonts() (r0 *FontAtlas) { return }

func (self *IO) FontDefault() (r0 *Font) { return }

func (self *IO) FontAllowUserScaling() (r0 bool) { return }

func (self *IO) ConfigNavSwapGamepadButtons() (r0 bool) { return }

func (self *IO) ConfigNavMoveSetMousePos() (r0 bool) { return }

func (self *IO) ConfigNavCaptureKeyboard() (r0 bool) { return }

func (self *IO) ConfigNavEscapeClearFocusItem() (r0 bool) { return }

func (self *IO) ConfigNavEscapeClearFocusWindow() (r0 bool) { return }

func (self *IO) ConfigNavCursorVisibleAuto() (r0 bool) { return }

func (self *IO) ConfigNavCursorVisibleAlways() (r0 bool) { return }

func (self *IO) ConfigDockingNoSplit() (r0 bool) { return }

func (self *IO) ConfigDockingWithShift() (r0 bool) { return }

func (self *IO) ConfigDockingAlwaysTabBar() (r0 bool) { return }

func (self *IO) ConfigDockingTransparentPayload() (r0 bool) { return }

func (self *IO) ConfigViewportsNoAutoMerge() (r0 bool) { return }

func (self *IO) ConfigViewportsNoTaskBarIcon() (r0 bool) { return }

func (self *IO) ConfigViewportsNoDecoration() (r0 bool) { return }

func (self *IO) ConfigViewportsNoDefaultParent() (r0 bool) { return }

func (self *IO) ConfigViewportsPlatformFocusSetsImGuiFocus() (r0 bool) { return }

func (self *IO) ConfigDpiScaleFonts() (r0 bool) { return }

func (self *IO) ConfigDpiScaleViewports() (r0 bool) { return }

func (self *IO) MouseDrawCursor() (r0 bool) { return }

func (self *IO) ConfigMacOSXBehaviors() (r0 bool) { return }

func (self *IO) ConfigInputTrickleEventQueue() (r0 bool) { return }

func (self *IO) ConfigInputTextCursorBlink() (r0 bool) { return }

func (self *IO) ConfigInputTextEnterKeepActive() (r0 bool) { return }

func (self *IO) ConfigDragClickToInputText() (r0 bool) { return }

func (self *IO) ConfigWindowsResizeFromEdges() (r0 bool) { return }

func (self *IO) ConfigWindowsMoveFromTitleBarOnly() (r0 bool) { return }

func (self *IO) ConfigWindowsCopyContentsWithCtrlC() (r0 bool) { return }

func (self *IO) ConfigScrollbarScrollByPage() (r0 bool) { return }

func (self *IO) ConfigMemoryCompactTimer() (r0 float32) { return }

func (self *IO) MouseDoubleClickTime() (r0 float32) { return }

func (self *IO) MouseDoubleClickMaxDist() (r0 float32) { return }

func (self *IO) MouseDragThreshold() (r0 float32) { return }

func (self *IO) KeyRepeatDelay() (r0 float32) { return }

func (self *IO) KeyRepeatRate() (r0 float32) { return }

func (self *IO) ConfigErrorRecovery() (r0 bool) { return }

func (self *IO) ConfigErrorRecoveryEnableAssert() (r0 bool) { return }

func (self *IO) ConfigErrorRecoveryEnableDebugLog() (r0 bool) { return }

func (self *IO) ConfigErrorRecoveryEnableTooltip() (r0 bool) { return }

func (self *IO) ConfigDebugIsDebuggerPresent() (r0 bool) { return }

func (self *IO) ConfigDebugHighlightIdConflicts() (r0 bool) { return }

func (self *IO) ConfigDebugHighlightIdConflictsShowItemPicker() (r0 bool) { return }

func (self *IO) ConfigDebugBeginReturnValueOnce() (r0 bool) { return }

func (self *IO) ConfigDebugBeginReturnValueLoop() (r0 bool) { return }

func (self *IO) ConfigDebugIgnoreFocusLoss() (r0 bool) { return }

func (self *IO) ConfigDebugIniSettings() (r0 bool) { return }

func (self *IO) BackendPlatformName() (r0 string) { return }

func (self *IO) BackendRendererName() (r0 string) { return }

func (self *IO) BackendPlatformUserData() (r0 uintptr) { return }

func (self *IO) BackendRendererUserData() (r0 uintptr) { return }

func (self *IO) BackendLanguageUserData() (r0 uintptr) { return }

func (self *IO) WantCaptureMouse() (r0 bool) { return }

func (self *IO) WantCaptureKeyboard() (r0 bool) { return }

func (self *IO) WantTextInput() (r0 bool) { return }

func (self *IO) WantSetMousePos() (r0 bool) { return }

func (self *IO) WantSaveIniSettings() (r0 bool) { return }

func (self *IO) NavActive() (r0 bool) { return }

func (self *IO) NavVisible() (r0 bool) { return }

func (self *IO) Framerate() (r0 float32) { return }

func (self *IO) MetricsRenderVertices() (r0 int32) { return }

func (self *IO) MetricsRenderIndices() (r0 int32) { return }

func (self *IO) MetricsRenderWindows() (r0 int32) { return }

func (self *IO) MetricsActiveWindows() (r0 int32) { return }

func (self *IO) MouseDelta() (r0 Vec2) { return }

func (self *IO) Ctx() (r0 *Context) { return }

func (self *IO) MousePos() (r0 Vec2) { return }

func (self *IO) MouseDown() (r0 [5]bool) { return }

func (self *IO) MouseWheel() (r0 float32) { return }

func (self *IO) MouseWheelH() (r0 float32) { return }

func (self *IO) MouseSource() (r0 MouseSource) { return }

func (self *IO) MouseHoveredViewport() (r0 ID) { return }

func (self *IO) KeyCtrl() (r0 bool) { return }

func (self *IO) KeyShift() (r0 bool) { return }

func (self *IO) KeyAlt() (r0 bool) { return }

func (self *IO) KeySuper() (r0 bool) { return }

func (self *IO) KeyMods() (r0 KeyChord) { return }

func (self *IO) KeysData() (r0 [155]KeyData) { return }

func (self *IO) WantCaptureMouseUnlessPopupClose() (r0 bool) { return }

func (self *IO) MousePosPrev() (r0 Vec2) { return }

func (self *IO) MouseClickedPos() (r0 [5]Vec2) { return }

func (self *IO) MouseClickedTime() (r0 [5]float64) { return }

func (self *IO) MouseClicked() (r0 [5]bool) { return }

func (self *IO) MouseDoubleClicked() (r0 [5]bool) { return }

func (self *IO) MouseClickedCount() (r0 [5](uint16)) { return }

func (self *IO) MouseClickedLastCount() (r0 [5](uint16)) { return }

func (self *IO) MouseReleased() (r0 [5]bool) { return }

func (self *IO) MouseReleasedTime() (r0 [5]float64) { return }

func (self *IO) MouseDownOwned() (r0 [5]bool) { return }

func (self *IO) MouseDownOwnedUnlessPopupClose() (r0 [5]bool) { return }

func (self *IO) MouseWheelRequestAxisSwap() (r0 bool) { return }

func (self *IO) MouseCtrlLeftAsRightClick() (r0 bool) { return }

func (self *IO) MouseDownDuration() (r0 [5]float32) { return }

func (self *IO) MouseDownDurationPrev() (r0 [5]float32) { return }

func (self *IO) MouseDragMaxDistanceAbs() (r0 [5]Vec2) { return }

func (self *IO) MouseDragMaxDistanceSqr() (r0 [5]float32) { return }

func (self *IO) PenPressure() (r0 float32) { return }

func (self *IO) AppFocusLost() (r0 bool) { return }

func (self *IO) AppAcceptingEvents() (r0 bool) { return }

func (self *IO) InputQueueSurrogate() (r0 uint16) { return }

func (self *IO) InputQueueCharacters() (r0 vectors.Vector[(Wchar)]) { return }

func (self InputEvent) SetType(v InputEventType) {}

func (self InputEvent) SetSource(v InputSource) {}

func (self InputEvent) SetEventId(v uint32) {}

func (self InputEvent) SetAddedByTestEngine(v bool) {}

func (self *InputEvent) Type() (r0 InputEventType) { return }

func (self *InputEvent) Source() (r0 InputSource) { return }

func (self *InputEvent) EventId() (r0 uint32) { return }

func (self *InputEvent) AddedByTestEngine() (r0 bool) { return }

func (self InputEventAppFocused) SetFocused(v bool) {}

func (self *InputEventAppFocused) Focused() (r0 bool) { return }

func (self InputEventKey) SetKey(v Key) {}

func (self InputEventKey) SetDown(v bool) {}

func (self InputEventKey) SetAnalogValue(v float32) {}

func (self *InputEventKey) Key() (r0 Key) { return }

func (self *InputEventKey) Down() (r0 bool) { return }

func (self *InputEventKey) AnalogValue() (r0 float32) { return }

func (self InputEventMouseButton) SetButton(v int32) {}

func (self InputEventMouseButton) SetDown(v bool) {}

func (self InputEventMouseButton) SetMouseSource(v MouseSource) {}

func (self *InputEventMouseButton) Button() (r0 int32) { return }

func (self *InputEventMouseButton) Down() (r0 bool) { return }

func (self *InputEventMouseButton) MouseSource() (r0 MouseSource) { return }

func (self InputEventMousePos) SetPosX(v float32) {}

func (self InputEventMousePos) SetPosY(v float32) {}

func (self InputEventMousePos) SetMouseSource(v MouseSource) {}

func (self *InputEventMousePos) PosX() (r0 float32) { return }

func (self *InputEventMousePos) PosY() (r0 float32) { return }

func (self *InputEventMousePos) MouseSource() (r0 MouseSource) { return }

func (self InputEventMouseViewport) SetHoveredViewportID(v ID) {}

func (self *InputEventMouseViewport) HoveredViewportID() (r0 ID) { return }

func (self InputEventMouseWheel) SetWheelX(v float32) {}

func (self InputEventMouseWheel) SetWheelY(v float32) {}

func (self InputEventMouseWheel) SetMouseSource(v MouseSource) {}

func (self *InputEventMouseWheel) WheelX() (r0 float32) { return }

func (self *InputEventMouseWheel) WheelY() (r0 float32) { return }

func (self *InputEventMouseWheel) MouseSource() (r0 MouseSource) { return }

func (self InputEventText) SetChar(v uint32) {}

func (self *InputEventText) Char() (r0 uint32) { return }

func (self InputTextCallbackData) SetCtx(v *Context) {}

func (self InputTextCallbackData) SetEventFlag(v InputTextFlags) {}

func (self InputTextCallbackData) SetFlags(v InputTextFlags) {}

func (self InputTextCallbackData) SetUserData(v uintptr) {}

func (self InputTextCallbackData) SetEventChar(v Wchar) {}

func (self InputTextCallbackData) SetEventKey(v Key) {}

func (self InputTextCallbackData) SetBuf(v string) {}

func (self InputTextCallbackData) SetBufTextLen(v int32) {}

func (self InputTextCallbackData) SetBufSize(v int32) {}

func (self InputTextCallbackData) SetBufDirty(v bool) {}

func (self InputTextCallbackData) SetCursorPos(v int32) {}

func (self InputTextCallbackData) SetSelectionStart(v int32) {}

func (self InputTextCallbackData) SetSelectionEnd(v int32) {}

func (self *InputTextCallbackData) Ctx() (r0 *Context) { return }

func (self *InputTextCallbackData) EventFlag() (r0 InputTextFlags) { return }

func (self *InputTextCallbackData) Flags() (r0 InputTextFlags) { return }

func (self *InputTextCallbackData) UserData() (r0 uintptr) { return }

func (self *InputTextCallbackData) EventChar() (r0 Wchar) { return }

func (self *InputTextCallbackData) EventKey() (r0 Key) { return }

func (self *InputTextCallbackData) Buf() (r0 string) { return }

func (self *InputTextCallbackData) BufTextLen() (r0 int32) { return }

func (self *InputTextCallbackData) BufSize() (r0 int32) { return }

func (self *InputTextCallbackData) BufDirty() (r0 bool) { return }

func (self *InputTextCallbackData) CursorPos() (r0 int32) { return }

func (self *InputTextCallbackData) SelectionStart() (r0 int32) { return }

func (self *InputTextCallbackData) SelectionEnd() (r0 int32) { return }

func (self InputTextDeactivatedState) SetID(v ID) {}

func (self InputTextDeactivatedState) SetTextA(v vectors.Vector[int8]) {}

func (self *InputTextDeactivatedState) ID() (r0 ID) { return }

func (self *InputTextDeactivatedState) TextA() (r0 vectors.Vector[int8]) { return }

func (self InputTextState) SetCtx(v *Context) {}

func (self InputTextState) SetFlags(v InputTextFlags) {}

func (self InputTextState) SetID(v ID) {}

func (self InputTextState) SetTextLen(v int32) {}

func (self InputTextState) SetTextSrc(v string) {}

func (self InputTextState) SetTextA(v vectors.Vector[int8]) {}

func (self InputTextState) SetTextToRevertTo(v vectors.Vector[int8]) {}

func (self InputTextState) SetCallbackTextBackup(v vectors.Vector[int8]) {}

func (self InputTextState) SetBufCapacity(v int32) {}

func (self InputTextState) SetScroll(v Vec2) {}

func (self InputTextState) SetLineCount(v int32) {}

func (self InputTextState) SetWrapWidth(v float32) {}

func (self InputTextState) SetCursorAnim(v float32) {}

func (self InputTextState) SetCursorFollow(v bool) {}

func (self InputTextState) SetCursorCenterY(v bool) {}

func (self InputTextState) SetSelectedAllMouseLock(v bool) {}

func (self InputTextState) SetEdited(v bool) {}

func (self InputTextState) SetWantReloadUserBuf(v bool) {}

func (self InputTextState) SetLastMoveDirectionLR(v int) {}

func (self InputTextState) SetReloadSelectionStart(v int32) {}

func (self InputTextState) SetReloadSelectionEnd(v int32) {}

func (self *InputTextState) Ctx() (r0 *Context) { return }

func (self *InputTextState) Flags() (r0 InputTextFlags) { return }

func (self *InputTextState) ID() (r0 ID) { return }

func (self *InputTextState) TextLen() (r0 int32) { return }

func (self *InputTextState) TextSrc() (r0 string) { return }

func (self *InputTextState) TextA() (r0 vectors.Vector[int8]) { return }

func (self *InputTextState) TextToRevertTo() (r0 vectors.Vector[int8]) { return }

func (self *InputTextState) CallbackTextBackup() (r0 vectors.Vector[int8]) { return }

func (self *InputTextState) BufCapacity() (r0 int32) { return }

func (self *InputTextState) Scroll() (r0 Vec2) { return }

func (self *InputTextState) LineCount() (r0 int32) { return }

func (self *InputTextState) WrapWidth() (r0 float32) { return }

func (self *InputTextState) CursorAnim() (r0 float32) { return }

func (self *InputTextState) CursorFollow() (r0 bool) { return }

func (self *InputTextState) CursorCenterY() (r0 bool) { return }

func (self *InputTextState) SelectedAllMouseLock() (r0 bool) { return }

func (self *InputTextState) Edited() (r0 bool) { return }

func (self *InputTextState) WantReloadUserBuf() (r0 bool) { return }

func (self *InputTextState) LastMoveDirectionLR() (r0 int) { return }

func (self *InputTextState) ReloadSelectionStart() (r0 int32) { return }

func (self *InputTextState) ReloadSelectionEnd() (r0 int32) { return }

func (self KeyData) SetDown(v bool) {}

func (self KeyData) SetDownDuration(v float32) {}

func (self KeyData) SetDownDurationPrev(v float32) {}

func (self KeyData) SetAnalogValue(v float32) {}

func (self *KeyData) Down() (r0 bool) { return }

func (self *KeyData) DownDuration() (r0 float32) { return }

func (self *KeyData) DownDurationPrev() (r0 float32) { return }

func (self *KeyData) AnalogValue() (r0 float32) { return }

func (self KeyOwnerData) SetOwnerCurr(v ID) {}

func (self KeyOwnerData) SetOwnerNext(v ID) {}

func (self KeyOwnerData) SetLockThisFrame(v bool) {}

func (self KeyOwnerData) SetLockUntilRelease(v bool) {}

func (self *KeyOwnerData) OwnerCurr() (r0 ID) { return }

func (self *KeyOwnerData) OwnerNext() (r0 ID) { return }

func (self *KeyOwnerData) LockThisFrame() (r0 bool) { return }

func (self *KeyOwnerData) LockUntilRelease() (r0 bool) { return }

func (self KeyRoutingData) SetNextEntryIndex(v KeyRoutingIndex) {}

func (self KeyRoutingData) SetMods(v uint16) {}

func (self KeyRoutingData) SetRoutingCurrScore(v uint16) {}

func (self KeyRoutingData) SetRoutingNextScore(v uint16) {}

func (self KeyRoutingData) SetRoutingCurr(v ID) {}

func (self KeyRoutingData) SetRoutingNext(v ID) {}

func (self *KeyRoutingData) NextEntryIndex() (r0 KeyRoutingIndex) { return }

func (self *KeyRoutingData) Mods() (r0 uint16) { return }

func (self *KeyRoutingData) RoutingCurrScore() (r0 uint16) { return }

func (self *KeyRoutingData) RoutingNextScore() (r0 uint16) { return }

func (self *KeyRoutingData) RoutingCurr() (r0 ID) { return }

func (self *KeyRoutingData) RoutingNext() (r0 ID) { return }

func (self KeyRoutingTable) SetIndex(v *[155]KeyRoutingIndex) {}

func (self KeyRoutingTable) SetEntries(v vectors.Vector[KeyRoutingData]) {}

func (self KeyRoutingTable) SetEntriesNext(v vectors.Vector[KeyRoutingData]) {}

func (self *KeyRoutingTable) Index() (r0 [155]KeyRoutingIndex) { return }

func (self *KeyRoutingTable) Entries() (r0 vectors.Vector[KeyRoutingData]) { return }

func (self *KeyRoutingTable) EntriesNext() (r0 vectors.Vector[KeyRoutingData]) { return }

func (self LastItemData) SetID(v ID) {}

func (self LastItemData) SetItemFlags(v ItemFlags) {}

func (self LastItemData) SetStatusFlags(v ItemStatusFlags) {}

func (self LastItemData) SetRect(v Rect) {}

func (self LastItemData) SetNavRect(v Rect) {}

func (self LastItemData) SetDisplayRect(v Rect) {}

func (self LastItemData) SetClipRect(v Rect) {}

func (self LastItemData) SetShortcut(v KeyChord) {}

func (self *LastItemData) ID() (r0 ID) { return }

func (self *LastItemData) ItemFlags() (r0 ItemFlags) { return }

func (self *LastItemData) StatusFlags() (r0 ItemStatusFlags) { return }

func (self *LastItemData) Rect() (r0 Rect) { return }

func (self *LastItemData) NavRect() (r0 Rect) { return }

func (self *LastItemData) DisplayRect() (r0 Rect) { return }

func (self *LastItemData) ClipRect() (r0 Rect) { return }

func (self *LastItemData) Shortcut() (r0 KeyChord) { return }

func (self ListClipper) SetCtx(v *Context) {}

func (self ListClipper) SetDisplayStart(v int32) {}

func (self ListClipper) SetDisplayEnd(v int32) {}

func (self ListClipper) SetItemsCount(v int32) {}

func (self ListClipper) SetItemsHeight(v float32) {}

func (self ListClipper) SetStartPosY(v float64) {}

func (self ListClipper) SetStartSeekOffsetY(v float64) {}

func (self ListClipper) SetTempData(v uintptr) {}

func (self ListClipper) SetFlags(v ListClipperFlags) {}

func (self *ListClipper) Ctx() (r0 *Context) { return }

func (self *ListClipper) DisplayStart() (r0 int32) { return }

func (self *ListClipper) DisplayEnd() (r0 int32) { return }

func (self *ListClipper) ItemsCount() (r0 int32) { return }

func (self *ListClipper) ItemsHeight() (r0 float32) { return }

func (self *ListClipper) StartPosY() (r0 float64) { return }

func (self *ListClipper) StartSeekOffsetY() (r0 float64) { return }

func (self *ListClipper) TempData() (r0 uintptr) { return }

func (self *ListClipper) Flags() (r0 ListClipperFlags) { return }

func (self ListClipperData) SetListClipper(v *ListClipper) {}

func (self ListClipperData) SetLossynessOffset(v float32) {}

func (self ListClipperData) SetStepNo(v int32) {}

func (self ListClipperData) SetItemsFrozen(v int32) {}

func (self ListClipperData) SetRanges(v vectors.Vector[ListClipperRange]) {}

func (self *ListClipperData) ListClipper() (r0 *ListClipper) { return }

func (self *ListClipperData) LossynessOffset() (r0 float32) { return }

func (self *ListClipperData) StepNo() (r0 int32) { return }

func (self *ListClipperData) ItemsFrozen() (r0 int32) { return }

func (self *ListClipperData) Ranges() (r0 vectors.Vector[ListClipperRange]) { return }

func (self ListClipperRange) SetMin(v int32) {}

func (self ListClipperRange) SetMax(v int32) {}

func (self ListClipperRange) SetPosToIndexConvert(v bool) {}

func (self ListClipperRange) SetPosToIndexOffsetMin(v int) {}

func (self ListClipperRange) SetPosToIndexOffsetMax(v int) {}

func (self *ListClipperRange) Min() (r0 int32) { return }

func (self *ListClipperRange) Max() (r0 int32) { return }

func (self *ListClipperRange) PosToIndexConvert() (r0 bool) { return }

func (self *ListClipperRange) PosToIndexOffsetMin() (r0 int) { return }

func (self *ListClipperRange) PosToIndexOffsetMax() (r0 int) { return }

func (self LocEntry) SetKey(v LocKey) {}

func (self LocEntry) SetText(v string) {}

func (self *LocEntry) Key() (r0 LocKey) { return }

func (self *LocEntry) Text() (r0 string) { return }

func (self MenuColumns) SetTotalWidth(v uint32) {}

func (self MenuColumns) SetNextTotalWidth(v uint32) {}

func (self MenuColumns) SetSpacing(v uint16) {}

func (self MenuColumns) SetOffsetIcon(v uint16) {}

func (self MenuColumns) SetOffsetLabel(v uint16) {}

func (self MenuColumns) SetOffsetShortcut(v uint16) {}

func (self MenuColumns) SetOffsetMark(v uint16) {}

func (self MenuColumns) SetWidths(v *[4]uint16) {}

func (self *MenuColumns) TotalWidth() (r0 uint32) { return }

func (self *MenuColumns) NextTotalWidth() (r0 uint32) { return }

func (self *MenuColumns) Spacing() (r0 uint16) { return }

func (self *MenuColumns) OffsetIcon() (r0 uint16) { return }

func (self *MenuColumns) OffsetLabel() (r0 uint16) { return }

func (self *MenuColumns) OffsetShortcut() (r0 uint16) { return }

func (self *MenuColumns) OffsetMark() (r0 uint16) { return }

func (self *MenuColumns) Widths() (r0 [4](uint16)) { return }

func (self MetricsConfig) SetShowDebugLog(v bool) {}

func (self MetricsConfig) SetShowIDStackTool(v bool) {}

func (self MetricsConfig) SetShowWindowsRects(v bool) {}

func (self MetricsConfig) SetShowWindowsBeginOrder(v bool) {}

func (self MetricsConfig) SetShowTablesRects(v bool) {}

func (self MetricsConfig) SetShowDrawCmdMesh(v bool) {}

func (self MetricsConfig) SetShowDrawCmdBoundingBoxes(v bool) {}

func (self MetricsConfig) SetShowTextEncodingViewer(v bool) {}

func (self MetricsConfig) SetShowTextureUsedRect(v bool) {}

func (self MetricsConfig) SetShowDockingNodes(v bool) {}

func (self MetricsConfig) SetShowWindowsRectsType(v int32) {}

func (self MetricsConfig) SetShowTablesRectsType(v int32) {}

func (self MetricsConfig) SetHighlightMonitorIdx(v int32) {}

func (self MetricsConfig) SetHighlightViewportID(v ID) {}

func (self MetricsConfig) SetShowFontPreview(v bool) {}

func (self *MetricsConfig) ShowDebugLog() (r0 bool) { return }

func (self *MetricsConfig) ShowIDStackTool() (r0 bool) { return }

func (self *MetricsConfig) ShowWindowsRects() (r0 bool) { return }

func (self *MetricsConfig) ShowWindowsBeginOrder() (r0 bool) { return }

func (self *MetricsConfig) ShowTablesRects() (r0 bool) { return }

func (self *MetricsConfig) ShowDrawCmdMesh() (r0 bool) { return }

func (self *MetricsConfig) ShowDrawCmdBoundingBoxes() (r0 bool) { return }

func (self *MetricsConfig) ShowTextEncodingViewer() (r0 bool) { return }

func (self *MetricsConfig) ShowTextureUsedRect() (r0 bool) { return }

func (self *MetricsConfig) ShowDockingNodes() (r0 bool) { return }

func (self *MetricsConfig) ShowWindowsRectsType() (r0 int32) { return }

func (self *MetricsConfig) ShowTablesRectsType() (r0 int32) { return }

func (self *MetricsConfig) HighlightMonitorIdx() (r0 int32) { return }

func (self *MetricsConfig) HighlightViewportID() (r0 ID) { return }

func (self *MetricsConfig) ShowFontPreview() (r0 bool) { return }

func (self MultiSelectIO) SetRequests(v vectors.Vector[SelectionRequest]) {}

func (self MultiSelectIO) SetRangeSrcItem(v SelectionUserData) {}

func (self MultiSelectIO) SetNavIdItem(v SelectionUserData) {}

func (self MultiSelectIO) SetNavIdSelected(v bool) {}

func (self MultiSelectIO) SetRangeSrcReset(v bool) {}

func (self MultiSelectIO) SetItemsCount(v int32) {}

func (self *MultiSelectIO) Requests() (r0 vectors.Vector[SelectionRequest]) { return }

func (self *MultiSelectIO) RangeSrcItem() (r0 SelectionUserData) { return }

func (self *MultiSelectIO) NavIdItem() (r0 SelectionUserData) { return }

func (self *MultiSelectIO) NavIdSelected() (r0 bool) { return }

func (self *MultiSelectIO) RangeSrcReset() (r0 bool) { return }

func (self *MultiSelectIO) ItemsCount() (r0 int32) { return }

func (self MultiSelectState) SetWindow(v *Window) {}

func (self MultiSelectState) SetID(v ID) {}

func (self MultiSelectState) SetLastFrameActive(v int32) {}

func (self MultiSelectState) SetLastSelectionSize(v int32) {}

func (self MultiSelectState) SetRangeSelected(v int) {}

func (self MultiSelectState) SetNavIdSelected(v int) {}

func (self MultiSelectState) SetRangeSrcItem(v SelectionUserData) {}

func (self MultiSelectState) SetNavIdItem(v SelectionUserData) {}

func (self *MultiSelectState) Window() (r0 *Window) { return }

func (self *MultiSelectState) ID() (r0 ID) { return }

func (self *MultiSelectState) LastFrameActive() (r0 int32) { return }

func (self *MultiSelectState) LastSelectionSize() (r0 int32) { return }

func (self *MultiSelectState) RangeSelected() (r0 int) { return }

func (self *MultiSelectState) NavIdSelected() (r0 int) { return }

func (self *MultiSelectState) RangeSrcItem() (r0 SelectionUserData) { return }

func (self *MultiSelectState) NavIdItem() (r0 SelectionUserData) { return }

func (self MultiSelectTempData) SetIO(v MultiSelectIO) {}

func (self MultiSelectTempData) SetStorage(v *MultiSelectState) {}

func (self MultiSelectTempData) SetFocusScopeId(v ID) {}

func (self MultiSelectTempData) SetFlags(v MultiSelectFlags) {}

func (self MultiSelectTempData) SetScopeRectMin(v Vec2) {}

func (self MultiSelectTempData) SetBackupCursorMaxPos(v Vec2) {}

func (self MultiSelectTempData) SetLastSubmittedItem(v SelectionUserData) {}

func (self MultiSelectTempData) SetBoxSelectId(v ID) {}

func (self MultiSelectTempData) SetKeyMods(v KeyChord) {}

func (self MultiSelectTempData) SetLoopRequestSetAll(v int) {}

func (self MultiSelectTempData) SetIsEndIO(v bool) {}

func (self MultiSelectTempData) SetIsFocused(v bool) {}

func (self MultiSelectTempData) SetIsKeyboardSetRange(v bool) {}

func (self MultiSelectTempData) SetNavIdPassedBy(v bool) {}

func (self MultiSelectTempData) SetRangeSrcPassedBy(v bool) {}

func (self MultiSelectTempData) SetRangeDstPassedBy(v bool) {}

func (self *MultiSelectTempData) IO() (r0 MultiSelectIO) { return }

func (self *MultiSelectTempData) Storage() (r0 *MultiSelectState) { return }

func (self *MultiSelectTempData) FocusScopeId() (r0 ID) { return }

func (self *MultiSelectTempData) Flags() (r0 MultiSelectFlags) { return }

func (self *MultiSelectTempData) ScopeRectMin() (r0 Vec2) { return }

func (self *MultiSelectTempData) BackupCursorMaxPos() (r0 Vec2) { return }

func (self *MultiSelectTempData) LastSubmittedItem() (r0 SelectionUserData) { return }

func (self *MultiSelectTempData) BoxSelectId() (r0 ID) { return }

func (self *MultiSelectTempData) KeyMods() (r0 KeyChord) { return }

func (self *MultiSelectTempData) LoopRequestSetAll() (r0 int) { return }

func (self *MultiSelectTempData) IsEndIO() (r0 bool) { return }

func (self *MultiSelectTempData) IsFocused() (r0 bool) { return }

func (self *MultiSelectTempData) IsKeyboardSetRange() (r0 bool) { return }

func (self *MultiSelectTempData) NavIdPassedBy() (r0 bool) { return }

func (self *MultiSelectTempData) RangeSrcPassedBy() (r0 bool) { return }

func (self *MultiSelectTempData) RangeDstPassedBy() (r0 bool) { return }

func (self NavItemData) SetWindow(v *Window) {}

func (self NavItemData) SetID(v ID) {}

func (self NavItemData) SetFocusScopeId(v ID) {}

func (self NavItemData) SetRectRel(v Rect) {}

func (self NavItemData) SetItemFlags(v ItemFlags) {}

func (self NavItemData) SetDistBox(v float32) {}

func (self NavItemData) SetDistCenter(v float32) {}

func (self NavItemData) SetDistAxial(v float32) {}

func (self NavItemData) SetSelectionUserData(v SelectionUserData) {}

func (self *NavItemData) Window() (r0 *Window) { return }

func (self *NavItemData) ID() (r0 ID) { return }

func (self *NavItemData) FocusScopeId() (r0 ID) { return }

func (self *NavItemData) RectRel() (r0 Rect) { return }

func (self *NavItemData) ItemFlags() (r0 ItemFlags) { return }

func (self *NavItemData) DistBox() (r0 float32) { return }

func (self *NavItemData) DistCenter() (r0 float32) { return }

func (self *NavItemData) DistAxial() (r0 float32) { return }

func (self *NavItemData) SelectionUserData() (r0 SelectionUserData) { return }

func (self NextItemData) SetHasFlags(v NextItemDataFlags) {}

func (self NextItemData) SetItemFlags(v ItemFlags) {}

func (self NextItemData) SetFocusScopeId(v ID) {}

func (self NextItemData) SetSelectionUserData(v SelectionUserData) {}

func (self NextItemData) SetWidth(v float32) {}

func (self NextItemData) SetShortcut(v KeyChord) {}

func (self NextItemData) SetShortcutFlags(v InputFlags) {}

func (self NextItemData) SetOpenVal(v bool) {}

func (self NextItemData) SetOpenCond(v byte) {}

func (self NextItemData) SetRefVal(v DataTypeStorage) {}

func (self NextItemData) SetStorageId(v ID) {}

func (self *NextItemData) HasFlags() (r0 NextItemDataFlags) { return }

func (self *NextItemData) ItemFlags() (r0 ItemFlags) { return }

func (self *NextItemData) FocusScopeId() (r0 ID) { return }

func (self *NextItemData) SelectionUserData() (r0 SelectionUserData) { return }

func (self *NextItemData) Width() (r0 float32) { return }

func (self *NextItemData) Shortcut() (r0 KeyChord) { return }

func (self *NextItemData) ShortcutFlags() (r0 InputFlags) { return }

func (self *NextItemData) OpenVal() (r0 bool) { return }

func (self *NextItemData) OpenCond() (r0 byte) { return }

func (self *NextItemData) RefVal() (r0 DataTypeStorage) { return }

func (self *NextItemData) StorageId() (r0 ID) { return }

func (self NextWindowData) SetHasFlags(v NextWindowDataFlags) {}

func (self NextWindowData) SetPosCond(v Cond) {}

func (self NextWindowData) SetSizeCond(v Cond) {}

func (self NextWindowData) SetCollapsedCond(v Cond) {}

func (self NextWindowData) SetDockCond(v Cond) {}

func (self NextWindowData) SetPosVal(v Vec2) {}

func (self NextWindowData) SetPosPivotVal(v Vec2) {}

func (self NextWindowData) SetSizeVal(v Vec2) {}

func (self NextWindowData) SetContentSizeVal(v Vec2) {}

func (self NextWindowData) SetScrollVal(v Vec2) {}

func (self NextWindowData) SetWindowFlags(v WindowFlags) {}

func (self NextWindowData) SetChildFlags(v ChildFlags) {}

func (self NextWindowData) SetPosUndock(v bool) {}

func (self NextWindowData) SetCollapsedVal(v bool) {}

func (self NextWindowData) SetSizeConstraintRect(v Rect) {}

func (self NextWindowData) SetSizeCallback(v SizeCallback) {}

func (self NextWindowData) SetSizeCallbackUserData(v uintptr) {}

func (self NextWindowData) SetBgAlphaVal(v float32) {}

func (self NextWindowData) SetViewportId(v ID) {}

func (self NextWindowData) SetDockId(v ID) {}

func (self NextWindowData) SetWindowClass(v WindowClass) {}

func (self NextWindowData) SetMenuBarOffsetMinVal(v Vec2) {}

func (self NextWindowData) SetRefreshFlagsVal(v WindowRefreshFlags) {}

func (self *NextWindowData) HasFlags() (r0 NextWindowDataFlags) { return }

func (self *NextWindowData) PosCond() (r0 Cond) { return }

func (self *NextWindowData) SizeCond() (r0 Cond) { return }

func (self *NextWindowData) CollapsedCond() (r0 Cond) { return }

func (self *NextWindowData) DockCond() (r0 Cond) { return }

func (self *NextWindowData) PosVal() (r0 Vec2) { return }

func (self *NextWindowData) PosPivotVal() (r0 Vec2) { return }

func (self *NextWindowData) SizeVal() (r0 Vec2) { return }

func (self *NextWindowData) ContentSizeVal() (r0 Vec2) { return }

func (self *NextWindowData) ScrollVal() (r0 Vec2) { return }

func (self *NextWindowData) WindowFlags() (r0 WindowFlags) { return }

func (self *NextWindowData) ChildFlags() (r0 ChildFlags) { return }

func (self *NextWindowData) PosUndock() (r0 bool) { return }

func (self *NextWindowData) CollapsedVal() (r0 bool) { return }

func (self *NextWindowData) SizeConstraintRect() (r0 Rect) { return }

func (self *NextWindowData) SizeCallback() (r0 SizeCallback) { return }

func (self *NextWindowData) SizeCallbackUserData() (r0 uintptr) { return }

func (self *NextWindowData) BgAlphaVal() (r0 float32) { return }

func (self *NextWindowData) ViewportId() (r0 ID) { return }

func (self *NextWindowData) DockId() (r0 ID) { return }

func (self *NextWindowData) WindowClass() (r0 WindowClass) { return }

func (self *NextWindowData) MenuBarOffsetMinVal() (r0 Vec2) { return }

func (self *NextWindowData) RefreshFlagsVal() (r0 WindowRefreshFlags) { return }

func (self OldColumnData) SetOffsetNorm(v float32) {}

func (self OldColumnData) SetOffsetNormBeforeResize(v float32) {}

func (self OldColumnData) SetFlags(v OldColumnFlags) {}

func (self OldColumnData) SetClipRect(v Rect) {}

func (self *OldColumnData) OffsetNorm() (r0 float32) { return }

func (self *OldColumnData) OffsetNormBeforeResize() (r0 float32) { return }

func (self *OldColumnData) Flags() (r0 OldColumnFlags) { return }

func (self *OldColumnData) ClipRect() (r0 Rect) { return }

func (self OldColumns) SetID(v ID) {}

func (self OldColumns) SetFlags(v OldColumnFlags) {}

func (self OldColumns) SetIsFirstFrame(v bool) {}

func (self OldColumns) SetIsBeingResized(v bool) {}

func (self OldColumns) SetCurrent(v int32) {}

func (self OldColumns) SetCount(v int32) {}

func (self OldColumns) SetOffMinX(v float32) {}

func (self OldColumns) SetOffMaxX(v float32) {}

func (self OldColumns) SetLineMinY(v float32) {}

func (self OldColumns) SetLineMaxY(v float32) {}

func (self OldColumns) SetHostCursorPosY(v float32) {}

func (self OldColumns) SetHostCursorMaxPosX(v float32) {}

func (self OldColumns) SetHostInitialClipRect(v Rect) {}

func (self OldColumns) SetHostBackupClipRect(v Rect) {}

func (self OldColumns) SetHostBackupParentWorkRect(v Rect) {}

func (self OldColumns) SetColumns(v vectors.Vector[OldColumnData]) {}

func (self OldColumns) SetSplitter(v DrawListSplitter) {}

func (self *OldColumns) ID() (r0 ID) { return }

func (self *OldColumns) Flags() (r0 OldColumnFlags) { return }

func (self *OldColumns) IsFirstFrame() (r0 bool) { return }

func (self *OldColumns) IsBeingResized() (r0 bool) { return }

func (self *OldColumns) Current() (r0 int32) { return }

func (self *OldColumns) Count() (r0 int32) { return }

func (self *OldColumns) OffMinX() (r0 float32) { return }

func (self *OldColumns) OffMaxX() (r0 float32) { return }

func (self *OldColumns) LineMinY() (r0 float32) { return }

func (self *OldColumns) LineMaxY() (r0 float32) { return }

func (self *OldColumns) HostCursorPosY() (r0 float32) { return }

func (self *OldColumns) HostCursorMaxPosX() (r0 float32) { return }

func (self *OldColumns) HostInitialClipRect() (r0 Rect) { return }

func (self *OldColumns) HostBackupClipRect() (r0 Rect) { return }

func (self *OldColumns) HostBackupParentWorkRect() (r0 Rect) { return }

func (self *OldColumns) Columns() (r0 vectors.Vector[OldColumnData]) { return }

func (self *OldColumns) Splitter() (r0 DrawListSplitter) { return }

func (self OnceUponAFrame) SetRefFrame(v int32) {}

func (self *OnceUponAFrame) RefFrame() (r0 int32) { return }

func (self Payload) SetData(v uintptr) {}

func (self Payload) SetDataSize(v int32) {}

func (self Payload) SetSourceId(v ID) {}

func (self Payload) SetSourceParentId(v ID) {}

func (self Payload) SetDataFrameCount(v int32) {}

func (self Payload) SetDataType(v *[33]rune) {}

func (self Payload) SetPreview(v bool) {}

func (self Payload) SetDelivery(v bool) {}

func (self *Payload) Data() (r0 uintptr) { return }

func (self *Payload) DataSize() (r0 int32) { return }

func (self *Payload) SourceId() (r0 ID) { return }

func (self *Payload) SourceParentId() (r0 ID) { return }

func (self *Payload) DataFrameCount() (r0 int32) { return }

func (self *Payload) DataType() (r0 [33]rune) { return }

func (self *Payload) Preview() (r0 bool) { return }

func (self *Payload) Delivery() (r0 bool) { return }

func (self PlatformIO) SetPlatformClipboardUserData(v uintptr) {}

func (self PlatformIO) SetPlatformOpenInShellUserData(v uintptr) {}

func (self PlatformIO) SetPlatformImeUserData(v uintptr) {}

func (self PlatformIO) SetPlatformLocaleDecimalPoint(v Wchar) {}

func (self PlatformIO) SetRendererTextureMaxWidth(v int32) {}

func (self PlatformIO) SetRendererTextureMaxHeight(v int32) {}

func (self PlatformIO) SetRendererRenderState(v uintptr) {}

func (self PlatformIO) SetMonitors(v vectors.Vector[PlatformMonitor]) {}

func (self *PlatformIO) PlatformClipboardUserData() (r0 uintptr) { return }

func (self *PlatformIO) PlatformOpenInShellUserData() (r0 uintptr) { return }

func (self *PlatformIO) PlatformImeUserData() (r0 uintptr) { return }

func (self *PlatformIO) PlatformLocaleDecimalPoint() (r0 Wchar) { return }

func (self *PlatformIO) RendererTextureMaxWidth() (r0 int32) { return }

func (self *PlatformIO) RendererTextureMaxHeight() (r0 int32) { return }

func (self *PlatformIO) RendererRenderState() (r0 uintptr) { return }

func (self *PlatformIO) Monitors() (r0 vectors.Vector[PlatformMonitor]) { return }

func (self *PlatformIO) Textures() (r0 vectors.Vector[TextureData]) { return }

func (self *PlatformIO) Viewports() (r0 vectors.Vector[Viewport]) { return }

func (self PlatformImeData) SetWantVisible(v bool) {}

func (self PlatformImeData) SetWantTextInput(v bool) {}

func (self PlatformImeData) SetInputPos(v Vec2) {}

func (self PlatformImeData) SetInputLineHeight(v float32) {}

func (self PlatformImeData) SetViewportId(v ID) {}

func (self *PlatformImeData) WantVisible() (r0 bool) { return }

func (self *PlatformImeData) WantTextInput() (r0 bool) { return }

func (self *PlatformImeData) InputPos() (r0 Vec2) { return }

func (self *PlatformImeData) InputLineHeight() (r0 float32) { return }

func (self *PlatformImeData) ViewportId() (r0 ID) { return }

func (self PlatformMonitor) SetMainPos(v Vec2) {}

func (self PlatformMonitor) SetMainSize(v Vec2) {}

func (self PlatformMonitor) SetWorkPos(v Vec2) {}

func (self PlatformMonitor) SetWorkSize(v Vec2) {}

func (self PlatformMonitor) SetDpiScale(v float32) {}

func (self PlatformMonitor) SetPlatformHandle(v uintptr) {}

func (self *PlatformMonitor) MainPos() (r0 Vec2) { return }

func (self *PlatformMonitor) MainSize() (r0 Vec2) { return }

func (self *PlatformMonitor) WorkPos() (r0 Vec2) { return }

func (self *PlatformMonitor) WorkSize() (r0 Vec2) { return }

func (self *PlatformMonitor) DpiScale() (r0 float32) { return }

func (self *PlatformMonitor) PlatformHandle() (r0 uintptr) { return }

func (self PopupData) SetPopupId(v ID) {}

func (self PopupData) SetWindow(v *Window) {}

func (self PopupData) SetRestoreNavWindow(v *Window) {}

func (self PopupData) SetParentNavLayer(v int32) {}

func (self PopupData) SetOpenFrameCount(v int32) {}

func (self PopupData) SetOpenParentId(v ID) {}

func (self PopupData) SetOpenPopupPos(v Vec2) {}

func (self PopupData) SetOpenMousePos(v Vec2) {}

func (self *PopupData) PopupId() (r0 ID) { return }

func (self *PopupData) Window() (r0 *Window) { return }

func (self *PopupData) RestoreNavWindow() (r0 *Window) { return }

func (self *PopupData) ParentNavLayer() (r0 int32) { return }

func (self *PopupData) OpenFrameCount() (r0 int32) { return }

func (self *PopupData) OpenParentId() (r0 ID) { return }

func (self *PopupData) OpenPopupPos() (r0 Vec2) { return }

func (self *PopupData) OpenMousePos() (r0 Vec2) { return }

func (self PtrOrIndex) SetPtr(v uintptr) {}

func (self PtrOrIndex) SetIndex(v int32) {}

func (self *PtrOrIndex) Ptr() (r0 uintptr) { return }

func (self *PtrOrIndex) Index() (r0 int32) { return }

func (self SelectionBasicStorage) SetSize(v int32) {}

func (self SelectionBasicStorage) SetPreserveOrder(v bool) {}

func (self SelectionBasicStorage) SetUserData(v uintptr) {}

func (self SelectionBasicStorage) SetSelectionOrder(v int32) {}

func (self SelectionBasicStorage) SetStorage(v Storage) {}

func (self *SelectionBasicStorage) Size() (r0 int32) { return }

func (self *SelectionBasicStorage) PreserveOrder() (r0 bool) { return }

func (self *SelectionBasicStorage) UserData() (r0 uintptr) { return }

func (self *SelectionBasicStorage) SelectionOrder() (r0 int32) { return }

func (self *SelectionBasicStorage) Storage() (r0 Storage) { return }

func (self SelectionExternalStorage) SetUserData(v uintptr) {}

func (self *SelectionExternalStorage) UserData() (r0 uintptr) { return }

func (self SelectionRequest) SetType(v SelectionRequestType) {}

func (self SelectionRequest) SetSelected(v bool) {}

func (self SelectionRequest) SetRangeDirection(v int) {}

func (self SelectionRequest) SetRangeFirstItem(v SelectionUserData) {}

func (self SelectionRequest) SetRangeLastItem(v SelectionUserData) {}

func (self *SelectionRequest) Type() (r0 SelectionRequestType) { return }

func (self *SelectionRequest) Selected() (r0 bool) { return }

func (self *SelectionRequest) RangeDirection() (r0 int) { return }

func (self *SelectionRequest) RangeFirstItem() (r0 SelectionUserData) { return }

func (self *SelectionRequest) RangeLastItem() (r0 SelectionUserData) { return }

func (self SettingsHandler) SetTypeName(v string) {}

func (self SettingsHandler) SetTypeHash(v ID) {}

func (self SettingsHandler) SetUserData(v uintptr) {}

func (self *SettingsHandler) TypeName() (r0 string) { return }

func (self *SettingsHandler) TypeHash() (r0 ID) { return }

func (self *SettingsHandler) UserData() (r0 uintptr) { return }

func (self ShrinkWidthItem) SetIndex(v int32) {}

func (self ShrinkWidthItem) SetWidth(v float32) {}

func (self ShrinkWidthItem) SetInitialWidth(v float32) {}

func (self *ShrinkWidthItem) Index() (r0 int32) { return }

func (self *ShrinkWidthItem) Width() (r0 float32) { return }

func (self *ShrinkWidthItem) InitialWidth() (r0 float32) { return }

func (self SizeCallbackData) SetUserData(v uintptr) {}

func (self SizeCallbackData) SetPos(v Vec2) {}

func (self SizeCallbackData) SetCurrentSize(v Vec2) {}

func (self SizeCallbackData) SetDesiredSize(v Vec2) {}

func (self *SizeCallbackData) UserData() (r0 uintptr) { return }

func (self *SizeCallbackData) Pos() (r0 Vec2) { return }

func (self *SizeCallbackData) CurrentSize() (r0 Vec2) { return }

func (self *SizeCallbackData) DesiredSize() (r0 Vec2) { return }

func (self StackLevelInfo) SetID(v ID) {}

func (self StackLevelInfo) SetQueryFrameCount(v int) {}

func (self StackLevelInfo) SetQuerySuccess(v bool) {}

func (self StackLevelInfo) SetDataType(v int) {}

func (self StackLevelInfo) SetDescOffset(v int32) {}

func (self *StackLevelInfo) ID() (r0 ID) { return }

func (self *StackLevelInfo) QueryFrameCount() (r0 int) { return }

func (self *StackLevelInfo) QuerySuccess() (r0 bool) { return }

func (self *StackLevelInfo) DataType() (r0 int) { return }

func (self *StackLevelInfo) DescOffset() (r0 int32) { return }

func (self Storage) SetData(v vectors.Vector[StoragePair]) {}

func (self *Storage) Data() (r0 vectors.Vector[StoragePair]) { return }

func (self StoragePair) SetKey(v ID) {}

func (self *StoragePair) Key() (r0 ID) { return }

func (self Style) SetFontSizeBase(v float32) {}

func (self Style) SetFontScaleMain(v float32) {}

func (self Style) SetFontScaleDpi(v float32) {}

func (self Style) SetAlpha(v float32) {}

func (self Style) SetDisabledAlpha(v float32) {}

func (self Style) SetWindowPadding(v Vec2) {}

func (self Style) SetWindowRounding(v float32) {}

func (self Style) SetWindowBorderSize(v float32) {}

func (self Style) SetWindowBorderHoverPadding(v float32) {}

func (self Style) SetWindowMinSize(v Vec2) {}

func (self Style) SetWindowTitleAlign(v Vec2) {}

func (self Style) SetWindowMenuButtonPosition(v Dir) {}

func (self Style) SetChildRounding(v float32) {}

func (self Style) SetChildBorderSize(v float32) {}

func (self Style) SetPopupRounding(v float32) {}

func (self Style) SetPopupBorderSize(v float32) {}

func (self Style) SetFramePadding(v Vec2) {}

func (self Style) SetFrameRounding(v float32) {}

func (self Style) SetFrameBorderSize(v float32) {}

func (self Style) SetItemSpacing(v Vec2) {}

func (self Style) SetItemInnerSpacing(v Vec2) {}

func (self Style) SetCellPadding(v Vec2) {}

func (self Style) SetTouchExtraPadding(v Vec2) {}

func (self Style) SetIndentSpacing(v float32) {}

func (self Style) SetColumnsMinSpacing(v float32) {}

func (self Style) SetScrollbarSize(v float32) {}

func (self Style) SetScrollbarRounding(v float32) {}

func (self Style) SetScrollbarPadding(v float32) {}

func (self Style) SetGrabMinSize(v float32) {}

func (self Style) SetGrabRounding(v float32) {}

func (self Style) SetLogSliderDeadzone(v float32) {}

func (self Style) SetImageBorderSize(v float32) {}

func (self Style) SetTabRounding(v float32) {}

func (self Style) SetTabBorderSize(v float32) {}

func (self Style) SetTabMinWidthBase(v float32) {}

func (self Style) SetTabMinWidthShrink(v float32) {}

func (self Style) SetTabCloseButtonMinWidthSelected(v float32) {}

func (self Style) SetTabCloseButtonMinWidthUnselected(v float32) {}

func (self Style) SetTabBarBorderSize(v float32) {}

func (self Style) SetTabBarOverlineSize(v float32) {}

func (self Style) SetTableAngledHeadersAngle(v float32) {}

func (self Style) SetTableAngledHeadersTextAlign(v Vec2) {}

func (self Style) SetTreeLinesFlags(v TreeNodeFlags) {}

func (self Style) SetTreeLinesSize(v float32) {}

func (self Style) SetTreeLinesRounding(v float32) {}

func (self Style) SetColorButtonPosition(v Dir) {}

func (self Style) SetButtonTextAlign(v Vec2) {}

func (self Style) SetSelectableTextAlign(v Vec2) {}

func (self Style) SetSeparatorTextBorderSize(v float32) {}

func (self Style) SetSeparatorTextAlign(v Vec2) {}

func (self Style) SetSeparatorTextPadding(v Vec2) {}

func (self Style) SetDisplayWindowPadding(v Vec2) {}

func (self Style) SetDisplaySafeAreaPadding(v Vec2) {}

func (self Style) SetDockingNodeHasCloseButton(v bool) {}

func (self Style) SetDockingSeparatorSize(v float32) {}

func (self Style) SetMouseCursorScale(v float32) {}

func (self Style) SetAntiAliasedLines(v bool) {}

func (self Style) SetAntiAliasedLinesUseTex(v bool) {}

func (self Style) SetAntiAliasedFill(v bool) {}

func (self Style) SetCurveTessellationTol(v float32) {}

func (self Style) SetCircleTessellationMaxError(v float32) {}

func (self Style) SetColors(v *[61]Vec4) {}

func (self Style) SetHoverStationaryDelay(v float32) {}

func (self Style) SetHoverDelayShort(v float32) {}

func (self Style) SetHoverDelayNormal(v float32) {}

func (self Style) SetHoverFlagsForTooltipMouse(v HoveredFlags) {}

func (self Style) SetHoverFlagsForTooltipNav(v HoveredFlags) {}

func (self Style) SetMainScale(v float32) {}

func (self Style) SetNextFrameFontSizeBase(v float32) {}

func (self *Style) FontSizeBase() (r0 float32) { return }

func (self *Style) FontScaleMain() (r0 float32) { return }

func (self *Style) FontScaleDpi() (r0 float32) { return }

func (self *Style) Alpha() (r0 float32) { return }

func (self *Style) DisabledAlpha() (r0 float32) { return }

func (self *Style) WindowPadding() (r0 Vec2) { return }

func (self *Style) WindowRounding() (r0 float32) { return }

func (self *Style) WindowBorderSize() (r0 float32) { return }

func (self *Style) WindowBorderHoverPadding() (r0 float32) { return }

func (self *Style) WindowMinSize() (r0 Vec2) { return }

func (self *Style) WindowTitleAlign() (r0 Vec2) { return }

func (self *Style) WindowMenuButtonPosition() (r0 Dir) { return }

func (self *Style) ChildRounding() (r0 float32) { return }

func (self *Style) ChildBorderSize() (r0 float32) { return }

func (self *Style) PopupRounding() (r0 float32) { return }

func (self *Style) PopupBorderSize() (r0 float32) { return }

func (self *Style) FramePadding() (r0 Vec2) { return }

func (self *Style) FrameRounding() (r0 float32) { return }

func (self *Style) FrameBorderSize() (r0 float32) { return }

func (self *Style) ItemSpacing() (r0 Vec2) { return }

func (self *Style) ItemInnerSpacing() (r0 Vec2) { return }

func (self *Style) CellPadding() (r0 Vec2) { return }

func (self *Style) TouchExtraPadding() (r0 Vec2) { return }

func (self *Style) IndentSpacing() (r0 float32) { return }

func (self *Style) ColumnsMinSpacing() (r0 float32) { return }

func (self *Style) ScrollbarSize() (r0 float32) { return }

func (self *Style) ScrollbarRounding() (r0 float32) { return }

func (self *Style) ScrollbarPadding() (r0 float32) { return }

func (self *Style) GrabMinSize() (r0 float32) { return }

func (self *Style) GrabRounding() (r0 float32) { return }

func (self *Style) LogSliderDeadzone() (r0 float32) { return }

func (self *Style) ImageBorderSize() (r0 float32) { return }

func (self *Style) TabRounding() (r0 float32) { return }

func (self *Style) TabBorderSize() (r0 float32) { return }

func (self *Style) TabMinWidthBase() (r0 float32) { return }

func (self *Style) TabMinWidthShrink() (r0 float32) { return }

func (self *Style) TabCloseButtonMinWidthSelected() (r0 float32) { return }

func (self *Style) TabCloseButtonMinWidthUnselected() (r0 float32) { return }

func (self *Style) TabBarBorderSize() (r0 float32) { return }

func (self *Style) TabBarOverlineSize() (r0 float32) { return }

func (self *Style) TableAngledHeadersAngle() (r0 float32) { return }

func (self *Style) TableAngledHeadersTextAlign() (r0 Vec2) { return }

func (self *Style) TreeLinesFlags() (r0 TreeNodeFlags) { return }

func (self *Style) TreeLinesSize() (r0 float32) { return }

func (self *Style) TreeLinesRounding() (r0 float32) { return }

func (self *Style) ColorButtonPosition() (r0 Dir) { return }

func (self *Style) ButtonTextAlign() (r0 Vec2) { return }

func (self *Style) SelectableTextAlign() (r0 Vec2) { return }

func (self *Style) SeparatorTextBorderSize() (r0 float32) { return }

func (self *Style) SeparatorTextAlign() (r0 Vec2) { return }

func (self *Style) SeparatorTextPadding() (r0 Vec2) { return }

func (self *Style) DisplayWindowPadding() (r0 Vec2) { return }

func (self *Style) DisplaySafeAreaPadding() (r0 Vec2) { return }

func (self *Style) DockingNodeHasCloseButton() (r0 bool) { return }

func (self *Style) DockingSeparatorSize() (r0 float32) { return }

func (self *Style) MouseCursorScale() (r0 float32) { return }

func (self *Style) AntiAliasedLines() (r0 bool) { return }

func (self *Style) AntiAliasedLinesUseTex() (r0 bool) { return }

func (self *Style) AntiAliasedFill() (r0 bool) { return }

func (self *Style) CurveTessellationTol() (r0 float32) { return }

func (self *Style) CircleTessellationMaxError() (r0 float32) { return }

func (self *Style) Colors() (r0 [61]Vec4) { return }

func (self *Style) HoverStationaryDelay() (r0 float32) { return }

func (self *Style) HoverDelayShort() (r0 float32) { return }

func (self *Style) HoverDelayNormal() (r0 float32) { return }

func (self *Style) HoverFlagsForTooltipMouse() (r0 HoveredFlags) { return }

func (self *Style) HoverFlagsForTooltipNav() (r0 HoveredFlags) { return }

func (self *Style) MainScale() (r0 float32) { return }

func (self *Style) NextFrameFontSizeBase() (r0 float32) { return }

func (self StyleMod) SetVarIdx(v StyleVar) {}

func (self *StyleMod) VarIdx() (r0 StyleVar) { return }

func (self StyleVarInfo) SetCount(v uint32) {}

func (self StyleVarInfo) SetDataType(v DataType) {}

func (self StyleVarInfo) SetOffset(v uint32) {}

func (self *StyleVarInfo) Count() (r0 uint32) { return }

func (self *StyleVarInfo) DataType() (r0 DataType) { return }

func (self *StyleVarInfo) Offset() (r0 uint32) { return }

func (self TabBar) SetWindow(v *Window) {}

func (self TabBar) SetTabs(v vectors.Vector[TabItem]) {}

func (self TabBar) SetFlags(v TabBarFlags) {}

func (self TabBar) SetID(v ID) {}

func (self TabBar) SetSelectedTabId(v ID) {}

func (self TabBar) SetNextSelectedTabId(v ID) {}

func (self TabBar) SetVisibleTabId(v ID) {}

func (self TabBar) SetCurrFrameVisible(v int32) {}

func (self TabBar) SetPrevFrameVisible(v int32) {}

func (self TabBar) SetBarRect(v Rect) {}

func (self TabBar) SetBarRectPrevWidth(v float32) {}

func (self TabBar) SetCurrTabsContentsHeight(v float32) {}

func (self TabBar) SetPrevTabsContentsHeight(v float32) {}

func (self TabBar) SetWidthAllTabs(v float32) {}

func (self TabBar) SetWidthAllTabsIdeal(v float32) {}

func (self TabBar) SetScrollingAnim(v float32) {}

func (self TabBar) SetScrollingTarget(v float32) {}

func (self TabBar) SetScrollingTargetDistToVisibility(v float32) {}

func (self TabBar) SetScrollingSpeed(v float32) {}

func (self TabBar) SetScrollingRectMinX(v float32) {}

func (self TabBar) SetScrollingRectMaxX(v float32) {}

func (self TabBar) SetSeparatorMinX(v float32) {}

func (self TabBar) SetSeparatorMaxX(v float32) {}

func (self TabBar) SetReorderRequestTabId(v ID) {}

func (self TabBar) SetReorderRequestOffset(v int16) {}

func (self TabBar) SetBeginCount(v int) {}

func (self TabBar) SetWantLayout(v bool) {}

func (self TabBar) SetVisibleTabWasSubmitted(v bool) {}

func (self TabBar) SetTabsAddedNew(v bool) {}

func (self TabBar) SetScrollButtonEnabled(v bool) {}

func (self TabBar) SetTabsActiveCount(v int16) {}

func (self TabBar) SetLastTabItemIdx(v int16) {}

func (self TabBar) SetItemSpacingY(v float32) {}

func (self TabBar) SetFramePadding(v Vec2) {}

func (self TabBar) SetBackupCursorPos(v Vec2) {}

func (self TabBar) SetTabsNames(v TextBuffer) {}

func (self *TabBar) Window() (r0 *Window) { return }

func (self *TabBar) Tabs() (r0 vectors.Vector[TabItem]) { return }

func (self *TabBar) Flags() (r0 TabBarFlags) { return }

func (self *TabBar) ID() (r0 ID) { return }

func (self *TabBar) SelectedTabId() (r0 ID) { return }

func (self *TabBar) NextSelectedTabId() (r0 ID) { return }

func (self *TabBar) VisibleTabId() (r0 ID) { return }

func (self *TabBar) CurrFrameVisible() (r0 int32) { return }

func (self *TabBar) PrevFrameVisible() (r0 int32) { return }

func (self *TabBar) BarRect() (r0 Rect) { return }

func (self *TabBar) BarRectPrevWidth() (r0 float32) { return }

func (self *TabBar) CurrTabsContentsHeight() (r0 float32) { return }

func (self *TabBar) PrevTabsContentsHeight() (r0 float32) { return }

func (self *TabBar) WidthAllTabs() (r0 float32) { return }

func (self *TabBar) WidthAllTabsIdeal() (r0 float32) { return }

func (self *TabBar) ScrollingAnim() (r0 float32) { return }

func (self *TabBar) ScrollingTarget() (r0 float32) { return }

func (self *TabBar) ScrollingTargetDistToVisibility() (r0 float32) { return }

func (self *TabBar) ScrollingSpeed() (r0 float32) { return }

func (self *TabBar) ScrollingRectMinX() (r0 float32) { return }

func (self *TabBar) ScrollingRectMaxX() (r0 float32) { return }

func (self *TabBar) SeparatorMinX() (r0 float32) { return }

func (self *TabBar) SeparatorMaxX() (r0 float32) { return }

func (self *TabBar) ReorderRequestTabId() (r0 ID) { return }

func (self *TabBar) ReorderRequestOffset() (r0 int16) { return }

func (self *TabBar) BeginCount() (r0 int) { return }

func (self *TabBar) WantLayout() (r0 bool) { return }

func (self *TabBar) VisibleTabWasSubmitted() (r0 bool) { return }

func (self *TabBar) TabsAddedNew() (r0 bool) { return }

func (self *TabBar) ScrollButtonEnabled() (r0 bool) { return }

func (self *TabBar) TabsActiveCount() (r0 int16) { return }

func (self *TabBar) LastTabItemIdx() (r0 int16) { return }

func (self *TabBar) ItemSpacingY() (r0 float32) { return }

func (self *TabBar) FramePadding() (r0 Vec2) { return }

func (self *TabBar) BackupCursorPos() (r0 Vec2) { return }

func (self *TabBar) TabsNames() (r0 TextBuffer) { return }

func (self TabItem) SetID(v ID) {}

func (self TabItem) SetFlags(v TabItemFlags) {}

func (self TabItem) SetWindow(v *Window) {}

func (self TabItem) SetLastFrameVisible(v int32) {}

func (self TabItem) SetLastFrameSelected(v int32) {}

func (self TabItem) SetOffset(v float32) {}

func (self TabItem) SetWidth(v float32) {}

func (self TabItem) SetContentWidth(v float32) {}

func (self TabItem) SetRequestedWidth(v float32) {}

func (self TabItem) SetNameOffset(v int) {}

func (self TabItem) SetBeginOrder(v int16) {}

func (self TabItem) SetIndexDuringLayout(v int16) {}

func (self TabItem) SetWantClose(v bool) {}

func (self *TabItem) ID() (r0 ID) { return }

func (self *TabItem) Flags() (r0 TabItemFlags) { return }

func (self *TabItem) Window() (r0 *Window) { return }

func (self *TabItem) LastFrameVisible() (r0 int32) { return }

func (self *TabItem) LastFrameSelected() (r0 int32) { return }

func (self *TabItem) Offset() (r0 float32) { return }

func (self *TabItem) Width() (r0 float32) { return }

func (self *TabItem) ContentWidth() (r0 float32) { return }

func (self *TabItem) RequestedWidth() (r0 float32) { return }

func (self *TabItem) NameOffset() (r0 int) { return }

func (self *TabItem) BeginOrder() (r0 int16) { return }

func (self *TabItem) IndexDuringLayout() (r0 int16) { return }

func (self *TabItem) WantClose() (r0 bool) { return }

func (self Table) SetID(v ID) {}

func (self Table) SetFlags(v TableFlags) {}

func (self Table) SetRawData(v uintptr) {}

func (self Table) SetTempData(v *TableTempData) {}

func (self Table) SetEnabledMaskByDisplayOrder(v BitArrayPtr) {}

func (self Table) SetEnabledMaskByIndex(v BitArrayPtr) {}

func (self Table) SetVisibleMaskByIndex(v BitArrayPtr) {}

func (self Table) SetSettingsLoadedFlags(v TableFlags) {}

func (self Table) SetSettingsOffset(v int32) {}

func (self Table) SetLastFrameActive(v int32) {}

func (self Table) SetColumnsCount(v int32) {}

func (self Table) SetCurrentRow(v int32) {}

func (self Table) SetCurrentColumn(v int32) {}

func (self Table) SetInstanceCurrent(v int16) {}

func (self Table) SetInstanceInteracted(v int16) {}

func (self Table) SetRowPosY1(v float32) {}

func (self Table) SetRowPosY2(v float32) {}

func (self Table) SetRowMinHeight(v float32) {}

func (self Table) SetRowCellPaddingY(v float32) {}

func (self Table) SetRowTextBaseline(v float32) {}

func (self Table) SetRowIndentOffsetX(v float32) {}

func (self Table) SetRowFlags(v TableRowFlags) {}

func (self Table) SetLastRowFlags(v TableRowFlags) {}

func (self Table) SetRowBgColorCounter(v int32) {}

func (self Table) SetRowBgColor(v *[2]uint32) {}

func (self Table) SetBorderColorStrong(v uint32) {}

func (self Table) SetBorderColorLight(v uint32) {}

func (self Table) SetBorderX1(v float32) {}

func (self Table) SetBorderX2(v float32) {}

func (self Table) SetHostIndentX(v float32) {}

func (self Table) SetMinColumnWidth(v float32) {}

func (self Table) SetOuterPaddingX(v float32) {}

func (self Table) SetCellPaddingX(v float32) {}

func (self Table) SetCellSpacingX1(v float32) {}

func (self Table) SetCellSpacingX2(v float32) {}

func (self Table) SetInnerWidth(v float32) {}

func (self Table) SetColumnsGivenWidth(v float32) {}

func (self Table) SetColumnsAutoFitWidth(v float32) {}

func (self Table) SetColumnsStretchSumWeights(v float32) {}

func (self Table) SetResizedColumnNextWidth(v float32) {}

func (self Table) SetResizeLockMinContentsX2(v float32) {}

func (self Table) SetRefScale(v float32) {}

func (self Table) SetAngledHeadersHeight(v float32) {}

func (self Table) SetAngledHeadersSlope(v float32) {}

func (self Table) SetOuterRect(v Rect) {}

func (self Table) SetInnerRect(v Rect) {}

func (self Table) SetWorkRect(v Rect) {}

func (self Table) SetInnerClipRect(v Rect) {}

func (self Table) SetBgClipRect(v Rect) {}

func (self Table) SetBg0ClipRectForDrawCmd(v Rect) {}

func (self Table) SetBg2ClipRectForDrawCmd(v Rect) {}

func (self Table) SetHostClipRect(v Rect) {}

func (self Table) SetHostBackupInnerClipRect(v Rect) {}

func (self Table) SetOuterWindow(v *Window) {}

func (self Table) SetInnerWindow(v *Window) {}

func (self Table) SetColumnsNames(v TextBuffer) {}

func (self Table) SetDrawSplitter(v *DrawListSplitter) {}

func (self Table) SetInstanceDataFirst(v TableInstanceData) {}

func (self Table) SetInstanceDataExtra(v vectors.Vector[TableInstanceData]) {}

func (self Table) SetSortSpecsSingle(v TableColumnSortSpecs) {}

func (self Table) SetSortSpecsMulti(v vectors.Vector[TableColumnSortSpecs]) {}

func (self Table) SetSortSpecs(v TableSortSpecs) {}

func (self Table) SetSortSpecsCount(v TableColumnIdx) {}

func (self Table) SetColumnsEnabledCount(v TableColumnIdx) {}

func (self Table) SetColumnsEnabledFixedCount(v TableColumnIdx) {}

func (self Table) SetDeclColumnsCount(v TableColumnIdx) {}

func (self Table) SetAngledHeadersCount(v TableColumnIdx) {}

func (self Table) SetHoveredColumnBody(v TableColumnIdx) {}

func (self Table) SetHoveredColumnBorder(v TableColumnIdx) {}

func (self Table) SetHighlightColumnHeader(v TableColumnIdx) {}

func (self Table) SetAutoFitSingleColumn(v TableColumnIdx) {}

func (self Table) SetResizedColumn(v TableColumnIdx) {}

func (self Table) SetLastResizedColumn(v TableColumnIdx) {}

func (self Table) SetHeldHeaderColumn(v TableColumnIdx) {}

func (self Table) SetReorderColumn(v TableColumnIdx) {}

func (self Table) SetReorderColumnDir(v TableColumnIdx) {}

func (self Table) SetLeftMostEnabledColumn(v TableColumnIdx) {}

func (self Table) SetRightMostEnabledColumn(v TableColumnIdx) {}

func (self Table) SetLeftMostStretchedColumn(v TableColumnIdx) {}

func (self Table) SetRightMostStretchedColumn(v TableColumnIdx) {}

func (self Table) SetContextPopupColumn(v TableColumnIdx) {}

func (self Table) SetFreezeRowsRequest(v TableColumnIdx) {}

func (self Table) SetFreezeRowsCount(v TableColumnIdx) {}

func (self Table) SetFreezeColumnsRequest(v TableColumnIdx) {}

func (self Table) SetFreezeColumnsCount(v TableColumnIdx) {}

func (self Table) SetRowCellDataCurrent(v TableColumnIdx) {}

func (self Table) SetDummyDrawChannel(v TableDrawChannelIdx) {}

func (self Table) SetBg2DrawChannelCurrent(v TableDrawChannelIdx) {}

func (self Table) SetBg2DrawChannelUnfrozen(v TableDrawChannelIdx) {}

func (self Table) SetNavLayer(v int) {}

func (self Table) SetIsLayoutLocked(v bool) {}

func (self Table) SetIsInsideRow(v bool) {}

func (self Table) SetIsInitializing(v bool) {}

func (self Table) SetIsSortSpecsDirty(v bool) {}

func (self Table) SetIsUsingHeaders(v bool) {}

func (self Table) SetIsContextPopupOpen(v bool) {}

func (self Table) SetDisableDefaultContextMenu(v bool) {}

func (self Table) SetIsSettingsRequestLoad(v bool) {}

func (self Table) SetIsSettingsDirty(v bool) {}

func (self Table) SetIsDefaultDisplayOrder(v bool) {}

func (self Table) SetIsResetAllRequest(v bool) {}

func (self Table) SetIsResetDisplayOrderRequest(v bool) {}

func (self Table) SetIsUnfrozenRows(v bool) {}

func (self Table) SetIsDefaultSizingPolicy(v bool) {}

func (self Table) SetIsActiveIdAliveBeforeTable(v bool) {}

func (self Table) SetIsActiveIdInTable(v bool) {}

func (self Table) SetHasScrollbarYCurr(v bool) {}

func (self Table) SetHasScrollbarYPrev(v bool) {}

func (self Table) SetMemoryCompacted(v bool) {}

func (self Table) SetHostSkipItems(v bool) {}

func (self *Table) ID() (r0 ID) { return }

func (self *Table) Flags() (r0 TableFlags) { return }

func (self *Table) RawData() (r0 uintptr) { return }

func (self *Table) TempData() (r0 *TableTempData) { return }

func (self *Table) EnabledMaskByDisplayOrder() (r0 BitArrayPtr) { return }

func (self *Table) EnabledMaskByIndex() (r0 BitArrayPtr) { return }

func (self *Table) VisibleMaskByIndex() (r0 BitArrayPtr) { return }

func (self *Table) SettingsLoadedFlags() (r0 TableFlags) { return }

func (self *Table) SettingsOffset() (r0 int32) { return }

func (self *Table) LastFrameActive() (r0 int32) { return }

func (self *Table) ColumnsCount() (r0 int32) { return }

func (self *Table) CurrentRow() (r0 int32) { return }

func (self *Table) CurrentColumn() (r0 int32) { return }

func (self *Table) InstanceCurrent() (r0 int16) { return }

func (self *Table) InstanceInteracted() (r0 int16) { return }

func (self *Table) RowPosY1() (r0 float32) { return }

func (self *Table) RowPosY2() (r0 float32) { return }

func (self *Table) RowMinHeight() (r0 float32) { return }

func (self *Table) RowCellPaddingY() (r0 float32) { return }

func (self *Table) RowTextBaseline() (r0 float32) { return }

func (self *Table) RowIndentOffsetX() (r0 float32) { return }

func (self *Table) RowFlags() (r0 TableRowFlags) { return }

func (self *Table) LastRowFlags() (r0 TableRowFlags) { return }

func (self *Table) RowBgColorCounter() (r0 int32) { return }

func (self *Table) RowBgColor() (r0 [2](uint32)) { return }

func (self *Table) BorderColorStrong() (r0 uint32) { return }

func (self *Table) BorderColorLight() (r0 uint32) { return }

func (self *Table) BorderX1() (r0 float32) { return }

func (self *Table) BorderX2() (r0 float32) { return }

func (self *Table) HostIndentX() (r0 float32) { return }

func (self *Table) MinColumnWidth() (r0 float32) { return }

func (self *Table) OuterPaddingX() (r0 float32) { return }

func (self *Table) CellPaddingX() (r0 float32) { return }

func (self *Table) CellSpacingX1() (r0 float32) { return }

func (self *Table) CellSpacingX2() (r0 float32) { return }

func (self *Table) InnerWidth() (r0 float32) { return }

func (self *Table) ColumnsGivenWidth() (r0 float32) { return }

func (self *Table) ColumnsAutoFitWidth() (r0 float32) { return }

func (self *Table) ColumnsStretchSumWeights() (r0 float32) { return }

func (self *Table) ResizedColumnNextWidth() (r0 float32) { return }

func (self *Table) ResizeLockMinContentsX2() (r0 float32) { return }

func (self *Table) RefScale() (r0 float32) { return }

func (self *Table) AngledHeadersHeight() (r0 float32) { return }

func (self *Table) AngledHeadersSlope() (r0 float32) { return }

func (self *Table) OuterRect() (r0 Rect) { return }

func (self *Table) InnerRect() (r0 Rect) { return }

func (self *Table) WorkRect() (r0 Rect) { return }

func (self *Table) InnerClipRect() (r0 Rect) { return }

func (self *Table) BgClipRect() (r0 Rect) { return }

func (self *Table) Bg0ClipRectForDrawCmd() (r0 Rect) { return }

func (self *Table) Bg2ClipRectForDrawCmd() (r0 Rect) { return }

func (self *Table) HostClipRect() (r0 Rect) { return }

func (self *Table) HostBackupInnerClipRect() (r0 Rect) { return }

func (self *Table) OuterWindow() (r0 *Window) { return }

func (self *Table) InnerWindow() (r0 *Window) { return }

func (self *Table) ColumnsNames() (r0 TextBuffer) { return }

func (self *Table) DrawSplitter() (r0 *DrawListSplitter) { return }

func (self *Table) InstanceDataFirst() (r0 TableInstanceData) { return }

func (self *Table) InstanceDataExtra() (r0 vectors.Vector[TableInstanceData]) { return }

func (self *Table) SortSpecsSingle() (r0 TableColumnSortSpecs) { return }

func (self *Table) SortSpecsMulti() (r0 vectors.Vector[TableColumnSortSpecs]) { return }

func (self *Table) SortSpecs() (r0 TableSortSpecs) { return }

func (self *Table) SortSpecsCount() (r0 TableColumnIdx) { return }

func (self *Table) ColumnsEnabledCount() (r0 TableColumnIdx) { return }

func (self *Table) ColumnsEnabledFixedCount() (r0 TableColumnIdx) { return }

func (self *Table) DeclColumnsCount() (r0 TableColumnIdx) { return }

func (self *Table) AngledHeadersCount() (r0 TableColumnIdx) { return }

func (self *Table) HoveredColumnBody() (r0 TableColumnIdx) { return }

func (self *Table) HoveredColumnBorder() (r0 TableColumnIdx) { return }

func (self *Table) HighlightColumnHeader() (r0 TableColumnIdx) { return }

func (self *Table) AutoFitSingleColumn() (r0 TableColumnIdx) { return }

func (self *Table) ResizedColumn() (r0 TableColumnIdx) { return }

func (self *Table) LastResizedColumn() (r0 TableColumnIdx) { return }

func (self *Table) HeldHeaderColumn() (r0 TableColumnIdx) { return }

func (self *Table) ReorderColumn() (r0 TableColumnIdx) { return }

func (self *Table) ReorderColumnDir() (r0 TableColumnIdx) { return }

func (self *Table) LeftMostEnabledColumn() (r0 TableColumnIdx) { return }

func (self *Table) RightMostEnabledColumn() (r0 TableColumnIdx) { return }

func (self *Table) LeftMostStretchedColumn() (r0 TableColumnIdx) { return }

func (self *Table) RightMostStretchedColumn() (r0 TableColumnIdx) { return }

func (self *Table) ContextPopupColumn() (r0 TableColumnIdx) { return }

func (self *Table) FreezeRowsRequest() (r0 TableColumnIdx) { return }

func (self *Table) FreezeRowsCount() (r0 TableColumnIdx) { return }

func (self *Table) FreezeColumnsRequest() (r0 TableColumnIdx) { return }

func (self *Table) FreezeColumnsCount() (r0 TableColumnIdx) { return }

func (self *Table) RowCellDataCurrent() (r0 TableColumnIdx) { return }

func (self *Table) DummyDrawChannel() (r0 TableDrawChannelIdx) { return }

func (self *Table) Bg2DrawChannelCurrent() (r0 TableDrawChannelIdx) { return }

func (self *Table) Bg2DrawChannelUnfrozen() (r0 TableDrawChannelIdx) { return }

func (self *Table) NavLayer() (r0 int) { return }

func (self *Table) IsLayoutLocked() (r0 bool) { return }

func (self *Table) IsInsideRow() (r0 bool) { return }

func (self *Table) IsInitializing() (r0 bool) { return }

func (self *Table) IsSortSpecsDirty() (r0 bool) { return }

func (self *Table) IsUsingHeaders() (r0 bool) { return }

func (self *Table) IsContextPopupOpen() (r0 bool) { return }

func (self *Table) DisableDefaultContextMenu() (r0 bool) { return }

func (self *Table) IsSettingsRequestLoad() (r0 bool) { return }

func (self *Table) IsSettingsDirty() (r0 bool) { return }

func (self *Table) IsDefaultDisplayOrder() (r0 bool) { return }

func (self *Table) IsResetAllRequest() (r0 bool) { return }

func (self *Table) IsResetDisplayOrderRequest() (r0 bool) { return }

func (self *Table) IsUnfrozenRows() (r0 bool) { return }

func (self *Table) IsDefaultSizingPolicy() (r0 bool) { return }

func (self *Table) IsActiveIdAliveBeforeTable() (r0 bool) { return }

func (self *Table) IsActiveIdInTable() (r0 bool) { return }

func (self *Table) HasScrollbarYCurr() (r0 bool) { return }

func (self *Table) HasScrollbarYPrev() (r0 bool) { return }

func (self *Table) MemoryCompacted() (r0 bool) { return }

func (self *Table) HostSkipItems() (r0 bool) { return }

func (self TableCellData) SetBgColor(v uint32) {}

func (self TableCellData) SetColumn(v TableColumnIdx) {}

func (self *TableCellData) BgColor() (r0 uint32) { return }

func (self *TableCellData) Column() (r0 TableColumnIdx) { return }

func (self TableColumn) SetFlags(v TableColumnFlags) {}

func (self TableColumn) SetWidthGiven(v float32) {}

func (self TableColumn) SetMinX(v float32) {}

func (self TableColumn) SetMaxX(v float32) {}

func (self TableColumn) SetWidthRequest(v float32) {}

func (self TableColumn) SetWidthAuto(v float32) {}

func (self TableColumn) SetWidthMax(v float32) {}

func (self TableColumn) SetStretchWeight(v float32) {}

func (self TableColumn) SetInitStretchWeightOrWidth(v float32) {}

func (self TableColumn) SetClipRect(v Rect) {}

func (self TableColumn) SetUserID(v ID) {}

func (self TableColumn) SetWorkMinX(v float32) {}

func (self TableColumn) SetWorkMaxX(v float32) {}

func (self TableColumn) SetItemWidth(v float32) {}

func (self TableColumn) SetContentMaxXFrozen(v float32) {}

func (self TableColumn) SetContentMaxXUnfrozen(v float32) {}

func (self TableColumn) SetContentMaxXHeadersUsed(v float32) {}

func (self TableColumn) SetContentMaxXHeadersIdeal(v float32) {}

func (self TableColumn) SetNameOffset(v int16) {}

func (self TableColumn) SetDisplayOrder(v TableColumnIdx) {}

func (self TableColumn) SetIndexWithinEnabledSet(v TableColumnIdx) {}

func (self TableColumn) SetPrevEnabledColumn(v TableColumnIdx) {}

func (self TableColumn) SetNextEnabledColumn(v TableColumnIdx) {}

func (self TableColumn) SetSortOrder(v TableColumnIdx) {}

func (self TableColumn) SetDrawChannelCurrent(v TableDrawChannelIdx) {}

func (self TableColumn) SetDrawChannelFrozen(v TableDrawChannelIdx) {}

func (self TableColumn) SetDrawChannelUnfrozen(v TableDrawChannelIdx) {}

func (self TableColumn) SetIsEnabled(v bool) {}

func (self TableColumn) SetIsUserEnabled(v bool) {}

func (self TableColumn) SetIsUserEnabledNextFrame(v bool) {}

func (self TableColumn) SetIsVisibleX(v bool) {}

func (self TableColumn) SetIsVisibleY(v bool) {}

func (self TableColumn) SetIsRequestOutput(v bool) {}

func (self TableColumn) SetIsSkipItems(v bool) {}

func (self TableColumn) SetIsPreserveWidthAuto(v bool) {}

func (self TableColumn) SetNavLayerCurrent(v int) {}

func (self TableColumn) SetAutoFitQueue(v byte) {}

func (self TableColumn) SetCannotSkipItemsQueue(v byte) {}

func (self TableColumn) SetSortDirection(v byte) {}

func (self TableColumn) SetSortDirectionsAvailCount(v byte) {}

func (self TableColumn) SetSortDirectionsAvailMask(v byte) {}

func (self TableColumn) SetSortDirectionsAvailList(v byte) {}

func (self *TableColumn) Flags() (r0 TableColumnFlags) { return }

func (self *TableColumn) WidthGiven() (r0 float32) { return }

func (self *TableColumn) MinX() (r0 float32) { return }

func (self *TableColumn) MaxX() (r0 float32) { return }

func (self *TableColumn) WidthRequest() (r0 float32) { return }

func (self *TableColumn) WidthAuto() (r0 float32) { return }

func (self *TableColumn) WidthMax() (r0 float32) { return }

func (self *TableColumn) StretchWeight() (r0 float32) { return }

func (self *TableColumn) InitStretchWeightOrWidth() (r0 float32) { return }

func (self *TableColumn) ClipRect() (r0 Rect) { return }

func (self *TableColumn) UserID() (r0 ID) { return }

func (self *TableColumn) WorkMinX() (r0 float32) { return }

func (self *TableColumn) WorkMaxX() (r0 float32) { return }

func (self *TableColumn) ItemWidth() (r0 float32) { return }

func (self *TableColumn) ContentMaxXFrozen() (r0 float32) { return }

func (self *TableColumn) ContentMaxXUnfrozen() (r0 float32) { return }

func (self *TableColumn) ContentMaxXHeadersUsed() (r0 float32) { return }

func (self *TableColumn) ContentMaxXHeadersIdeal() (r0 float32) { return }

func (self *TableColumn) NameOffset() (r0 int16) { return }

func (self *TableColumn) DisplayOrder() (r0 TableColumnIdx) { return }

func (self *TableColumn) IndexWithinEnabledSet() (r0 TableColumnIdx) { return }

func (self *TableColumn) PrevEnabledColumn() (r0 TableColumnIdx) { return }

func (self *TableColumn) NextEnabledColumn() (r0 TableColumnIdx) { return }

func (self *TableColumn) SortOrder() (r0 TableColumnIdx) { return }

func (self *TableColumn) DrawChannelCurrent() (r0 TableDrawChannelIdx) { return }

func (self *TableColumn) DrawChannelFrozen() (r0 TableDrawChannelIdx) { return }

func (self *TableColumn) DrawChannelUnfrozen() (r0 TableDrawChannelIdx) { return }

func (self *TableColumn) IsEnabled() (r0 bool) { return }

func (self *TableColumn) IsUserEnabled() (r0 bool) { return }

func (self *TableColumn) IsUserEnabledNextFrame() (r0 bool) { return }

func (self *TableColumn) IsVisibleX() (r0 bool) { return }

func (self *TableColumn) IsVisibleY() (r0 bool) { return }

func (self *TableColumn) IsRequestOutput() (r0 bool) { return }

func (self *TableColumn) IsSkipItems() (r0 bool) { return }

func (self *TableColumn) IsPreserveWidthAuto() (r0 bool) { return }

func (self *TableColumn) NavLayerCurrent() (r0 int) { return }

func (self *TableColumn) AutoFitQueue() (r0 byte) { return }

func (self *TableColumn) CannotSkipItemsQueue() (r0 byte) { return }

func (self *TableColumn) SortDirection() (r0 byte) { return }

func (self *TableColumn) SortDirectionsAvailCount() (r0 byte) { return }

func (self *TableColumn) SortDirectionsAvailMask() (r0 byte) { return }

func (self *TableColumn) SortDirectionsAvailList() (r0 byte) { return }

func (self TableColumnSettings) SetWidthOrWeight(v float32) {}

func (self TableColumnSettings) SetUserID(v ID) {}

func (self TableColumnSettings) SetIndex(v TableColumnIdx) {}

func (self TableColumnSettings) SetDisplayOrder(v TableColumnIdx) {}

func (self TableColumnSettings) SetSortOrder(v TableColumnIdx) {}

func (self TableColumnSettings) SetSortDirection(v byte) {}

func (self TableColumnSettings) SetIsEnabled(v int) {}

func (self TableColumnSettings) SetIsStretch(v byte) {}

func (self *TableColumnSettings) WidthOrWeight() (r0 float32) { return }

func (self *TableColumnSettings) UserID() (r0 ID) { return }

func (self *TableColumnSettings) Index() (r0 TableColumnIdx) { return }

func (self *TableColumnSettings) DisplayOrder() (r0 TableColumnIdx) { return }

func (self *TableColumnSettings) SortOrder() (r0 TableColumnIdx) { return }

func (self *TableColumnSettings) SortDirection() (r0 byte) { return }

func (self *TableColumnSettings) IsEnabled() (r0 int) { return }

func (self *TableColumnSettings) IsStretch() (r0 byte) { return }

func (self TableColumnSortSpecs) SetColumnUserID(v ID) {}

func (self TableColumnSortSpecs) SetColumnIndex(v int16) {}

func (self TableColumnSortSpecs) SetSortOrder(v int16) {}

func (self TableColumnSortSpecs) SetSortDirection(v SortDirection) {}

func (self *TableColumnSortSpecs) ColumnUserID() (r0 ID) { return }

func (self *TableColumnSortSpecs) ColumnIndex() (r0 int16) { return }

func (self *TableColumnSortSpecs) SortOrder() (r0 int16) { return }

func (self *TableColumnSortSpecs) SortDirection() (r0 SortDirection) { return }

func (self TableHeaderData) SetIndex(v TableColumnIdx) {}

func (self TableHeaderData) SetTextColor(v uint32) {}

func (self TableHeaderData) SetBgColor0(v uint32) {}

func (self TableHeaderData) SetBgColor1(v uint32) {}

func (self *TableHeaderData) Index() (r0 TableColumnIdx) { return }

func (self *TableHeaderData) TextColor() (r0 uint32) { return }

func (self *TableHeaderData) BgColor0() (r0 uint32) { return }

func (self *TableHeaderData) BgColor1() (r0 uint32) { return }

func (self TableInstanceData) SetTableInstanceID(v ID) {}

func (self TableInstanceData) SetLastOuterHeight(v float32) {}

func (self TableInstanceData) SetLastTopHeadersRowHeight(v float32) {}

func (self TableInstanceData) SetLastFrozenHeight(v float32) {}

func (self TableInstanceData) SetHoveredRowLast(v int32) {}

func (self TableInstanceData) SetHoveredRowNext(v int32) {}

func (self *TableInstanceData) TableInstanceID() (r0 ID) { return }

func (self *TableInstanceData) LastOuterHeight() (r0 float32) { return }

func (self *TableInstanceData) LastTopHeadersRowHeight() (r0 float32) { return }

func (self *TableInstanceData) LastFrozenHeight() (r0 float32) { return }

func (self *TableInstanceData) HoveredRowLast() (r0 int32) { return }

func (self *TableInstanceData) HoveredRowNext() (r0 int32) { return }

func (self TableSettings) SetID(v ID) {}

func (self TableSettings) SetSaveFlags(v TableFlags) {}

func (self TableSettings) SetRefScale(v float32) {}

func (self TableSettings) SetColumnsCount(v TableColumnIdx) {}

func (self TableSettings) SetColumnsCountMax(v TableColumnIdx) {}

func (self TableSettings) SetWantApply(v bool) {}

func (self *TableSettings) ID() (r0 ID) { return }

func (self *TableSettings) SaveFlags() (r0 TableFlags) { return }

func (self *TableSettings) RefScale() (r0 float32) { return }

func (self *TableSettings) ColumnsCount() (r0 TableColumnIdx) { return }

func (self *TableSettings) ColumnsCountMax() (r0 TableColumnIdx) { return }

func (self *TableSettings) WantApply() (r0 bool) { return }

func (self TableSortSpecs) SetSpecs(v *TableColumnSortSpecs) {}

func (self TableSortSpecs) SetSpecsCount(v int32) {}

func (self TableSortSpecs) SetSpecsDirty(v bool) {}

func (self *TableSortSpecs) Specs() (r0 *TableColumnSortSpecs) { return }

func (self *TableSortSpecs) SpecsCount() (r0 int32) { return }

func (self *TableSortSpecs) SpecsDirty() (r0 bool) { return }

func (self TableTempData) SetTableIndex(v int32) {}

func (self TableTempData) SetLastTimeActive(v float32) {}

func (self TableTempData) SetAngledHeadersExtraWidth(v float32) {}

func (self TableTempData) SetAngledHeadersRequests(v vectors.Vector[TableHeaderData]) {}

func (self TableTempData) SetUserOuterSize(v Vec2) {}

func (self TableTempData) SetDrawSplitter(v DrawListSplitter) {}

func (self TableTempData) SetHostBackupWorkRect(v Rect) {}

func (self TableTempData) SetHostBackupParentWorkRect(v Rect) {}

func (self TableTempData) SetHostBackupPrevLineSize(v Vec2) {}

func (self TableTempData) SetHostBackupCurrLineSize(v Vec2) {}

func (self TableTempData) SetHostBackupCursorMaxPos(v Vec2) {}

func (self TableTempData) SetHostBackupColumnsOffset(v Vec1) {}

func (self TableTempData) SetHostBackupItemWidth(v float32) {}

func (self TableTempData) SetHostBackupItemWidthStackSize(v int32) {}

func (self *TableTempData) TableIndex() (r0 int32) { return }

func (self *TableTempData) LastTimeActive() (r0 float32) { return }

func (self *TableTempData) AngledHeadersExtraWidth() (r0 float32) { return }

func (self *TableTempData) AngledHeadersRequests() (r0 vectors.Vector[TableHeaderData]) { return }

func (self *TableTempData) UserOuterSize() (r0 Vec2) { return }

func (self *TableTempData) DrawSplitter() (r0 DrawListSplitter) { return }

func (self *TableTempData) HostBackupWorkRect() (r0 Rect) { return }

func (self *TableTempData) HostBackupParentWorkRect() (r0 Rect) { return }

func (self *TableTempData) HostBackupPrevLineSize() (r0 Vec2) { return }

func (self *TableTempData) HostBackupCurrLineSize() (r0 Vec2) { return }

func (self *TableTempData) HostBackupCursorMaxPos() (r0 Vec2) { return }

func (self *TableTempData) HostBackupColumnsOffset() (r0 Vec1) { return }

func (self *TableTempData) HostBackupItemWidth() (r0 float32) { return }

func (self *TableTempData) HostBackupItemWidthStackSize() (r0 int32) { return }

func (self TextBuffer) SetBuf(v vectors.Vector[int8]) {}

func (self *TextBuffer) Buf() (r0 vectors.Vector[int8]) { return }

func (self TextFilter) SetInputBuf(v *[256]rune) {}

func (self TextFilter) SetFilters(v vectors.Vector[TextRange]) {}

func (self TextFilter) SetCountGrep(v int32) {}

func (self *TextFilter) InputBuf() (r0 [256]rune) { return }

func (self *TextFilter) Filters() (r0 vectors.Vector[TextRange]) { return }

func (self *TextFilter) CountGrep() (r0 int32) { return }

func (self TextIndex) SetOffsets(v vectors.Vector[int32]) {}

func (self TextIndex) SetEndOffset(v int32) {}

func (self *TextIndex) Offsets() (r0 vectors.Vector[int32]) { return }

func (self *TextIndex) EndOffset() (r0 int32) { return }

func (self TextRange) SetB(v string) {}

func (self TextRange) SetE(v string) {}

func (self *TextRange) B() (r0 string) { return }

func (self *TextRange) E() (r0 string) { return }

func (self TreeNodeStackData) SetID(v ID) {}

func (self TreeNodeStackData) SetTreeFlags(v TreeNodeFlags) {}

func (self TreeNodeStackData) SetItemFlags(v ItemFlags) {}

func (self TreeNodeStackData) SetNavRect(v Rect) {}

func (self TreeNodeStackData) SetDrawLinesX1(v float32) {}

func (self TreeNodeStackData) SetDrawLinesToNodesY2(v float32) {}

func (self TreeNodeStackData) SetDrawLinesTableColumn(v TableColumnIdx) {}

func (self *TreeNodeStackData) ID() (r0 ID) { return }

func (self *TreeNodeStackData) TreeFlags() (r0 TreeNodeFlags) { return }

func (self *TreeNodeStackData) ItemFlags() (r0 ItemFlags) { return }

func (self *TreeNodeStackData) NavRect() (r0 Rect) { return }

func (self *TreeNodeStackData) DrawLinesX1() (r0 float32) { return }

func (self *TreeNodeStackData) DrawLinesToNodesY2() (r0 float32) { return }

func (self *TreeNodeStackData) DrawLinesTableColumn() (r0 TableColumnIdx) { return }

func (self TypingSelectRequest) SetFlags(v TypingSelectFlags) {}

func (self TypingSelectRequest) SetSearchBufferLen(v int32) {}

func (self TypingSelectRequest) SetSearchBuffer(v string) {}

func (self TypingSelectRequest) SetSelectRequest(v bool) {}

func (self TypingSelectRequest) SetSingleCharMode(v bool) {}

func (self TypingSelectRequest) SetSingleCharSize(v int) {}

func (self *TypingSelectRequest) Flags() (r0 TypingSelectFlags) { return }

func (self *TypingSelectRequest) SearchBufferLen() (r0 int32) { return }

func (self *TypingSelectRequest) SearchBuffer() (r0 string) { return }

func (self *TypingSelectRequest) SelectRequest() (r0 bool) { return }

func (self *TypingSelectRequest) SingleCharMode() (r0 bool) { return }

func (self *TypingSelectRequest) SingleCharSize() (r0 int) { return }

func (self TypingSelectState) SetRequest(v TypingSelectRequest) {}

func (self TypingSelectState) SetSearchBuffer(v *[64]rune) {}

func (self TypingSelectState) SetFocusScope(v ID) {}

func (self TypingSelectState) SetLastRequestFrame(v int32) {}

func (self TypingSelectState) SetLastRequestTime(v float32) {}

func (self TypingSelectState) SetSingleCharModeLock(v bool) {}

func (self *TypingSelectState) Request() (r0 TypingSelectRequest) { return }

func (self *TypingSelectState) SearchBuffer() (r0 [64]rune) { return }

func (self *TypingSelectState) FocusScope() (r0 ID) { return }

func (self *TypingSelectState) LastRequestFrame() (r0 int32) { return }

func (self *TypingSelectState) LastRequestTime() (r0 float32) { return }

func (self *TypingSelectState) SingleCharModeLock() (r0 bool) { return }

func (self Viewport) SetID(v ID) {}

func (self Viewport) SetFlags(v ViewportFlags) {}

func (self Viewport) SetPos(v Vec2) {}

func (self Viewport) SetSize(v Vec2) {}

func (self Viewport) SetFramebufferScale(v Vec2) {}

func (self Viewport) SetWorkPos(v Vec2) {}

func (self Viewport) SetWorkSize(v Vec2) {}

func (self Viewport) SetDpiScale(v float32) {}

func (self Viewport) SetParentViewportId(v ID) {}

func (self Viewport) SetParentViewport(v *Viewport) {}

func (self Viewport) SetDrawData(v *DrawData) {}

func (self Viewport) SetRendererUserData(v uintptr) {}

func (self Viewport) SetPlatformUserData(v uintptr) {}

func (self Viewport) SetPlatformHandle(v uintptr) {}

func (self Viewport) SetPlatformHandleRaw(v uintptr) {}

func (self Viewport) SetPlatformWindowCreated(v bool) {}

func (self Viewport) SetPlatformRequestMove(v bool) {}

func (self Viewport) SetPlatformRequestResize(v bool) {}

func (self Viewport) SetPlatformRequestClose(v bool) {}

func (self *Viewport) ID() (r0 ID) { return }

func (self *Viewport) Flags() (r0 ViewportFlags) { return }

func (self *Viewport) Pos() (r0 Vec2) { return }

func (self *Viewport) Size() (r0 Vec2) { return }

func (self *Viewport) FramebufferScale() (r0 Vec2) { return }

func (self *Viewport) WorkPos() (r0 Vec2) { return }

func (self *Viewport) WorkSize() (r0 Vec2) { return }

func (self *Viewport) DpiScale() (r0 float32) { return }

func (self *Viewport) ParentViewportId() (r0 ID) { return }

func (self *Viewport) ParentViewport() (r0 *Viewport) { return }

func (self *Viewport) DrawData() (r0 *DrawData) { return }

func (self *Viewport) RendererUserData() (r0 uintptr) { return }

func (self *Viewport) PlatformUserData() (r0 uintptr) { return }

func (self *Viewport) PlatformHandle() (r0 uintptr) { return }

func (self *Viewport) PlatformHandleRaw() (r0 uintptr) { return }

func (self *Viewport) PlatformWindowCreated() (r0 bool) { return }

func (self *Viewport) PlatformRequestMove() (r0 bool) { return }

func (self *Viewport) PlatformRequestResize() (r0 bool) { return }

func (self *Viewport) PlatformRequestClose() (r0 bool) { return }

func (self ViewportP) SetImGuiViewport(v Viewport) {}

func (self ViewportP) SetWindow(v *Window) {}

func (self ViewportP) SetIdx(v int32) {}

func (self ViewportP) SetLastFrameActive(v int32) {}

func (self ViewportP) SetLastFocusedStampCount(v int32) {}

func (self ViewportP) SetLastNameHash(v ID) {}

func (self ViewportP) SetLastPos(v Vec2) {}

func (self ViewportP) SetLastSize(v Vec2) {}

func (self ViewportP) SetAlpha(v float32) {}

func (self ViewportP) SetLastAlpha(v float32) {}

func (self ViewportP) SetLastFocusedHadNavWindow(v bool) {}

func (self ViewportP) SetPlatformMonitor(v int16) {}

func (self ViewportP) SetBgFgDrawListsLastFrame(v *[2]int32) {}

func (self ViewportP) SetBgFgDrawLists(v *[2]*DrawList) {}

func (self ViewportP) SetDrawDataP(v DrawData) {}

func (self ViewportP) SetDrawDataBuilder(v DrawDataBuilder) {}

func (self ViewportP) SetLastPlatformPos(v Vec2) {}

func (self ViewportP) SetLastPlatformSize(v Vec2) {}

func (self ViewportP) SetLastRendererSize(v Vec2) {}

func (self ViewportP) SetWorkInsetMin(v Vec2) {}

func (self ViewportP) SetWorkInsetMax(v Vec2) {}

func (self ViewportP) SetBuildWorkInsetMin(v Vec2) {}

func (self ViewportP) SetBuildWorkInsetMax(v Vec2) {}

func (self *ViewportP) ImGuiViewport() (r0 Viewport) { return }

func (self *ViewportP) Window() (r0 *Window) { return }

func (self *ViewportP) Idx() (r0 int32) { return }

func (self *ViewportP) LastFrameActive() (r0 int32) { return }

func (self *ViewportP) LastFocusedStampCount() (r0 int32) { return }

func (self *ViewportP) LastNameHash() (r0 ID) { return }

func (self *ViewportP) LastPos() (r0 Vec2) { return }

func (self *ViewportP) LastSize() (r0 Vec2) { return }

func (self *ViewportP) Alpha() (r0 float32) { return }

func (self *ViewportP) LastAlpha() (r0 float32) { return }

func (self *ViewportP) LastFocusedHadNavWindow() (r0 bool) { return }

func (self *ViewportP) PlatformMonitor() (r0 int16) { return }

func (self *ViewportP) BgFgDrawListsLastFrame() (r0 [2]int32) { return }

func (self *ViewportP) BgFgDrawLists() (r0 [2]*DrawList) { return }

func (self *ViewportP) DrawDataP() (r0 DrawData) { return }

func (self *ViewportP) DrawDataBuilder() (r0 DrawDataBuilder) { return }

func (self *ViewportP) LastPlatformPos() (r0 Vec2) { return }

func (self *ViewportP) LastPlatformSize() (r0 Vec2) { return }

func (self *ViewportP) LastRendererSize() (r0 Vec2) { return }

func (self *ViewportP) WorkInsetMin() (r0 Vec2) { return }

func (self *ViewportP) WorkInsetMax() (r0 Vec2) { return }

func (self *ViewportP) BuildWorkInsetMin() (r0 Vec2) { return }

func (self *ViewportP) BuildWorkInsetMax() (r0 Vec2) { return }

func (self Window) SetCtx(v *Context) {}

func (self Window) SetName(v string) {}

func (self Window) SetID(v ID) {}

func (self Window) SetFlags(v WindowFlags) {}

func (self Window) SetFlagsPreviousFrame(v WindowFlags) {}

func (self Window) SetChildFlags(v ChildFlags) {}

func (self Window) SetWindowClass(v WindowClass) {}

func (self Window) SetViewport(v *ViewportP) {}

func (self Window) SetViewportId(v ID) {}

func (self Window) SetViewportPos(v Vec2) {}

func (self Window) SetViewportAllowPlatformMonitorExtend(v int32) {}

func (self Window) SetPos(v Vec2) {}

func (self Window) SetSize(v Vec2) {}

func (self Window) SetSizeFull(v Vec2) {}

func (self Window) SetContentSize(v Vec2) {}

func (self Window) SetContentSizeIdeal(v Vec2) {}

func (self Window) SetContentSizeExplicit(v Vec2) {}

func (self Window) SetWindowPadding(v Vec2) {}

func (self Window) SetWindowRounding(v float32) {}

func (self Window) SetWindowBorderSize(v float32) {}

func (self Window) SetTitleBarHeight(v float32) {}

func (self Window) SetMenuBarHeight(v float32) {}

func (self Window) SetDecoOuterSizeX1(v float32) {}

func (self Window) SetDecoOuterSizeY1(v float32) {}

func (self Window) SetDecoOuterSizeX2(v float32) {}

func (self Window) SetDecoOuterSizeY2(v float32) {}

func (self Window) SetDecoInnerSizeX1(v float32) {}

func (self Window) SetDecoInnerSizeY1(v float32) {}

func (self Window) SetNameBufLen(v int32) {}

func (self Window) SetMoveId(v ID) {}

func (self Window) SetTabId(v ID) {}

func (self Window) SetChildId(v ID) {}

func (self Window) SetPopupId(v ID) {}

func (self Window) SetScroll(v Vec2) {}

func (self Window) SetScrollMax(v Vec2) {}

func (self Window) SetScrollTarget(v Vec2) {}

func (self Window) SetScrollTargetCenterRatio(v Vec2) {}

func (self Window) SetScrollTargetEdgeSnapDist(v Vec2) {}

func (self Window) SetScrollbarSizes(v Vec2) {}

func (self Window) SetScrollbarX(v bool) {}

func (self Window) SetScrollbarY(v bool) {}

func (self Window) SetScrollbarXStabilizeEnabled(v bool) {}

func (self Window) SetScrollbarXStabilizeToggledHistory(v byte) {}

func (self Window) SetViewportOwned(v bool) {}

func (self Window) SetActive(v bool) {}

func (self Window) SetWasActive(v bool) {}

func (self Window) SetWriteAccessed(v bool) {}

func (self Window) SetCollapsed(v bool) {}

func (self Window) SetWantCollapseToggle(v bool) {}

func (self Window) SetSkipItems(v bool) {}

func (self Window) SetSkipRefresh(v bool) {}

func (self Window) SetAppearing(v bool) {}

func (self Window) SetHidden(v bool) {}

func (self Window) SetIsFallbackWindow(v bool) {}

func (self Window) SetIsExplicitChild(v bool) {}

func (self Window) SetHasCloseButton(v bool) {}

func (self Window) SetBeginCount(v int16) {}

func (self Window) SetBeginCountPreviousFrame(v int16) {}

func (self Window) SetBeginOrderWithinParent(v int16) {}

func (self Window) SetBeginOrderWithinContext(v int16) {}

func (self Window) SetFocusOrder(v int16) {}

func (self Window) SetAutoFitFramesX(v int) {}

func (self Window) SetAutoFitFramesY(v int) {}

func (self Window) SetAutoFitOnlyGrows(v bool) {}

func (self Window) SetAutoPosLastDirection(v Dir) {}

func (self Window) SetHiddenFramesCanSkipItems(v int) {}

func (self Window) SetHiddenFramesCannotSkipItems(v int) {}

func (self Window) SetHiddenFramesForRenderOnly(v int) {}

func (self Window) SetDisableInputsFrames(v int) {}

func (self Window) SetSetWindowPosAllowFlags(v Cond) {}

func (self Window) SetSetWindowSizeAllowFlags(v Cond) {}

func (self Window) SetSetWindowCollapsedAllowFlags(v Cond) {}

func (self Window) SetSetWindowDockAllowFlags(v Cond) {}

func (self Window) SetSetWindowPosVal(v Vec2) {}

func (self Window) SetSetWindowPosPivot(v Vec2) {}

func (self Window) SetIDStack(v vectors.Vector[ID]) {}

func (self Window) SetDC(v WindowTempData) {}

func (self Window) SetOuterRectClipped(v Rect) {}

func (self Window) SetInnerRect(v Rect) {}

func (self Window) SetInnerClipRect(v Rect) {}

func (self Window) SetWorkRect(v Rect) {}

func (self Window) SetParentWorkRect(v Rect) {}

func (self Window) SetClipRect(v Rect) {}

func (self Window) SetContentRegionRect(v Rect) {}

func (self Window) SetLastFrameActive(v int32) {}

func (self Window) SetLastFrameJustFocused(v int32) {}

func (self Window) SetLastTimeActive(v float32) {}

func (self Window) SetItemWidthDefault(v float32) {}

func (self Window) SetStateStorage(v Storage) {}

func (self Window) SetColumnsStorage(v vectors.Vector[OldColumns]) {}

func (self Window) SetFontWindowScale(v float32) {}

func (self Window) SetFontWindowScaleParents(v float32) {}

func (self Window) SetFontRefSize(v float32) {}

func (self Window) SetSettingsOffset(v int32) {}

func (self Window) SetDrawList(v *DrawList) {}

func (self Window) SetDrawListInst(v DrawList) {}

func (self Window) SetParentWindow(v *Window) {}

func (self Window) SetParentWindowInBeginStack(v *Window) {}

func (self Window) SetRootWindow(v *Window) {}

func (self Window) SetRootWindowPopupTree(v *Window) {}

func (self Window) SetRootWindowDockTree(v *Window) {}

func (self Window) SetRootWindowForTitleBarHighlight(v *Window) {}

func (self Window) SetRootWindowForNav(v *Window) {}

func (self Window) SetParentWindowForFocusRoute(v *Window) {}

func (self Window) SetNavLastChildNavWindow(v *Window) {}

func (self Window) SetNavLastIds(v *[2]ID) {}

func (self Window) SetNavRectRel(v *[2]Rect) {}

func (self Window) SetNavPreferredScoringPosRel(v [2]*Vec2) {}

func (self Window) SetNavRootFocusScopeId(v ID) {}

func (self Window) SetMemoryDrawListIdxCapacity(v int32) {}

func (self Window) SetMemoryDrawListVtxCapacity(v int32) {}

func (self Window) SetMemoryCompacted(v bool) {}

func (self Window) SetDockIsActive(v bool) {}

func (self Window) SetDockNodeIsVisible(v bool) {}

func (self Window) SetDockTabIsVisible(v bool) {}

func (self Window) SetDockTabWantClose(v bool) {}

func (self Window) SetDockOrder(v int16) {}

func (self Window) SetDockStyle(v WindowDockStyle) {}

func (self Window) SetDockNode(v *DockNode) {}

func (self Window) SetDockNodeAsHost(v *DockNode) {}

func (self Window) SetDockId(v ID) {}

func (self *Window) Ctx() (r0 *Context) { return }

func (self *Window) Name() (r0 string) { return }

func (self *Window) ID() (r0 ID) { return }

func (self *Window) Flags() (r0 WindowFlags) { return }

func (self *Window) FlagsPreviousFrame() (r0 WindowFlags) { return }

func (self *Window) ChildFlags() (r0 ChildFlags) { return }

func (self *Window) WindowClass() (r0 WindowClass) { return }

func (self *Window) Viewport() (r0 *ViewportP) { return }

func (self *Window) ViewportId() (r0 ID) { return }

func (self *Window) ViewportPos() (r0 Vec2) { return }

func (self *Window) ViewportAllowPlatformMonitorExtend() (r0 int32) { return }

func (self *Window) Pos() (r0 Vec2) { return }

func (self *Window) Size() (r0 Vec2) { return }

func (self *Window) SizeFull() (r0 Vec2) { return }

func (self *Window) ContentSize() (r0 Vec2) { return }

func (self *Window) ContentSizeIdeal() (r0 Vec2) { return }

func (self *Window) ContentSizeExplicit() (r0 Vec2) { return }

func (self *Window) WindowPadding() (r0 Vec2) { return }

func (self *Window) WindowRounding() (r0 float32) { return }

func (self *Window) WindowBorderSize() (r0 float32) { return }

func (self *Window) TitleBarHeight() (r0 float32) { return }

func (self *Window) MenuBarHeight() (r0 float32) { return }

func (self *Window) DecoOuterSizeX1() (r0 float32) { return }

func (self *Window) DecoOuterSizeY1() (r0 float32) { return }

func (self *Window) DecoOuterSizeX2() (r0 float32) { return }

func (self *Window) DecoOuterSizeY2() (r0 float32) { return }

func (self *Window) DecoInnerSizeX1() (r0 float32) { return }

func (self *Window) DecoInnerSizeY1() (r0 float32) { return }

func (self *Window) NameBufLen() (r0 int32) { return }

func (self *Window) MoveId() (r0 ID) { return }

func (self *Window) TabId() (r0 ID) { return }

func (self *Window) ChildId() (r0 ID) { return }

func (self *Window) PopupId() (r0 ID) { return }

func (self *Window) Scroll() (r0 Vec2) { return }

func (self *Window) ScrollMax() (r0 Vec2) { return }

func (self *Window) ScrollTarget() (r0 Vec2) { return }

func (self *Window) ScrollTargetCenterRatio() (r0 Vec2) { return }

func (self *Window) ScrollTargetEdgeSnapDist() (r0 Vec2) { return }

func (self *Window) ScrollbarSizes() (r0 Vec2) { return }

func (self *Window) ScrollbarX() (r0 bool) { return }

func (self *Window) ScrollbarY() (r0 bool) { return }

func (self *Window) ScrollbarXStabilizeEnabled() (r0 bool) { return }

func (self *Window) ScrollbarXStabilizeToggledHistory() (r0 byte) { return }

func (self *Window) ViewportOwned() (r0 bool) { return }

func (self *Window) Active() (r0 bool) { return }

func (self *Window) WasActive() (r0 bool) { return }

func (self *Window) WriteAccessed() (r0 bool) { return }

func (self *Window) Collapsed() (r0 bool) { return }

func (self *Window) WantCollapseToggle() (r0 bool) { return }

func (self *Window) SkipItems() (r0 bool) { return }

func (self *Window) SkipRefresh() (r0 bool) { return }

func (self *Window) Appearing() (r0 bool) { return }

func (self *Window) Hidden() (r0 bool) { return }

func (self *Window) IsFallbackWindow() (r0 bool) { return }

func (self *Window) IsExplicitChild() (r0 bool) { return }

func (self *Window) HasCloseButton() (r0 bool) { return }

func (self *Window) BeginCount() (r0 int16) { return }

func (self *Window) BeginCountPreviousFrame() (r0 int16) { return }

func (self *Window) BeginOrderWithinParent() (r0 int16) { return }

func (self *Window) BeginOrderWithinContext() (r0 int16) { return }

func (self *Window) FocusOrder() (r0 int16) { return }

func (self *Window) AutoFitFramesX() (r0 int) { return }

func (self *Window) AutoFitFramesY() (r0 int) { return }

func (self *Window) AutoFitOnlyGrows() (r0 bool) { return }

func (self *Window) AutoPosLastDirection() (r0 Dir) { return }

func (self *Window) HiddenFramesCanSkipItems() (r0 int) { return }

func (self *Window) HiddenFramesCannotSkipItems() (r0 int) { return }

func (self *Window) HiddenFramesForRenderOnly() (r0 int) { return }

func (self *Window) DisableInputsFrames() (r0 int) { return }

func (self *Window) SetWindowPosAllowFlags() (r0 Cond) { return }

func (self *Window) SetWindowSizeAllowFlags() (r0 Cond) { return }

func (self *Window) SetWindowCollapsedAllowFlags() (r0 Cond) { return }

func (self *Window) SetWindowDockAllowFlags() (r0 Cond) { return }

func (self *Window) SetWindowPosVal() (r0 Vec2) { return }

func (self *Window) SetWindowPosPivot() (r0 Vec2) { return }

func (self *Window) IDStack() (r0 vectors.Vector[ID]) { return }

func (self *Window) DC() (r0 WindowTempData) { return }

func (self *Window) OuterRectClipped() (r0 Rect) { return }

func (self *Window) InnerRect() (r0 Rect) { return }

func (self *Window) InnerClipRect() (r0 Rect) { return }

func (self *Window) WorkRect() (r0 Rect) { return }

func (self *Window) ParentWorkRect() (r0 Rect) { return }

func (self *Window) ClipRect() (r0 Rect) { return }

func (self *Window) ContentRegionRect() (r0 Rect) { return }

func (self *Window) LastFrameActive() (r0 int32) { return }

func (self *Window) LastFrameJustFocused() (r0 int32) { return }

func (self *Window) LastTimeActive() (r0 float32) { return }

func (self *Window) ItemWidthDefault() (r0 float32) { return }

func (self *Window) StateStorage() (r0 Storage) { return }

func (self *Window) ColumnsStorage() (r0 vectors.Vector[OldColumns]) { return }

func (self *Window) FontWindowScale() (r0 float32) { return }

func (self *Window) FontWindowScaleParents() (r0 float32) { return }

func (self *Window) FontRefSize() (r0 float32) { return }

func (self *Window) SettingsOffset() (r0 int32) { return }

func (self *Window) DrawList() (r0 *DrawList) { return }

func (self *Window) DrawListInst() (r0 DrawList) { return }

func (self *Window) ParentWindow() (r0 *Window) { return }

func (self *Window) ParentWindowInBeginStack() (r0 *Window) { return }

func (self *Window) RootWindow() (r0 *Window) { return }

func (self *Window) RootWindowPopupTree() (r0 *Window) { return }

func (self *Window) RootWindowDockTree() (r0 *Window) { return }

func (self *Window) RootWindowForTitleBarHighlight() (r0 *Window) { return }

func (self *Window) RootWindowForNav() (r0 *Window) { return }

func (self *Window) ParentWindowForFocusRoute() (r0 *Window) { return }

func (self *Window) NavLastChildNavWindow() (r0 *Window) { return }

func (self *Window) NavLastIds() (r0 [2]ID) { return }

func (self *Window) NavRectRel() (r0 [2]Rect) { return }

func (self *Window) NavPreferredScoringPosRel() (r0 [2]Vec2) { return }

func (self *Window) NavRootFocusScopeId() (r0 ID) { return }

func (self *Window) MemoryDrawListIdxCapacity() (r0 int32) { return }

func (self *Window) MemoryDrawListVtxCapacity() (r0 int32) { return }

func (self *Window) MemoryCompacted() (r0 bool) { return }

func (self *Window) DockIsActive() (r0 bool) { return }

func (self *Window) DockNodeIsVisible() (r0 bool) { return }

func (self *Window) DockTabIsVisible() (r0 bool) { return }

func (self *Window) DockTabWantClose() (r0 bool) { return }

func (self *Window) DockOrder() (r0 int16) { return }

func (self *Window) DockStyle() (r0 WindowDockStyle) { return }

func (self *Window) DockNode() (r0 *DockNode) { return }

func (self *Window) DockNodeAsHost() (r0 *DockNode) { return }

func (self *Window) DockId() (r0 ID) { return }

func (self WindowClass) SetClassId(v ID) {}

func (self WindowClass) SetParentViewportId(v ID) {}

func (self WindowClass) SetFocusRouteParentWindowId(v ID) {}

func (self WindowClass) SetViewportFlagsOverrideSet(v ViewportFlags) {}

func (self WindowClass) SetViewportFlagsOverrideClear(v ViewportFlags) {}

func (self WindowClass) SetTabItemFlagsOverrideSet(v TabItemFlags) {}

func (self WindowClass) SetDockNodeFlagsOverrideSet(v DockNodeFlags) {}

func (self WindowClass) SetDockingAlwaysTabBar(v bool) {}

func (self WindowClass) SetDockingAllowUnclassed(v bool) {}

func (self *WindowClass) ClassId() (r0 ID) { return }

func (self *WindowClass) ParentViewportId() (r0 ID) { return }

func (self *WindowClass) FocusRouteParentWindowId() (r0 ID) { return }

func (self *WindowClass) ViewportFlagsOverrideSet() (r0 ViewportFlags) { return }

func (self *WindowClass) ViewportFlagsOverrideClear() (r0 ViewportFlags) { return }

func (self *WindowClass) TabItemFlagsOverrideSet() (r0 TabItemFlags) { return }

func (self *WindowClass) DockNodeFlagsOverrideSet() (r0 DockNodeFlags) { return }

func (self *WindowClass) DockingAlwaysTabBar() (r0 bool) { return }

func (self *WindowClass) DockingAllowUnclassed() (r0 bool) { return }

func (self WindowDockStyle) SetColors(v *[8]uint32) {}

func (self *WindowDockStyle) Colors() (r0 [8](uint32)) { return }

func (self WindowSettings) SetID(v ID) {}

func (self WindowSettings) SetViewportId(v ID) {}

func (self WindowSettings) SetDockId(v ID) {}

func (self WindowSettings) SetClassId(v ID) {}

func (self WindowSettings) SetDockOrder(v int16) {}

func (self WindowSettings) SetCollapsed(v bool) {}

func (self WindowSettings) SetIsChild(v bool) {}

func (self WindowSettings) SetWantApply(v bool) {}

func (self WindowSettings) SetWantDelete(v bool) {}

func (self *WindowSettings) ID() (r0 ID) { return }

func (self *WindowSettings) ViewportId() (r0 ID) { return }

func (self *WindowSettings) DockId() (r0 ID) { return }

func (self *WindowSettings) ClassId() (r0 ID) { return }

func (self *WindowSettings) DockOrder() (r0 int16) { return }

func (self *WindowSettings) Collapsed() (r0 bool) { return }

func (self *WindowSettings) IsChild() (r0 bool) { return }

func (self *WindowSettings) WantApply() (r0 bool) { return }

func (self *WindowSettings) WantDelete() (r0 bool) { return }

func (self WindowStackData) SetWindow(v *Window) {}

func (self WindowStackData) SetParentLastItemDataBackup(v LastItemData) {}

func (self WindowStackData) SetStackSizesInBegin(v ErrorRecoveryState) {}

func (self WindowStackData) SetDisabledOverrideReenable(v bool) {}

func (self WindowStackData) SetDisabledOverrideReenableAlphaBackup(v float32) {}

func (self *WindowStackData) Window() (r0 *Window) { return }

func (self *WindowStackData) ParentLastItemDataBackup() (r0 LastItemData) { return }

func (self *WindowStackData) StackSizesInBegin() (r0 ErrorRecoveryState) { return }

func (self *WindowStackData) DisabledOverrideReenable() (r0 bool) { return }

func (self *WindowStackData) DisabledOverrideReenableAlphaBackup() (r0 float32) { return }

func (self WindowTempData) SetCursorPos(v Vec2) {}

func (self WindowTempData) SetCursorPosPrevLine(v Vec2) {}

func (self WindowTempData) SetCursorStartPos(v Vec2) {}

func (self WindowTempData) SetCursorMaxPos(v Vec2) {}

func (self WindowTempData) SetIdealMaxPos(v Vec2) {}

func (self WindowTempData) SetCurrLineSize(v Vec2) {}

func (self WindowTempData) SetPrevLineSize(v Vec2) {}

func (self WindowTempData) SetCurrLineTextBaseOffset(v float32) {}

func (self WindowTempData) SetPrevLineTextBaseOffset(v float32) {}

func (self WindowTempData) SetIsSameLine(v bool) {}

func (self WindowTempData) SetIsSetPos(v bool) {}

func (self WindowTempData) SetIndent(v Vec1) {}

func (self WindowTempData) SetColumnsOffset(v Vec1) {}

func (self WindowTempData) SetGroupOffset(v Vec1) {}

func (self WindowTempData) SetCursorStartPosLossyness(v Vec2) {}

func (self WindowTempData) SetNavLayerCurrent(v NavLayer) {}

func (self WindowTempData) SetNavLayersActiveMask(v int16) {}

func (self WindowTempData) SetNavLayersActiveMaskNext(v int16) {}

func (self WindowTempData) SetNavIsScrollPushableX(v bool) {}

func (self WindowTempData) SetNavHideHighlightOneFrame(v bool) {}

func (self WindowTempData) SetNavWindowHasScrollY(v bool) {}

func (self WindowTempData) SetMenuBarAppending(v bool) {}

func (self WindowTempData) SetMenuBarOffset(v Vec2) {}

func (self WindowTempData) SetMenuColumns(v MenuColumns) {}

func (self WindowTempData) SetTreeDepth(v int32) {}

func (self WindowTempData) SetTreeHasStackDataDepthMask(v uint32) {}

func (self WindowTempData) SetTreeRecordsClippedNodesY2Mask(v uint32) {}

func (self WindowTempData) SetStateStorage(v *Storage) {}

func (self WindowTempData) SetCurrentColumns(v *OldColumns) {}

func (self WindowTempData) SetCurrentTableIdx(v int32) {}

func (self WindowTempData) SetLayoutType(v LayoutType) {}

func (self WindowTempData) SetParentLayoutType(v LayoutType) {}

func (self WindowTempData) SetModalDimBgColor(v uint32) {}

func (self WindowTempData) SetWindowItemStatusFlags(v ItemStatusFlags) {}

func (self WindowTempData) SetChildItemStatusFlags(v ItemStatusFlags) {}

func (self WindowTempData) SetDockTabItemStatusFlags(v ItemStatusFlags) {}

func (self WindowTempData) SetDockTabItemRect(v Rect) {}

func (self WindowTempData) SetItemWidth(v float32) {}

func (self WindowTempData) SetTextWrapPos(v float32) {}

func (self WindowTempData) SetItemWidthStack(v vectors.Vector[float32]) {}

func (self WindowTempData) SetTextWrapPosStack(v vectors.Vector[float32]) {}

func (self *WindowTempData) CursorPos() (r0 Vec2) { return }

func (self *WindowTempData) CursorPosPrevLine() (r0 Vec2) { return }

func (self *WindowTempData) CursorStartPos() (r0 Vec2) { return }

func (self *WindowTempData) CursorMaxPos() (r0 Vec2) { return }

func (self *WindowTempData) IdealMaxPos() (r0 Vec2) { return }

func (self *WindowTempData) CurrLineSize() (r0 Vec2) { return }

func (self *WindowTempData) PrevLineSize() (r0 Vec2) { return }

func (self *WindowTempData) CurrLineTextBaseOffset() (r0 float32) { return }

func (self *WindowTempData) PrevLineTextBaseOffset() (r0 float32) { return }

func (self *WindowTempData) IsSameLine() (r0 bool) { return }

func (self *WindowTempData) IsSetPos() (r0 bool) { return }

func (self *WindowTempData) Indent() (r0 Vec1) { return }

func (self *WindowTempData) ColumnsOffset() (r0 Vec1) { return }

func (self *WindowTempData) GroupOffset() (r0 Vec1) { return }

func (self *WindowTempData) CursorStartPosLossyness() (r0 Vec2) { return }

func (self *WindowTempData) NavLayerCurrent() (r0 NavLayer) { return }

func (self *WindowTempData) NavLayersActiveMask() (r0 int16) { return }

func (self *WindowTempData) NavLayersActiveMaskNext() (r0 int16) { return }

func (self *WindowTempData) NavIsScrollPushableX() (r0 bool) { return }

func (self *WindowTempData) NavHideHighlightOneFrame() (r0 bool) { return }

func (self *WindowTempData) NavWindowHasScrollY() (r0 bool) { return }

func (self *WindowTempData) MenuBarAppending() (r0 bool) { return }

func (self *WindowTempData) MenuBarOffset() (r0 Vec2) { return }

func (self *WindowTempData) MenuColumns() (r0 MenuColumns) { return }

func (self *WindowTempData) TreeDepth() (r0 int32) { return }

func (self *WindowTempData) TreeHasStackDataDepthMask() (r0 uint32) { return }

func (self *WindowTempData) TreeRecordsClippedNodesY2Mask() (r0 uint32) { return }

func (self *WindowTempData) ChildWindows() (r0 vectors.Vector[Window]) { return }

func (self *WindowTempData) StateStorage() (r0 *Storage) { return }

func (self *WindowTempData) CurrentColumns() (r0 *OldColumns) { return }

func (self *WindowTempData) CurrentTableIdx() (r0 int32) { return }

func (self *WindowTempData) LayoutType() (r0 LayoutType) { return }

func (self *WindowTempData) ParentLayoutType() (r0 LayoutType) { return }

func (self *WindowTempData) ModalDimBgColor() (r0 uint32) { return }

func (self *WindowTempData) WindowItemStatusFlags() (r0 ItemStatusFlags) { return }

func (self *WindowTempData) ChildItemStatusFlags() (r0 ItemStatusFlags) { return }

func (self *WindowTempData) DockTabItemStatusFlags() (r0 ItemStatusFlags) { return }

func (self *WindowTempData) DockTabItemRect() (r0 Rect) { return }

func (self *WindowTempData) ItemWidth() (r0 float32) { return }

func (self *WindowTempData) TextWrapPos() (r0 float32) { return }

func (self *WindowTempData) ItemWidthStack() (r0 vectors.Vector[float32]) { return }

func (self *WindowTempData) TextWrapPosStack() (r0 vectors.Vector[float32]) { return }

func (self TextureData) SetUniqueID(v int32) {}

func (self TextureData) SetBackendUserData(v uintptr) {}

func (self TextureData) SetFormat(v TextureFormat) {}

func (self TextureData) SetWidth(v int32) {}

func (self TextureData) SetHeight(v int32) {}

func (self TextureData) SetBytesPerPixel(v int32) {}

func (self TextureData) SetPixels(v *uint) {}

func (self TextureData) SetUsedRect(v TextureRect) {}

func (self TextureData) SetUpdateRect(v TextureRect) {}

func (self TextureData) SetUpdates(v vectors.Vector[TextureRect]) {}

func (self TextureData) SetUnusedFrames(v int32) {}

func (self TextureData) SetRefCount(v uint16) {}

func (self TextureData) SetUseColors(v bool) {}

func (self TextureData) SetWantDestroyNextFrame(v bool) {}

func (self *TextureData) UniqueID() (r0 int32) { return }

func (self *TextureData) Status() (r0 TextureStatus) { return }

func (self *TextureData) BackendUserData() (r0 uintptr) { return }

func (self *TextureData) Format() (r0 TextureFormat) { return }

func (self *TextureData) Width() (r0 int32) { return }

func (self *TextureData) Height() (r0 int32) { return }

func (self *TextureData) BytesPerPixel() (r0 int32) { return }

func (self *TextureData) UsedRect() (r0 TextureRect) { return }

func (self *TextureData) UpdateRect() (r0 TextureRect) { return }

func (self *TextureData) Updates() (r0 vectors.Vector[TextureRect]) { return }

func (self *TextureData) UnusedFrames() (r0 int32) { return }

func (self *TextureData) RefCount() (r0 uint16) { return }

func (self *TextureData) UseColors() (r0 bool) { return }

func (self *TextureData) WantDestroyNextFrame() (r0 bool) { return }

func (self TextureRect) SetX(v uint16) {}

func (self TextureRect) SetY(v uint16) {}

func (self TextureRect) SetW(v uint16) {}

func (self TextureRect) SetH(v uint16) {}

func (self *TextureRect) X() (r0 uint16) { return }

func (self *TextureRect) Y() (r0 uint16) { return }

func (self *TextureRect) W() (r0 uint16) { return }

func (self *TextureRect) H() (r0 uint16) { return }

func (self TextureRef) SetTexData(v *TextureData) {}

func (self TextureRef) SetTexID(v TextureID) {}

func (self *TextureRef) TexData() (r0 *TextureData) { return }

func (self *TextureRef) GetTexID() (r0 TextureID) { return }

func (self Vec2i) SetX(v int32) {}

func (self Vec2i) SetY(v int32) {}

func (self *Vec2i) X() (r0 int32) { return }

func (self *Vec2i) Y() (r0 int32) { return }

func (self *stbrpcontextopaque) ContextopaqueGetData() (r0 [80]rune) { return }

type InputTextCallback func(data InputTextCallbackData) int

type inputTextInternalState struct {
}

func InputTextWithHint(label, hint string, buf *string, flags InputTextFlags, callback InputTextCallback) (r0 bool) {
	return
}

func InputTextMultiline(label string, buf *string, size Vec2, flags InputTextFlags, callback InputTextCallback) (r0 bool) {
	return
}

type Texture struct {
	ID     TextureRef
	Width  int
	Height int
}

func CreateTextureNrgba(img *image.NRGBA) (r0 *Texture) { return }

func (t *Texture) Delete() {}

func (io IO) SetMouseButtonDown(i int, down bool) {}

func (io IO) AddMouseWheelDelta(horizontal, vertical float32) {}

func (d DrawData) CommandLists() (r0 []DrawList) { return }

func (d DrawList) GetVertexBuffer() (r0 unsafe.Pointer, r1 int) { return }

func (d DrawList) GetIndexBuffer() (r0 unsafe.Pointer, r1 int) { return }

func (d DrawList) Commands() (r0 []DrawCmd) { return }

func (d DrawCmd) HasUserCallback() (r0 bool) { return }

func (d DrawCmd) CallUserCallback(list DrawList) {}

func (fa FontGlyphRangesBuilder) BuildRanges(ranges GlyphRange) {}

type BitArrayForNamedKeys struct {
	CData *native_ImBitArrayForNamedKeys
}

func (self *BitArrayForNamedKeys) Handle() (r0 *native_ImBitArrayForNamedKeys, r1 func()) { return }

func (self BitArrayForNamedKeys) C() (r0 native_ImBitArrayForNamedKeys, r1 func()) { return }

func NewEmptyBitArrayForNamedKeys() (r0 *BitArrayForNamedKeys) { return }

func NewBitArrayForNamedKeysFromC[SRC any](cvalue SRC) (r0 *BitArrayForNamedKeys) { return }

type BitArrayPtr struct {
	Data *uint32
}

func (self *BitArrayPtr) Handle() (r0 *native_ImBitArrayPtr, r1 func()) { return }

func (selfStruct *BitArrayPtr) C() (r0 native_ImBitArrayPtr, r1 func()) { return }

func NewBitArrayPtrFromC[SRC any](cvalue SRC) (r0 *BitArrayPtr) { return }

type BitVector struct {
	CData *native_ImBitVector
}

func (self *BitVector) Handle() (r0 *native_ImBitVector, r1 func()) { return }

func (self BitVector) C() (r0 native_ImBitVector, r1 func()) { return }

func NewEmptyBitVector() (r0 *BitVector) { return }

func NewBitVectorFromC[SRC any](cvalue SRC) (r0 *BitVector) { return }

type DrawChannel struct {
	CData *native_ImDrawChannel
}

func (self *DrawChannel) Handle() (r0 *native_ImDrawChannel, r1 func()) { return }

func (self DrawChannel) C() (r0 native_ImDrawChannel, r1 func()) { return }

func NewEmptyDrawChannel() (r0 *DrawChannel) { return }

func NewDrawChannelFromC[SRC any](cvalue SRC) (r0 *DrawChannel) { return }

type DrawCmd struct {
	CData *native_ImDrawCmd
}

func (self *DrawCmd) Handle() (r0 *native_ImDrawCmd, r1 func()) { return }

func (self DrawCmd) C() (r0 native_ImDrawCmd, r1 func()) { return }

func NewEmptyDrawCmd() (r0 *DrawCmd) { return }

func NewDrawCmdFromC[SRC any](cvalue SRC) (r0 *DrawCmd) { return }

type DrawCmdHeader struct {
	CData *native_ImDrawCmdHeader
}

func (self *DrawCmdHeader) Handle() (r0 *native_ImDrawCmdHeader, r1 func()) { return }

func (self DrawCmdHeader) C() (r0 native_ImDrawCmdHeader, r1 func()) { return }

func NewEmptyDrawCmdHeader() (r0 *DrawCmdHeader) { return }

func NewDrawCmdHeaderFromC[SRC any](cvalue SRC) (r0 *DrawCmdHeader) { return }

type DrawData struct {
	CData *native_ImDrawData
}

func (self *DrawData) Handle() (r0 *native_ImDrawData, r1 func()) { return }

func (self DrawData) C() (r0 native_ImDrawData, r1 func()) { return }

func NewEmptyDrawData() (r0 *DrawData) { return }

func NewDrawDataFromC[SRC any](cvalue SRC) (r0 *DrawData) { return }

type DrawDataBuilder struct {
	CData *native_ImDrawDataBuilder
}

func (self *DrawDataBuilder) Handle() (r0 *native_ImDrawDataBuilder, r1 func()) { return }

func (self DrawDataBuilder) C() (r0 native_ImDrawDataBuilder, r1 func()) { return }

func NewEmptyDrawDataBuilder() (r0 *DrawDataBuilder) { return }

func NewDrawDataBuilderFromC[SRC any](cvalue SRC) (r0 *DrawDataBuilder) { return }

type DrawIdx uint16

func (selfSrc *DrawIdx) Handle() (r0 *native_ImDrawIdx, r1 func()) { return }

func (self DrawIdx) C() (r0 native_ImDrawIdx, r1 func()) { return }

func NewDrawIdxFromC[SRC any](cvalue SRC) (r0 *DrawIdx) { return }

type DrawList struct {
	CData *native_ImDrawList
}

func (self *DrawList) Handle() (r0 *native_ImDrawList, r1 func()) { return }

func (self DrawList) C() (r0 native_ImDrawList, r1 func()) { return }

func NewEmptyDrawList() (r0 *DrawList) { return }

func NewDrawListFromC[SRC any](cvalue SRC) (r0 *DrawList) { return }

type DrawListSharedData struct {
	CData *native_ImDrawListSharedData
}

func (self *DrawListSharedData) Handle() (r0 *native_ImDrawListSharedData, r1 func()) { return }

func (self DrawListSharedData) C() (r0 native_ImDrawListSharedData, r1 func()) { return }

func NewEmptyDrawListSharedData() (r0 *DrawListSharedData) { return }

func NewDrawListSharedDataFromC[SRC any](cvalue SRC) (r0 *DrawListSharedData) { return }

type DrawListSplitter struct {
	CData *native_ImDrawListSplitter
}

func (self *DrawListSplitter) Handle() (r0 *native_ImDrawListSplitter, r1 func()) { return }

func (self DrawListSplitter) C() (r0 native_ImDrawListSplitter, r1 func()) { return }

func NewEmptyDrawListSplitter() (r0 *DrawListSplitter) { return }

func NewDrawListSplitterFromC[SRC any](cvalue SRC) (r0 *DrawListSplitter) { return }

type DrawVert struct {
	CData *native_ImDrawVert
}

func (self *DrawVert) Handle() (r0 *native_ImDrawVert, r1 func()) { return }

func (self DrawVert) C() (r0 native_ImDrawVert, r1 func()) { return }

func NewEmptyDrawVert() (r0 *DrawVert) { return }

func NewDrawVertFromC[SRC any](cvalue SRC) (r0 *DrawVert) { return }

type Font struct {
	CData *native_ImFont
}

func (self *Font) Handle() (r0 *native_ImFont, r1 func()) { return }

func (self Font) C() (r0 native_ImFont, r1 func()) { return }

func NewEmptyFont() (r0 *Font) { return }

func NewFontFromC[SRC any](cvalue SRC) (r0 *Font) { return }

type FontAtlas struct {
	CData *native_ImFontAtlas
}

func (self *FontAtlas) Handle() (r0 *native_ImFontAtlas, r1 func()) { return }

func (self FontAtlas) C() (r0 native_ImFontAtlas, r1 func()) { return }

func NewEmptyFontAtlas() (r0 *FontAtlas) { return }

func NewFontAtlasFromC[SRC any](cvalue SRC) (r0 *FontAtlas) { return }

type FontAtlasBuilder struct {
	CData *native_ImFontAtlasBuilder
}

func (self *FontAtlasBuilder) Handle() (r0 *native_ImFontAtlasBuilder, r1 func()) { return }

func (self FontAtlasBuilder) C() (r0 native_ImFontAtlasBuilder, r1 func()) { return }

func NewEmptyFontAtlasBuilder() (r0 *FontAtlasBuilder) { return }

func NewFontAtlasBuilderFromC[SRC any](cvalue SRC) (r0 *FontAtlasBuilder) { return }

type FontAtlasPostProcessData struct {
	CData *native_ImFontAtlasPostProcessData
}

func (self *FontAtlasPostProcessData) Handle() (r0 *native_ImFontAtlasPostProcessData, r1 func()) {
	return
}

func (self FontAtlasPostProcessData) C() (r0 native_ImFontAtlasPostProcessData, r1 func()) { return }

func NewEmptyFontAtlasPostProcessData() (r0 *FontAtlasPostProcessData) { return }

func NewFontAtlasPostProcessDataFromC[SRC any](cvalue SRC) (r0 *FontAtlasPostProcessData) { return }

type FontAtlasRect struct {
	CData *native_ImFontAtlasRect
}

func (self *FontAtlasRect) Handle() (r0 *native_ImFontAtlasRect, r1 func()) { return }

func (self FontAtlasRect) C() (r0 native_ImFontAtlasRect, r1 func()) { return }

func NewEmptyFontAtlasRect() (r0 *FontAtlasRect) { return }

func NewFontAtlasRectFromC[SRC any](cvalue SRC) (r0 *FontAtlasRect) { return }

type FontAtlasRectEntry struct {
	CData *native_ImFontAtlasRectEntry
}

func (self *FontAtlasRectEntry) Handle() (r0 *native_ImFontAtlasRectEntry, r1 func()) { return }

func (self FontAtlasRectEntry) C() (r0 native_ImFontAtlasRectEntry, r1 func()) { return }

func NewEmptyFontAtlasRectEntry() (r0 *FontAtlasRectEntry) { return }

func NewFontAtlasRectEntryFromC[SRC any](cvalue SRC) (r0 *FontAtlasRectEntry) { return }

type FontAtlasRectId int32

func (selfSrc *FontAtlasRectId) Handle() (r0 *native_ImFontAtlasRectId, r1 func()) { return }

func (self FontAtlasRectId) C() (r0 native_ImFontAtlasRectId, r1 func()) { return }

func NewFontAtlasRectIdFromC[SRC any](cvalue SRC) (r0 *FontAtlasRectId) { return }

type FontBaked struct {
	CData *native_ImFontBaked
}

func (self *FontBaked) Handle() (r0 *native_ImFontBaked, r1 func()) { return }

func (self FontBaked) C() (r0 native_ImFontBaked, r1 func()) { return }

func NewEmptyFontBaked() (r0 *FontBaked) { return }

func NewFontBakedFromC[SRC any](cvalue SRC) (r0 *FontBaked) { return }

type FontConfig struct {
	CData *native_ImFontConfig
}

func (self *FontConfig) Handle() (r0 *native_ImFontConfig, r1 func()) { return }

func (self FontConfig) C() (r0 native_ImFontConfig, r1 func()) { return }

func NewEmptyFontConfig() (r0 *FontConfig) { return }

func NewFontConfigFromC[SRC any](cvalue SRC) (r0 *FontConfig) { return }

type FontGlyph struct {
	CData *native_ImFontGlyph
}

func (self *FontGlyph) Handle() (r0 *native_ImFontGlyph, r1 func()) { return }

func (self FontGlyph) C() (r0 native_ImFontGlyph, r1 func()) { return }

func NewEmptyFontGlyph() (r0 *FontGlyph) { return }

func NewFontGlyphFromC[SRC any](cvalue SRC) (r0 *FontGlyph) { return }

type FontGlyphRangesBuilder struct {
	CData *native_ImFontGlyphRangesBuilder
}

func (self *FontGlyphRangesBuilder) Handle() (r0 *native_ImFontGlyphRangesBuilder, r1 func()) { return }

func (self FontGlyphRangesBuilder) C() (r0 native_ImFontGlyphRangesBuilder, r1 func()) { return }

func NewEmptyFontGlyphRangesBuilder() (r0 *FontGlyphRangesBuilder) { return }

func NewFontGlyphRangesBuilderFromC[SRC any](cvalue SRC) (r0 *FontGlyphRangesBuilder) { return }

type FontLoader struct {
	CData *native_ImFontLoader
}

func (self *FontLoader) Handle() (r0 *native_ImFontLoader, r1 func()) { return }

func (self FontLoader) C() (r0 native_ImFontLoader, r1 func()) { return }

func NewEmptyFontLoader() (r0 *FontLoader) { return }

func NewFontLoaderFromC[SRC any](cvalue SRC) (r0 *FontLoader) { return }

type FontStackData struct {
	CData *native_ImFontStackData
}

func (self *FontStackData) Handle() (r0 *native_ImFontStackData, r1 func()) { return }

func (self FontStackData) C() (r0 native_ImFontStackData, r1 func()) { return }

func NewEmptyFontStackData() (r0 *FontStackData) { return }

func NewFontStackDataFromC[SRC any](cvalue SRC) (r0 *FontStackData) { return }

type BoxSelectState struct {
	CData *native_ImGuiBoxSelectState
}

func (self *BoxSelectState) Handle() (r0 *native_ImGuiBoxSelectState, r1 func()) { return }

func (self BoxSelectState) C() (r0 native_ImGuiBoxSelectState, r1 func()) { return }

func NewEmptyBoxSelectState() (r0 *BoxSelectState) { return }

func NewBoxSelectStateFromC[SRC any](cvalue SRC) (r0 *BoxSelectState) { return }

type ColorMod struct {
	CData *native_ImGuiColorMod
}

func (self *ColorMod) Handle() (r0 *native_ImGuiColorMod, r1 func()) { return }

func (self ColorMod) C() (r0 native_ImGuiColorMod, r1 func()) { return }

func NewEmptyColorMod() (r0 *ColorMod) { return }

func NewColorModFromC[SRC any](cvalue SRC) (r0 *ColorMod) { return }

type ComboPreviewData struct {
	CData *native_ImGuiComboPreviewData
}

func (self *ComboPreviewData) Handle() (r0 *native_ImGuiComboPreviewData, r1 func()) { return }

func (self ComboPreviewData) C() (r0 native_ImGuiComboPreviewData, r1 func()) { return }

func NewEmptyComboPreviewData() (r0 *ComboPreviewData) { return }

func NewComboPreviewDataFromC[SRC any](cvalue SRC) (r0 *ComboPreviewData) { return }

type Context struct {
	CData *native_ImGuiContext
}

func (self *Context) Handle() (r0 *native_ImGuiContext, r1 func()) { return }

func (self Context) C() (r0 native_ImGuiContext, r1 func()) { return }

func NewEmptyContext() (r0 *Context) { return }

func NewContextFromC[SRC any](cvalue SRC) (r0 *Context) { return }

type ContextHook struct {
	CData *native_ImGuiContextHook
}

func (self *ContextHook) Handle() (r0 *native_ImGuiContextHook, r1 func()) { return }

func (self ContextHook) C() (r0 native_ImGuiContextHook, r1 func()) { return }

func NewEmptyContextHook() (r0 *ContextHook) { return }

func NewContextHookFromC[SRC any](cvalue SRC) (r0 *ContextHook) { return }

type DataTypeInfo struct {
	CData *native_ImGuiDataTypeInfo
}

func (self *DataTypeInfo) Handle() (r0 *native_ImGuiDataTypeInfo, r1 func()) { return }

func (self DataTypeInfo) C() (r0 native_ImGuiDataTypeInfo, r1 func()) { return }

func NewEmptyDataTypeInfo() (r0 *DataTypeInfo) { return }

func NewDataTypeInfoFromC[SRC any](cvalue SRC) (r0 *DataTypeInfo) { return }

type DataTypeStorage struct {
	CData *native_ImGuiDataTypeStorage
}

func (self *DataTypeStorage) Handle() (r0 *native_ImGuiDataTypeStorage, r1 func()) { return }

func (self DataTypeStorage) C() (r0 native_ImGuiDataTypeStorage, r1 func()) { return }

func NewEmptyDataTypeStorage() (r0 *DataTypeStorage) { return }

func NewDataTypeStorageFromC[SRC any](cvalue SRC) (r0 *DataTypeStorage) { return }

type DeactivatedItemData struct {
	CData *native_ImGuiDeactivatedItemData
}

func (self *DeactivatedItemData) Handle() (r0 *native_ImGuiDeactivatedItemData, r1 func()) { return }

func (self DeactivatedItemData) C() (r0 native_ImGuiDeactivatedItemData, r1 func()) { return }

func NewEmptyDeactivatedItemData() (r0 *DeactivatedItemData) { return }

func NewDeactivatedItemDataFromC[SRC any](cvalue SRC) (r0 *DeactivatedItemData) { return }

type DebugAllocEntry struct {
	CData *native_ImGuiDebugAllocEntry
}

func (self *DebugAllocEntry) Handle() (r0 *native_ImGuiDebugAllocEntry, r1 func()) { return }

func (self DebugAllocEntry) C() (r0 native_ImGuiDebugAllocEntry, r1 func()) { return }

func NewEmptyDebugAllocEntry() (r0 *DebugAllocEntry) { return }

func NewDebugAllocEntryFromC[SRC any](cvalue SRC) (r0 *DebugAllocEntry) { return }

type DebugAllocInfo struct {
	CData *native_ImGuiDebugAllocInfo
}

func (self *DebugAllocInfo) Handle() (r0 *native_ImGuiDebugAllocInfo, r1 func()) { return }

func (self DebugAllocInfo) C() (r0 native_ImGuiDebugAllocInfo, r1 func()) { return }

func NewEmptyDebugAllocInfo() (r0 *DebugAllocInfo) { return }

func NewDebugAllocInfoFromC[SRC any](cvalue SRC) (r0 *DebugAllocInfo) { return }

type DockContext struct {
	CData *native_ImGuiDockContext
}

func (self *DockContext) Handle() (r0 *native_ImGuiDockContext, r1 func()) { return }

func (self DockContext) C() (r0 native_ImGuiDockContext, r1 func()) { return }

func NewEmptyDockContext() (r0 *DockContext) { return }

func NewDockContextFromC[SRC any](cvalue SRC) (r0 *DockContext) { return }

type DockNode struct {
	CData *native_ImGuiDockNode
}

func (self *DockNode) Handle() (r0 *native_ImGuiDockNode, r1 func()) { return }

func (self DockNode) C() (r0 native_ImGuiDockNode, r1 func()) { return }

func NewEmptyDockNode() (r0 *DockNode) { return }

func NewDockNodeFromC[SRC any](cvalue SRC) (r0 *DockNode) { return }

type DockNodeSettings struct {
	CData *native_ImGuiDockNodeSettings
}

func (self *DockNodeSettings) Handle() (r0 *native_ImGuiDockNodeSettings, r1 func()) { return }

func NewDockNodeSettingsFromC[SRC any](cvalue SRC) (r0 *DockNodeSettings) { return }

type DockRequest struct {
	CData *native_ImGuiDockRequest
}

func (self *DockRequest) Handle() (r0 *native_ImGuiDockRequest, r1 func()) { return }

func NewDockRequestFromC[SRC any](cvalue SRC) (r0 *DockRequest) { return }

type ErrorRecoveryState struct {
	CData *native_ImGuiErrorRecoveryState
}

func (self *ErrorRecoveryState) Handle() (r0 *native_ImGuiErrorRecoveryState, r1 func()) { return }

func (self ErrorRecoveryState) C() (r0 native_ImGuiErrorRecoveryState, r1 func()) { return }

func NewEmptyErrorRecoveryState() (r0 *ErrorRecoveryState) { return }

func NewErrorRecoveryStateFromC[SRC any](cvalue SRC) (r0 *ErrorRecoveryState) { return }

type FocusScopeData struct {
	CData *native_ImGuiFocusScopeData
}

func (self *FocusScopeData) Handle() (r0 *native_ImGuiFocusScopeData, r1 func()) { return }

func (self FocusScopeData) C() (r0 native_ImGuiFocusScopeData, r1 func()) { return }

func NewEmptyFocusScopeData() (r0 *FocusScopeData) { return }

func NewFocusScopeDataFromC[SRC any](cvalue SRC) (r0 *FocusScopeData) { return }

type GroupData struct {
	CData *native_ImGuiGroupData
}

func (self *GroupData) Handle() (r0 *native_ImGuiGroupData, r1 func()) { return }

func (self GroupData) C() (r0 native_ImGuiGroupData, r1 func()) { return }

func NewEmptyGroupData() (r0 *GroupData) { return }

func NewGroupDataFromC[SRC any](cvalue SRC) (r0 *GroupData) { return }

type ID uint32

func (selfSrc *ID) Handle() (r0 *native_ImGuiID, r1 func()) { return }

func (self ID) C() (r0 native_ImGuiID, r1 func()) { return }

func NewIDFromC[SRC any](cvalue SRC) (r0 *ID) { return }

type IDStackTool struct {
	CData *native_ImGuiIDStackTool
}

func (self *IDStackTool) Handle() (r0 *native_ImGuiIDStackTool, r1 func()) { return }

func (self IDStackTool) C() (r0 native_ImGuiIDStackTool, r1 func()) { return }

func NewEmptyIDStackTool() (r0 *IDStackTool) { return }

func NewIDStackToolFromC[SRC any](cvalue SRC) (r0 *IDStackTool) { return }

type IO struct {
	CData *native_ImGuiIO
}

func (self *IO) Handle() (r0 *native_ImGuiIO, r1 func()) { return }

func (self IO) C() (r0 native_ImGuiIO, r1 func()) { return }

func NewEmptyIO() (r0 *IO) { return }

func NewIOFromC[SRC any](cvalue SRC) (r0 *IO) { return }

type InputEvent struct {
	CData *native_ImGuiInputEvent
}

func (self *InputEvent) Handle() (r0 *native_ImGuiInputEvent, r1 func()) { return }

func (self InputEvent) C() (r0 native_ImGuiInputEvent, r1 func()) { return }

func NewEmptyInputEvent() (r0 *InputEvent) { return }

func NewInputEventFromC[SRC any](cvalue SRC) (r0 *InputEvent) { return }

type InputEventAppFocused struct {
	CData *native_ImGuiInputEventAppFocused
}

func (self *InputEventAppFocused) Handle() (r0 *native_ImGuiInputEventAppFocused, r1 func()) { return }

func (self InputEventAppFocused) C() (r0 native_ImGuiInputEventAppFocused, r1 func()) { return }

func NewEmptyInputEventAppFocused() (r0 *InputEventAppFocused) { return }

func NewInputEventAppFocusedFromC[SRC any](cvalue SRC) (r0 *InputEventAppFocused) { return }

type InputEventKey struct {
	CData *native_ImGuiInputEventKey
}

func (self *InputEventKey) Handle() (r0 *native_ImGuiInputEventKey, r1 func()) { return }

func (self InputEventKey) C() (r0 native_ImGuiInputEventKey, r1 func()) { return }

func NewEmptyInputEventKey() (r0 *InputEventKey) { return }

func NewInputEventKeyFromC[SRC any](cvalue SRC) (r0 *InputEventKey) { return }

type InputEventMouseButton struct {
	CData *native_ImGuiInputEventMouseButton
}

func (self *InputEventMouseButton) Handle() (r0 *native_ImGuiInputEventMouseButton, r1 func()) {
	return
}

func (self InputEventMouseButton) C() (r0 native_ImGuiInputEventMouseButton, r1 func()) { return }

func NewEmptyInputEventMouseButton() (r0 *InputEventMouseButton) { return }

func NewInputEventMouseButtonFromC[SRC any](cvalue SRC) (r0 *InputEventMouseButton) { return }

type InputEventMousePos struct {
	CData *native_ImGuiInputEventMousePos
}

func (self *InputEventMousePos) Handle() (r0 *native_ImGuiInputEventMousePos, r1 func()) { return }

func (self InputEventMousePos) C() (r0 native_ImGuiInputEventMousePos, r1 func()) { return }

func NewEmptyInputEventMousePos() (r0 *InputEventMousePos) { return }

func NewInputEventMousePosFromC[SRC any](cvalue SRC) (r0 *InputEventMousePos) { return }

type InputEventMouseViewport struct {
	CData *native_ImGuiInputEventMouseViewport
}

func (self *InputEventMouseViewport) Handle() (r0 *native_ImGuiInputEventMouseViewport, r1 func()) {
	return
}

func (self InputEventMouseViewport) C() (r0 native_ImGuiInputEventMouseViewport, r1 func()) { return }

func NewEmptyInputEventMouseViewport() (r0 *InputEventMouseViewport) { return }

func NewInputEventMouseViewportFromC[SRC any](cvalue SRC) (r0 *InputEventMouseViewport) { return }

type InputEventMouseWheel struct {
	CData *native_ImGuiInputEventMouseWheel
}

func (self *InputEventMouseWheel) Handle() (r0 *native_ImGuiInputEventMouseWheel, r1 func()) { return }

func (self InputEventMouseWheel) C() (r0 native_ImGuiInputEventMouseWheel, r1 func()) { return }

func NewEmptyInputEventMouseWheel() (r0 *InputEventMouseWheel) { return }

func NewInputEventMouseWheelFromC[SRC any](cvalue SRC) (r0 *InputEventMouseWheel) { return }

type InputEventText struct {
	CData *native_ImGuiInputEventText
}

func (self *InputEventText) Handle() (r0 *native_ImGuiInputEventText, r1 func()) { return }

func (self InputEventText) C() (r0 native_ImGuiInputEventText, r1 func()) { return }

func NewEmptyInputEventText() (r0 *InputEventText) { return }

func NewInputEventTextFromC[SRC any](cvalue SRC) (r0 *InputEventText) { return }

type InputTextCallbackData struct {
	CData *native_ImGuiInputTextCallbackData
}

func (self *InputTextCallbackData) Handle() (r0 *native_ImGuiInputTextCallbackData, r1 func()) {
	return
}

func (self InputTextCallbackData) C() (r0 native_ImGuiInputTextCallbackData, r1 func()) { return }

func NewEmptyInputTextCallbackData() (r0 *InputTextCallbackData) { return }

func NewInputTextCallbackDataFromC[SRC any](cvalue SRC) (r0 *InputTextCallbackData) { return }

type InputTextDeactivateData struct {
	CData *native_ImGuiInputTextDeactivateData
}

func (self *InputTextDeactivateData) Handle() (r0 *native_ImGuiInputTextDeactivateData, r1 func()) {
	return
}

func NewInputTextDeactivateDataFromC[SRC any](cvalue SRC) (r0 *InputTextDeactivateData) { return }

type InputTextDeactivatedState struct {
	CData *native_ImGuiInputTextDeactivatedState
}

func (self *InputTextDeactivatedState) Handle() (r0 *native_ImGuiInputTextDeactivatedState, r1 func()) {
	return
}

func (self InputTextDeactivatedState) C() (r0 native_ImGuiInputTextDeactivatedState, r1 func()) {
	return
}

func NewEmptyInputTextDeactivatedState() (r0 *InputTextDeactivatedState) { return }

func NewInputTextDeactivatedStateFromC[SRC any](cvalue SRC) (r0 *InputTextDeactivatedState) { return }

type InputTextState struct {
	CData *native_ImGuiInputTextState
}

func (self *InputTextState) Handle() (r0 *native_ImGuiInputTextState, r1 func()) { return }

func (self InputTextState) C() (r0 native_ImGuiInputTextState, r1 func()) { return }

func NewEmptyInputTextState() (r0 *InputTextState) { return }

func NewInputTextStateFromC[SRC any](cvalue SRC) (r0 *InputTextState) { return }

type KeyChord int32

func (selfSrc *KeyChord) Handle() (r0 *native_ImGuiKeyChord, r1 func()) { return }

func (self KeyChord) C() (r0 native_ImGuiKeyChord, r1 func()) { return }

func NewKeyChordFromC[SRC any](cvalue SRC) (r0 *KeyChord) { return }

type KeyData struct {
	CData *native_ImGuiKeyData
}

func (self *KeyData) Handle() (r0 *native_ImGuiKeyData, r1 func()) { return }

func (self KeyData) C() (r0 native_ImGuiKeyData, r1 func()) { return }

func NewEmptyKeyData() (r0 *KeyData) { return }

func NewKeyDataFromC[SRC any](cvalue SRC) (r0 *KeyData) { return }

type KeyOwnerData struct {
	CData *native_ImGuiKeyOwnerData
}

func (self *KeyOwnerData) Handle() (r0 *native_ImGuiKeyOwnerData, r1 func()) { return }

func (self KeyOwnerData) C() (r0 native_ImGuiKeyOwnerData, r1 func()) { return }

func NewEmptyKeyOwnerData() (r0 *KeyOwnerData) { return }

func NewKeyOwnerDataFromC[SRC any](cvalue SRC) (r0 *KeyOwnerData) { return }

type KeyRoutingData struct {
	CData *native_ImGuiKeyRoutingData
}

func (self *KeyRoutingData) Handle() (r0 *native_ImGuiKeyRoutingData, r1 func()) { return }

func (self KeyRoutingData) C() (r0 native_ImGuiKeyRoutingData, r1 func()) { return }

func NewEmptyKeyRoutingData() (r0 *KeyRoutingData) { return }

func NewKeyRoutingDataFromC[SRC any](cvalue SRC) (r0 *KeyRoutingData) { return }

type KeyRoutingIndex int16

func (selfSrc *KeyRoutingIndex) Handle() (r0 *native_ImGuiKeyRoutingIndex, r1 func()) { return }

func (self KeyRoutingIndex) C() (r0 native_ImGuiKeyRoutingIndex, r1 func()) { return }

func NewKeyRoutingIndexFromC[SRC any](cvalue SRC) (r0 *KeyRoutingIndex) { return }

type KeyRoutingTable struct {
	CData *native_ImGuiKeyRoutingTable
}

func (self *KeyRoutingTable) Handle() (r0 *native_ImGuiKeyRoutingTable, r1 func()) { return }

func (self KeyRoutingTable) C() (r0 native_ImGuiKeyRoutingTable, r1 func()) { return }

func NewEmptyKeyRoutingTable() (r0 *KeyRoutingTable) { return }

func NewKeyRoutingTableFromC[SRC any](cvalue SRC) (r0 *KeyRoutingTable) { return }

type LastItemData struct {
	CData *native_ImGuiLastItemData
}

func (self *LastItemData) Handle() (r0 *native_ImGuiLastItemData, r1 func()) { return }

func (self LastItemData) C() (r0 native_ImGuiLastItemData, r1 func()) { return }

func NewEmptyLastItemData() (r0 *LastItemData) { return }

func NewLastItemDataFromC[SRC any](cvalue SRC) (r0 *LastItemData) { return }

type ListClipper struct {
	CData *native_ImGuiListClipper
}

func (self *ListClipper) Handle() (r0 *native_ImGuiListClipper, r1 func()) { return }

func (self ListClipper) C() (r0 native_ImGuiListClipper, r1 func()) { return }

func NewEmptyListClipper() (r0 *ListClipper) { return }

func NewListClipperFromC[SRC any](cvalue SRC) (r0 *ListClipper) { return }

type ListClipperData struct {
	CData *native_ImGuiListClipperData
}

func (self *ListClipperData) Handle() (r0 *native_ImGuiListClipperData, r1 func()) { return }

func (self ListClipperData) C() (r0 native_ImGuiListClipperData, r1 func()) { return }

func NewEmptyListClipperData() (r0 *ListClipperData) { return }

func NewListClipperDataFromC[SRC any](cvalue SRC) (r0 *ListClipperData) { return }

type ListClipperRange struct {
	CData *native_ImGuiListClipperRange
}

func (self *ListClipperRange) Handle() (r0 *native_ImGuiListClipperRange, r1 func()) { return }

func (self ListClipperRange) C() (r0 native_ImGuiListClipperRange, r1 func()) { return }

func NewEmptyListClipperRange() (r0 *ListClipperRange) { return }

func NewListClipperRangeFromC[SRC any](cvalue SRC) (r0 *ListClipperRange) { return }

type LocEntry struct {
	CData *native_ImGuiLocEntry
}

func (self *LocEntry) Handle() (r0 *native_ImGuiLocEntry, r1 func()) { return }

func (self LocEntry) C() (r0 native_ImGuiLocEntry, r1 func()) { return }

func NewEmptyLocEntry() (r0 *LocEntry) { return }

func NewLocEntryFromC[SRC any](cvalue SRC) (r0 *LocEntry) { return }

type MenuColumns struct {
	CData *native_ImGuiMenuColumns
}

func (self *MenuColumns) Handle() (r0 *native_ImGuiMenuColumns, r1 func()) { return }

func (self MenuColumns) C() (r0 native_ImGuiMenuColumns, r1 func()) { return }

func NewEmptyMenuColumns() (r0 *MenuColumns) { return }

func NewMenuColumnsFromC[SRC any](cvalue SRC) (r0 *MenuColumns) { return }

type MetricsConfig struct {
	CData *native_ImGuiMetricsConfig
}

func (self *MetricsConfig) Handle() (r0 *native_ImGuiMetricsConfig, r1 func()) { return }

func (self MetricsConfig) C() (r0 native_ImGuiMetricsConfig, r1 func()) { return }

func NewEmptyMetricsConfig() (r0 *MetricsConfig) { return }

func NewMetricsConfigFromC[SRC any](cvalue SRC) (r0 *MetricsConfig) { return }

type MultiSelectIO struct {
	CData *native_ImGuiMultiSelectIO
}

func (self *MultiSelectIO) Handle() (r0 *native_ImGuiMultiSelectIO, r1 func()) { return }

func (self MultiSelectIO) C() (r0 native_ImGuiMultiSelectIO, r1 func()) { return }

func NewEmptyMultiSelectIO() (r0 *MultiSelectIO) { return }

func NewMultiSelectIOFromC[SRC any](cvalue SRC) (r0 *MultiSelectIO) { return }

type MultiSelectState struct {
	CData *native_ImGuiMultiSelectState
}

func (self *MultiSelectState) Handle() (r0 *native_ImGuiMultiSelectState, r1 func()) { return }

func (self MultiSelectState) C() (r0 native_ImGuiMultiSelectState, r1 func()) { return }

func NewEmptyMultiSelectState() (r0 *MultiSelectState) { return }

func NewMultiSelectStateFromC[SRC any](cvalue SRC) (r0 *MultiSelectState) { return }

type MultiSelectTempData struct {
	CData *native_ImGuiMultiSelectTempData
}

func (self *MultiSelectTempData) Handle() (r0 *native_ImGuiMultiSelectTempData, r1 func()) { return }

func (self MultiSelectTempData) C() (r0 native_ImGuiMultiSelectTempData, r1 func()) { return }

func NewEmptyMultiSelectTempData() (r0 *MultiSelectTempData) { return }

func NewMultiSelectTempDataFromC[SRC any](cvalue SRC) (r0 *MultiSelectTempData) { return }

type NavItemData struct {
	CData *native_ImGuiNavItemData
}

func (self *NavItemData) Handle() (r0 *native_ImGuiNavItemData, r1 func()) { return }

func (self NavItemData) C() (r0 native_ImGuiNavItemData, r1 func()) { return }

func NewEmptyNavItemData() (r0 *NavItemData) { return }

func NewNavItemDataFromC[SRC any](cvalue SRC) (r0 *NavItemData) { return }

type NextItemData struct {
	CData *native_ImGuiNextItemData
}

func (self *NextItemData) Handle() (r0 *native_ImGuiNextItemData, r1 func()) { return }

func (self NextItemData) C() (r0 native_ImGuiNextItemData, r1 func()) { return }

func NewEmptyNextItemData() (r0 *NextItemData) { return }

func NewNextItemDataFromC[SRC any](cvalue SRC) (r0 *NextItemData) { return }

type NextWindowData struct {
	CData *native_ImGuiNextWindowData
}

func (self *NextWindowData) Handle() (r0 *native_ImGuiNextWindowData, r1 func()) { return }

func (self NextWindowData) C() (r0 native_ImGuiNextWindowData, r1 func()) { return }

func NewEmptyNextWindowData() (r0 *NextWindowData) { return }

func NewNextWindowDataFromC[SRC any](cvalue SRC) (r0 *NextWindowData) { return }

type OldColumnData struct {
	CData *native_ImGuiOldColumnData
}

func (self *OldColumnData) Handle() (r0 *native_ImGuiOldColumnData, r1 func()) { return }

func (self OldColumnData) C() (r0 native_ImGuiOldColumnData, r1 func()) { return }

func NewEmptyOldColumnData() (r0 *OldColumnData) { return }

func NewOldColumnDataFromC[SRC any](cvalue SRC) (r0 *OldColumnData) { return }

type OldColumns struct {
	CData *native_ImGuiOldColumns
}

func (self *OldColumns) Handle() (r0 *native_ImGuiOldColumns, r1 func()) { return }

func (self OldColumns) C() (r0 native_ImGuiOldColumns, r1 func()) { return }

func NewEmptyOldColumns() (r0 *OldColumns) { return }

func NewOldColumnsFromC[SRC any](cvalue SRC) (r0 *OldColumns) { return }

type OnceUponAFrame struct {
	CData *native_ImGuiOnceUponAFrame
}

func (self *OnceUponAFrame) Handle() (r0 *native_ImGuiOnceUponAFrame, r1 func()) { return }

func (self OnceUponAFrame) C() (r0 native_ImGuiOnceUponAFrame, r1 func()) { return }

func NewEmptyOnceUponAFrame() (r0 *OnceUponAFrame) { return }

func NewOnceUponAFrameFromC[SRC any](cvalue SRC) (r0 *OnceUponAFrame) { return }

type Payload struct {
	CData *native_ImGuiPayload
}

func (self *Payload) Handle() (r0 *native_ImGuiPayload, r1 func()) { return }

func (self Payload) C() (r0 native_ImGuiPayload, r1 func()) { return }

func NewEmptyPayload() (r0 *Payload) { return }

func NewPayloadFromC[SRC any](cvalue SRC) (r0 *Payload) { return }

type PlatformIO struct {
	CData *native_ImGuiPlatformIO
}

func (self *PlatformIO) Handle() (r0 *native_ImGuiPlatformIO, r1 func()) { return }

func (self PlatformIO) C() (r0 native_ImGuiPlatformIO, r1 func()) { return }

func NewEmptyPlatformIO() (r0 *PlatformIO) { return }

func NewPlatformIOFromC[SRC any](cvalue SRC) (r0 *PlatformIO) { return }

type PlatformImeData struct {
	CData *native_ImGuiPlatformImeData
}

func (self *PlatformImeData) Handle() (r0 *native_ImGuiPlatformImeData, r1 func()) { return }

func (self PlatformImeData) C() (r0 native_ImGuiPlatformImeData, r1 func()) { return }

func NewEmptyPlatformImeData() (r0 *PlatformImeData) { return }

func NewPlatformImeDataFromC[SRC any](cvalue SRC) (r0 *PlatformImeData) { return }

type PlatformMonitor struct {
	CData *native_ImGuiPlatformMonitor
}

func (self *PlatformMonitor) Handle() (r0 *native_ImGuiPlatformMonitor, r1 func()) { return }

func (self PlatformMonitor) C() (r0 native_ImGuiPlatformMonitor, r1 func()) { return }

func NewEmptyPlatformMonitor() (r0 *PlatformMonitor) { return }

func NewPlatformMonitorFromC[SRC any](cvalue SRC) (r0 *PlatformMonitor) { return }

type PopupData struct {
	CData *native_ImGuiPopupData
}

func (self *PopupData) Handle() (r0 *native_ImGuiPopupData, r1 func()) { return }

func (self PopupData) C() (r0 native_ImGuiPopupData, r1 func()) { return }

func NewEmptyPopupData() (r0 *PopupData) { return }

func NewPopupDataFromC[SRC any](cvalue SRC) (r0 *PopupData) { return }

type PtrOrIndex struct {
	CData *native_ImGuiPtrOrIndex
}

func (self *PtrOrIndex) Handle() (r0 *native_ImGuiPtrOrIndex, r1 func()) { return }

func (self PtrOrIndex) C() (r0 native_ImGuiPtrOrIndex, r1 func()) { return }

func NewEmptyPtrOrIndex() (r0 *PtrOrIndex) { return }

func NewPtrOrIndexFromC[SRC any](cvalue SRC) (r0 *PtrOrIndex) { return }

type SelectionBasicStorage struct {
	CData *native_ImGuiSelectionBasicStorage
}

func (self *SelectionBasicStorage) Handle() (r0 *native_ImGuiSelectionBasicStorage, r1 func()) {
	return
}

func (self SelectionBasicStorage) C() (r0 native_ImGuiSelectionBasicStorage, r1 func()) { return }

func NewEmptySelectionBasicStorage() (r0 *SelectionBasicStorage) { return }

func NewSelectionBasicStorageFromC[SRC any](cvalue SRC) (r0 *SelectionBasicStorage) { return }

type SelectionExternalStorage struct {
	CData *native_ImGuiSelectionExternalStorage
}

func (self *SelectionExternalStorage) Handle() (r0 *native_ImGuiSelectionExternalStorage, r1 func()) {
	return
}

func (self SelectionExternalStorage) C() (r0 native_ImGuiSelectionExternalStorage, r1 func()) { return }

func NewEmptySelectionExternalStorage() (r0 *SelectionExternalStorage) { return }

func NewSelectionExternalStorageFromC[SRC any](cvalue SRC) (r0 *SelectionExternalStorage) { return }

type SelectionRequest struct {
	CData *native_ImGuiSelectionRequest
}

func (self *SelectionRequest) Handle() (r0 *native_ImGuiSelectionRequest, r1 func()) { return }

func (self SelectionRequest) C() (r0 native_ImGuiSelectionRequest, r1 func()) { return }

func NewEmptySelectionRequest() (r0 *SelectionRequest) { return }

func NewSelectionRequestFromC[SRC any](cvalue SRC) (r0 *SelectionRequest) { return }

type SelectionUserData int64

func (selfSrc *SelectionUserData) Handle() (r0 *native_ImGuiSelectionUserData, r1 func()) { return }

func (self SelectionUserData) C() (r0 native_ImGuiSelectionUserData, r1 func()) { return }

func NewSelectionUserDataFromC[SRC any](cvalue SRC) (r0 *SelectionUserData) { return }

type SettingsHandler struct {
	CData *native_ImGuiSettingsHandler
}

func (self *SettingsHandler) Handle() (r0 *native_ImGuiSettingsHandler, r1 func()) { return }

func (self SettingsHandler) C() (r0 native_ImGuiSettingsHandler, r1 func()) { return }

func NewEmptySettingsHandler() (r0 *SettingsHandler) { return }

func NewSettingsHandlerFromC[SRC any](cvalue SRC) (r0 *SettingsHandler) { return }

type ShrinkWidthItem struct {
	CData *native_ImGuiShrinkWidthItem
}

func (self *ShrinkWidthItem) Handle() (r0 *native_ImGuiShrinkWidthItem, r1 func()) { return }

func (self ShrinkWidthItem) C() (r0 native_ImGuiShrinkWidthItem, r1 func()) { return }

func NewEmptyShrinkWidthItem() (r0 *ShrinkWidthItem) { return }

func NewShrinkWidthItemFromC[SRC any](cvalue SRC) (r0 *ShrinkWidthItem) { return }

type SizeCallbackData struct {
	CData *native_ImGuiSizeCallbackData
}

func (self *SizeCallbackData) Handle() (r0 *native_ImGuiSizeCallbackData, r1 func()) { return }

func (self SizeCallbackData) C() (r0 native_ImGuiSizeCallbackData, r1 func()) { return }

func NewEmptySizeCallbackData() (r0 *SizeCallbackData) { return }

func NewSizeCallbackDataFromC[SRC any](cvalue SRC) (r0 *SizeCallbackData) { return }

type StackLevelInfo struct {
	CData *native_ImGuiStackLevelInfo
}

func (self *StackLevelInfo) Handle() (r0 *native_ImGuiStackLevelInfo, r1 func()) { return }

func (self StackLevelInfo) C() (r0 native_ImGuiStackLevelInfo, r1 func()) { return }

func NewEmptyStackLevelInfo() (r0 *StackLevelInfo) { return }

func NewStackLevelInfoFromC[SRC any](cvalue SRC) (r0 *StackLevelInfo) { return }

type Storage struct {
	CData *native_ImGuiStorage
}

func (self *Storage) Handle() (r0 *native_ImGuiStorage, r1 func()) { return }

func (self Storage) C() (r0 native_ImGuiStorage, r1 func()) { return }

func NewEmptyStorage() (r0 *Storage) { return }

func NewStorageFromC[SRC any](cvalue SRC) (r0 *Storage) { return }

type StoragePair struct {
	CData *native_ImGuiStoragePair
}

func (self *StoragePair) Handle() (r0 *native_ImGuiStoragePair, r1 func()) { return }

func (self StoragePair) C() (r0 native_ImGuiStoragePair, r1 func()) { return }

func NewEmptyStoragePair() (r0 *StoragePair) { return }

func NewStoragePairFromC[SRC any](cvalue SRC) (r0 *StoragePair) { return }

type Style struct {
	CData *native_ImGuiStyle
}

func (self *Style) Handle() (r0 *native_ImGuiStyle, r1 func()) { return }

func (self Style) C() (r0 native_ImGuiStyle, r1 func()) { return }

func NewEmptyStyle() (r0 *Style) { return }

func NewStyleFromC[SRC any](cvalue SRC) (r0 *Style) { return }

type StyleMod struct {
	CData *native_ImGuiStyleMod
}

func (self *StyleMod) Handle() (r0 *native_ImGuiStyleMod, r1 func()) { return }

func (self StyleMod) C() (r0 native_ImGuiStyleMod, r1 func()) { return }

func NewEmptyStyleMod() (r0 *StyleMod) { return }

func NewStyleModFromC[SRC any](cvalue SRC) (r0 *StyleMod) { return }

type StyleVarInfo struct {
	CData *native_ImGuiStyleVarInfo
}

func (self *StyleVarInfo) Handle() (r0 *native_ImGuiStyleVarInfo, r1 func()) { return }

func (self StyleVarInfo) C() (r0 native_ImGuiStyleVarInfo, r1 func()) { return }

func NewEmptyStyleVarInfo() (r0 *StyleVarInfo) { return }

func NewStyleVarInfoFromC[SRC any](cvalue SRC) (r0 *StyleVarInfo) { return }

type TabBar struct {
	CData *native_ImGuiTabBar
}

func (self *TabBar) Handle() (r0 *native_ImGuiTabBar, r1 func()) { return }

func (self TabBar) C() (r0 native_ImGuiTabBar, r1 func()) { return }

func NewEmptyTabBar() (r0 *TabBar) { return }

func NewTabBarFromC[SRC any](cvalue SRC) (r0 *TabBar) { return }

type TabItem struct {
	CData *native_ImGuiTabItem
}

func (self *TabItem) Handle() (r0 *native_ImGuiTabItem, r1 func()) { return }

func (self TabItem) C() (r0 native_ImGuiTabItem, r1 func()) { return }

func NewEmptyTabItem() (r0 *TabItem) { return }

func NewTabItemFromC[SRC any](cvalue SRC) (r0 *TabItem) { return }

type Table struct {
	CData *native_ImGuiTable
}

func (self *Table) Handle() (r0 *native_ImGuiTable, r1 func()) { return }

func (self Table) C() (r0 native_ImGuiTable, r1 func()) { return }

func NewEmptyTable() (r0 *Table) { return }

func NewTableFromC[SRC any](cvalue SRC) (r0 *Table) { return }

type TableCellData struct {
	CData *native_ImGuiTableCellData
}

func (self *TableCellData) Handle() (r0 *native_ImGuiTableCellData, r1 func()) { return }

func (self TableCellData) C() (r0 native_ImGuiTableCellData, r1 func()) { return }

func NewEmptyTableCellData() (r0 *TableCellData) { return }

func NewTableCellDataFromC[SRC any](cvalue SRC) (r0 *TableCellData) { return }

type TableColumn struct {
	CData *native_ImGuiTableColumn
}

func (self *TableColumn) Handle() (r0 *native_ImGuiTableColumn, r1 func()) { return }

func (self TableColumn) C() (r0 native_ImGuiTableColumn, r1 func()) { return }

func NewEmptyTableColumn() (r0 *TableColumn) { return }

func NewTableColumnFromC[SRC any](cvalue SRC) (r0 *TableColumn) { return }

type TableColumnIdx int16

func (selfSrc *TableColumnIdx) Handle() (r0 *native_ImGuiTableColumnIdx, r1 func()) { return }

func (self TableColumnIdx) C() (r0 native_ImGuiTableColumnIdx, r1 func()) { return }

func NewTableColumnIdxFromC[SRC any](cvalue SRC) (r0 *TableColumnIdx) { return }

type TableColumnSettings struct {
	CData *native_ImGuiTableColumnSettings
}

func (self *TableColumnSettings) Handle() (r0 *native_ImGuiTableColumnSettings, r1 func()) { return }

func (self TableColumnSettings) C() (r0 native_ImGuiTableColumnSettings, r1 func()) { return }

func NewEmptyTableColumnSettings() (r0 *TableColumnSettings) { return }

func NewTableColumnSettingsFromC[SRC any](cvalue SRC) (r0 *TableColumnSettings) { return }

type TableColumnSortSpecs struct {
	CData *native_ImGuiTableColumnSortSpecs
}

func (self *TableColumnSortSpecs) Handle() (r0 *native_ImGuiTableColumnSortSpecs, r1 func()) { return }

func (self TableColumnSortSpecs) C() (r0 native_ImGuiTableColumnSortSpecs, r1 func()) { return }

func NewEmptyTableColumnSortSpecs() (r0 *TableColumnSortSpecs) { return }

func NewTableColumnSortSpecsFromC[SRC any](cvalue SRC) (r0 *TableColumnSortSpecs) { return }

type TableColumnsSettings struct {
	CData *native_ImGuiTableColumnsSettings
}

func (self *TableColumnsSettings) Handle() (r0 *native_ImGuiTableColumnsSettings, r1 func()) { return }

func NewTableColumnsSettingsFromC[SRC any](cvalue SRC) (r0 *TableColumnsSettings) { return }

type TableDrawChannelIdx uint16

func (selfSrc *TableDrawChannelIdx) Handle() (r0 *native_ImGuiTableDrawChannelIdx, r1 func()) { return }

func (self TableDrawChannelIdx) C() (r0 native_ImGuiTableDrawChannelIdx, r1 func()) { return }

func NewTableDrawChannelIdxFromC[SRC any](cvalue SRC) (r0 *TableDrawChannelIdx) { return }

type TableHeaderData struct {
	CData *native_ImGuiTableHeaderData
}

func (self *TableHeaderData) Handle() (r0 *native_ImGuiTableHeaderData, r1 func()) { return }

func (self TableHeaderData) C() (r0 native_ImGuiTableHeaderData, r1 func()) { return }

func NewEmptyTableHeaderData() (r0 *TableHeaderData) { return }

func NewTableHeaderDataFromC[SRC any](cvalue SRC) (r0 *TableHeaderData) { return }

type TableInstanceData struct {
	CData *native_ImGuiTableInstanceData
}

func (self *TableInstanceData) Handle() (r0 *native_ImGuiTableInstanceData, r1 func()) { return }

func (self TableInstanceData) C() (r0 native_ImGuiTableInstanceData, r1 func()) { return }

func NewEmptyTableInstanceData() (r0 *TableInstanceData) { return }

func NewTableInstanceDataFromC[SRC any](cvalue SRC) (r0 *TableInstanceData) { return }

type TableSettings struct {
	CData *native_ImGuiTableSettings
}

func (self *TableSettings) Handle() (r0 *native_ImGuiTableSettings, r1 func()) { return }

func (self TableSettings) C() (r0 native_ImGuiTableSettings, r1 func()) { return }

func NewEmptyTableSettings() (r0 *TableSettings) { return }

func NewTableSettingsFromC[SRC any](cvalue SRC) (r0 *TableSettings) { return }

type TableSortSpecs struct {
	CData *native_ImGuiTableSortSpecs
}

func (self *TableSortSpecs) Handle() (r0 *native_ImGuiTableSortSpecs, r1 func()) { return }

func (self TableSortSpecs) C() (r0 native_ImGuiTableSortSpecs, r1 func()) { return }

func NewEmptyTableSortSpecs() (r0 *TableSortSpecs) { return }

func NewTableSortSpecsFromC[SRC any](cvalue SRC) (r0 *TableSortSpecs) { return }

type TableTempData struct {
	CData *native_ImGuiTableTempData
}

func (self *TableTempData) Handle() (r0 *native_ImGuiTableTempData, r1 func()) { return }

func (self TableTempData) C() (r0 native_ImGuiTableTempData, r1 func()) { return }

func NewEmptyTableTempData() (r0 *TableTempData) { return }

func NewTableTempDataFromC[SRC any](cvalue SRC) (r0 *TableTempData) { return }

type TextBuffer struct {
	CData *native_ImGuiTextBuffer
}

func (self *TextBuffer) Handle() (r0 *native_ImGuiTextBuffer, r1 func()) { return }

func (self TextBuffer) C() (r0 native_ImGuiTextBuffer, r1 func()) { return }

func NewEmptyTextBuffer() (r0 *TextBuffer) { return }

func NewTextBufferFromC[SRC any](cvalue SRC) (r0 *TextBuffer) { return }

type TextFilter struct {
	CData *native_ImGuiTextFilter
}

func (self *TextFilter) Handle() (r0 *native_ImGuiTextFilter, r1 func()) { return }

func (self TextFilter) C() (r0 native_ImGuiTextFilter, r1 func()) { return }

func NewEmptyTextFilter() (r0 *TextFilter) { return }

func NewTextFilterFromC[SRC any](cvalue SRC) (r0 *TextFilter) { return }

type TextIndex struct {
	CData *native_ImGuiTextIndex
}

func (self *TextIndex) Handle() (r0 *native_ImGuiTextIndex, r1 func()) { return }

func (self TextIndex) C() (r0 native_ImGuiTextIndex, r1 func()) { return }

func NewEmptyTextIndex() (r0 *TextIndex) { return }

func NewTextIndexFromC[SRC any](cvalue SRC) (r0 *TextIndex) { return }

type TextRange struct {
	CData *native_ImGuiTextRange
}

func (self *TextRange) Handle() (r0 *native_ImGuiTextRange, r1 func()) { return }

func (self TextRange) C() (r0 native_ImGuiTextRange, r1 func()) { return }

func NewEmptyTextRange() (r0 *TextRange) { return }

func NewTextRangeFromC[SRC any](cvalue SRC) (r0 *TextRange) { return }

type TreeNodeStackData struct {
	CData *native_ImGuiTreeNodeStackData
}

func (self *TreeNodeStackData) Handle() (r0 *native_ImGuiTreeNodeStackData, r1 func()) { return }

func (self TreeNodeStackData) C() (r0 native_ImGuiTreeNodeStackData, r1 func()) { return }

func NewEmptyTreeNodeStackData() (r0 *TreeNodeStackData) { return }

func NewTreeNodeStackDataFromC[SRC any](cvalue SRC) (r0 *TreeNodeStackData) { return }

type TypingSelectRequest struct {
	CData *native_ImGuiTypingSelectRequest
}

func (self *TypingSelectRequest) Handle() (r0 *native_ImGuiTypingSelectRequest, r1 func()) { return }

func (self TypingSelectRequest) C() (r0 native_ImGuiTypingSelectRequest, r1 func()) { return }

func NewEmptyTypingSelectRequest() (r0 *TypingSelectRequest) { return }

func NewTypingSelectRequestFromC[SRC any](cvalue SRC) (r0 *TypingSelectRequest) { return }

type TypingSelectState struct {
	CData *native_ImGuiTypingSelectState
}

func (self *TypingSelectState) Handle() (r0 *native_ImGuiTypingSelectState, r1 func()) { return }

func (self TypingSelectState) C() (r0 native_ImGuiTypingSelectState, r1 func()) { return }

func NewEmptyTypingSelectState() (r0 *TypingSelectState) { return }

func NewTypingSelectStateFromC[SRC any](cvalue SRC) (r0 *TypingSelectState) { return }

type Viewport struct {
	CData *native_ImGuiViewport
}

func (self *Viewport) Handle() (r0 *native_ImGuiViewport, r1 func()) { return }

func (self Viewport) C() (r0 native_ImGuiViewport, r1 func()) { return }

func NewEmptyViewport() (r0 *Viewport) { return }

func NewViewportFromC[SRC any](cvalue SRC) (r0 *Viewport) { return }

type ViewportP struct {
	CData *native_ImGuiViewportP
}

func (self *ViewportP) Handle() (r0 *native_ImGuiViewportP, r1 func()) { return }

func (self ViewportP) C() (r0 native_ImGuiViewportP, r1 func()) { return }

func NewEmptyViewportP() (r0 *ViewportP) { return }

func NewViewportPFromC[SRC any](cvalue SRC) (r0 *ViewportP) { return }

type Window struct {
	CData *native_ImGuiWindow
}

func (self *Window) Handle() (r0 *native_ImGuiWindow, r1 func()) { return }

func (self Window) C() (r0 native_ImGuiWindow, r1 func()) { return }

func NewEmptyWindow() (r0 *Window) { return }

func NewWindowFromC[SRC any](cvalue SRC) (r0 *Window) { return }

type WindowClass struct {
	CData *native_ImGuiWindowClass
}

func (self *WindowClass) Handle() (r0 *native_ImGuiWindowClass, r1 func()) { return }

func (self WindowClass) C() (r0 native_ImGuiWindowClass, r1 func()) { return }

func NewEmptyWindowClass() (r0 *WindowClass) { return }

func NewWindowClassFromC[SRC any](cvalue SRC) (r0 *WindowClass) { return }

type WindowDockStyle struct {
	CData *native_ImGuiWindowDockStyle
}

func (self *WindowDockStyle) Handle() (r0 *native_ImGuiWindowDockStyle, r1 func()) { return }

func (self WindowDockStyle) C() (r0 native_ImGuiWindowDockStyle, r1 func()) { return }

func NewEmptyWindowDockStyle() (r0 *WindowDockStyle) { return }

func NewWindowDockStyleFromC[SRC any](cvalue SRC) (r0 *WindowDockStyle) { return }

type WindowSettings struct {
	CData *native_ImGuiWindowSettings
}

func (self *WindowSettings) Handle() (r0 *native_ImGuiWindowSettings, r1 func()) { return }

func (self WindowSettings) C() (r0 native_ImGuiWindowSettings, r1 func()) { return }

func NewEmptyWindowSettings() (r0 *WindowSettings) { return }

func NewWindowSettingsFromC[SRC any](cvalue SRC) (r0 *WindowSettings) { return }

type WindowStackData struct {
	CData *native_ImGuiWindowStackData
}

func (self *WindowStackData) Handle() (r0 *native_ImGuiWindowStackData, r1 func()) { return }

func (self WindowStackData) C() (r0 native_ImGuiWindowStackData, r1 func()) { return }

func NewEmptyWindowStackData() (r0 *WindowStackData) { return }

func NewWindowStackDataFromC[SRC any](cvalue SRC) (r0 *WindowStackData) { return }

type WindowTempData struct {
	CData *native_ImGuiWindowTempData
}

func (self *WindowTempData) Handle() (r0 *native_ImGuiWindowTempData, r1 func()) { return }

func (self WindowTempData) C() (r0 native_ImGuiWindowTempData, r1 func()) { return }

func NewEmptyWindowTempData() (r0 *WindowTempData) { return }

func NewWindowTempDataFromC[SRC any](cvalue SRC) (r0 *WindowTempData) { return }

type PoolIdx int32

func (selfSrc *PoolIdx) Handle() (r0 *native_ImPoolIdx, r1 func()) { return }

func (self PoolIdx) C() (r0 native_ImPoolIdx, r1 func()) { return }

func NewPoolIdxFromC[SRC any](cvalue SRC) (r0 *PoolIdx) { return }

type TextureData struct {
	CData *native_ImTextureData
}

func (self *TextureData) Handle() (r0 *native_ImTextureData, r1 func()) { return }

func (self TextureData) C() (r0 native_ImTextureData, r1 func()) { return }

func NewEmptyTextureData() (r0 *TextureData) { return }

func NewTextureDataFromC[SRC any](cvalue SRC) (r0 *TextureData) { return }

type TextureID uint64

func (selfSrc *TextureID) Handle() (r0 *native_ImTextureID, r1 func()) { return }

func (self TextureID) C() (r0 native_ImTextureID, r1 func()) { return }

func NewTextureIDFromC[SRC any](cvalue SRC) (r0 *TextureID) { return }

type TextureRect struct {
	CData *native_ImTextureRect
}

func (self *TextureRect) Handle() (r0 *native_ImTextureRect, r1 func()) { return }

func (self TextureRect) C() (r0 native_ImTextureRect, r1 func()) { return }

func NewEmptyTextureRect() (r0 *TextureRect) { return }

func NewTextureRectFromC[SRC any](cvalue SRC) (r0 *TextureRect) { return }

type TextureRef struct {
	CData *native_ImTextureRef
}

func (self *TextureRef) Handle() (r0 *native_ImTextureRef, r1 func()) { return }

func (self TextureRef) C() (r0 native_ImTextureRef, r1 func()) { return }

func NewEmptyTextureRef() (r0 *TextureRef) { return }

func NewTextureRefFromC[SRC any](cvalue SRC) (r0 *TextureRef) { return }

type Vec1 struct {
	CData *native_ImVec1
}

func (self *Vec1) Handle() (r0 *native_ImVec1, r1 func()) { return }

func (self Vec1) C() (r0 native_ImVec1, r1 func()) { return }

func NewEmptyVec1() (r0 *Vec1) { return }

func NewVec1FromC[SRC any](cvalue SRC) (r0 *Vec1) { return }

type Vec2i struct {
	CData *native_ImVec2i
}

func (self *Vec2i) Handle() (r0 *native_ImVec2i, r1 func()) { return }

func (self Vec2i) C() (r0 native_ImVec2i, r1 func()) { return }

func NewEmptyVec2i() (r0 *Vec2i) { return }

func NewVec2iFromC[SRC any](cvalue SRC) (r0 *Vec2i) { return }

type Wchar16 uint16

func (selfSrc *Wchar16) Handle() (r0 *native_ImWchar16, r1 func()) { return }

func (self Wchar16) C() (r0 native_ImWchar16, r1 func()) { return }

func NewWchar16FromC[SRC any](cvalue SRC) (r0 *Wchar16) { return }

type Wchar32 uint32

func (selfSrc *Wchar32) Handle() (r0 *native_ImWchar32, r1 func()) { return }

func (self Wchar32) C() (r0 native_ImWchar32, r1 func()) { return }

func NewWchar32FromC[SRC any](cvalue SRC) (r0 *Wchar32) { return }

type STBTexteditState struct {
	CData *native_STB_TexteditState
}

func (self *STBTexteditState) Handle() (r0 *native_STB_TexteditState, r1 func()) { return }

func NewSTBTexteditStateFromC[SRC any](cvalue SRC) (r0 *STBTexteditState) { return }

type stbrpcontextopaque struct {
	CData *native_stbrp_context_opaque
}

func (self *stbrpcontextopaque) Handle() (r0 *native_stbrp_context_opaque, r1 func()) { return }

func (self stbrpcontextopaque) C() (r0 native_stbrp_context_opaque, r1 func()) { return }

func NewEmptystbrpcontextopaque() (r0 *stbrpcontextopaque) { return }

func NewstbrpcontextopaqueFromC[SRC any](cvalue SRC) (r0 *stbrpcontextopaque) { return }

type stbrpnode struct {
	CData *native_stbrp_node
}

func (self *stbrpnode) Handle() (r0 *native_stbrp_node, r1 func()) { return }

func NewstbrpnodeFromC[SRC any](cvalue SRC) (r0 *stbrpnode) { return }

func VertexBufferLayout() (r0 int, r1 int, r2 int, r3 int) { return }

func IndexBufferLayout() (r0 int) { return }

type GlyphRange uintptr

func NewGlyphRange() (r0 GlyphRange) { return }

func (gr GlyphRange) Handle() (r0 *native_ImVector_ImWchar) { return }

func (gr GlyphRange) Destroy() {}

func (gr GlyphRange) Data() (r0 *Wchar) { return }

func (fa FontAtlas) FontCount() (r0 int) { return }

func (v Vec2) Add(another Vec2) (r0 Vec2) { return }

func (v Vec2) Sub(another Vec2) (r0 Vec2) { return }

func (v Vec2) Mul(k float32) (r0 Vec2) { return }

func (v Vec2) Div(k float32) (r0 Vec2) { return }

func (v Vec4) Add(p Vec2) (r0 Vec4) { return }

func (v Vec4) Sub(p Vec2) (r0 Vec4) { return }
