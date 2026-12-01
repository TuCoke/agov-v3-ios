package imgui

type BitArrayForNamedKeys struct {
	CData *imguiNative_ImBitArrayForNamedKeys
}

func (self *BitArrayForNamedKeys) Handle() (result *imguiNative_ImBitArrayForNamedKeys, fin func()) {
	return
}

func (self BitArrayForNamedKeys) C() (imguiNative_ImBitArrayForNamedKeys, func()) {
	var r0 imguiNative_ImBitArrayForNamedKeys
	var r1 func()
	return r0, r1
}

func NewEmptyBitArrayForNamedKeys() *BitArrayForNamedKeys { var r0 *BitArrayForNamedKeys; return r0 }

func NewBitArrayForNamedKeysFromC[SRC any](cvalue SRC) *BitArrayForNamedKeys {
	var r0 *BitArrayForNamedKeys
	return r0
}

type BitArrayPtr struct {
	Data *uint32
}

func (self *BitArrayPtr) Handle() (*imguiNative_ImBitArrayPtr, func()) {
	var r0 *imguiNative_ImBitArrayPtr
	var r1 func()
	return r0, r1
}

func (selfStruct *BitArrayPtr) C() (result imguiNative_ImBitArrayPtr, fin func()) { return }

func NewBitArrayPtrFromC[SRC any](cvalue SRC) *BitArrayPtr { var r0 *BitArrayPtr; return r0 }

type BitVector struct {
	CData *imguiNative_ImBitVector
}

func (self *BitVector) Handle() (result *imguiNative_ImBitVector, fin func()) { return }

func (self BitVector) C() (imguiNative_ImBitVector, func()) {
	var r0 imguiNative_ImBitVector
	var r1 func()
	return r0, r1
}

func NewEmptyBitVector() *BitVector { var r0 *BitVector; return r0 }

func NewBitVectorFromC[SRC any](cvalue SRC) *BitVector { var r0 *BitVector; return r0 }

type DrawChannel struct {
	CData *imguiNative_ImDrawChannel
}

func (self *DrawChannel) Handle() (result *imguiNative_ImDrawChannel, fin func()) { return }

func (self DrawChannel) C() (imguiNative_ImDrawChannel, func()) {
	var r0 imguiNative_ImDrawChannel
	var r1 func()
	return r0, r1
}

func NewEmptyDrawChannel() *DrawChannel { var r0 *DrawChannel; return r0 }

func NewDrawChannelFromC[SRC any](cvalue SRC) *DrawChannel { var r0 *DrawChannel; return r0 }

type DrawCmd struct {
	CData *imguiNative_ImDrawCmd
}

func (self *DrawCmd) Handle() (result *imguiNative_ImDrawCmd, fin func()) { return }

func (self DrawCmd) C() (imguiNative_ImDrawCmd, func()) {
	var r0 imguiNative_ImDrawCmd
	var r1 func()
	return r0, r1
}

func NewEmptyDrawCmd() *DrawCmd { var r0 *DrawCmd; return r0 }

func NewDrawCmdFromC[SRC any](cvalue SRC) *DrawCmd { var r0 *DrawCmd; return r0 }

type DrawCmdHeader struct {
	CData *imguiNative_ImDrawCmdHeader
}

func (self *DrawCmdHeader) Handle() (result *imguiNative_ImDrawCmdHeader, fin func()) { return }

func (self DrawCmdHeader) C() (imguiNative_ImDrawCmdHeader, func()) {
	var r0 imguiNative_ImDrawCmdHeader
	var r1 func()
	return r0, r1
}

func NewEmptyDrawCmdHeader() *DrawCmdHeader { var r0 *DrawCmdHeader; return r0 }

func NewDrawCmdHeaderFromC[SRC any](cvalue SRC) *DrawCmdHeader { var r0 *DrawCmdHeader; return r0 }

type DrawData struct {
	CData *imguiNative_ImDrawData
}

func (self *DrawData) Handle() (result *imguiNative_ImDrawData, fin func()) { return }

func (self DrawData) C() (imguiNative_ImDrawData, func()) {
	var r0 imguiNative_ImDrawData
	var r1 func()
	return r0, r1
}

func NewEmptyDrawData() *DrawData { var r0 *DrawData; return r0 }

func NewDrawDataFromC[SRC any](cvalue SRC) *DrawData { var r0 *DrawData; return r0 }

type DrawDataBuilder struct {
	CData *imguiNative_ImDrawDataBuilder
}

func (self *DrawDataBuilder) Handle() (result *imguiNative_ImDrawDataBuilder, fin func()) { return }

func (self DrawDataBuilder) C() (imguiNative_ImDrawDataBuilder, func()) {
	var r0 imguiNative_ImDrawDataBuilder
	var r1 func()
	return r0, r1
}

func NewEmptyDrawDataBuilder() *DrawDataBuilder { var r0 *DrawDataBuilder; return r0 }

func NewDrawDataBuilderFromC[SRC any](cvalue SRC) *DrawDataBuilder {
	var r0 *DrawDataBuilder
	return r0
}

type DrawIdx uint16

func (selfSrc *DrawIdx) Handle() (result *imguiNative_ImDrawIdx, fin func()) { return }

func (self DrawIdx) C() (imguiNative_ImDrawIdx, func()) {
	var r0 imguiNative_ImDrawIdx
	var r1 func()
	return r0, r1
}

func NewDrawIdxFromC[SRC any](cvalue SRC) *DrawIdx { var r0 *DrawIdx; return r0 }

type DrawList struct {
	CData *imguiNative_ImDrawList
}

func (self *DrawList) Handle() (result *imguiNative_ImDrawList, fin func()) { return }

func (self DrawList) C() (imguiNative_ImDrawList, func()) {
	var r0 imguiNative_ImDrawList
	var r1 func()
	return r0, r1
}

func NewEmptyDrawList() *DrawList { var r0 *DrawList; return r0 }

func NewDrawListFromC[SRC any](cvalue SRC) *DrawList { var r0 *DrawList; return r0 }

type DrawListSharedData struct {
	CData *imguiNative_ImDrawListSharedData
}

func (self *DrawListSharedData) Handle() (result *imguiNative_ImDrawListSharedData, fin func()) {
	return
}

func (self DrawListSharedData) C() (imguiNative_ImDrawListSharedData, func()) {
	var r0 imguiNative_ImDrawListSharedData
	var r1 func()
	return r0, r1
}

func NewEmptyDrawListSharedData() *DrawListSharedData { var r0 *DrawListSharedData; return r0 }

func NewDrawListSharedDataFromC[SRC any](cvalue SRC) *DrawListSharedData {
	var r0 *DrawListSharedData
	return r0
}

type DrawListSplitter struct {
	CData *imguiNative_ImDrawListSplitter
}

func (self *DrawListSplitter) Handle() (result *imguiNative_ImDrawListSplitter, fin func()) { return }

func (self DrawListSplitter) C() (imguiNative_ImDrawListSplitter, func()) {
	var r0 imguiNative_ImDrawListSplitter
	var r1 func()
	return r0, r1
}

func NewEmptyDrawListSplitter() *DrawListSplitter { var r0 *DrawListSplitter; return r0 }

func NewDrawListSplitterFromC[SRC any](cvalue SRC) *DrawListSplitter {
	var r0 *DrawListSplitter
	return r0
}

type DrawVert struct {
	CData *imguiNative_ImDrawVert
}

func (self *DrawVert) Handle() (result *imguiNative_ImDrawVert, fin func()) { return }

func (self DrawVert) C() (imguiNative_ImDrawVert, func()) {
	var r0 imguiNative_ImDrawVert
	var r1 func()
	return r0, r1
}

func NewEmptyDrawVert() *DrawVert { var r0 *DrawVert; return r0 }

func NewDrawVertFromC[SRC any](cvalue SRC) *DrawVert { var r0 *DrawVert; return r0 }

type Font struct {
	CData *imguiNative_ImFont
}

func (self *Font) Handle() (result *imguiNative_ImFont, fin func()) { return }

func (self Font) C() (imguiNative_ImFont, func()) {
	var r0 imguiNative_ImFont
	var r1 func()
	return r0, r1
}

func NewEmptyFont() *Font { var r0 *Font; return r0 }

func NewFontFromC[SRC any](cvalue SRC) *Font { var r0 *Font; return r0 }

type FontAtlas struct {
	CData *imguiNative_ImFontAtlas
}

func (self *FontAtlas) Handle() (result *imguiNative_ImFontAtlas, fin func()) { return }

func (self FontAtlas) C() (imguiNative_ImFontAtlas, func()) {
	var r0 imguiNative_ImFontAtlas
	var r1 func()
	return r0, r1
}

func NewEmptyFontAtlas() *FontAtlas { var r0 *FontAtlas; return r0 }

func NewFontAtlasFromC[SRC any](cvalue SRC) *FontAtlas { var r0 *FontAtlas; return r0 }

type FontAtlasBuilder struct {
	CData *imguiNative_ImFontAtlasBuilder
}

func (self *FontAtlasBuilder) Handle() (result *imguiNative_ImFontAtlasBuilder, fin func()) { return }

func (self FontAtlasBuilder) C() (imguiNative_ImFontAtlasBuilder, func()) {
	var r0 imguiNative_ImFontAtlasBuilder
	var r1 func()
	return r0, r1
}

func NewEmptyFontAtlasBuilder() *FontAtlasBuilder { var r0 *FontAtlasBuilder; return r0 }

func NewFontAtlasBuilderFromC[SRC any](cvalue SRC) *FontAtlasBuilder {
	var r0 *FontAtlasBuilder
	return r0
}

type FontAtlasPostProcessData struct {
	CData *imguiNative_ImFontAtlasPostProcessData
}

func (self *FontAtlasPostProcessData) Handle() (result *imguiNative_ImFontAtlasPostProcessData, fin func()) {
	return
}

func (self FontAtlasPostProcessData) C() (imguiNative_ImFontAtlasPostProcessData, func()) {
	var r0 imguiNative_ImFontAtlasPostProcessData
	var r1 func()
	return r0, r1
}

func NewEmptyFontAtlasPostProcessData() *FontAtlasPostProcessData {
	var r0 *FontAtlasPostProcessData
	return r0
}

func NewFontAtlasPostProcessDataFromC[SRC any](cvalue SRC) *FontAtlasPostProcessData {
	var r0 *FontAtlasPostProcessData
	return r0
}

type FontAtlasRect struct {
	CData *imguiNative_ImFontAtlasRect
}

func (self *FontAtlasRect) Handle() (result *imguiNative_ImFontAtlasRect, fin func()) { return }

func (self FontAtlasRect) C() (imguiNative_ImFontAtlasRect, func()) {
	var r0 imguiNative_ImFontAtlasRect
	var r1 func()
	return r0, r1
}

func NewEmptyFontAtlasRect() *FontAtlasRect { var r0 *FontAtlasRect; return r0 }

func NewFontAtlasRectFromC[SRC any](cvalue SRC) *FontAtlasRect { var r0 *FontAtlasRect; return r0 }

type FontAtlasRectEntry struct {
	CData *imguiNative_ImFontAtlasRectEntry
}

func (self *FontAtlasRectEntry) Handle() (result *imguiNative_ImFontAtlasRectEntry, fin func()) {
	return
}

func (self FontAtlasRectEntry) C() (imguiNative_ImFontAtlasRectEntry, func()) {
	var r0 imguiNative_ImFontAtlasRectEntry
	var r1 func()
	return r0, r1
}

func NewEmptyFontAtlasRectEntry() *FontAtlasRectEntry { var r0 *FontAtlasRectEntry; return r0 }

func NewFontAtlasRectEntryFromC[SRC any](cvalue SRC) *FontAtlasRectEntry {
	var r0 *FontAtlasRectEntry
	return r0
}

type FontAtlasRectId int32

func (selfSrc *FontAtlasRectId) Handle() (result *imguiNative_ImFontAtlasRectId, fin func()) { return }

func (self FontAtlasRectId) C() (imguiNative_ImFontAtlasRectId, func()) {
	var r0 imguiNative_ImFontAtlasRectId
	var r1 func()
	return r0, r1
}

func NewFontAtlasRectIdFromC[SRC any](cvalue SRC) *FontAtlasRectId {
	var r0 *FontAtlasRectId
	return r0
}

type FontBaked struct {
	CData *imguiNative_ImFontBaked
}

func (self *FontBaked) Handle() (result *imguiNative_ImFontBaked, fin func()) { return }

func (self FontBaked) C() (imguiNative_ImFontBaked, func()) {
	var r0 imguiNative_ImFontBaked
	var r1 func()
	return r0, r1
}

func NewEmptyFontBaked() *FontBaked { var r0 *FontBaked; return r0 }

func NewFontBakedFromC[SRC any](cvalue SRC) *FontBaked { var r0 *FontBaked; return r0 }

type FontConfig struct {
	CData *imguiNative_ImFontConfig
}

func (self *FontConfig) Handle() (result *imguiNative_ImFontConfig, fin func()) { return }

func (self FontConfig) C() (imguiNative_ImFontConfig, func()) {
	var r0 imguiNative_ImFontConfig
	var r1 func()
	return r0, r1
}

func NewEmptyFontConfig() *FontConfig { var r0 *FontConfig; return r0 }

func NewFontConfigFromC[SRC any](cvalue SRC) *FontConfig { var r0 *FontConfig; return r0 }

type FontGlyph struct {
	CData *imguiNative_ImFontGlyph
}

func (self *FontGlyph) Handle() (result *imguiNative_ImFontGlyph, fin func()) { return }

func (self FontGlyph) C() (imguiNative_ImFontGlyph, func()) {
	var r0 imguiNative_ImFontGlyph
	var r1 func()
	return r0, r1
}

func NewEmptyFontGlyph() *FontGlyph { var r0 *FontGlyph; return r0 }

func NewFontGlyphFromC[SRC any](cvalue SRC) *FontGlyph { var r0 *FontGlyph; return r0 }

type FontGlyphRangesBuilder struct {
	CData *imguiNative_ImFontGlyphRangesBuilder
}

func (self *FontGlyphRangesBuilder) Handle() (result *imguiNative_ImFontGlyphRangesBuilder, fin func()) {
	return
}

func (self FontGlyphRangesBuilder) C() (imguiNative_ImFontGlyphRangesBuilder, func()) {
	var r0 imguiNative_ImFontGlyphRangesBuilder
	var r1 func()
	return r0, r1
}

func NewEmptyFontGlyphRangesBuilder() *FontGlyphRangesBuilder {
	var r0 *FontGlyphRangesBuilder
	return r0
}

func NewFontGlyphRangesBuilderFromC[SRC any](cvalue SRC) *FontGlyphRangesBuilder {
	var r0 *FontGlyphRangesBuilder
	return r0
}

type FontLoader struct {
	CData *imguiNative_ImFontLoader
}

func (self *FontLoader) Handle() (result *imguiNative_ImFontLoader, fin func()) { return }

func (self FontLoader) C() (imguiNative_ImFontLoader, func()) {
	var r0 imguiNative_ImFontLoader
	var r1 func()
	return r0, r1
}

func NewEmptyFontLoader() *FontLoader { var r0 *FontLoader; return r0 }

func NewFontLoaderFromC[SRC any](cvalue SRC) *FontLoader { var r0 *FontLoader; return r0 }

type FontStackData struct {
	CData *imguiNative_ImFontStackData
}

func (self *FontStackData) Handle() (result *imguiNative_ImFontStackData, fin func()) { return }

func (self FontStackData) C() (imguiNative_ImFontStackData, func()) {
	var r0 imguiNative_ImFontStackData
	var r1 func()
	return r0, r1
}

func NewEmptyFontStackData() *FontStackData { var r0 *FontStackData; return r0 }

func NewFontStackDataFromC[SRC any](cvalue SRC) *FontStackData { var r0 *FontStackData; return r0 }

type BoxSelectState struct {
	CData *imguiNative_ImGuiBoxSelectState
}

func (self *BoxSelectState) Handle() (result *imguiNative_ImGuiBoxSelectState, fin func()) { return }

func (self BoxSelectState) C() (imguiNative_ImGuiBoxSelectState, func()) {
	var r0 imguiNative_ImGuiBoxSelectState
	var r1 func()
	return r0, r1
}

func NewEmptyBoxSelectState() *BoxSelectState { var r0 *BoxSelectState; return r0 }

func NewBoxSelectStateFromC[SRC any](cvalue SRC) *BoxSelectState { var r0 *BoxSelectState; return r0 }

type ColorMod struct {
	CData *imguiNative_ImGuiColorMod
}

func (self *ColorMod) Handle() (result *imguiNative_ImGuiColorMod, fin func()) { return }

func (self ColorMod) C() (imguiNative_ImGuiColorMod, func()) {
	var r0 imguiNative_ImGuiColorMod
	var r1 func()
	return r0, r1
}

func NewEmptyColorMod() *ColorMod { var r0 *ColorMod; return r0 }

func NewColorModFromC[SRC any](cvalue SRC) *ColorMod { var r0 *ColorMod; return r0 }

type ComboPreviewData struct {
	CData *imguiNative_ImGuiComboPreviewData
}

func (self *ComboPreviewData) Handle() (result *imguiNative_ImGuiComboPreviewData, fin func()) {
	return
}

func (self ComboPreviewData) C() (imguiNative_ImGuiComboPreviewData, func()) {
	var r0 imguiNative_ImGuiComboPreviewData
	var r1 func()
	return r0, r1
}

func NewEmptyComboPreviewData() *ComboPreviewData { var r0 *ComboPreviewData; return r0 }

func NewComboPreviewDataFromC[SRC any](cvalue SRC) *ComboPreviewData {
	var r0 *ComboPreviewData
	return r0
}

type Context struct {
	CData *imguiNative_ImGuiContext
}

func (self *Context) Handle() (result *imguiNative_ImGuiContext, fin func()) { return }

func (self Context) C() (imguiNative_ImGuiContext, func()) {
	var r0 imguiNative_ImGuiContext
	var r1 func()
	return r0, r1
}

func NewEmptyContext() *Context { var r0 *Context; return r0 }

func NewContextFromC[SRC any](cvalue SRC) *Context { var r0 *Context; return r0 }

type ContextHook struct {
	CData *imguiNative_ImGuiContextHook
}

func (self *ContextHook) Handle() (result *imguiNative_ImGuiContextHook, fin func()) { return }

func (self ContextHook) C() (imguiNative_ImGuiContextHook, func()) {
	var r0 imguiNative_ImGuiContextHook
	var r1 func()
	return r0, r1
}

func NewEmptyContextHook() *ContextHook { var r0 *ContextHook; return r0 }

func NewContextHookFromC[SRC any](cvalue SRC) *ContextHook { var r0 *ContextHook; return r0 }

type DataTypeInfo struct {
	CData *imguiNative_ImGuiDataTypeInfo
}

func (self *DataTypeInfo) Handle() (result *imguiNative_ImGuiDataTypeInfo, fin func()) { return }

func (self DataTypeInfo) C() (imguiNative_ImGuiDataTypeInfo, func()) {
	var r0 imguiNative_ImGuiDataTypeInfo
	var r1 func()
	return r0, r1
}

func NewEmptyDataTypeInfo() *DataTypeInfo { var r0 *DataTypeInfo; return r0 }

func NewDataTypeInfoFromC[SRC any](cvalue SRC) *DataTypeInfo { var r0 *DataTypeInfo; return r0 }

type DataTypeStorage struct {
	CData *imguiNative_ImGuiDataTypeStorage
}

func (self *DataTypeStorage) Handle() (result *imguiNative_ImGuiDataTypeStorage, fin func()) { return }

func (self DataTypeStorage) C() (imguiNative_ImGuiDataTypeStorage, func()) {
	var r0 imguiNative_ImGuiDataTypeStorage
	var r1 func()
	return r0, r1
}

func NewEmptyDataTypeStorage() *DataTypeStorage { var r0 *DataTypeStorage; return r0 }

func NewDataTypeStorageFromC[SRC any](cvalue SRC) *DataTypeStorage {
	var r0 *DataTypeStorage
	return r0
}

type DeactivatedItemData struct {
	CData *imguiNative_ImGuiDeactivatedItemData
}

func (self *DeactivatedItemData) Handle() (result *imguiNative_ImGuiDeactivatedItemData, fin func()) {
	return
}

func (self DeactivatedItemData) C() (imguiNative_ImGuiDeactivatedItemData, func()) {
	var r0 imguiNative_ImGuiDeactivatedItemData
	var r1 func()
	return r0, r1
}

func NewEmptyDeactivatedItemData() *DeactivatedItemData { var r0 *DeactivatedItemData; return r0 }

func NewDeactivatedItemDataFromC[SRC any](cvalue SRC) *DeactivatedItemData {
	var r0 *DeactivatedItemData
	return r0
}

type DebugAllocEntry struct {
	CData *imguiNative_ImGuiDebugAllocEntry
}

func (self *DebugAllocEntry) Handle() (result *imguiNative_ImGuiDebugAllocEntry, fin func()) { return }

func (self DebugAllocEntry) C() (imguiNative_ImGuiDebugAllocEntry, func()) {
	var r0 imguiNative_ImGuiDebugAllocEntry
	var r1 func()
	return r0, r1
}

func NewEmptyDebugAllocEntry() *DebugAllocEntry { var r0 *DebugAllocEntry; return r0 }

func NewDebugAllocEntryFromC[SRC any](cvalue SRC) *DebugAllocEntry {
	var r0 *DebugAllocEntry
	return r0
}

type DebugAllocInfo struct {
	CData *imguiNative_ImGuiDebugAllocInfo
}

func (self *DebugAllocInfo) Handle() (result *imguiNative_ImGuiDebugAllocInfo, fin func()) { return }

func (self DebugAllocInfo) C() (imguiNative_ImGuiDebugAllocInfo, func()) {
	var r0 imguiNative_ImGuiDebugAllocInfo
	var r1 func()
	return r0, r1
}

func NewEmptyDebugAllocInfo() *DebugAllocInfo { var r0 *DebugAllocInfo; return r0 }

func NewDebugAllocInfoFromC[SRC any](cvalue SRC) *DebugAllocInfo { var r0 *DebugAllocInfo; return r0 }

type DockContext struct {
	CData *imguiNative_ImGuiDockContext
}

func (self *DockContext) Handle() (result *imguiNative_ImGuiDockContext, fin func()) { return }

func (self DockContext) C() (imguiNative_ImGuiDockContext, func()) {
	var r0 imguiNative_ImGuiDockContext
	var r1 func()
	return r0, r1
}

func NewEmptyDockContext() *DockContext { var r0 *DockContext; return r0 }

func NewDockContextFromC[SRC any](cvalue SRC) *DockContext { var r0 *DockContext; return r0 }

type DockNode struct {
	CData *imguiNative_ImGuiDockNode
}

func (self *DockNode) Handle() (result *imguiNative_ImGuiDockNode, fin func()) { return }

func (self DockNode) C() (imguiNative_ImGuiDockNode, func()) {
	var r0 imguiNative_ImGuiDockNode
	var r1 func()
	return r0, r1
}

func NewEmptyDockNode() *DockNode { var r0 *DockNode; return r0 }

func NewDockNodeFromC[SRC any](cvalue SRC) *DockNode { var r0 *DockNode; return r0 }

type DockNodeSettings struct {
	CData *imguiNative_ImGuiDockNodeSettings
}

func (self *DockNodeSettings) Handle() (result *imguiNative_ImGuiDockNodeSettings, fin func()) {
	return
}

func NewDockNodeSettingsFromC[SRC any](cvalue SRC) *DockNodeSettings {
	var r0 *DockNodeSettings
	return r0
}

type DockRequest struct {
	CData *imguiNative_ImGuiDockRequest
}

func (self *DockRequest) Handle() (result *imguiNative_ImGuiDockRequest, fin func()) { return }

func NewDockRequestFromC[SRC any](cvalue SRC) *DockRequest { var r0 *DockRequest; return r0 }

type ErrorRecoveryState struct {
	CData *imguiNative_ImGuiErrorRecoveryState
}

func (self *ErrorRecoveryState) Handle() (result *imguiNative_ImGuiErrorRecoveryState, fin func()) {
	return
}

func (self ErrorRecoveryState) C() (imguiNative_ImGuiErrorRecoveryState, func()) {
	var r0 imguiNative_ImGuiErrorRecoveryState
	var r1 func()
	return r0, r1
}

func NewEmptyErrorRecoveryState() *ErrorRecoveryState { var r0 *ErrorRecoveryState; return r0 }

func NewErrorRecoveryStateFromC[SRC any](cvalue SRC) *ErrorRecoveryState {
	var r0 *ErrorRecoveryState
	return r0
}

type FocusScopeData struct {
	CData *imguiNative_ImGuiFocusScopeData
}

func (self *FocusScopeData) Handle() (result *imguiNative_ImGuiFocusScopeData, fin func()) { return }

func (self FocusScopeData) C() (imguiNative_ImGuiFocusScopeData, func()) {
	var r0 imguiNative_ImGuiFocusScopeData
	var r1 func()
	return r0, r1
}

func NewEmptyFocusScopeData() *FocusScopeData { var r0 *FocusScopeData; return r0 }

func NewFocusScopeDataFromC[SRC any](cvalue SRC) *FocusScopeData { var r0 *FocusScopeData; return r0 }

type GroupData struct {
	CData *imguiNative_ImGuiGroupData
}

func (self *GroupData) Handle() (result *imguiNative_ImGuiGroupData, fin func()) { return }

func (self GroupData) C() (imguiNative_ImGuiGroupData, func()) {
	var r0 imguiNative_ImGuiGroupData
	var r1 func()
	return r0, r1
}

func NewEmptyGroupData() *GroupData { var r0 *GroupData; return r0 }

func NewGroupDataFromC[SRC any](cvalue SRC) *GroupData { var r0 *GroupData; return r0 }

type ID uint32

func (selfSrc *ID) Handle() (result *imguiNative_ImGuiID, fin func()) { return }

func (self ID) C() (imguiNative_ImGuiID, func()) {
	var r0 imguiNative_ImGuiID
	var r1 func()
	return r0, r1
}

func NewIDFromC[SRC any](cvalue SRC) *ID { var r0 *ID; return r0 }

type IDStackTool struct {
	CData *imguiNative_ImGuiIDStackTool
}

func (self *IDStackTool) Handle() (result *imguiNative_ImGuiIDStackTool, fin func()) { return }

func (self IDStackTool) C() (imguiNative_ImGuiIDStackTool, func()) {
	var r0 imguiNative_ImGuiIDStackTool
	var r1 func()
	return r0, r1
}

func NewEmptyIDStackTool() *IDStackTool { var r0 *IDStackTool; return r0 }

func NewIDStackToolFromC[SRC any](cvalue SRC) *IDStackTool { var r0 *IDStackTool; return r0 }

type IO struct {
	CData *imguiNative_ImGuiIO
}

func (self *IO) Handle() (result *imguiNative_ImGuiIO, fin func()) { return }

func (self IO) C() (imguiNative_ImGuiIO, func()) {
	var r0 imguiNative_ImGuiIO
	var r1 func()
	return r0, r1
}

func NewEmptyIO() *IO { var r0 *IO; return r0 }

func NewIOFromC[SRC any](cvalue SRC) *IO { var r0 *IO; return r0 }

type InputEvent struct {
	CData *imguiNative_ImGuiInputEvent
}

func (self *InputEvent) Handle() (result *imguiNative_ImGuiInputEvent, fin func()) { return }

func (self InputEvent) C() (imguiNative_ImGuiInputEvent, func()) {
	var r0 imguiNative_ImGuiInputEvent
	var r1 func()
	return r0, r1
}

func NewEmptyInputEvent() *InputEvent { var r0 *InputEvent; return r0 }

func NewInputEventFromC[SRC any](cvalue SRC) *InputEvent { var r0 *InputEvent; return r0 }

type InputEventAppFocused struct {
	CData *imguiNative_ImGuiInputEventAppFocused
}

func (self *InputEventAppFocused) Handle() (result *imguiNative_ImGuiInputEventAppFocused, fin func()) {
	return
}

func (self InputEventAppFocused) C() (imguiNative_ImGuiInputEventAppFocused, func()) {
	var r0 imguiNative_ImGuiInputEventAppFocused
	var r1 func()
	return r0, r1
}

func NewEmptyInputEventAppFocused() *InputEventAppFocused { var r0 *InputEventAppFocused; return r0 }

func NewInputEventAppFocusedFromC[SRC any](cvalue SRC) *InputEventAppFocused {
	var r0 *InputEventAppFocused
	return r0
}

type InputEventKey struct {
	CData *imguiNative_ImGuiInputEventKey
}

func (self *InputEventKey) Handle() (result *imguiNative_ImGuiInputEventKey, fin func()) { return }

func (self InputEventKey) C() (imguiNative_ImGuiInputEventKey, func()) {
	var r0 imguiNative_ImGuiInputEventKey
	var r1 func()
	return r0, r1
}

func NewEmptyInputEventKey() *InputEventKey { var r0 *InputEventKey; return r0 }

func NewInputEventKeyFromC[SRC any](cvalue SRC) *InputEventKey { var r0 *InputEventKey; return r0 }

type InputEventMouseButton struct {
	CData *imguiNative_ImGuiInputEventMouseButton
}

func (self *InputEventMouseButton) Handle() (result *imguiNative_ImGuiInputEventMouseButton, fin func()) {
	return
}

func (self InputEventMouseButton) C() (imguiNative_ImGuiInputEventMouseButton, func()) {
	var r0 imguiNative_ImGuiInputEventMouseButton
	var r1 func()
	return r0, r1
}

func NewEmptyInputEventMouseButton() *InputEventMouseButton { var r0 *InputEventMouseButton; return r0 }

func NewInputEventMouseButtonFromC[SRC any](cvalue SRC) *InputEventMouseButton {
	var r0 *InputEventMouseButton
	return r0
}

type InputEventMousePos struct {
	CData *imguiNative_ImGuiInputEventMousePos
}

func (self *InputEventMousePos) Handle() (result *imguiNative_ImGuiInputEventMousePos, fin func()) {
	return
}

func (self InputEventMousePos) C() (imguiNative_ImGuiInputEventMousePos, func()) {
	var r0 imguiNative_ImGuiInputEventMousePos
	var r1 func()
	return r0, r1
}

func NewEmptyInputEventMousePos() *InputEventMousePos { var r0 *InputEventMousePos; return r0 }

func NewInputEventMousePosFromC[SRC any](cvalue SRC) *InputEventMousePos {
	var r0 *InputEventMousePos
	return r0
}

type InputEventMouseViewport struct {
	CData *imguiNative_ImGuiInputEventMouseViewport
}

func (self *InputEventMouseViewport) Handle() (result *imguiNative_ImGuiInputEventMouseViewport, fin func()) {
	return
}

func (self InputEventMouseViewport) C() (imguiNative_ImGuiInputEventMouseViewport, func()) {
	var r0 imguiNative_ImGuiInputEventMouseViewport
	var r1 func()
	return r0, r1
}

func NewEmptyInputEventMouseViewport() *InputEventMouseViewport {
	var r0 *InputEventMouseViewport
	return r0
}

func NewInputEventMouseViewportFromC[SRC any](cvalue SRC) *InputEventMouseViewport {
	var r0 *InputEventMouseViewport
	return r0
}

type InputEventMouseWheel struct {
	CData *imguiNative_ImGuiInputEventMouseWheel
}

func (self *InputEventMouseWheel) Handle() (result *imguiNative_ImGuiInputEventMouseWheel, fin func()) {
	return
}

func (self InputEventMouseWheel) C() (imguiNative_ImGuiInputEventMouseWheel, func()) {
	var r0 imguiNative_ImGuiInputEventMouseWheel
	var r1 func()
	return r0, r1
}

func NewEmptyInputEventMouseWheel() *InputEventMouseWheel { var r0 *InputEventMouseWheel; return r0 }

func NewInputEventMouseWheelFromC[SRC any](cvalue SRC) *InputEventMouseWheel {
	var r0 *InputEventMouseWheel
	return r0
}

type InputEventText struct {
	CData *imguiNative_ImGuiInputEventText
}

func (self *InputEventText) Handle() (result *imguiNative_ImGuiInputEventText, fin func()) { return }

func (self InputEventText) C() (imguiNative_ImGuiInputEventText, func()) {
	var r0 imguiNative_ImGuiInputEventText
	var r1 func()
	return r0, r1
}

func NewEmptyInputEventText() *InputEventText { var r0 *InputEventText; return r0 }

func NewInputEventTextFromC[SRC any](cvalue SRC) *InputEventText { var r0 *InputEventText; return r0 }

type InputTextCallbackData struct {
	CData *imguiNative_ImGuiInputTextCallbackData
}

func (self *InputTextCallbackData) Handle() (result *imguiNative_ImGuiInputTextCallbackData, fin func()) {
	return
}

func (self InputTextCallbackData) C() (imguiNative_ImGuiInputTextCallbackData, func()) {
	var r0 imguiNative_ImGuiInputTextCallbackData
	var r1 func()
	return r0, r1
}

func NewEmptyInputTextCallbackData() *InputTextCallbackData { var r0 *InputTextCallbackData; return r0 }

func NewInputTextCallbackDataFromC[SRC any](cvalue SRC) *InputTextCallbackData {
	var r0 *InputTextCallbackData
	return r0
}

type InputTextDeactivateData struct {
	CData *imguiNative_ImGuiInputTextDeactivateData
}

func (self *InputTextDeactivateData) Handle() (result *imguiNative_ImGuiInputTextDeactivateData, fin func()) {
	return
}

func NewInputTextDeactivateDataFromC[SRC any](cvalue SRC) *InputTextDeactivateData {
	var r0 *InputTextDeactivateData
	return r0
}

type InputTextDeactivatedState struct {
	CData *imguiNative_ImGuiInputTextDeactivatedState
}

func (self *InputTextDeactivatedState) Handle() (result *imguiNative_ImGuiInputTextDeactivatedState, fin func()) {
	return
}

func (self InputTextDeactivatedState) C() (imguiNative_ImGuiInputTextDeactivatedState, func()) {
	var r0 imguiNative_ImGuiInputTextDeactivatedState
	var r1 func()
	return r0, r1
}

func NewEmptyInputTextDeactivatedState() *InputTextDeactivatedState {
	var r0 *InputTextDeactivatedState
	return r0
}

func NewInputTextDeactivatedStateFromC[SRC any](cvalue SRC) *InputTextDeactivatedState {
	var r0 *InputTextDeactivatedState
	return r0
}

type InputTextState struct {
	CData *imguiNative_ImGuiInputTextState
}

func (self *InputTextState) Handle() (result *imguiNative_ImGuiInputTextState, fin func()) { return }

func (self InputTextState) C() (imguiNative_ImGuiInputTextState, func()) {
	var r0 imguiNative_ImGuiInputTextState
	var r1 func()
	return r0, r1
}

func NewEmptyInputTextState() *InputTextState { var r0 *InputTextState; return r0 }

func NewInputTextStateFromC[SRC any](cvalue SRC) *InputTextState { var r0 *InputTextState; return r0 }

type KeyChord int32

func (selfSrc *KeyChord) Handle() (result *imguiNative_ImGuiKeyChord, fin func()) { return }

func (self KeyChord) C() (imguiNative_ImGuiKeyChord, func()) {
	var r0 imguiNative_ImGuiKeyChord
	var r1 func()
	return r0, r1
}

func NewKeyChordFromC[SRC any](cvalue SRC) *KeyChord { var r0 *KeyChord; return r0 }

type KeyData struct {
	CData *imguiNative_ImGuiKeyData
}

func (self *KeyData) Handle() (result *imguiNative_ImGuiKeyData, fin func()) { return }

func (self KeyData) C() (imguiNative_ImGuiKeyData, func()) {
	var r0 imguiNative_ImGuiKeyData
	var r1 func()
	return r0, r1
}

func NewEmptyKeyData() *KeyData { var r0 *KeyData; return r0 }

func NewKeyDataFromC[SRC any](cvalue SRC) *KeyData { var r0 *KeyData; return r0 }

type KeyOwnerData struct {
	CData *imguiNative_ImGuiKeyOwnerData
}

func (self *KeyOwnerData) Handle() (result *imguiNative_ImGuiKeyOwnerData, fin func()) { return }

func (self KeyOwnerData) C() (imguiNative_ImGuiKeyOwnerData, func()) {
	var r0 imguiNative_ImGuiKeyOwnerData
	var r1 func()
	return r0, r1
}

func NewEmptyKeyOwnerData() *KeyOwnerData { var r0 *KeyOwnerData; return r0 }

func NewKeyOwnerDataFromC[SRC any](cvalue SRC) *KeyOwnerData { var r0 *KeyOwnerData; return r0 }

type KeyRoutingData struct {
	CData *imguiNative_ImGuiKeyRoutingData
}

func (self *KeyRoutingData) Handle() (result *imguiNative_ImGuiKeyRoutingData, fin func()) { return }

func (self KeyRoutingData) C() (imguiNative_ImGuiKeyRoutingData, func()) {
	var r0 imguiNative_ImGuiKeyRoutingData
	var r1 func()
	return r0, r1
}

func NewEmptyKeyRoutingData() *KeyRoutingData { var r0 *KeyRoutingData; return r0 }

func NewKeyRoutingDataFromC[SRC any](cvalue SRC) *KeyRoutingData { var r0 *KeyRoutingData; return r0 }

type KeyRoutingIndex int16

func (selfSrc *KeyRoutingIndex) Handle() (result *imguiNative_ImGuiKeyRoutingIndex, fin func()) {
	return
}

func (self KeyRoutingIndex) C() (imguiNative_ImGuiKeyRoutingIndex, func()) {
	var r0 imguiNative_ImGuiKeyRoutingIndex
	var r1 func()
	return r0, r1
}

func NewKeyRoutingIndexFromC[SRC any](cvalue SRC) *KeyRoutingIndex {
	var r0 *KeyRoutingIndex
	return r0
}

type KeyRoutingTable struct {
	CData *imguiNative_ImGuiKeyRoutingTable
}

func (self *KeyRoutingTable) Handle() (result *imguiNative_ImGuiKeyRoutingTable, fin func()) { return }

func (self KeyRoutingTable) C() (imguiNative_ImGuiKeyRoutingTable, func()) {
	var r0 imguiNative_ImGuiKeyRoutingTable
	var r1 func()
	return r0, r1
}

func NewEmptyKeyRoutingTable() *KeyRoutingTable { var r0 *KeyRoutingTable; return r0 }

func NewKeyRoutingTableFromC[SRC any](cvalue SRC) *KeyRoutingTable {
	var r0 *KeyRoutingTable
	return r0
}

type LastItemData struct {
	CData *imguiNative_ImGuiLastItemData
}

func (self *LastItemData) Handle() (result *imguiNative_ImGuiLastItemData, fin func()) { return }

func (self LastItemData) C() (imguiNative_ImGuiLastItemData, func()) {
	var r0 imguiNative_ImGuiLastItemData
	var r1 func()
	return r0, r1
}

func NewEmptyLastItemData() *LastItemData { var r0 *LastItemData; return r0 }

func NewLastItemDataFromC[SRC any](cvalue SRC) *LastItemData { var r0 *LastItemData; return r0 }

type ListClipper struct {
	CData *imguiNative_ImGuiListClipper
}

func (self *ListClipper) Handle() (result *imguiNative_ImGuiListClipper, fin func()) { return }

func (self ListClipper) C() (imguiNative_ImGuiListClipper, func()) {
	var r0 imguiNative_ImGuiListClipper
	var r1 func()
	return r0, r1
}

func NewEmptyListClipper() *ListClipper { var r0 *ListClipper; return r0 }

func NewListClipperFromC[SRC any](cvalue SRC) *ListClipper { var r0 *ListClipper; return r0 }

type ListClipperData struct {
	CData *imguiNative_ImGuiListClipperData
}

func (self *ListClipperData) Handle() (result *imguiNative_ImGuiListClipperData, fin func()) { return }

func (self ListClipperData) C() (imguiNative_ImGuiListClipperData, func()) {
	var r0 imguiNative_ImGuiListClipperData
	var r1 func()
	return r0, r1
}

func NewEmptyListClipperData() *ListClipperData { var r0 *ListClipperData; return r0 }

func NewListClipperDataFromC[SRC any](cvalue SRC) *ListClipperData {
	var r0 *ListClipperData
	return r0
}

type ListClipperRange struct {
	CData *imguiNative_ImGuiListClipperRange
}

func (self *ListClipperRange) Handle() (result *imguiNative_ImGuiListClipperRange, fin func()) {
	return
}

func (self ListClipperRange) C() (imguiNative_ImGuiListClipperRange, func()) {
	var r0 imguiNative_ImGuiListClipperRange
	var r1 func()
	return r0, r1
}

func NewEmptyListClipperRange() *ListClipperRange { var r0 *ListClipperRange; return r0 }

func NewListClipperRangeFromC[SRC any](cvalue SRC) *ListClipperRange {
	var r0 *ListClipperRange
	return r0
}

type LocEntry struct {
	CData *imguiNative_ImGuiLocEntry
}

func (self *LocEntry) Handle() (result *imguiNative_ImGuiLocEntry, fin func()) { return }

func (self LocEntry) C() (imguiNative_ImGuiLocEntry, func()) {
	var r0 imguiNative_ImGuiLocEntry
	var r1 func()
	return r0, r1
}

func NewEmptyLocEntry() *LocEntry { var r0 *LocEntry; return r0 }

func NewLocEntryFromC[SRC any](cvalue SRC) *LocEntry { var r0 *LocEntry; return r0 }

type MenuColumns struct {
	CData *imguiNative_ImGuiMenuColumns
}

func (self *MenuColumns) Handle() (result *imguiNative_ImGuiMenuColumns, fin func()) { return }

func (self MenuColumns) C() (imguiNative_ImGuiMenuColumns, func()) {
	var r0 imguiNative_ImGuiMenuColumns
	var r1 func()
	return r0, r1
}

func NewEmptyMenuColumns() *MenuColumns { var r0 *MenuColumns; return r0 }

func NewMenuColumnsFromC[SRC any](cvalue SRC) *MenuColumns { var r0 *MenuColumns; return r0 }

type MetricsConfig struct {
	CData *imguiNative_ImGuiMetricsConfig
}

func (self *MetricsConfig) Handle() (result *imguiNative_ImGuiMetricsConfig, fin func()) { return }

func (self MetricsConfig) C() (imguiNative_ImGuiMetricsConfig, func()) {
	var r0 imguiNative_ImGuiMetricsConfig
	var r1 func()
	return r0, r1
}

func NewEmptyMetricsConfig() *MetricsConfig { var r0 *MetricsConfig; return r0 }

func NewMetricsConfigFromC[SRC any](cvalue SRC) *MetricsConfig { var r0 *MetricsConfig; return r0 }

type MultiSelectIO struct {
	CData *imguiNative_ImGuiMultiSelectIO
}

func (self *MultiSelectIO) Handle() (result *imguiNative_ImGuiMultiSelectIO, fin func()) { return }

func (self MultiSelectIO) C() (imguiNative_ImGuiMultiSelectIO, func()) {
	var r0 imguiNative_ImGuiMultiSelectIO
	var r1 func()
	return r0, r1
}

func NewEmptyMultiSelectIO() *MultiSelectIO { var r0 *MultiSelectIO; return r0 }

func NewMultiSelectIOFromC[SRC any](cvalue SRC) *MultiSelectIO { var r0 *MultiSelectIO; return r0 }

type MultiSelectState struct {
	CData *imguiNative_ImGuiMultiSelectState
}

func (self *MultiSelectState) Handle() (result *imguiNative_ImGuiMultiSelectState, fin func()) {
	return
}

func (self MultiSelectState) C() (imguiNative_ImGuiMultiSelectState, func()) {
	var r0 imguiNative_ImGuiMultiSelectState
	var r1 func()
	return r0, r1
}

func NewEmptyMultiSelectState() *MultiSelectState { var r0 *MultiSelectState; return r0 }

func NewMultiSelectStateFromC[SRC any](cvalue SRC) *MultiSelectState {
	var r0 *MultiSelectState
	return r0
}

type MultiSelectTempData struct {
	CData *imguiNative_ImGuiMultiSelectTempData
}

func (self *MultiSelectTempData) Handle() (result *imguiNative_ImGuiMultiSelectTempData, fin func()) {
	return
}

func (self MultiSelectTempData) C() (imguiNative_ImGuiMultiSelectTempData, func()) {
	var r0 imguiNative_ImGuiMultiSelectTempData
	var r1 func()
	return r0, r1
}

func NewEmptyMultiSelectTempData() *MultiSelectTempData { var r0 *MultiSelectTempData; return r0 }

func NewMultiSelectTempDataFromC[SRC any](cvalue SRC) *MultiSelectTempData {
	var r0 *MultiSelectTempData
	return r0
}

type NavItemData struct {
	CData *imguiNative_ImGuiNavItemData
}

func (self *NavItemData) Handle() (result *imguiNative_ImGuiNavItemData, fin func()) { return }

func (self NavItemData) C() (imguiNative_ImGuiNavItemData, func()) {
	var r0 imguiNative_ImGuiNavItemData
	var r1 func()
	return r0, r1
}

func NewEmptyNavItemData() *NavItemData { var r0 *NavItemData; return r0 }

func NewNavItemDataFromC[SRC any](cvalue SRC) *NavItemData { var r0 *NavItemData; return r0 }

type NextItemData struct {
	CData *imguiNative_ImGuiNextItemData
}

func (self *NextItemData) Handle() (result *imguiNative_ImGuiNextItemData, fin func()) { return }

func (self NextItemData) C() (imguiNative_ImGuiNextItemData, func()) {
	var r0 imguiNative_ImGuiNextItemData
	var r1 func()
	return r0, r1
}

func NewEmptyNextItemData() *NextItemData { var r0 *NextItemData; return r0 }

func NewNextItemDataFromC[SRC any](cvalue SRC) *NextItemData { var r0 *NextItemData; return r0 }

type NextWindowData struct {
	CData *imguiNative_ImGuiNextWindowData
}

func (self *NextWindowData) Handle() (result *imguiNative_ImGuiNextWindowData, fin func()) { return }

func (self NextWindowData) C() (imguiNative_ImGuiNextWindowData, func()) {
	var r0 imguiNative_ImGuiNextWindowData
	var r1 func()
	return r0, r1
}

func NewEmptyNextWindowData() *NextWindowData { var r0 *NextWindowData; return r0 }

func NewNextWindowDataFromC[SRC any](cvalue SRC) *NextWindowData { var r0 *NextWindowData; return r0 }

type OldColumnData struct {
	CData *imguiNative_ImGuiOldColumnData
}

func (self *OldColumnData) Handle() (result *imguiNative_ImGuiOldColumnData, fin func()) { return }

func (self OldColumnData) C() (imguiNative_ImGuiOldColumnData, func()) {
	var r0 imguiNative_ImGuiOldColumnData
	var r1 func()
	return r0, r1
}

func NewEmptyOldColumnData() *OldColumnData { var r0 *OldColumnData; return r0 }

func NewOldColumnDataFromC[SRC any](cvalue SRC) *OldColumnData { var r0 *OldColumnData; return r0 }

type OldColumns struct {
	CData *imguiNative_ImGuiOldColumns
}

func (self *OldColumns) Handle() (result *imguiNative_ImGuiOldColumns, fin func()) { return }

func (self OldColumns) C() (imguiNative_ImGuiOldColumns, func()) {
	var r0 imguiNative_ImGuiOldColumns
	var r1 func()
	return r0, r1
}

func NewEmptyOldColumns() *OldColumns { var r0 *OldColumns; return r0 }

func NewOldColumnsFromC[SRC any](cvalue SRC) *OldColumns { var r0 *OldColumns; return r0 }

type OnceUponAFrame struct {
	CData *imguiNative_ImGuiOnceUponAFrame
}

func (self *OnceUponAFrame) Handle() (result *imguiNative_ImGuiOnceUponAFrame, fin func()) { return }

func (self OnceUponAFrame) C() (imguiNative_ImGuiOnceUponAFrame, func()) {
	var r0 imguiNative_ImGuiOnceUponAFrame
	var r1 func()
	return r0, r1
}

func NewEmptyOnceUponAFrame() *OnceUponAFrame { var r0 *OnceUponAFrame; return r0 }

func NewOnceUponAFrameFromC[SRC any](cvalue SRC) *OnceUponAFrame { var r0 *OnceUponAFrame; return r0 }

type Payload struct {
	CData *imguiNative_ImGuiPayload
}

func (self *Payload) Handle() (result *imguiNative_ImGuiPayload, fin func()) { return }

func (self Payload) C() (imguiNative_ImGuiPayload, func()) {
	var r0 imguiNative_ImGuiPayload
	var r1 func()
	return r0, r1
}

func NewEmptyPayload() *Payload { var r0 *Payload; return r0 }

func NewPayloadFromC[SRC any](cvalue SRC) *Payload { var r0 *Payload; return r0 }

type PlatformIO struct {
	CData *imguiNative_ImGuiPlatformIO
}

func (self *PlatformIO) Handle() (result *imguiNative_ImGuiPlatformIO, fin func()) { return }

func (self PlatformIO) C() (imguiNative_ImGuiPlatformIO, func()) {
	var r0 imguiNative_ImGuiPlatformIO
	var r1 func()
	return r0, r1
}

func NewEmptyPlatformIO() *PlatformIO { var r0 *PlatformIO; return r0 }

func NewPlatformIOFromC[SRC any](cvalue SRC) *PlatformIO { var r0 *PlatformIO; return r0 }

type PlatformImeData struct {
	CData *imguiNative_ImGuiPlatformImeData
}

func (self *PlatformImeData) Handle() (result *imguiNative_ImGuiPlatformImeData, fin func()) { return }

func (self PlatformImeData) C() (imguiNative_ImGuiPlatformImeData, func()) {
	var r0 imguiNative_ImGuiPlatformImeData
	var r1 func()
	return r0, r1
}

func NewEmptyPlatformImeData() *PlatformImeData { var r0 *PlatformImeData; return r0 }

func NewPlatformImeDataFromC[SRC any](cvalue SRC) *PlatformImeData {
	var r0 *PlatformImeData
	return r0
}

type PlatformMonitor struct {
	CData *imguiNative_ImGuiPlatformMonitor
}

func (self *PlatformMonitor) Handle() (result *imguiNative_ImGuiPlatformMonitor, fin func()) { return }

func (self PlatformMonitor) C() (imguiNative_ImGuiPlatformMonitor, func()) {
	var r0 imguiNative_ImGuiPlatformMonitor
	var r1 func()
	return r0, r1
}

func NewEmptyPlatformMonitor() *PlatformMonitor { var r0 *PlatformMonitor; return r0 }

func NewPlatformMonitorFromC[SRC any](cvalue SRC) *PlatformMonitor {
	var r0 *PlatformMonitor
	return r0
}

type PopupData struct {
	CData *imguiNative_ImGuiPopupData
}

func (self *PopupData) Handle() (result *imguiNative_ImGuiPopupData, fin func()) { return }

func (self PopupData) C() (imguiNative_ImGuiPopupData, func()) {
	var r0 imguiNative_ImGuiPopupData
	var r1 func()
	return r0, r1
}

func NewEmptyPopupData() *PopupData { var r0 *PopupData; return r0 }

func NewPopupDataFromC[SRC any](cvalue SRC) *PopupData { var r0 *PopupData; return r0 }

type PtrOrIndex struct {
	CData *imguiNative_ImGuiPtrOrIndex
}

func (self *PtrOrIndex) Handle() (result *imguiNative_ImGuiPtrOrIndex, fin func()) { return }

func (self PtrOrIndex) C() (imguiNative_ImGuiPtrOrIndex, func()) {
	var r0 imguiNative_ImGuiPtrOrIndex
	var r1 func()
	return r0, r1
}

func NewEmptyPtrOrIndex() *PtrOrIndex { var r0 *PtrOrIndex; return r0 }

func NewPtrOrIndexFromC[SRC any](cvalue SRC) *PtrOrIndex { var r0 *PtrOrIndex; return r0 }

type SelectionBasicStorage struct {
	CData *imguiNative_ImGuiSelectionBasicStorage
}

func (self *SelectionBasicStorage) Handle() (result *imguiNative_ImGuiSelectionBasicStorage, fin func()) {
	return
}

func (self SelectionBasicStorage) C() (imguiNative_ImGuiSelectionBasicStorage, func()) {
	var r0 imguiNative_ImGuiSelectionBasicStorage
	var r1 func()
	return r0, r1
}

func NewEmptySelectionBasicStorage() *SelectionBasicStorage { var r0 *SelectionBasicStorage; return r0 }

func NewSelectionBasicStorageFromC[SRC any](cvalue SRC) *SelectionBasicStorage {
	var r0 *SelectionBasicStorage
	return r0
}

type SelectionExternalStorage struct {
	CData *imguiNative_ImGuiSelectionExternalStorage
}

func (self *SelectionExternalStorage) Handle() (result *imguiNative_ImGuiSelectionExternalStorage, fin func()) {
	return
}

func (self SelectionExternalStorage) C() (imguiNative_ImGuiSelectionExternalStorage, func()) {
	var r0 imguiNative_ImGuiSelectionExternalStorage
	var r1 func()
	return r0, r1
}

func NewEmptySelectionExternalStorage() *SelectionExternalStorage {
	var r0 *SelectionExternalStorage
	return r0
}

func NewSelectionExternalStorageFromC[SRC any](cvalue SRC) *SelectionExternalStorage {
	var r0 *SelectionExternalStorage
	return r0
}

type SelectionRequest struct {
	CData *imguiNative_ImGuiSelectionRequest
}

func (self *SelectionRequest) Handle() (result *imguiNative_ImGuiSelectionRequest, fin func()) {
	return
}

func (self SelectionRequest) C() (imguiNative_ImGuiSelectionRequest, func()) {
	var r0 imguiNative_ImGuiSelectionRequest
	var r1 func()
	return r0, r1
}

func NewEmptySelectionRequest() *SelectionRequest { var r0 *SelectionRequest; return r0 }

func NewSelectionRequestFromC[SRC any](cvalue SRC) *SelectionRequest {
	var r0 *SelectionRequest
	return r0
}

type SelectionUserData int64

func (selfSrc *SelectionUserData) Handle() (result *imguiNative_ImGuiSelectionUserData, fin func()) {
	return
}

func (self SelectionUserData) C() (imguiNative_ImGuiSelectionUserData, func()) {
	var r0 imguiNative_ImGuiSelectionUserData
	var r1 func()
	return r0, r1
}

func NewSelectionUserDataFromC[SRC any](cvalue SRC) *SelectionUserData {
	var r0 *SelectionUserData
	return r0
}

type SettingsHandler struct {
	CData *imguiNative_ImGuiSettingsHandler
}

func (self *SettingsHandler) Handle() (result *imguiNative_ImGuiSettingsHandler, fin func()) { return }

func (self SettingsHandler) C() (imguiNative_ImGuiSettingsHandler, func()) {
	var r0 imguiNative_ImGuiSettingsHandler
	var r1 func()
	return r0, r1
}

func NewEmptySettingsHandler() *SettingsHandler { var r0 *SettingsHandler; return r0 }

func NewSettingsHandlerFromC[SRC any](cvalue SRC) *SettingsHandler {
	var r0 *SettingsHandler
	return r0
}

type ShrinkWidthItem struct {
	CData *imguiNative_ImGuiShrinkWidthItem
}

func (self *ShrinkWidthItem) Handle() (result *imguiNative_ImGuiShrinkWidthItem, fin func()) { return }

func (self ShrinkWidthItem) C() (imguiNative_ImGuiShrinkWidthItem, func()) {
	var r0 imguiNative_ImGuiShrinkWidthItem
	var r1 func()
	return r0, r1
}

func NewEmptyShrinkWidthItem() *ShrinkWidthItem { var r0 *ShrinkWidthItem; return r0 }

func NewShrinkWidthItemFromC[SRC any](cvalue SRC) *ShrinkWidthItem {
	var r0 *ShrinkWidthItem
	return r0
}

type SizeCallbackData struct {
	CData *imguiNative_ImGuiSizeCallbackData
}

func (self *SizeCallbackData) Handle() (result *imguiNative_ImGuiSizeCallbackData, fin func()) {
	return
}

func (self SizeCallbackData) C() (imguiNative_ImGuiSizeCallbackData, func()) {
	var r0 imguiNative_ImGuiSizeCallbackData
	var r1 func()
	return r0, r1
}

func NewEmptySizeCallbackData() *SizeCallbackData { var r0 *SizeCallbackData; return r0 }

func NewSizeCallbackDataFromC[SRC any](cvalue SRC) *SizeCallbackData {
	var r0 *SizeCallbackData
	return r0
}

type StackLevelInfo struct {
	CData *imguiNative_ImGuiStackLevelInfo
}

func (self *StackLevelInfo) Handle() (result *imguiNative_ImGuiStackLevelInfo, fin func()) { return }

func (self StackLevelInfo) C() (imguiNative_ImGuiStackLevelInfo, func()) {
	var r0 imguiNative_ImGuiStackLevelInfo
	var r1 func()
	return r0, r1
}

func NewEmptyStackLevelInfo() *StackLevelInfo { var r0 *StackLevelInfo; return r0 }

func NewStackLevelInfoFromC[SRC any](cvalue SRC) *StackLevelInfo { var r0 *StackLevelInfo; return r0 }

type Storage struct {
	CData *imguiNative_ImGuiStorage
}

func (self *Storage) Handle() (result *imguiNative_ImGuiStorage, fin func()) { return }

func (self Storage) C() (imguiNative_ImGuiStorage, func()) {
	var r0 imguiNative_ImGuiStorage
	var r1 func()
	return r0, r1
}

func NewEmptyStorage() *Storage { var r0 *Storage; return r0 }

func NewStorageFromC[SRC any](cvalue SRC) *Storage { var r0 *Storage; return r0 }

type StoragePair struct {
	CData *imguiNative_ImGuiStoragePair
}

func (self *StoragePair) Handle() (result *imguiNative_ImGuiStoragePair, fin func()) { return }

func (self StoragePair) C() (imguiNative_ImGuiStoragePair, func()) {
	var r0 imguiNative_ImGuiStoragePair
	var r1 func()
	return r0, r1
}

func NewEmptyStoragePair() *StoragePair { var r0 *StoragePair; return r0 }

func NewStoragePairFromC[SRC any](cvalue SRC) *StoragePair { var r0 *StoragePair; return r0 }

type Style struct {
	CData *imguiNative_ImGuiStyle
}

func (self *Style) Handle() (result *imguiNative_ImGuiStyle, fin func()) { return }

func (self Style) C() (imguiNative_ImGuiStyle, func()) {
	var r0 imguiNative_ImGuiStyle
	var r1 func()
	return r0, r1
}

func NewEmptyStyle() *Style { var r0 *Style; return r0 }

func NewStyleFromC[SRC any](cvalue SRC) *Style { var r0 *Style; return r0 }

type StyleMod struct {
	CData *imguiNative_ImGuiStyleMod
}

func (self *StyleMod) Handle() (result *imguiNative_ImGuiStyleMod, fin func()) { return }

func (self StyleMod) C() (imguiNative_ImGuiStyleMod, func()) {
	var r0 imguiNative_ImGuiStyleMod
	var r1 func()
	return r0, r1
}

func NewEmptyStyleMod() *StyleMod { var r0 *StyleMod; return r0 }

func NewStyleModFromC[SRC any](cvalue SRC) *StyleMod { var r0 *StyleMod; return r0 }

type StyleVarInfo struct {
	CData *imguiNative_ImGuiStyleVarInfo
}

func (self *StyleVarInfo) Handle() (result *imguiNative_ImGuiStyleVarInfo, fin func()) { return }

func (self StyleVarInfo) C() (imguiNative_ImGuiStyleVarInfo, func()) {
	var r0 imguiNative_ImGuiStyleVarInfo
	var r1 func()
	return r0, r1
}

func NewEmptyStyleVarInfo() *StyleVarInfo { var r0 *StyleVarInfo; return r0 }

func NewStyleVarInfoFromC[SRC any](cvalue SRC) *StyleVarInfo { var r0 *StyleVarInfo; return r0 }

type TabBar struct {
	CData *imguiNative_ImGuiTabBar
}

func (self *TabBar) Handle() (result *imguiNative_ImGuiTabBar, fin func()) { return }

func (self TabBar) C() (imguiNative_ImGuiTabBar, func()) {
	var r0 imguiNative_ImGuiTabBar
	var r1 func()
	return r0, r1
}

func NewEmptyTabBar() *TabBar { var r0 *TabBar; return r0 }

func NewTabBarFromC[SRC any](cvalue SRC) *TabBar { var r0 *TabBar; return r0 }

type TabItem struct {
	CData *imguiNative_ImGuiTabItem
}

func (self *TabItem) Handle() (result *imguiNative_ImGuiTabItem, fin func()) { return }

func (self TabItem) C() (imguiNative_ImGuiTabItem, func()) {
	var r0 imguiNative_ImGuiTabItem
	var r1 func()
	return r0, r1
}

func NewEmptyTabItem() *TabItem { var r0 *TabItem; return r0 }

func NewTabItemFromC[SRC any](cvalue SRC) *TabItem { var r0 *TabItem; return r0 }

type Table struct {
	CData *imguiNative_ImGuiTable
}

func (self *Table) Handle() (result *imguiNative_ImGuiTable, fin func()) { return }

func (self Table) C() (imguiNative_ImGuiTable, func()) {
	var r0 imguiNative_ImGuiTable
	var r1 func()
	return r0, r1
}

func NewEmptyTable() *Table { var r0 *Table; return r0 }

func NewTableFromC[SRC any](cvalue SRC) *Table { var r0 *Table; return r0 }

type TableCellData struct {
	CData *imguiNative_ImGuiTableCellData
}

func (self *TableCellData) Handle() (result *imguiNative_ImGuiTableCellData, fin func()) { return }

func (self TableCellData) C() (imguiNative_ImGuiTableCellData, func()) {
	var r0 imguiNative_ImGuiTableCellData
	var r1 func()
	return r0, r1
}

func NewEmptyTableCellData() *TableCellData { var r0 *TableCellData; return r0 }

func NewTableCellDataFromC[SRC any](cvalue SRC) *TableCellData { var r0 *TableCellData; return r0 }

type TableColumn struct {
	CData *imguiNative_ImGuiTableColumn
}

func (self *TableColumn) Handle() (result *imguiNative_ImGuiTableColumn, fin func()) { return }

func (self TableColumn) C() (imguiNative_ImGuiTableColumn, func()) {
	var r0 imguiNative_ImGuiTableColumn
	var r1 func()
	return r0, r1
}

func NewEmptyTableColumn() *TableColumn { var r0 *TableColumn; return r0 }

func NewTableColumnFromC[SRC any](cvalue SRC) *TableColumn { var r0 *TableColumn; return r0 }

type TableColumnIdx int16

func (selfSrc *TableColumnIdx) Handle() (result *imguiNative_ImGuiTableColumnIdx, fin func()) { return }

func (self TableColumnIdx) C() (imguiNative_ImGuiTableColumnIdx, func()) {
	var r0 imguiNative_ImGuiTableColumnIdx
	var r1 func()
	return r0, r1
}

func NewTableColumnIdxFromC[SRC any](cvalue SRC) *TableColumnIdx { var r0 *TableColumnIdx; return r0 }

type TableColumnSettings struct {
	CData *imguiNative_ImGuiTableColumnSettings
}

func (self *TableColumnSettings) Handle() (result *imguiNative_ImGuiTableColumnSettings, fin func()) {
	return
}

func (self TableColumnSettings) C() (imguiNative_ImGuiTableColumnSettings, func()) {
	var r0 imguiNative_ImGuiTableColumnSettings
	var r1 func()
	return r0, r1
}

func NewEmptyTableColumnSettings() *TableColumnSettings { var r0 *TableColumnSettings; return r0 }

func NewTableColumnSettingsFromC[SRC any](cvalue SRC) *TableColumnSettings {
	var r0 *TableColumnSettings
	return r0
}

type TableColumnSortSpecs struct {
	CData *imguiNative_ImGuiTableColumnSortSpecs
}

func (self *TableColumnSortSpecs) Handle() (result *imguiNative_ImGuiTableColumnSortSpecs, fin func()) {
	return
}

func (self TableColumnSortSpecs) C() (imguiNative_ImGuiTableColumnSortSpecs, func()) {
	var r0 imguiNative_ImGuiTableColumnSortSpecs
	var r1 func()
	return r0, r1
}

func NewEmptyTableColumnSortSpecs() *TableColumnSortSpecs { var r0 *TableColumnSortSpecs; return r0 }

func NewTableColumnSortSpecsFromC[SRC any](cvalue SRC) *TableColumnSortSpecs {
	var r0 *TableColumnSortSpecs
	return r0
}

type TableColumnsSettings struct {
	CData *imguiNative_ImGuiTableColumnsSettings
}

func (self *TableColumnsSettings) Handle() (result *imguiNative_ImGuiTableColumnsSettings, fin func()) {
	return
}

func NewTableColumnsSettingsFromC[SRC any](cvalue SRC) *TableColumnsSettings {
	var r0 *TableColumnsSettings
	return r0
}

type TableDrawChannelIdx uint16

func (selfSrc *TableDrawChannelIdx) Handle() (result *imguiNative_ImGuiTableDrawChannelIdx, fin func()) {
	return
}

func (self TableDrawChannelIdx) C() (imguiNative_ImGuiTableDrawChannelIdx, func()) {
	var r0 imguiNative_ImGuiTableDrawChannelIdx
	var r1 func()
	return r0, r1
}

func NewTableDrawChannelIdxFromC[SRC any](cvalue SRC) *TableDrawChannelIdx {
	var r0 *TableDrawChannelIdx
	return r0
}

type TableHeaderData struct {
	CData *imguiNative_ImGuiTableHeaderData
}

func (self *TableHeaderData) Handle() (result *imguiNative_ImGuiTableHeaderData, fin func()) { return }

func (self TableHeaderData) C() (imguiNative_ImGuiTableHeaderData, func()) {
	var r0 imguiNative_ImGuiTableHeaderData
	var r1 func()
	return r0, r1
}

func NewEmptyTableHeaderData() *TableHeaderData { var r0 *TableHeaderData; return r0 }

func NewTableHeaderDataFromC[SRC any](cvalue SRC) *TableHeaderData {
	var r0 *TableHeaderData
	return r0
}

type TableInstanceData struct {
	CData *imguiNative_ImGuiTableInstanceData
}

func (self *TableInstanceData) Handle() (result *imguiNative_ImGuiTableInstanceData, fin func()) {
	return
}

func (self TableInstanceData) C() (imguiNative_ImGuiTableInstanceData, func()) {
	var r0 imguiNative_ImGuiTableInstanceData
	var r1 func()
	return r0, r1
}

func NewEmptyTableInstanceData() *TableInstanceData { var r0 *TableInstanceData; return r0 }

func NewTableInstanceDataFromC[SRC any](cvalue SRC) *TableInstanceData {
	var r0 *TableInstanceData
	return r0
}

type TableSettings struct {
	CData *imguiNative_ImGuiTableSettings
}

func (self *TableSettings) Handle() (result *imguiNative_ImGuiTableSettings, fin func()) { return }

func (self TableSettings) C() (imguiNative_ImGuiTableSettings, func()) {
	var r0 imguiNative_ImGuiTableSettings
	var r1 func()
	return r0, r1
}

func NewEmptyTableSettings() *TableSettings { var r0 *TableSettings; return r0 }

func NewTableSettingsFromC[SRC any](cvalue SRC) *TableSettings { var r0 *TableSettings; return r0 }

type TableSortSpecs struct {
	CData *imguiNative_ImGuiTableSortSpecs
}

func (self *TableSortSpecs) Handle() (result *imguiNative_ImGuiTableSortSpecs, fin func()) { return }

func (self TableSortSpecs) C() (imguiNative_ImGuiTableSortSpecs, func()) {
	var r0 imguiNative_ImGuiTableSortSpecs
	var r1 func()
	return r0, r1
}

func NewEmptyTableSortSpecs() *TableSortSpecs { var r0 *TableSortSpecs; return r0 }

func NewTableSortSpecsFromC[SRC any](cvalue SRC) *TableSortSpecs { var r0 *TableSortSpecs; return r0 }

type TableTempData struct {
	CData *imguiNative_ImGuiTableTempData
}

func (self *TableTempData) Handle() (result *imguiNative_ImGuiTableTempData, fin func()) { return }

func (self TableTempData) C() (imguiNative_ImGuiTableTempData, func()) {
	var r0 imguiNative_ImGuiTableTempData
	var r1 func()
	return r0, r1
}

func NewEmptyTableTempData() *TableTempData { var r0 *TableTempData; return r0 }

func NewTableTempDataFromC[SRC any](cvalue SRC) *TableTempData { var r0 *TableTempData; return r0 }

type TextBuffer struct {
	CData *imguiNative_ImGuiTextBuffer
}

func (self *TextBuffer) Handle() (result *imguiNative_ImGuiTextBuffer, fin func()) { return }

func (self TextBuffer) C() (imguiNative_ImGuiTextBuffer, func()) {
	var r0 imguiNative_ImGuiTextBuffer
	var r1 func()
	return r0, r1
}

func NewEmptyTextBuffer() *TextBuffer { var r0 *TextBuffer; return r0 }

func NewTextBufferFromC[SRC any](cvalue SRC) *TextBuffer { var r0 *TextBuffer; return r0 }

type TextFilter struct {
	CData *imguiNative_ImGuiTextFilter
}

func (self *TextFilter) Handle() (result *imguiNative_ImGuiTextFilter, fin func()) { return }

func (self TextFilter) C() (imguiNative_ImGuiTextFilter, func()) {
	var r0 imguiNative_ImGuiTextFilter
	var r1 func()
	return r0, r1
}

func NewEmptyTextFilter() *TextFilter { var r0 *TextFilter; return r0 }

func NewTextFilterFromC[SRC any](cvalue SRC) *TextFilter { var r0 *TextFilter; return r0 }

type TextIndex struct {
	CData *imguiNative_ImGuiTextIndex
}

func (self *TextIndex) Handle() (result *imguiNative_ImGuiTextIndex, fin func()) { return }

func (self TextIndex) C() (imguiNative_ImGuiTextIndex, func()) {
	var r0 imguiNative_ImGuiTextIndex
	var r1 func()
	return r0, r1
}

func NewEmptyTextIndex() *TextIndex { var r0 *TextIndex; return r0 }

func NewTextIndexFromC[SRC any](cvalue SRC) *TextIndex { var r0 *TextIndex; return r0 }

type TextRange struct {
	CData *imguiNative_ImGuiTextRange
}

func (self *TextRange) Handle() (result *imguiNative_ImGuiTextRange, fin func()) { return }

func (self TextRange) C() (imguiNative_ImGuiTextRange, func()) {
	var r0 imguiNative_ImGuiTextRange
	var r1 func()
	return r0, r1
}

func NewEmptyTextRange() *TextRange { var r0 *TextRange; return r0 }

func NewTextRangeFromC[SRC any](cvalue SRC) *TextRange { var r0 *TextRange; return r0 }

type TreeNodeStackData struct {
	CData *imguiNative_ImGuiTreeNodeStackData
}

func (self *TreeNodeStackData) Handle() (result *imguiNative_ImGuiTreeNodeStackData, fin func()) {
	return
}

func (self TreeNodeStackData) C() (imguiNative_ImGuiTreeNodeStackData, func()) {
	var r0 imguiNative_ImGuiTreeNodeStackData
	var r1 func()
	return r0, r1
}

func NewEmptyTreeNodeStackData() *TreeNodeStackData { var r0 *TreeNodeStackData; return r0 }

func NewTreeNodeStackDataFromC[SRC any](cvalue SRC) *TreeNodeStackData {
	var r0 *TreeNodeStackData
	return r0
}

type TypingSelectRequest struct {
	CData *imguiNative_ImGuiTypingSelectRequest
}

func (self *TypingSelectRequest) Handle() (result *imguiNative_ImGuiTypingSelectRequest, fin func()) {
	return
}

func (self TypingSelectRequest) C() (imguiNative_ImGuiTypingSelectRequest, func()) {
	var r0 imguiNative_ImGuiTypingSelectRequest
	var r1 func()
	return r0, r1
}

func NewEmptyTypingSelectRequest() *TypingSelectRequest { var r0 *TypingSelectRequest; return r0 }

func NewTypingSelectRequestFromC[SRC any](cvalue SRC) *TypingSelectRequest {
	var r0 *TypingSelectRequest
	return r0
}

type TypingSelectState struct {
	CData *imguiNative_ImGuiTypingSelectState
}

func (self *TypingSelectState) Handle() (result *imguiNative_ImGuiTypingSelectState, fin func()) {
	return
}

func (self TypingSelectState) C() (imguiNative_ImGuiTypingSelectState, func()) {
	var r0 imguiNative_ImGuiTypingSelectState
	var r1 func()
	return r0, r1
}

func NewEmptyTypingSelectState() *TypingSelectState { var r0 *TypingSelectState; return r0 }

func NewTypingSelectStateFromC[SRC any](cvalue SRC) *TypingSelectState {
	var r0 *TypingSelectState
	return r0
}

type Viewport struct {
	CData *imguiNative_ImGuiViewport
}

func (self *Viewport) Handle() (result *imguiNative_ImGuiViewport, fin func()) { return }

func (self Viewport) C() (imguiNative_ImGuiViewport, func()) {
	var r0 imguiNative_ImGuiViewport
	var r1 func()
	return r0, r1
}

func NewEmptyViewport() *Viewport { var r0 *Viewport; return r0 }

func NewViewportFromC[SRC any](cvalue SRC) *Viewport { var r0 *Viewport; return r0 }

type ViewportP struct {
	CData *imguiNative_ImGuiViewportP
}

func (self *ViewportP) Handle() (result *imguiNative_ImGuiViewportP, fin func()) { return }

func (self ViewportP) C() (imguiNative_ImGuiViewportP, func()) {
	var r0 imguiNative_ImGuiViewportP
	var r1 func()
	return r0, r1
}

func NewEmptyViewportP() *ViewportP { var r0 *ViewportP; return r0 }

func NewViewportPFromC[SRC any](cvalue SRC) *ViewportP { var r0 *ViewportP; return r0 }

type Window struct {
	CData *imguiNative_ImGuiWindow
}

func (self *Window) Handle() (result *imguiNative_ImGuiWindow, fin func()) { return }

func (self Window) C() (imguiNative_ImGuiWindow, func()) {
	var r0 imguiNative_ImGuiWindow
	var r1 func()
	return r0, r1
}

func NewEmptyWindow() *Window { var r0 *Window; return r0 }

func NewWindowFromC[SRC any](cvalue SRC) *Window { var r0 *Window; return r0 }

type WindowClass struct {
	CData *imguiNative_ImGuiWindowClass
}

func (self *WindowClass) Handle() (result *imguiNative_ImGuiWindowClass, fin func()) { return }

func (self WindowClass) C() (imguiNative_ImGuiWindowClass, func()) {
	var r0 imguiNative_ImGuiWindowClass
	var r1 func()
	return r0, r1
}

func NewEmptyWindowClass() *WindowClass { var r0 *WindowClass; return r0 }

func NewWindowClassFromC[SRC any](cvalue SRC) *WindowClass { var r0 *WindowClass; return r0 }

type WindowDockStyle struct {
	CData *imguiNative_ImGuiWindowDockStyle
}

func (self *WindowDockStyle) Handle() (result *imguiNative_ImGuiWindowDockStyle, fin func()) { return }

func (self WindowDockStyle) C() (imguiNative_ImGuiWindowDockStyle, func()) {
	var r0 imguiNative_ImGuiWindowDockStyle
	var r1 func()
	return r0, r1
}

func NewEmptyWindowDockStyle() *WindowDockStyle { var r0 *WindowDockStyle; return r0 }

func NewWindowDockStyleFromC[SRC any](cvalue SRC) *WindowDockStyle {
	var r0 *WindowDockStyle
	return r0
}

type WindowSettings struct {
	CData *imguiNative_ImGuiWindowSettings
}

func (self *WindowSettings) Handle() (result *imguiNative_ImGuiWindowSettings, fin func()) { return }

func (self WindowSettings) C() (imguiNative_ImGuiWindowSettings, func()) {
	var r0 imguiNative_ImGuiWindowSettings
	var r1 func()
	return r0, r1
}

func NewEmptyWindowSettings() *WindowSettings { var r0 *WindowSettings; return r0 }

func NewWindowSettingsFromC[SRC any](cvalue SRC) *WindowSettings { var r0 *WindowSettings; return r0 }

type WindowStackData struct {
	CData *imguiNative_ImGuiWindowStackData
}

func (self *WindowStackData) Handle() (result *imguiNative_ImGuiWindowStackData, fin func()) { return }

func (self WindowStackData) C() (imguiNative_ImGuiWindowStackData, func()) {
	var r0 imguiNative_ImGuiWindowStackData
	var r1 func()
	return r0, r1
}

func NewEmptyWindowStackData() *WindowStackData { var r0 *WindowStackData; return r0 }

func NewWindowStackDataFromC[SRC any](cvalue SRC) *WindowStackData {
	var r0 *WindowStackData
	return r0
}

type WindowTempData struct {
	CData *imguiNative_ImGuiWindowTempData
}

func (self *WindowTempData) Handle() (result *imguiNative_ImGuiWindowTempData, fin func()) { return }

func (self WindowTempData) C() (imguiNative_ImGuiWindowTempData, func()) {
	var r0 imguiNative_ImGuiWindowTempData
	var r1 func()
	return r0, r1
}

func NewEmptyWindowTempData() *WindowTempData { var r0 *WindowTempData; return r0 }

func NewWindowTempDataFromC[SRC any](cvalue SRC) *WindowTempData { var r0 *WindowTempData; return r0 }

type PoolIdx int32

func (selfSrc *PoolIdx) Handle() (result *imguiNative_ImPoolIdx, fin func()) { return }

func (self PoolIdx) C() (imguiNative_ImPoolIdx, func()) {
	var r0 imguiNative_ImPoolIdx
	var r1 func()
	return r0, r1
}

func NewPoolIdxFromC[SRC any](cvalue SRC) *PoolIdx { var r0 *PoolIdx; return r0 }

type TextureData struct {
	CData *imguiNative_ImTextureData
}

func (self *TextureData) Handle() (result *imguiNative_ImTextureData, fin func()) { return }

func (self TextureData) C() (imguiNative_ImTextureData, func()) {
	var r0 imguiNative_ImTextureData
	var r1 func()
	return r0, r1
}

func NewEmptyTextureData() *TextureData { var r0 *TextureData; return r0 }

func NewTextureDataFromC[SRC any](cvalue SRC) *TextureData { var r0 *TextureData; return r0 }

func (selfSrc *TextureID) Handle() (result *imguiNative_ImTextureID, fin func()) { return }

func (self TextureID) C() (imguiNative_ImTextureID, func()) {
	var r0 imguiNative_ImTextureID
	var r1 func()
	return r0, r1
}

func NewTextureIDFromC[SRC any](cvalue SRC) *TextureID { var r0 *TextureID; return r0 }

type TextureRect struct {
	CData *imguiNative_ImTextureRect
}

func (self *TextureRect) Handle() (result *imguiNative_ImTextureRect, fin func()) { return }

func (self TextureRect) C() (imguiNative_ImTextureRect, func()) {
	var r0 imguiNative_ImTextureRect
	var r1 func()
	return r0, r1
}

func NewEmptyTextureRect() *TextureRect { var r0 *TextureRect; return r0 }

func NewTextureRectFromC[SRC any](cvalue SRC) *TextureRect { var r0 *TextureRect; return r0 }

type TextureRef struct {
	id         TextureID
	generation uint64
	CData      *imguiNative_ImTextureRef
}

func (self *TextureRef) Handle() (result *imguiNative_ImTextureRef, fin func()) { return }

func (self TextureRef) C() (imguiNative_ImTextureRef, func()) {
	var r0 imguiNative_ImTextureRef
	var r1 func()
	return r0, r1
}

func NewEmptyTextureRef() *TextureRef { var r0 *TextureRef; return r0 }

func NewTextureRefFromC[SRC any](cvalue SRC) *TextureRef { var r0 *TextureRef; return r0 }

type Vec1 struct {
	CData *imguiNative_ImVec1
}

func (self *Vec1) Handle() (result *imguiNative_ImVec1, fin func()) { return }

func (self Vec1) C() (imguiNative_ImVec1, func()) {
	var r0 imguiNative_ImVec1
	var r1 func()
	return r0, r1
}

func NewEmptyVec1() *Vec1 { var r0 *Vec1; return r0 }

func NewVec1FromC[SRC any](cvalue SRC) *Vec1 { var r0 *Vec1; return r0 }

type Vec2i struct {
	CData *imguiNative_ImVec2i
}

func (self *Vec2i) Handle() (result *imguiNative_ImVec2i, fin func()) { return }

func (self Vec2i) C() (imguiNative_ImVec2i, func()) {
	var r0 imguiNative_ImVec2i
	var r1 func()
	return r0, r1
}

func NewEmptyVec2i() *Vec2i { var r0 *Vec2i; return r0 }

func NewVec2iFromC[SRC any](cvalue SRC) *Vec2i { var r0 *Vec2i; return r0 }

type Wchar16 uint16

func (selfSrc *Wchar16) Handle() (result *imguiNative_ImWchar16, fin func()) { return }

func (self Wchar16) C() (imguiNative_ImWchar16, func()) {
	var r0 imguiNative_ImWchar16
	var r1 func()
	return r0, r1
}

func NewWchar16FromC[SRC any](cvalue SRC) *Wchar16 { var r0 *Wchar16; return r0 }

type Wchar32 uint32

func (selfSrc *Wchar32) Handle() (result *imguiNative_ImWchar32, fin func()) { return }

func (self Wchar32) C() (imguiNative_ImWchar32, func()) {
	var r0 imguiNative_ImWchar32
	var r1 func()
	return r0, r1
}

func NewWchar32FromC[SRC any](cvalue SRC) *Wchar32 { var r0 *Wchar32; return r0 }

type STBTexteditState struct {
	CData *imguiNative_STB_TexteditState
}

func (self *STBTexteditState) Handle() (result *imguiNative_STB_TexteditState, fin func()) { return }

func NewSTBTexteditStateFromC[SRC any](cvalue SRC) *STBTexteditState {
	var r0 *STBTexteditState
	return r0
}

type stbrpcontextopaque struct {
	CData *imguiNative_stbrp_context_opaque
}

func (self *stbrpcontextopaque) Handle() (result *imguiNative_stbrp_context_opaque, fin func()) {
	return
}

func (self stbrpcontextopaque) C() (imguiNative_stbrp_context_opaque, func()) {
	var r0 imguiNative_stbrp_context_opaque
	var r1 func()
	return r0, r1
}

func NewEmptystbrpcontextopaque() *stbrpcontextopaque { var r0 *stbrpcontextopaque; return r0 }

func NewstbrpcontextopaqueFromC[SRC any](cvalue SRC) *stbrpcontextopaque {
	var r0 *stbrpcontextopaque
	return r0
}

type stbrpnode struct {
	CData *imguiNative_stbrp_node
}

func (self *stbrpnode) Handle() (result *imguiNative_stbrp_node, fin func()) { return }

func NewstbrpnodeFromC[SRC any](cvalue SRC) *stbrpnode { var r0 *stbrpnode; return r0 }

type imguiNative_ImBitArrayForNamedKeys struct{}

type imguiNative_ImBitArrayPtr struct{}

type imguiNative_ImBitVector struct{}

type imguiNative_ImDrawChannel struct{}

type imguiNative_ImDrawCmdHeader struct{}

type imguiNative_ImDrawData struct{}

type imguiNative_ImDrawDataBuilder struct{}

type imguiNative_ImDrawIdx struct{}

type imguiNative_ImDrawListSharedData struct{}

type imguiNative_ImDrawListSplitter struct{}

type imguiNative_ImDrawVert struct{}

type imguiNative_ImFont struct{}

type imguiNative_ImFontAtlas struct{}

type imguiNative_ImFontAtlasBuilder struct{}

type imguiNative_ImFontAtlasPostProcessData struct{}

type imguiNative_ImFontAtlasRect struct{}

type imguiNative_ImFontAtlasRectEntry struct{}

type imguiNative_ImFontAtlasRectId struct{}

type imguiNative_ImFontBaked struct{}

type imguiNative_ImFontConfig struct{}

type imguiNative_ImFontGlyph struct{}

type imguiNative_ImFontGlyphRangesBuilder struct{}

type imguiNative_ImFontLoader struct{}

type imguiNative_ImFontStackData struct{}

type imguiNative_ImGuiBoxSelectState struct{}

type imguiNative_ImGuiColorMod struct{}

type imguiNative_ImGuiComboPreviewData struct{}

type imguiNative_ImGuiDataTypeInfo struct{}

type imguiNative_ImGuiDataTypeStorage struct{}

type imguiNative_ImGuiDeactivatedItemData struct{}

type imguiNative_ImGuiDebugAllocEntry struct{}

type imguiNative_ImGuiDebugAllocInfo struct{}

type imguiNative_ImGuiDockContext struct{}

type imguiNative_ImGuiDockNode struct{}

type imguiNative_ImGuiDockNodeSettings struct{}

type imguiNative_ImGuiDockRequest struct{}

type imguiNative_ImGuiErrorRecoveryState struct{}

type imguiNative_ImGuiFocusScopeData struct{}

type imguiNative_ImGuiGroupData struct{}

type imguiNative_ImGuiID struct{}

type imguiNative_ImGuiIDStackTool struct{}

type imguiNative_ImGuiIO struct{}

type imguiNative_ImGuiInputEvent struct{}

type imguiNative_ImGuiInputEventAppFocused struct{}

type imguiNative_ImGuiInputEventKey struct{}

type imguiNative_ImGuiInputEventMouseButton struct{}

type imguiNative_ImGuiInputEventMousePos struct{}

type imguiNative_ImGuiInputEventMouseViewport struct{}

type imguiNative_ImGuiInputEventMouseWheel struct{}

type imguiNative_ImGuiInputEventText struct{}

type imguiNative_ImGuiInputTextCallbackData struct{}

type imguiNative_ImGuiInputTextDeactivateData struct{}

type imguiNative_ImGuiInputTextDeactivatedState struct{}

type imguiNative_ImGuiInputTextState struct{}

type imguiNative_ImGuiKeyChord struct{}

type imguiNative_ImGuiKeyData struct{}

type imguiNative_ImGuiKeyOwnerData struct{}

type imguiNative_ImGuiKeyRoutingData struct{}

type imguiNative_ImGuiKeyRoutingIndex struct{}

type imguiNative_ImGuiKeyRoutingTable struct{}

type imguiNative_ImGuiLastItemData struct{}

type imguiNative_ImGuiListClipper struct{}

type imguiNative_ImGuiListClipperData struct{}

type imguiNative_ImGuiListClipperRange struct{}

type imguiNative_ImGuiLocEntry struct{}

type imguiNative_ImGuiMenuColumns struct{}

type imguiNative_ImGuiMetricsConfig struct{}

type imguiNative_ImGuiMultiSelectIO struct{}

type imguiNative_ImGuiMultiSelectState struct{}

type imguiNative_ImGuiMultiSelectTempData struct{}

type imguiNative_ImGuiNavItemData struct{}

type imguiNative_ImGuiNextItemData struct{}

type imguiNative_ImGuiNextWindowData struct{}

type imguiNative_ImGuiOldColumnData struct{}

type imguiNative_ImGuiOldColumns struct{}

type imguiNative_ImGuiOnceUponAFrame struct{}

type imguiNative_ImGuiPayload struct{}

type imguiNative_ImGuiPlatformIO struct{}

type imguiNative_ImGuiPlatformImeData struct{}

type imguiNative_ImGuiPlatformMonitor struct{}

type imguiNative_ImGuiPopupData struct{}

type imguiNative_ImGuiPtrOrIndex struct{}

type imguiNative_ImGuiSelectionBasicStorage struct{}

type imguiNative_ImGuiSelectionExternalStorage struct{}

type imguiNative_ImGuiSelectionRequest struct{}

type imguiNative_ImGuiSelectionUserData struct{}

type imguiNative_ImGuiSettingsHandler struct{}

type imguiNative_ImGuiShrinkWidthItem struct{}

type imguiNative_ImGuiStackLevelInfo struct{}

type imguiNative_ImGuiStorage struct{}

type imguiNative_ImGuiStoragePair struct{}

type imguiNative_ImGuiStyle struct{}

type imguiNative_ImGuiStyleMod struct{}

type imguiNative_ImGuiStyleVarInfo struct{}

type imguiNative_ImGuiTabBar struct{}

type imguiNative_ImGuiTabItem struct{}

type imguiNative_ImGuiTable struct{}

type imguiNative_ImGuiTableCellData struct{}

type imguiNative_ImGuiTableColumn struct{}

type imguiNative_ImGuiTableColumnIdx struct{}

type imguiNative_ImGuiTableColumnSettings struct{}

type imguiNative_ImGuiTableColumnSortSpecs struct{}

type imguiNative_ImGuiTableColumnsSettings struct{}

type imguiNative_ImGuiTableDrawChannelIdx struct{}

type imguiNative_ImGuiTableHeaderData struct{}

type imguiNative_ImGuiTableInstanceData struct{}

type imguiNative_ImGuiTableSettings struct{}

type imguiNative_ImGuiTableSortSpecs struct{}

type imguiNative_ImGuiTableTempData struct{}

type imguiNative_ImGuiTextBuffer struct{}

type imguiNative_ImGuiTextFilter struct{}

type imguiNative_ImGuiTextIndex struct{}

type imguiNative_ImGuiTextRange struct{}

type imguiNative_ImGuiTreeNodeStackData struct{}

type imguiNative_ImGuiTypingSelectRequest struct{}

type imguiNative_ImGuiTypingSelectState struct{}

type imguiNative_ImGuiViewport struct{}

type imguiNative_ImGuiViewportP struct{}

type imguiNative_ImGuiWindow struct{}

type imguiNative_ImGuiWindowClass struct{}

type imguiNative_ImGuiWindowDockStyle struct{}

type imguiNative_ImGuiWindowSettings struct{}

type imguiNative_ImGuiWindowStackData struct{}

type imguiNative_ImGuiWindowTempData struct{}

type imguiNative_ImPoolIdx struct{}

type imguiNative_ImTextureData struct{}

type imguiNative_ImTextureID struct{}

type imguiNative_ImTextureRect struct{}

type imguiNative_ImTextureRef struct{}

type imguiNative_ImVec1 struct{}

type imguiNative_ImVec2i struct{}

type imguiNative_ImWchar16 struct{}

type imguiNative_ImWchar32 struct{}

type imguiNative_STB_TexteditState struct{}

type imguiNative_stbrp_context_opaque struct{}

type imguiNative_stbrp_node struct{}
