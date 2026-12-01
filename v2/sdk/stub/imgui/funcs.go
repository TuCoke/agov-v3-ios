package imgui

import (
	"gomaton.dev/sdk/imgui/utils/vectors"
)

func (self *BitVector) InternalClear() {}

func (self *BitVector) InternalClearBit(n int32) {}

func (self *BitVector) InternalCreate(sz int32) {}

func (self *BitVector) InternalSetBit(n int32) {}

func (self *BitVector) InternalTestBit(n int32) bool { var r0 bool; return r0 }

func ColorHSVV(h, s, v, a float32) Color { var r0 Color; return r0 }

func (self *Color) SetHSVV(h, s, v, a float32) {}

func (self *Color) Destroy() {}

func (self *DrawCmd) TexID() TextureID { var r0 TextureID; return r0 }

func NewDrawCmd() *DrawCmd { var r0 *DrawCmd; return r0 }

func (self *DrawCmd) Destroy() {}

func InternalNewDrawDataBuilder() *DrawDataBuilder { var r0 *DrawDataBuilder; return r0 }

func (self *DrawDataBuilder) InternalDestroy() {}

func (self *DrawData) AddDrawList(draw_list *DrawList) {}

func (self *DrawData) Clear() {}

func (self *DrawData) DeIndexAllBuffers() {}

func NewDrawData() *DrawData { var r0 *DrawData; return r0 }

func (self *DrawData) ScaleClipRects(fb_scale Vec2) {}

func (self *DrawData) Destroy() {}

func InternalNewDrawListSharedData() *DrawListSharedData { var r0 *DrawListSharedData; return r0 }

func (self *DrawListSharedData) InternalSetCircleTessellationMaxError(max_error float32) {}

func (self *DrawListSharedData) InternalDestroy() {}

func (self *DrawListSplitter) Clear() {}

func (self *DrawListSplitter) ClearFreeMemory() {}

func NewDrawListSplitter() *DrawListSplitter { var r0 *DrawListSplitter; return r0 }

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

func (self *DrawList) CloneOutput() *DrawList { var r0 *DrawList; return r0 }

func (self *DrawList) ClipRectMax() Vec2 { var r0 Vec2; return r0 }

func (self *DrawList) ClipRectMin() Vec2 { var r0 Vec2; return r0 }

func NewDrawList(shared_data *DrawListSharedData) *DrawList { var r0 *DrawList; return r0 }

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

func (self *DrawList) CalcCircleAutoSegmentCount(radius float32) int32 { var r0 int32; return r0 }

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

func InternalNewFontAtlasBuilder() *FontAtlasBuilder { var r0 *FontAtlasBuilder; return r0 }

func (self *FontAtlasBuilder) InternalDestroy() {}

func NewFontAtlasRect() *FontAtlasRect { var r0 *FontAtlasRect; return r0 }

func (self *FontAtlasRect) Destroy() {}

func (self *FontAtlas) AddCustomRectV(width, height int32, out_r *FontAtlasRect) FontAtlasRectId {
	var r0 FontAtlasRectId
	return r0
}

func (self *FontAtlas) AddFont(font_cfg *FontConfig) *Font { var r0 *Font; return r0 }

func (self *FontAtlas) AddFontDefaultV(font_cfg *FontConfig) *Font { var r0 *Font; return r0 }

func (self *FontAtlas) AddFontFromFileTTFV(filename string, size_pixels float32, font_cfg *FontConfig, glyph_ranges *Wchar) *Font {
	var r0 *Font
	return r0
}

func (self *FontAtlas) AddFontFromMemoryCompressedBase85TTFV(compressed_font_data_base85 string, size_pixels float32, font_cfg *FontConfig, glyph_ranges *Wchar) *Font {
	var r0 *Font
	return r0
}

func (self *FontAtlas) AddFontFromMemoryCompressedTTFV(compressed_font_data uintptr, compressed_font_data_size int32, size_pixels float32, font_cfg *FontConfig, glyph_ranges *Wchar) *Font {
	var r0 *Font
	return r0
}

func (self *FontAtlas) AddFontFromMemoryTTFV(font_data uintptr, font_data_size int32, size_pixels float32, font_cfg *FontConfig, glyph_ranges *Wchar) *Font {
	var r0 *Font
	return r0
}

func (self *FontAtlas) Clear() {}

func (self *FontAtlas) ClearFonts() {}

func (self *FontAtlas) ClearInputData() {}

func (self *FontAtlas) ClearTexData() {}

func (self *FontAtlas) CompactCache() {}

func (self *FontAtlas) CustomRect(id FontAtlasRectId, out_r *FontAtlasRect) bool {
	var r0 bool
	return r0
}

func (self *FontAtlas) GlyphRangesDefault() *Wchar { var r0 *Wchar; return r0 }

func NewFontAtlas() *FontAtlas { var r0 *FontAtlas; return r0 }

func (self *FontAtlas) RemoveCustomRect(id FontAtlasRectId) {}

func (self *FontAtlas) RemoveFont(font *Font) {}

func (self *FontAtlas) SetFontLoader(font_loader *FontLoader) {}

func (self *FontAtlas) Destroy() {}

func (self *FontBaked) ClearOutputData() {}

func (self *FontBaked) FindGlyph(c Wchar) *FontGlyph { var r0 *FontGlyph; return r0 }

func (self *FontBaked) FindGlyphNoFallback(c Wchar) *FontGlyph { var r0 *FontGlyph; return r0 }

func (self *FontBaked) CharAdvance(c Wchar) float32 { var r0 float32; return r0 }

func NewFontBaked() *FontBaked { var r0 *FontBaked; return r0 }

func (self *FontBaked) IsGlyphLoaded(c Wchar) bool { var r0 bool; return r0 }

func (self *FontBaked) Destroy() {}

func NewFontConfig() *FontConfig { var r0 *FontConfig; return r0 }

func (self *FontConfig) Destroy() {}

func (self *FontGlyphRangesBuilder) AddChar(c Wchar) {}

func (self *FontGlyphRangesBuilder) AddRanges(ranges *Wchar) {}

func (self *FontGlyphRangesBuilder) AddTextV(text string) {}

func (self *FontGlyphRangesBuilder) Clear() {}

func (self *FontGlyphRangesBuilder) Bit(n uint64) bool { var r0 bool; return r0 }

func NewFontGlyphRangesBuilder() *FontGlyphRangesBuilder { var r0 *FontGlyphRangesBuilder; return r0 }

func (self *FontGlyphRangesBuilder) SetBit(n uint64) {}

func (self *FontGlyphRangesBuilder) Destroy() {}

func NewFontGlyph() *FontGlyph { var r0 *FontGlyph; return r0 }

func (self *FontGlyph) Destroy() {}

func InternalNewFontLoader() *FontLoader { var r0 *FontLoader; return r0 }

func (self *FontLoader) InternalDestroy() {}

func (self *Font) AddRemapChar(from_codepoint, to_codepoint Wchar) {}

func (self *Font) CalcTextSizeAV(size, max_width, wrap_width float32, text_begin string, out_remaining []string) Vec2 {
	var r0 Vec2
	return r0
}

func (self *Font) CalcWordWrapPosition(size float32, text string, wrap_width float32) string {
	var r0 string
	return r0
}

func (self *Font) ClearOutputData() {}

func (self *Font) DebugName() string { var r0 string; return r0 }

func (self *Font) FontBakedV(font_size, density float32) *FontBaked { var r0 *FontBaked; return r0 }

func NewFont() *Font { var r0 *Font; return r0 }

func (self *Font) IsGlyphInFont(c Wchar) bool { var r0 bool; return r0 }

func (self *Font) IsGlyphRangeUnused(c_begin, c_last uint32) bool { var r0 bool; return r0 }

func (self *Font) IsLoaded() bool { var r0 bool; return r0 }

func (self *Font) RenderCharV(draw_list *DrawList, size float32, pos Vec2, col uint32, c Wchar, cpu_fine_clip *Vec4) {
}

func (self *Font) RenderTextV(draw_list *DrawList, size float32, pos Vec2, col uint32, clip_rect Vec4, text_begin string, wrap_width float32, flags DrawTextFlags) {
}

func (self *Font) Destroy() {}

func InternalNewBoxSelectState() *BoxSelectState { var r0 *BoxSelectState; return r0 }

func (self *BoxSelectState) InternalDestroy() {}

func InternalNewComboPreviewData() *ComboPreviewData { var r0 *ComboPreviewData; return r0 }

func (self *ComboPreviewData) InternalDestroy() {}

func InternalNewContextHook() *ContextHook { var r0 *ContextHook; return r0 }

func (self *ContextHook) InternalDestroy() {}

func InternalNewContext(shared_font_atlas *FontAtlas) *Context { var r0 *Context; return r0 }

func (self *Context) InternalDestroy() {}

func InternalNewDebugAllocInfo() *DebugAllocInfo { var r0 *DebugAllocInfo; return r0 }

func (self *DebugAllocInfo) InternalDestroy() {}

func InternalNewDockContext() *DockContext { var r0 *DockContext; return r0 }

func (self *DockContext) InternalDestroy() {}

func InternalNewDockNode(id ID) *DockNode { var r0 *DockNode; return r0 }

func (self *DockNode) InternalIsCentralNode() bool { var r0 bool; return r0 }

func (self *DockNode) InternalIsDockSpace() bool { var r0 bool; return r0 }

func (self *DockNode) InternalIsEmpty() bool { var r0 bool; return r0 }

func (self *DockNode) InternalIsFloatingNode() bool { var r0 bool; return r0 }

func (self *DockNode) InternalIsHiddenTabBar() bool { var r0 bool; return r0 }

func (self *DockNode) InternalIsLeafNode() bool { var r0 bool; return r0 }

func (self *DockNode) InternalIsNoTabBar() bool { var r0 bool; return r0 }

func (self *DockNode) InternalIsRootNode() bool { var r0 bool; return r0 }

func (self *DockNode) InternalIsSplitNode() bool { var r0 bool; return r0 }

func (self *DockNode) InternalRect() Rect { var r0 Rect; return r0 }

func (self *DockNode) InternalSetLocalFlags(flags DockNodeFlags) {}

func (self *DockNode) InternalUpdateMergedFlags() {}

func (self *DockNode) InternalDestroy() {}

func InternalNewErrorRecoveryState() *ErrorRecoveryState { var r0 *ErrorRecoveryState; return r0 }

func (self *ErrorRecoveryState) InternalDestroy() {}

func InternalNewIDStackTool() *IDStackTool { var r0 *IDStackTool; return r0 }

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

func NewIO() *IO { var r0 *IO; return r0 }

func (self *IO) SetAppAcceptingEvents(accepting_events bool) {}

func (self *IO) SetKeyEventNativeDataV(key Key, native_keycode, native_scancode, native_legacy_index int32) {
}

func (self *IO) Destroy() {}

func InternalNewInputEvent() *InputEvent { var r0 *InputEvent; return r0 }

func (self *InputEvent) InternalDestroy() {}

func (self *InputTextCallbackData) ClearSelection() {}

func (self *InputTextCallbackData) DeleteChars(pos, bytes_count int32) {}

func (self *InputTextCallbackData) HasSelection() bool { var r0 bool; return r0 }

func NewInputTextCallbackData() *InputTextCallbackData { var r0 *InputTextCallbackData; return r0 }

func (self *InputTextCallbackData) InsertCharsV(pos int32, text string) {}

func (self *InputTextCallbackData) SelectAll() {}

func (self *InputTextCallbackData) Destroy() {}

func (self *InputTextDeactivatedState) InternalClearFreeMemory() {}

func InternalNewInputTextDeactivatedState() *InputTextDeactivatedState {
	var r0 *InputTextDeactivatedState
	return r0
}

func (self *InputTextDeactivatedState) InternalDestroy() {}

func (self *InputTextState) InternalClearFreeMemory() {}

func (self *InputTextState) InternalClearSelection() {}

func (self *InputTextState) InternalClearText() {}

func (self *InputTextState) InternalCursorAnimReset() {}

func (self *InputTextState) InternalCursorClamp() {}

func (self *InputTextState) InternalCursorPos() int32 { var r0 int32; return r0 }

func (self *InputTextState) InternalPreferredOffsetX() float32 { var r0 float32; return r0 }

func (self *InputTextState) InternalSelectionEnd() int32 { var r0 int32; return r0 }

func (self *InputTextState) InternalSelectionStart() int32 { var r0 int32; return r0 }

func (self *InputTextState) InternalHasSelection() bool { var r0 bool; return r0 }

func InternalNewInputTextState() *InputTextState { var r0 *InputTextState; return r0 }

func (self *InputTextState) InternalOnCharPressed(c uint32) {}

func (self *InputTextState) InternalOnKeyPressed(key int32) {}

func (self *InputTextState) InternalReloadUserBufAndKeepSelection() {}

func (self *InputTextState) InternalReloadUserBufAndMoveToEnd() {}

func (self *InputTextState) InternalReloadUserBufAndSelectAll() {}

func (self *InputTextState) InternalSelectAll() {}

func (self *InputTextState) InternalDestroy() {}

func InternalNewKeyOwnerData() *KeyOwnerData { var r0 *KeyOwnerData; return r0 }

func (self *KeyOwnerData) InternalDestroy() {}

func InternalNewKeyRoutingData() *KeyRoutingData { var r0 *KeyRoutingData; return r0 }

func (self *KeyRoutingData) InternalDestroy() {}

func (self *KeyRoutingTable) InternalClear() {}

func InternalNewKeyRoutingTable() *KeyRoutingTable { var r0 *KeyRoutingTable; return r0 }

func (self *KeyRoutingTable) InternalDestroy() {}

func InternalNewLastItemData() *LastItemData { var r0 *LastItemData; return r0 }

func (self *LastItemData) InternalDestroy() {}

func InternalNewListClipperData() *ListClipperData { var r0 *ListClipperData; return r0 }

func (self *ListClipperData) InternalReset(clipper *ListClipper) {}

func (self *ListClipperData) InternalDestroy() {}

func InternalListClipperRangeFromIndices(min, max int32) ListClipperRange {
	var r0 ListClipperRange
	return r0
}

func InternalListClipperRangeFromPositions(y1, y2 float32, off_min, off_max int32) ListClipperRange {
	var r0 ListClipperRange
	return r0
}

func (self *ListClipper) BeginV(items_count int32, items_height float32) {}

func (self *ListClipper) End() {}

func NewListClipper() *ListClipper { var r0 *ListClipper; return r0 }

func (self *ListClipper) IncludeItemByIndex(item_index int32) {}

func (self *ListClipper) IncludeItemsByIndex(item_begin, item_end int32) {}

func (self *ListClipper) SeekCursorForItem(item_index int32) {}

func (self *ListClipper) Step() bool { var r0 bool; return r0 }

func (self *ListClipper) Destroy() {}

func (self *MenuColumns) InternalCalcNextTotalWidth(update_offsets bool) {}

func (self *MenuColumns) InternalDeclColumns(w_icon, w_label, w_shortcut, w_mark float32) float32 {
	var r0 float32
	return r0
}

func InternalNewMenuColumns() *MenuColumns { var r0 *MenuColumns; return r0 }

func (self *MenuColumns) InternalUpdate(spacing float32, window_reappearing bool) {}

func (self *MenuColumns) InternalDestroy() {}

func InternalNewMultiSelectState() *MultiSelectState { var r0 *MultiSelectState; return r0 }

func (self *MultiSelectState) InternalDestroy() {}

func (self *MultiSelectTempData) InternalClear() {}

func (self *MultiSelectTempData) InternalClearIO() {}

func InternalNewMultiSelectTempData() *MultiSelectTempData { var r0 *MultiSelectTempData; return r0 }

func (self *MultiSelectTempData) InternalDestroy() {}

func (self *NavItemData) InternalClear() {}

func InternalNewNavItemData() *NavItemData { var r0 *NavItemData; return r0 }

func (self *NavItemData) InternalDestroy() {}

func (self *NextItemData) InternalClearFlags() {}

func InternalNewNextItemData() *NextItemData { var r0 *NextItemData; return r0 }

func (self *NextItemData) InternalDestroy() {}

func (self *NextWindowData) InternalClearFlags() {}

func InternalNewNextWindowData() *NextWindowData { var r0 *NextWindowData; return r0 }

func (self *NextWindowData) InternalDestroy() {}

func InternalNewOldColumnData() *OldColumnData { var r0 *OldColumnData; return r0 }

func (self *OldColumnData) InternalDestroy() {}

func InternalNewOldColumns() *OldColumns { var r0 *OldColumns; return r0 }

func (self *OldColumns) InternalDestroy() {}

func NewOnceUponAFrame() *OnceUponAFrame { var r0 *OnceUponAFrame; return r0 }

func (self *OnceUponAFrame) Destroy() {}

func (self *Payload) Clear() {}

func NewPayload() *Payload { var r0 *Payload; return r0 }

func (self *Payload) IsDataType(typeArg string) bool { var r0 bool; return r0 }

func (self *Payload) IsDelivery() bool { var r0 bool; return r0 }

func (self *Payload) IsPreview() bool { var r0 bool; return r0 }

func (self *Payload) Destroy() {}

func (self *PlatformIO) ClearPlatformHandlers() {}

func (self *PlatformIO) ClearRendererHandlers() {}

func NewPlatformIO() *PlatformIO { var r0 *PlatformIO; return r0 }

func (self *PlatformIO) Destroy() {}

func NewPlatformImeData() *PlatformImeData { var r0 *PlatformImeData; return r0 }

func (self *PlatformImeData) Destroy() {}

func NewPlatformMonitor() *PlatformMonitor { var r0 *PlatformMonitor; return r0 }

func (self *PlatformMonitor) Destroy() {}

func InternalNewPopupData() *PopupData { var r0 *PopupData; return r0 }

func (self *PopupData) InternalDestroy() {}

func InternalNewPtrOrIndexInt(index int32) *PtrOrIndex { var r0 *PtrOrIndex; return r0 }

func InternalNewPtrOrIndexPtr(ptr uintptr) *PtrOrIndex { var r0 *PtrOrIndex; return r0 }

func (self *PtrOrIndex) InternalDestroy() {}

func (self *SelectionBasicStorage) ApplyRequests(ms_io *MultiSelectIO) {}

func (self *SelectionBasicStorage) Clear() {}

func (self *SelectionBasicStorage) Contains(id ID) bool { var r0 bool; return r0 }

func (self *SelectionBasicStorage) StorageIdFromIndex(idx int32) ID { var r0 ID; return r0 }

func NewSelectionBasicStorage() *SelectionBasicStorage { var r0 *SelectionBasicStorage; return r0 }

func (self *SelectionBasicStorage) SetItemSelected(id ID, selected bool) {}

func (self *SelectionBasicStorage) Swap(r *SelectionBasicStorage) {}

func (self *SelectionBasicStorage) Destroy() {}

func (self *SelectionExternalStorage) ApplyRequests(ms_io *MultiSelectIO) {}

func NewSelectionExternalStorage() *SelectionExternalStorage {
	var r0 *SelectionExternalStorage
	return r0
}

func (self *SelectionExternalStorage) Destroy() {}

func InternalNewSettingsHandler() *SettingsHandler { var r0 *SettingsHandler; return r0 }

func (self *SettingsHandler) InternalDestroy() {}

func InternalNewStackLevelInfo() *StackLevelInfo { var r0 *StackLevelInfo; return r0 }

func (self *StackLevelInfo) InternalDestroy() {}

func NewStoragePairFloat(_key ID, _val float32) *StoragePair { var r0 *StoragePair; return r0 }

func NewStoragePairInt(_key ID, _val int32) *StoragePair { var r0 *StoragePair; return r0 }

func NewStoragePairPtr(_key ID, _val uintptr) *StoragePair { var r0 *StoragePair; return r0 }

func (self *StoragePair) Destroy() {}

func (self *Storage) BuildSortByKey() {}

func (self *Storage) Clear() {}

func (self *Storage) BoolV(key ID, default_val bool) bool { var r0 bool; return r0 }

func (self *Storage) BoolRefV(key ID, default_val bool) *bool { var r0 *bool; return r0 }

func (self *Storage) FloatV(key ID, default_val float32) float32 { var r0 float32; return r0 }

func (self *Storage) FloatRefV(key ID, default_val float32) *float32 { var r0 *float32; return r0 }

func (self *Storage) IntV(key ID, default_val int32) int32 { var r0 int32; return r0 }

func (self *Storage) IntRefV(key ID, default_val int32) *int32 { var r0 *int32; return r0 }

func (self *Storage) VoidPtr(key ID) uintptr { var r0 uintptr; return r0 }

func (self *Storage) SetAllInt(val int32) {}

func (self *Storage) SetBool(key ID, val bool) {}

func (self *Storage) SetFloat(key ID, val float32) {}

func (self *Storage) SetInt(key ID, val int32) {}

func (self *Storage) SetVoidPtr(key ID, val uintptr) {}

func InternalNewStyleModFloat(idx StyleVar, v float32) *StyleMod { var r0 *StyleMod; return r0 }

func InternalNewStyleModInt(idx StyleVar, v int32) *StyleMod { var r0 *StyleMod; return r0 }

func InternalNewStyleModVec2(idx StyleVar, v Vec2) *StyleMod { var r0 *StyleMod; return r0 }

func (self *StyleMod) InternalDestroy() {}

func (self *StyleVarInfo) InternalVarPtr(parent uintptr) uintptr { var r0 uintptr; return r0 }

func NewStyle() *Style { var r0 *Style; return r0 }

func (self *Style) ScaleAllSizes(scale_factor float32) {}

func (self *Style) Destroy() {}

func InternalNewTabBar() *TabBar { var r0 *TabBar; return r0 }

func (self *TabBar) InternalDestroy() {}

func InternalNewTabItem() *TabItem { var r0 *TabItem; return r0 }

func (self *TabItem) InternalDestroy() {}

func InternalNewTableColumnSettings() *TableColumnSettings { var r0 *TableColumnSettings; return r0 }

func (self *TableColumnSettings) InternalDestroy() {}

func NewTableColumnSortSpecs() *TableColumnSortSpecs { var r0 *TableColumnSortSpecs; return r0 }

func (self *TableColumnSortSpecs) Destroy() {}

func InternalNewTableColumn() *TableColumn { var r0 *TableColumn; return r0 }

func (self *TableColumn) InternalDestroy() {}

func InternalNewTableInstanceData() *TableInstanceData { var r0 *TableInstanceData; return r0 }

func (self *TableInstanceData) InternalDestroy() {}

func (self *TableSettings) InternalColumnSettings() *TableColumnSettings {
	var r0 *TableColumnSettings
	return r0
}

func InternalNewTableSettings() *TableSettings { var r0 *TableSettings; return r0 }

func (self *TableSettings) InternalDestroy() {}

func NewTableSortSpecs() *TableSortSpecs { var r0 *TableSortSpecs; return r0 }

func (self *TableSortSpecs) Destroy() {}

func InternalNewTableTempData() *TableTempData { var r0 *TableTempData; return r0 }

func (self *TableTempData) InternalDestroy() {}

func InternalNewTable() *Table { var r0 *Table; return r0 }

func (self *Table) InternalDestroy() {}

func NewTextBuffer() *TextBuffer { var r0 *TextBuffer; return r0 }

func (self *TextBuffer) AppendV(str, str_end string) {}

func (self *TextBuffer) Begin() string { var r0 string; return r0 }

func (self *TextBuffer) Cstr() string { var r0 string; return r0 }

func (self *TextBuffer) Clear() {}

func (self *TextBuffer) Destroy() {}

func (self *TextBuffer) Empty() bool { var r0 bool; return r0 }

func (self *TextBuffer) End() string { var r0 string; return r0 }

func (self *TextBuffer) Reserve(capacity int32) {}

func (self *TextBuffer) Resize(size int32) {}

func (self *TextBuffer) Size() int32 { var r0 int32; return r0 }

func (self *TextFilter) Build() {}

func (self *TextFilter) Clear() {}

func (self *TextFilter) DrawV(label string, width float32) bool { var r0 bool; return r0 }

func NewTextFilter(default_filter string) *TextFilter { var r0 *TextFilter; return r0 }

func (self *TextFilter) IsActive() bool { var r0 bool; return r0 }

func (self *TextFilter) PassFilterV(text string) bool { var r0 bool; return r0 }

func (self *TextFilter) Destroy() {}

func (self *TextIndex) InternalAppend(base string, old_size, new_size int32) {}

func (self *TextIndex) InternalClear() {}

func (self *TextIndex) InternalGetlinebegin(base string, n int32) string { var r0 string; return r0 }

func (self *TextIndex) InternalGetlineend(base string, n int32) string { var r0 string; return r0 }

func (self *TextIndex) InternalSize() int32 { var r0 int32; return r0 }

func NewTextRangeNil() *TextRange { var r0 *TextRange; return r0 }

func NewTextRangeStr(_b, _e string) *TextRange { var r0 *TextRange; return r0 }

func (self *TextRange) Destroy() {}

func (self *TextRange) Empty() bool { var r0 bool; return r0 }

func (self *TypingSelectState) InternalClear() {}

func InternalNewTypingSelectState() *TypingSelectState { var r0 *TypingSelectState; return r0 }

func (self *TypingSelectState) InternalDestroy() {}

func (self *ViewportP) InternalCalcWorkRectPos(inset_min Vec2) Vec2 { var r0 Vec2; return r0 }

func (self *ViewportP) InternalCalcWorkRectSize(inset_min, inset_max Vec2) Vec2 {
	var r0 Vec2
	return r0
}

func (self *ViewportP) InternalClearRequestFlags() {}

func (self *ViewportP) InternalBuildWorkRect() Rect { var r0 Rect; return r0 }

func (self *ViewportP) InternalMainRect() Rect { var r0 Rect; return r0 }

func (self *ViewportP) InternalWorkRect() Rect { var r0 Rect; return r0 }

func InternalNewViewportP() *ViewportP { var r0 *ViewportP; return r0 }

func (self *ViewportP) InternalUpdateWorkRect() {}

func (self *ViewportP) InternalDestroy() {}

func (self *Viewport) Center() Vec2 { var r0 Vec2; return r0 }

func (self *Viewport) WorkCenter() Vec2 { var r0 Vec2; return r0 }

func NewViewport() *Viewport { var r0 *Viewport; return r0 }

func (self *Viewport) Destroy() {}

func NewWindowClass() *WindowClass { var r0 *WindowClass; return r0 }

func (self *WindowClass) Destroy() {}

func (self *WindowSettings) InternalName() string { var r0 string; return r0 }

func InternalNewWindowSettings() *WindowSettings { var r0 *WindowSettings; return r0 }

func (self *WindowSettings) InternalDestroy() {}

func (self *Window) InternalIDFromPos(p_abs Vec2) ID { var r0 ID; return r0 }

func (self *Window) InternalIDFromRectangle(r_abs Rect) ID { var r0 ID; return r0 }

func (self *Window) InternalIDInt(n int32) ID { var r0 ID; return r0 }

func (self *Window) InternalIDPtr(ptr uintptr) ID { var r0 ID; return r0 }

func (self *Window) InternalIDStrV(str, str_end string) ID { var r0 ID; return r0 }

func InternalNewWindow(context *Context, name string) *Window { var r0 *Window; return r0 }

func (self *Window) InternalMenuBarRect() Rect { var r0 Rect; return r0 }

func (self *Window) InternalRect() Rect { var r0 Rect; return r0 }

func (self *Window) InternalTitleBarRect() Rect { var r0 Rect; return r0 }

func (self *Window) InternalDestroy() {}

func (self *Rect) InternalAddRect(r Rect) {}

func (self *Rect) InternalAddVec2(p Vec2) {}

func (self *Rect) InternalAsVec4() *Vec4 { var r0 *Vec4; return r0 }

func (self *Rect) InternalClipWith(r Rect) {}

func (self *Rect) InternalClipWithFull(r Rect) {}

func (self *Rect) InternalContainsWithPad(p, pad Vec2) bool { var r0 bool; return r0 }

func (self *Rect) InternalContainsRect(r Rect) bool { var r0 bool; return r0 }

func (self *Rect) InternalContainsVec2(p Vec2) bool { var r0 bool; return r0 }

func (self *Rect) InternalExpandFloat(amount float32) {}

func (self *Rect) InternalExpandVec2(amount Vec2) {}

func (self *Rect) InternalFloor() {}

func (self *Rect) InternalArea() float32 { var r0 float32; return r0 }

func (self *Rect) InternalBL() Vec2 { var r0 Vec2; return r0 }

func (self *Rect) InternalBR() Vec2 { var r0 Vec2; return r0 }

func (self *Rect) InternalCenter() Vec2 { var r0 Vec2; return r0 }

func (self *Rect) InternalHeight() float32 { var r0 float32; return r0 }

func (self *Rect) InternalSize() Vec2 { var r0 Vec2; return r0 }

func (self *Rect) InternalTL() Vec2 { var r0 Vec2; return r0 }

func (self *Rect) InternalTR() Vec2 { var r0 Vec2; return r0 }

func (self *Rect) InternalWidth() float32 { var r0 float32; return r0 }

func (self *Rect) InternalIsInverted() bool { var r0 bool; return r0 }

func (self *Rect) InternalOverlaps(r Rect) bool { var r0 bool; return r0 }

func (self *Rect) InternalToVec4() Vec4 { var r0 Vec4; return r0 }

func (self *Rect) InternalTranslate(d Vec2) {}

func (self *Rect) InternalTranslateX(dx float32) {}

func (self *Rect) InternalTranslateY(dy float32) {}

func (self *Rect) InternalDestroy() {}

func (self *TextureData) Create(format TextureFormat, w, h int32) {}

func (self *TextureData) DestroyPixels() {}

func (self *TextureData) Pitch() int32 { var r0 int32; return r0 }

func (self *TextureData) Pixels() uintptr { var r0 uintptr; return r0 }

func (self *TextureData) PixelsAt(x, y int32) uintptr { var r0 uintptr; return r0 }

func (self *TextureData) SizeInBytes() int32 { var r0 int32; return r0 }

func (self *TextureData) TexID() TextureID { var r0 TextureID; return r0 }

func (self *TextureData) TexRef() TextureRef { var r0 TextureRef; return r0 }

func NewTextureData() *TextureData { var r0 *TextureData; return r0 }

func (self *TextureData) SetStatus(status TextureStatus) {}

func (self *TextureData) SetTexID(tex_id TextureID) {}

func (self *TextureData) Destroy() {}

func (self *TextureRef) TexID() TextureID { var r0 TextureID; return r0 }

func NewTextureRefNil() *TextureRef { var r0 *TextureRef; return r0 }

func NewTextureRefTextureID(tex_id TextureID) *TextureRef { var r0 *TextureRef; return r0 }

func (self *TextureRef) Destroy() {}

func InternalNewVec1Float(_x float32) *Vec1 { var r0 *Vec1; return r0 }

func InternalNewVec1Nil() *Vec1 { var r0 *Vec1; return r0 }

func (self *Vec1) InternalDestroy() {}

func (self *Vec2) Destroy() {}

func InternalNewVec2iInt(_x, _y int32) *Vec2i { var r0 *Vec2i; return r0 }

func InternalNewVec2iNil() *Vec2i { var r0 *Vec2i; return r0 }

func (self *Vec2i) InternalDestroy() {}

func NewVec4Float(_x, _y, _z, _w float32) *Vec4 { var r0 *Vec4; return r0 }

func NewVec4Nil() *Vec4 { var r0 *Vec4; return r0 }

func (self *Vec4) Destroy() {}

func AcceptDragDropPayloadV(typeArg string, flags DragDropFlags) *Payload { var r0 *Payload; return r0 }

func InternalActivateItemByID(id ID) {}

func InternalAddContextHook(context *Context, hook *ContextHook) ID { var r0 ID; return r0 }

func InternalAddSettingsHandler(handler *SettingsHandler) {}

func ArrowButton(str_id string, dir Dir) bool { var r0 bool; return r0 }

func InternalArrowButtonExV(str_id string, dir Dir, size_arg Vec2, flags ButtonFlags) bool {
	var r0 bool
	return r0
}

func InternalBeginBoxSelect(scope_rect Rect, window *Window, box_select_id ID, ms_flags MultiSelectFlags) bool {
	var r0 bool
	return r0
}

func InternalBeginChildEx(name string, id ID, size_arg Vec2, child_flags ChildFlags, window_flags WindowFlags) bool {
	var r0 bool
	return r0
}

func BeginChildIDV(id ID, size Vec2, child_flags ChildFlags, window_flags WindowFlags) bool {
	var r0 bool
	return r0
}

func BeginChildStrV(str_id string, size Vec2, child_flags ChildFlags, window_flags WindowFlags) bool {
	var r0 bool
	return r0
}

func InternalBeginColumnsV(str_id string, count int32, flags OldColumnFlags) {}

func BeginComboV(label, preview_value string, flags ComboFlags) bool { var r0 bool; return r0 }

func InternalBeginComboPopup(popup_id ID, bb Rect, flags ComboFlags) bool { var r0 bool; return r0 }

func InternalBeginComboPreview() bool { var r0 bool; return r0 }

func InternalBeginDisabledOverrideReenable() {}

func InternalBeginDockableDragDropSource(window *Window) {}

func InternalBeginDockableDragDropTarget(window *Window) {}

func InternalBeginDocked(window *Window, p_open *bool) {}

func BeginDragDropSourceV(flags DragDropFlags) bool { var r0 bool; return r0 }

func BeginDragDropTarget() bool { var r0 bool; return r0 }

func InternalBeginDragDropTargetCustom(bb Rect, id ID) bool { var r0 bool; return r0 }

func InternalBeginDragDropTargetViewportV(viewport *Viewport, p_bb *Rect) bool {
	var r0 bool
	return r0
}

func InternalBeginErrorTooltip() bool { var r0 bool; return r0 }

func BeginItemTooltip() bool { var r0 bool; return r0 }

func BeginListBoxV(label string, size Vec2) bool { var r0 bool; return r0 }

func BeginMainMenuBar() bool { var r0 bool; return r0 }

func InternalBeginMenuExV(label, icon string, enabled bool) bool { var r0 bool; return r0 }

func BeginMultiSelectV(flags MultiSelectFlags, selection_size, items_count int32) *MultiSelectIO {
	var r0 *MultiSelectIO
	return r0
}

func BeginPopupV(str_id string, flags WindowFlags) bool { var r0 bool; return r0 }

func BeginPopupContextItemV(str_id string, popup_flags PopupFlags) bool { var r0 bool; return r0 }

func BeginPopupContextVoidV(str_id string, popup_flags PopupFlags) bool { var r0 bool; return r0 }

func BeginPopupContextWindowV(str_id string, popup_flags PopupFlags) bool { var r0 bool; return r0 }

func InternalBeginPopupEx(id ID, extra_window_flags WindowFlags) bool { var r0 bool; return r0 }

func InternalBeginPopupMenuEx(id ID, label string, extra_window_flags WindowFlags) bool {
	var r0 bool
	return r0
}

func BeginPopupModalV(name string, p_open *bool, flags WindowFlags) bool { var r0 bool; return r0 }

func BeginTabBarV(str_id string, flags TabBarFlags) bool { var r0 bool; return r0 }

func InternalBeginTabBarEx(tab_bar *TabBar, bb Rect, flags TabBarFlags) bool { var r0 bool; return r0 }

func BeginTabItemV(label string, p_open *bool, flags TabItemFlags) bool { var r0 bool; return r0 }

func BeginTableV(str_id string, columns int32, flags TableFlags, outer_size Vec2, inner_width float32) bool {
	var r0 bool
	return r0
}

func InternalBeginTableExV(name string, id ID, columns_count int32, flags TableFlags, outer_size Vec2, inner_width float32) bool {
	var r0 bool
	return r0
}

func InternalBeginTooltipEx(tooltip_flags TooltipFlags, extra_window_flags WindowFlags) bool {
	var r0 bool
	return r0
}

func InternalBeginTooltipHidden() bool { var r0 bool; return r0 }

func InternalBeginViewportSideBar(name string, viewport *Viewport, dir Dir, size float32, window_flags WindowFlags) bool {
	var r0 bool
	return r0
}

func InternalBringWindowToDisplayBack(window *Window) {}

func InternalBringWindowToDisplayBehind(window, above_window *Window) {}

func InternalBringWindowToDisplayFront(window *Window) {}

func InternalBringWindowToFocusFront(window *Window) {}

func InternalButtonBehaviorV(bb Rect, id ID, out_hovered, out_held *bool, flags ButtonFlags) bool {
	var r0 bool
	return r0
}

func InternalButtonExV(label string, size_arg Vec2, flags ButtonFlags) bool { var r0 bool; return r0 }

func InternalCalcClipRectVisibleItemsY(clip_rect Rect, pos Vec2, items_height float32, out_visible_start, out_visible_end *int32) {
}

func InternalCalcItemSize(size Vec2, default_w, default_h float32) Vec2 { var r0 Vec2; return r0 }

func InternalCalcRoundingFlagsForRectInRect(r_in, r_outer Rect, threshold float32) DrawFlags {
	var r0 DrawFlags
	return r0
}

func CalcTextSizeV(text string, hide_text_after_double_hash bool, wrap_width float32) Vec2 {
	var r0 Vec2
	return r0
}

func InternalCalcTypematicRepeatAmount(t0, t1, repeat_delay, repeat_rate float32) int32 {
	var r0 int32
	return r0
}

func InternalCalcWindowNextAutoFitSize(window *Window) Vec2 { var r0 Vec2; return r0 }

func InternalCalcWrapWidthForPos(pos Vec2, wrap_pos_x float32) float32 { var r0 float32; return r0 }

func InternalCallContextHooks(context *Context, typeArg ContextHookType) {}

func CheckboxFlagsIntPtr(label string, flags *int32, flags_value int32) bool { var r0 bool; return r0 }

func InternalCheckboxFlagsS64Ptr(label string, flags *int64, flags_value int64) bool {
	var r0 bool
	return r0
}

func InternalCheckboxFlagsU64Ptr(label string, flags *uint64, flags_value uint64) bool {
	var r0 bool
	return r0
}

func CheckboxFlagsUintPtr(label string, flags *uint32, flags_value uint32) bool {
	var r0 bool
	return r0
}

func InternalClearActiveID() {}

func InternalClearDragDrop() {}

func InternalClearIniSettings() {}

func InternalClearWindowSettings(name string) {}

func InternalCloseButton(id ID, pos Vec2) bool { var r0 bool; return r0 }

func InternalClosePopupToLevel(remaining int32, restore_focus_to_window_under_popup bool) {}

func InternalClosePopupsExceptModals() {}

func InternalClosePopupsOverWindow(ref_window *Window, restore_focus_to_window_under_popup bool) {}

func InternalCollapseButton(id ID, pos Vec2, dock_node *DockNode) bool { var r0 bool; return r0 }

func CollapsingHeaderBoolPtrV(label string, p_visible *bool, flags TreeNodeFlags) bool {
	var r0 bool
	return r0
}

func CollapsingHeaderTreeNodeFlagsV(label string, flags TreeNodeFlags) bool { var r0 bool; return r0 }

func ColorButtonV(desc_id string, col Vec4, flags ColorEditFlags, size Vec2) bool {
	var r0 bool
	return r0
}

func ColorConvertFloat4ToU32(in Vec4) uint32 { var r0 uint32; return r0 }

func ColorConvertHSVtoRGB(h, s, v float32, out_r, out_g, out_b *float32) {}

func ColorConvertRGBtoHSV(r, g, b float32, out_h, out_s, out_v *float32) {}

func ColorConvertU32ToFloat4(in uint32) Vec4 { var r0 Vec4; return r0 }

func ColorEdit3V(label string, col *[3]float32, flags ColorEditFlags) bool { var r0 bool; return r0 }

func ColorEdit4V(label string, col *[4]float32, flags ColorEditFlags) bool { var r0 bool; return r0 }

func InternalColorEditOptionsPopup(col *float32, flags ColorEditFlags) {}

func ColorPicker3V(label string, col *[3]float32, flags ColorEditFlags) bool { var r0 bool; return r0 }

func ColorPicker4V(label string, col *[4]float32, flags ColorEditFlags, ref_col *float32) bool {
	var r0 bool
	return r0
}

func InternalColorPickerOptionsPopup(ref_col *float32, flags ColorEditFlags) {}

func InternalColorTooltip(text string, col *float32, flags ColorEditFlags) {}

func ColumnsV(count int32, id string, borders bool) {}

func ComboStrV(label string, current_item *int32, items_separated_by_zeros string, popup_max_height_in_items int32) bool {
	var r0 bool
	return r0
}

func ComboStrarrV(label string, current_item *int32, items []string, items_count, popup_max_height_in_items int32) bool {
	var r0 bool
	return r0
}

func InternalConvertSingleModFlagToKey(key Key) Key { var r0 Key; return r0 }

func CreateContextV(shared_font_atlas *FontAtlas) *Context { var r0 *Context; return r0 }

func InternalCreateNewWindowSettings(name string) *WindowSettings { var r0 *WindowSettings; return r0 }

func InternalDataTypeApplyFromTextV(buf string, data_type DataType, p_data uintptr, format string, p_data_when_empty uintptr) bool {
	var r0 bool
	return r0
}

func InternalDataTypeApplyOp(data_type DataType, op int32, output, arg_1, arg_2 uintptr) {}

func InternalDataTypeClamp(data_type DataType, p_data, p_min, p_max uintptr) bool {
	var r0 bool
	return r0
}

func InternalDataTypeCompare(data_type DataType, arg_1, arg_2 uintptr) int32 { var r0 int32; return r0 }

func InternalDataTypeFormatString(buf string, buf_size int32, data_type DataType, p_data uintptr, format string) int32 {
	var r0 int32
	return r0
}

func InternalDataTypeGetInfo(data_type DataType) *DataTypeInfo { var r0 *DataTypeInfo; return r0 }

func InternalDataTypeIsZero(data_type DataType, p_data uintptr) bool { var r0 bool; return r0 }

func InternalDebugAllocHook(info *DebugAllocInfo, frame_count int32, ptr uintptr, size uint64) {}

func InternalDebugBreakButton(label, description_of_location string) bool { var r0 bool; return r0 }

func InternalDebugBreakButtonTooltip(keyboard_only bool, description_of_location string) {}

func InternalDebugBreakClearData() {}

func DebugCheckVersionAndDataLayout(version_str string, sz_io, sz_style, sz_vec2, sz_vec4, sz_drawvert, sz_drawidx uint64) bool {
	var r0 bool
	return r0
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

func InternalDockBuilderAddNodeV(node_id ID, flags DockNodeFlags) ID { var r0 ID; return r0 }

func InternalDockBuilderCopyWindowSettings(src_name, dst_name string) {}

func InternalDockBuilderDockWindow(window_name string, node_id ID) {}

func InternalDockBuilderFinish(node_id ID) {}

func InternalDockBuilderGetCentralNode(node_id ID) *DockNode { var r0 *DockNode; return r0 }

func InternalDockBuilderGetNode(node_id ID) *DockNode { var r0 *DockNode; return r0 }

func InternalDockBuilderRemoveNode(node_id ID) {}

func InternalDockBuilderRemoveNodeChildNodes(node_id ID) {}

func InternalDockBuilderRemoveNodeDockedWindowsV(node_id ID, clear_settings_refs bool) {}

func InternalDockBuilderSetNodePos(node_id ID, pos Vec2) {}

func InternalDockBuilderSetNodeSize(node_id ID, size Vec2) {}

func InternalDockBuilderSplitNode(node_id ID, split_dir Dir, size_ratio_for_node_at_dir float32, out_id_at_dir, out_id_at_opposite_dir *ID) ID {
	var r0 ID
	return r0
}

func InternalDockContextCalcDropPosForDocking(target *Window, target_node *DockNode, payload_window *Window, payload_node *DockNode, split_dir Dir, split_outer bool, out_pos *Vec2) bool {
	var r0 bool
	return r0
}

func InternalDockContextClearNodes(ctx *Context, root_id ID, clear_settings_refs bool) {}

func InternalDockContextEndFrame(ctx *Context) {}

func InternalDockContextFindNodeByID(ctx *Context, id ID) *DockNode { var r0 *DockNode; return r0 }

func InternalDockContextGenNodeID(ctx *Context) ID { var r0 ID; return r0 }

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

func InternalDockNodeBeginAmendTabBar(node *DockNode) bool { var r0 bool; return r0 }

func InternalDockNodeEndAmendTabBar() {}

func InternalDockNodeGetDepth(node *DockNode) int32 { var r0 int32; return r0 }

func InternalDockNodeGetRootNode(node *DockNode) *DockNode { var r0 *DockNode; return r0 }

func InternalDockNodeGetWindowMenuButtonId(node *DockNode) ID { var r0 ID; return r0 }

func InternalDockNodeIsInHierarchyOf(node, parent *DockNode) bool { var r0 bool; return r0 }

func InternalDockNodeWindowMenuHandlerDefault(ctx *Context, node *DockNode, tab_bar *TabBar) {}

func DockSpaceV(dockspace_id ID, size Vec2, flags DockNodeFlags, window_class *WindowClass) ID {
	var r0 ID
	return r0
}

func DockSpaceOverViewportV(dockspace_id ID, viewport *Viewport, flags DockNodeFlags, window_class *WindowClass) ID {
	var r0 ID
	return r0
}

func InternalDragBehavior(id ID, data_type DataType, p_v uintptr, v_speed float32, p_min, p_max uintptr, format string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func DragFloatV(label string, v *float32, v_speed, v_min, v_max float32, format string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func DragFloat2V(label string, v *[2]float32, v_speed, v_min, v_max float32, format string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func DragFloat3V(label string, v *[3]float32, v_speed, v_min, v_max float32, format string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func DragFloat4V(label string, v *[4]float32, v_speed, v_min, v_max float32, format string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func DragFloatRange2V(label string, v_current_min, v_current_max *float32, v_speed, v_min, v_max float32, format, format_max string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func DragIntV(label string, v *int32, v_speed float32, v_min, v_max int32, format string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func DragInt2V(label string, v *[2]int32, v_speed float32, v_min, v_max int32, format string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func DragInt3V(label string, v *[3]int32, v_speed float32, v_min, v_max int32, format string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func DragInt4V(label string, v *[4]int32, v_speed float32, v_min, v_max int32, format string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func DragIntRange2V(label string, v_current_min, v_current_max *int32, v_speed float32, v_min, v_max int32, format, format_max string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func DragScalarV(label string, data_type DataType, p_data uintptr, v_speed float32, p_min, p_max uintptr, format string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func DragScalarNV(label string, data_type DataType, p_data uintptr, components int32, v_speed float32, p_min, p_max uintptr, format string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func InternalEndBoxSelect(scope_rect Rect, ms_flags MultiSelectFlags) {}

func InternalEndColumns() {}

func EndCombo() {}

func InternalEndComboPreview() {}

func InternalEndDisabledOverrideReenable() {}

func EndDragDropSource() {}

func EndDragDropTarget() {}

func InternalEndErrorTooltip() {}

func EndFrame() {}

func EndMainMenuBar() {}

func EndMultiSelect() *MultiSelectIO { var r0 *MultiSelectIO; return r0 }

func InternalErrorCheckEndFrameFinalizeErrorTooltip() {}

func InternalErrorCheckUsingSetCursorPosToExtendParentBoundaries() {}

func InternalErrorLog(msg string) bool { var r0 bool; return r0 }

func InternalErrorRecoveryStoreState(state_out *ErrorRecoveryState) {}

func InternalErrorRecoveryTryToRecoverState(state_in *ErrorRecoveryState) {}

func InternalErrorRecoveryTryToRecoverWindowState(state_in *ErrorRecoveryState) {}

func InternalFindBestWindowPosForPopup(window *Window) Vec2 { var r0 Vec2; return r0 }

func InternalFindBestWindowPosForPopupEx(ref_pos, size Vec2, last_dir *Dir, r_outer, r_avoid Rect, policy PopupPositionPolicy) Vec2 {
	var r0 Vec2
	return r0
}

func InternalFindBlockingModal(window *Window) *Window { var r0 *Window; return r0 }

func InternalFindBottomMostVisibleWindowWithinBeginStack(window *Window) *Window {
	var r0 *Window
	return r0
}

func InternalFindHoveredViewportFromPlatformWindowStack(mouse_platform_pos Vec2) *ViewportP {
	var r0 *ViewportP
	return r0
}

func InternalFindOrCreateColumns(window *Window, id ID) *OldColumns { var r0 *OldColumns; return r0 }

func InternalFindRenderedTextEndV(text string) string { var r0 string; return r0 }

func InternalFindSettingsHandler(type_name string) *SettingsHandler {
	var r0 *SettingsHandler
	return r0
}

func FindViewportByID(id ID) *Viewport { var r0 *Viewport; return r0 }

func FindViewportByPlatformHandle(platform_handle uintptr) *Viewport { var r0 *Viewport; return r0 }

func InternalFindWindowByID(id ID) *Window { var r0 *Window; return r0 }

func InternalFindWindowByName(name string) *Window { var r0 *Window; return r0 }

func InternalFindWindowDisplayIndex(window *Window) int32 { var r0 int32; return r0 }

func InternalFindWindowSettingsByID(id ID) *WindowSettings { var r0 *WindowSettings; return r0 }

func InternalFindWindowSettingsByWindow(window *Window) *WindowSettings {
	var r0 *WindowSettings
	return r0
}

func InternalFixupKeyChord(key_chord KeyChord) KeyChord { var r0 KeyChord; return r0 }

func InternalFocusItem() {}

func InternalFocusTopMostWindowUnderOne(under_this_window, ignore_window *Window, filter_viewport *Viewport, flags FocusRequestFlags) {
}

func InternalFocusWindowV(window *Window, flags FocusRequestFlags) {}

func InternalGcAwakeTransientWindowBuffers(window *Window) {}

func InternalGcCompactTransientMiscBuffers() {}

func InternalGcCompactTransientWindowBuffers(window *Window) {}

func InternalActiveID() ID { var r0 ID; return r0 }

func BackgroundDrawListV(viewport *Viewport) *DrawList { var r0 *DrawList; return r0 }

func InternalBoxSelectState(id ID) *BoxSelectState { var r0 *BoxSelectState; return r0 }

func ClipboardText() string { var r0 string; return r0 }

func ColorU32ColV(idx Col, alpha_mul float32) uint32 { var r0 uint32; return r0 }

func ColorU32U32V(col uint32, alpha_mul float32) uint32 { var r0 uint32; return r0 }

func ColorU32Vec4(col Vec4) uint32 { var r0 uint32; return r0 }

func ColumnIndex() int32 { var r0 int32; return r0 }

func InternalColumnNormFromOffset(columns *OldColumns, offset float32) float32 {
	var r0 float32
	return r0
}

func ColumnOffsetV(column_index int32) float32 { var r0 float32; return r0 }

func InternalColumnOffsetFromNorm(columns *OldColumns, offset_norm float32) float32 {
	var r0 float32
	return r0
}

func ColumnWidthV(column_index int32) float32 { var r0 float32; return r0 }

func ColumnsCount() int32 { var r0 int32; return r0 }

func InternalColumnsID(str_id string, count int32) ID { var r0 ID; return r0 }

func CurrentContext() *Context { var r0 *Context; return r0 }

func InternalCurrentFocusScope() ID { var r0 ID; return r0 }

func InternalCurrentTabBar() *TabBar { var r0 *TabBar; return r0 }

func InternalCurrentTable() *Table { var r0 *Table; return r0 }

func InternalCurrentWindow() *Window { var r0 *Window; return r0 }

func InternalCurrentWindowRead() *Window { var r0 *Window; return r0 }

func InternalDefaultFont() *Font { var r0 *Font; return r0 }

func DragDropPayload() *Payload { var r0 *Payload; return r0 }

func CurrentDrawData() *DrawData { var r0 *DrawData; return r0 }

func CurrentDrawListSharedData() *DrawListSharedData { var r0 *DrawListSharedData; return r0 }

func InternalFocusID() ID { var r0 ID; return r0 }

func CurrentFont() *Font { var r0 *Font; return r0 }

func GetFontBaked() *FontBaked { var r0 *FontBaked; return r0 }

func InternalFontRasterizerDensity() float32 { var r0 float32; return r0 }

func FontTexUvWhitePixel() Vec2 { var r0 Vec2; return r0 }

func ForegroundDrawListViewportPtrV(viewport *Viewport) *DrawList { var r0 *DrawList; return r0 }

func InternalForegroundDrawListWindowPtr(window *Window) *DrawList { var r0 *DrawList; return r0 }

func FrameCount() int32 { var r0 int32; return r0 }

func InternalHoveredID() ID { var r0 ID; return r0 }

func InternalIDWithSeedInt(n int32, seed ID) ID { var r0 ID; return r0 }

func InternalIDWithSeedStr(str_id_begin, str_id_end string, seed ID) ID { var r0 ID; return r0 }

func IDInt(int_id int32) ID { var r0 ID; return r0 }

func IDPtr(ptr_id uintptr) ID { var r0 ID; return r0 }

func IDStr(str_id string) ID { var r0 ID; return r0 }

func IDStrStr(str_id_begin, str_id_end string) ID { var r0 ID; return r0 }

func InternalIOContextPtr(ctx *Context) *IO { var r0 *IO; return r0 }

func CurrentIO() *IO { var r0 *IO; return r0 }

func InternalInputTextState(id ID) *InputTextState { var r0 *InputTextState; return r0 }

func InternalItemFlags() ItemFlags { var r0 ItemFlags; return r0 }

func ItemID() ID { var r0 ID; return r0 }

func InternalItemStatusFlags() ItemStatusFlags { var r0 ItemStatusFlags; return r0 }

func InternalKeyChordName(key_chord KeyChord) string { var r0 string; return r0 }

func InternalKeyDataContextPtr(ctx *Context, key Key) *KeyData { var r0 *KeyData; return r0 }

func InternalKeyDataKey(key Key) *KeyData { var r0 *KeyData; return r0 }

func InternalKeyMagnitude2d(key_left, key_right, key_up, key_down Key) Vec2 { var r0 Vec2; return r0 }

func KeyName(key Key) string { var r0 string; return r0 }

func InternalKeyOwner(key Key) ID { var r0 ID; return r0 }

func InternalKeyOwnerData(ctx *Context, key Key) *KeyOwnerData { var r0 *KeyOwnerData; return r0 }

func KeyPressedAmount(key Key, repeat_delay, rate float32) int32 { var r0 int32; return r0 }

func MainViewport() *Viewport { var r0 *Viewport; return r0 }

func MouseClickedCount(button MouseButton) int32 { var r0 int32; return r0 }

func CurrentMouseCursor() MouseCursor { var r0 MouseCursor; return r0 }

func MouseDragDeltaV(button MouseButton, lock_threshold float32) Vec2 { var r0 Vec2; return r0 }

func MousePos() Vec2 { var r0 Vec2; return r0 }

func MousePosOnOpeningCurrentPopup() Vec2 { var r0 Vec2; return r0 }

func InternalMultiSelectState(id ID) *MultiSelectState { var r0 *MultiSelectState; return r0 }

func InternalNavTweakPressedAmount(axis Axis) float32 { var r0 float32; return r0 }

func InternalPlatformIOContextPtr(ctx *Context) *PlatformIO { var r0 *PlatformIO; return r0 }

func CurrentPlatformIO() *PlatformIO { var r0 *PlatformIO; return r0 }

func InternalPopupAllowedExtentRect(window *Window) Rect { var r0 Rect; return r0 }

func InternalRoundedFontSize(size float32) float32 { var r0 float32; return r0 }

func InternalShortcutRoutingData(key_chord KeyChord) *KeyRoutingData {
	var r0 *KeyRoutingData
	return r0
}

func StateStorage() *Storage { var r0 *Storage; return r0 }

func CurrentStyle() *Style { var r0 *Style; return r0 }

func StyleColorName(idx Col) string { var r0 string; return r0 }

func StyleColorVec4(idx Col) *Vec4 { var r0 *Vec4; return r0 }

func InternalStyleVarInfo(idx StyleVar) *StyleVarInfo { var r0 *StyleVarInfo; return r0 }

func Time() float64 { var r0 float64; return r0 }

func InternalTopMostAndVisiblePopupModal() *Window { var r0 *Window; return r0 }

func InternalTopMostPopupModal() *Window { var r0 *Window; return r0 }

func TreeNodeToLabelSpacing() float32 { var r0 float32; return r0 }

func InternalTypematicRepeatRate(flags InputFlags, repeat_delay, repeat_rate *float32) {}

func InternalTypingSelectRequestV(flags TypingSelectFlags) *TypingSelectRequest {
	var r0 *TypingSelectRequest
	return r0
}

func Version() string { var r0 string; return r0 }

func InternalViewportPlatformMonitor(viewport *Viewport) *PlatformMonitor {
	var r0 *PlatformMonitor
	return r0
}

func InternalWindowAlwaysWantOwnTabBar(window *Window) bool { var r0 bool; return r0 }

func WindowDockID() ID { var r0 ID; return r0 }

func InternalWindowDockNode() *DockNode { var r0 *DockNode; return r0 }

func WindowDpiScale() float32 { var r0 float32; return r0 }

func WindowDrawList() *DrawList { var r0 *DrawList; return r0 }

func InternalWindowResizeBorderID(window *Window, dir Dir) ID { var r0 ID; return r0 }

func InternalWindowResizeCornerID(window *Window, n int32) ID { var r0 ID; return r0 }

func InternalWindowScrollbarID(window *Window, axis Axis) ID { var r0 ID; return r0 }

func InternalWindowScrollbarRect(window *Window, axis Axis) Rect { var r0 Rect; return r0 }

func WindowViewport() *Viewport { var r0 *Viewport; return r0 }

func InternalImAbsFloat(x float32) float32 { var r0 float32; return r0 }

func InternalImAbsInt(x int32) int32 { var r0 int32; return r0 }

func InternalImAbsDouble(x float64) float64 { var r0 float64; return r0 }

func InternalImAlphaBlendColors(col_a, col_b uint32) uint32 { var r0 uint32; return r0 }

func InternalImBezierCubicCalc(p1, p2, p3, p4 Vec2, t float32) Vec2 { var r0 Vec2; return r0 }

func InternalImBezierCubicClosestPoint(p1, p2, p3, p4, p Vec2, num_segments int32) Vec2 {
	var r0 Vec2
	return r0
}

func InternalImBezierCubicClosestPointCasteljau(p1, p2, p3, p4, p Vec2, tess_tol float32) Vec2 {
	var r0 Vec2
	return r0
}

func InternalImBezierQuadraticCalc(p1, p2, p3 Vec2, t float32) Vec2 { var r0 Vec2; return r0 }

func InternalImBitArrayClearAllBits(arr *uint32, bitcount int32) {}

func InternalImBitArrayClearBit(arr *uint32, n int32) {}

func InternalImBitArrayGetStorageSizeInBytes(bitcount int32) uint64 { var r0 uint64; return r0 }

func InternalImBitArraySetBit(arr *uint32, n int32) {}

func InternalImBitArraySetBitRange(arr *uint32, n, n2 int32) {}

func InternalImBitArrayTestBit(arr *uint32, n int32) bool { var r0 bool; return r0 }

func InternalImCharIsBlankA(c rune) bool { var r0 bool; return r0 }

func InternalImCharIsBlankW(c uint32) bool { var r0 bool; return r0 }

func InternalImCharIsXdigitA(c rune) bool { var r0 bool; return r0 }

func InternalImClamp(v, mn, mx Vec2) Vec2 { var r0 Vec2; return r0 }

func InternalImCountSetBits(v uint32) uint32 { var r0 uint32; return r0 }

func InternalImDot(a, b Vec2) float32 { var r0 float32; return r0 }

func InternalImExponentialMovingAverage(avg, sample float32, n int32) float32 {
	var r0 float32
	return r0
}

func InternalImFileLoadToMemoryV(filename, mode string, out_file_size *uint64, padding_bytes int32) uintptr {
	var r0 uintptr
	return r0
}

func InternalImFloorFloat(f float32) float32 { var r0 float32; return r0 }

func InternalImFloorVec2(v Vec2) Vec2 { var r0 Vec2; return r0 }

func InternalImFontAtlasAddDrawListSharedData(atlas *FontAtlas, data *DrawListSharedData) {}

func InternalImFontAtlasBakedAdd(atlas *FontAtlas, font *Font, font_size, font_rasterizer_density float32, baked_id ID) *FontBaked {
	var r0 *FontBaked
	return r0
}

func InternalImFontAtlasBakedAddFontGlyph(atlas *FontAtlas, baked *FontBaked, src *FontConfig, in_glyph *FontGlyph) *FontGlyph {
	var r0 *FontGlyph
	return r0
}

func InternalImFontAtlasBakedAddFontGlyphAdvancedX(atlas *FontAtlas, baked *FontBaked, src *FontConfig, codepoint Wchar, advance_x float32) {
}

func InternalImFontAtlasBakedDiscard(atlas *FontAtlas, font *Font, baked *FontBaked) {}

func InternalImFontAtlasBakedDiscardFontGlyph(atlas *FontAtlas, font *Font, baked *FontBaked, glyph *FontGlyph) {
}

func InternalImFontAtlasBakedGetClosestMatch(atlas *FontAtlas, font *Font, font_size, font_rasterizer_density float32) *FontBaked {
	var r0 *FontBaked
	return r0
}

func InternalImFontAtlasBakedGetId(font_id ID, baked_size, rasterizer_density float32) ID {
	var r0 ID
	return r0
}

func InternalImFontAtlasBakedGetOrAdd(atlas *FontAtlas, font *Font, font_size, font_rasterizer_density float32) *FontBaked {
	var r0 *FontBaked
	return r0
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

func InternalImFontAtlasFontInitOutput(atlas *FontAtlas, font *Font) bool { var r0 bool; return r0 }

func InternalImFontAtlasFontSourceAddToFont(atlas *FontAtlas, font *Font, src *FontConfig) {}

func InternalImFontAtlasFontSourceInit(atlas *FontAtlas, src *FontConfig) bool {
	var r0 bool
	return r0
}

func InternalImFontAtlasGetFontLoaderForStbTruetype() *FontLoader { var r0 *FontLoader; return r0 }

func InternalImFontAtlasGetMouseCursorTexData(atlas *FontAtlas, cursor_type MouseCursor, out_offset, out_size *Vec2, out_uv_border, out_uv_fill [2]*Vec2) bool {
	var r0 bool
	return r0
}

func InternalImFontAtlasPackAddRectV(atlas *FontAtlas, w, h int32, overwrite_entry *FontAtlasRectEntry) FontAtlasRectId {
	var r0 FontAtlasRectId
	return r0
}

func InternalImFontAtlasPackDiscardRect(atlas *FontAtlas, id FontAtlasRectId) {}

func InternalImFontAtlasPackGetRect(atlas *FontAtlas, id FontAtlasRectId) *TextureRect {
	var r0 *TextureRect
	return r0
}

func InternalImFontAtlasPackGetRectSafe(atlas *FontAtlas, id FontAtlasRectId) *TextureRect {
	var r0 *TextureRect
	return r0
}

func InternalImFontAtlasPackInit(atlas *FontAtlas) {}

func InternalImFontAtlasRectIdGetGeneration(id FontAtlasRectId) uint32 { var r0 uint32; return r0 }

func InternalImFontAtlasRectIdGetIndex(id FontAtlasRectId) int32 { var r0 int32; return r0 }

func InternalImFontAtlasRectIdMake(index_idx, gen_idx int32) FontAtlasRectId {
	var r0 FontAtlasRectId
	return r0
}

func InternalImFontAtlasRemoveDrawListSharedData(atlas *FontAtlas, data *DrawListSharedData) {}

func InternalImFontAtlasTextureAdd(atlas *FontAtlas, w, h int32) *TextureData {
	var r0 *TextureData
	return r0
}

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

func InternalImFontAtlasTextureGetSizeEstimate(atlas *FontAtlas) Vec2i { var r0 Vec2i; return r0 }

func InternalImFontAtlasTextureGrowV(atlas *FontAtlas, old_w, old_h int32) {}

func InternalImFontAtlasTextureMakeSpace(atlas *FontAtlas) {}

func InternalImFontAtlasTextureRepack(atlas *FontAtlas, w, h int32) {}

func InternalImFontAtlasUpdateDrawListsSharedData(atlas *FontAtlas) {}

func InternalImFontAtlasUpdateDrawListsTextures(atlas *FontAtlas, old_tex, new_tex TextureRef) {}

func InternalImFontAtlasUpdateNewFrame(atlas *FontAtlas, frame_count int32, renderer_has_textures bool) {
}

func InternalImFontCalcTextSizeEx(font *Font, size, max_width, wrap_width float32, text_begin, text_end_display string, out_remaining []string, out_offset *Vec2, flags DrawTextFlags) Vec2 {
	var r0 Vec2
	return r0
}

func InternalImFontCalcWordWrapPositionExV(font *Font, size float32, text string, wrap_width float32, flags DrawTextFlags) string {
	var r0 string
	return r0
}

func InternalImFormatString(buf string, buf_size uint64, fmt string) int32 { var r0 int32; return r0 }

func InternalImFormatStringToTempBuffer(out_buf, out_buf_end []string, fmt string) {}

func InternalImHashDataV(data uintptr, data_size uint64, seed ID) ID { var r0 ID; return r0 }

func InternalImHashSkipUncontributingPrefix(label string) string { var r0 string; return r0 }

func InternalImHashStrV(data string, data_size uint64, seed ID) ID { var r0 ID; return r0 }

func InternalImInvLength(lhs Vec2, fail_value float32) float32 { var r0 float32; return r0 }

func InternalImIsFloatAboveGuaranteedIntegerPrecision(f float32) bool { var r0 bool; return r0 }

func InternalImIsPowerOfTwoInt(v int32) bool { var r0 bool; return r0 }

func InternalImIsPowerOfTwoU64(v uint64) bool { var r0 bool; return r0 }

func InternalImLengthSqrVec2(lhs Vec2) float32 { var r0 float32; return r0 }

func InternalImLengthSqrVec4(lhs Vec4) float32 { var r0 float32; return r0 }

func InternalImLerpVec2Float(a, b Vec2, t float32) Vec2 { var r0 Vec2; return r0 }

func InternalImLerpVec2Vec2(a, b, t Vec2) Vec2 { var r0 Vec2; return r0 }

func InternalImLerpVec4(a, b Vec4, t float32) Vec4 { var r0 Vec4; return r0 }

func InternalImLineClosestPoint(a, b, p Vec2) Vec2 { var r0 Vec2; return r0 }

func InternalImLinearRemapClamp(s0, s1, d0, d1, x float32) float32 { var r0 float32; return r0 }

func InternalImLinearSweep(current, target, speed float32) float32 { var r0 float32; return r0 }

func InternalImLogFloat(x float32) float32 { var r0 float32; return r0 }

func InternalImLogDouble(x float64) float64 { var r0 float64; return r0 }

func InternalImLowerBound(in_begin, in_end *StoragePair, key ID) *StoragePair {
	var r0 *StoragePair
	return r0
}

func InternalImMax(lhs, rhs Vec2) Vec2 { var r0 Vec2; return r0 }

func InternalImMemdup(src uintptr, size uint64) uintptr { var r0 uintptr; return r0 }

func InternalImMin(lhs, rhs Vec2) Vec2 { var r0 Vec2; return r0 }

func InternalImModPositive(a, b int32) int32 { var r0 int32; return r0 }

func InternalImMul(lhs, rhs Vec2) Vec2 { var r0 Vec2; return r0 }

func InternalImParseFormatFindEnd(format string) string { var r0 string; return r0 }

func InternalImParseFormatFindStart(format string) string { var r0 string; return r0 }

func InternalImParseFormatPrecision(format string, default_value int32) int32 {
	var r0 int32
	return r0
}

func InternalImParseFormatSanitizeForPrinting(fmt_in, fmt_out string, fmt_out_size uint64) {}

func InternalImParseFormatSanitizeForScanning(fmt_in, fmt_out string, fmt_out_size uint64) string {
	var r0 string
	return r0
}

func InternalImParseFormatTrimDecorations(format, buf string, buf_size uint64) string {
	var r0 string
	return r0
}

func InternalImPowFloat(x, y float32) float32 { var r0 float32; return r0 }

func InternalImPowDouble(x, y float64) float64 { var r0 float64; return r0 }

func InternalImRotate(v Vec2, cos_a, sin_a float32) Vec2 { var r0 Vec2; return r0 }

func InternalImRound64(f float32) float32 { var r0 float32; return r0 }

func InternalImRsqrtFloat(x float32) float32 { var r0 float32; return r0 }

func InternalImRsqrtDouble(x float64) float64 { var r0 float64; return r0 }

func InternalImSaturate(f float32) float32 { var r0 float32; return r0 }

func InternalImSignFloat(x float32) float32 { var r0 float32; return r0 }

func InternalImSignDouble(x float64) float64 { var r0 float64; return r0 }

func InternalImStrSkipBlank(str string) string { var r0 string; return r0 }

func InternalImStrTrimBlanks(str string) {}

func InternalImStrbol(buf_mid_line, buf_begin string) string { var r0 string; return r0 }

func InternalImStrchrRange(str_begin, str_end string, c rune) string { var r0 string; return r0 }

func InternalImStrdup(str string) string { var r0 string; return r0 }

func InternalImStrdupcpy(dst string, p_dst_size *uint64, str string) string { var r0 string; return r0 }

func InternalImStreolRange(str, str_end string) string { var r0 string; return r0 }

func InternalImStricmp(str1, str2 string) int32 { var r0 int32; return r0 }

func InternalImStristr(haystack, haystack_end, needle, needle_end string) string {
	var r0 string
	return r0
}

func InternalImStrlenW(str *Wchar) int32 { var r0 int32; return r0 }

func InternalImStrncpy(dst, src string, count uint64) {}

func InternalImStrnicmp(str1, str2 string, count uint64) int32 { var r0 int32; return r0 }

func InternalImTextCalcWordWrapNextLineStartV(text string, flags DrawTextFlags) string {
	var r0 string
	return r0
}

func InternalImTextCharFromUtf8(out_char *uint32, in_text, in_text_end string) int32 {
	var r0 int32
	return r0
}

func InternalImTextCharToUtf8(out_buf *[5]rune, c uint32) int32 { var r0 int32; return r0 }

func InternalImTextCountCharsFromUtf8(in_text, in_text_end string) int32 { var r0 int32; return r0 }

func InternalImTextCountLines(in_text, in_text_end string) int32 { var r0 int32; return r0 }

func InternalImTextCountUtf8BytesFromChar(in_text, in_text_end string) int32 { var r0 int32; return r0 }

func InternalImTextCountUtf8BytesFromStr(in_text, in_text_end *Wchar) int32 { var r0 int32; return r0 }

func InternalImTextFindPreviousUtf8Codepoint(in_text_start, in_text_curr string) string {
	var r0 string
	return r0
}

func InternalImTextStrFromUtf8V(out_buf *Wchar, out_buf_size int32, in_text, in_text_end string, in_remaining []string) int32 {
	var r0 int32
	return r0
}

func InternalImTextStrToUtf8(out_buf string, out_buf_size int32, in_text, in_text_end *Wchar) int32 {
	var r0 int32
	return r0
}

func InternalImTextureDataGetFormatBytesPerPixel(format TextureFormat) int32 { var r0 int32; return r0 }

func InternalImTextureDataGetFormatName(format TextureFormat) string { var r0 string; return r0 }

func InternalImTextureDataGetStatusName(status TextureStatus) string { var r0 string; return r0 }

func InternalImToUpper(c rune) rune { var r0 rune; return r0 }

func InternalImTriangleArea(a, b, c Vec2) float32 { var r0 float32; return r0 }

func InternalImTriangleBarycentricCoords(a, b, c, p Vec2, out_u, out_v, out_w *float32) {}

func InternalImTriangleClosestPoint(a, b, c, p Vec2) Vec2 { var r0 Vec2; return r0 }

func InternalImTriangleContainsPoint(a, b, c, p Vec2) bool { var r0 bool; return r0 }

func InternalImTriangleIsClockwise(a, b, c Vec2) bool { var r0 bool; return r0 }

func InternalImTrunc64(f float32) float32 { var r0 float32; return r0 }

func InternalImTruncFloat(f float32) float32 { var r0 float32; return r0 }

func InternalImTruncVec2(v Vec2) Vec2 { var r0 Vec2; return r0 }

func InternalImUpperPowerOfTwo(v int32) int32 { var r0 int32; return r0 }

func ImageV(tex_ref TextureRef, image_size, uv0, uv1 Vec2) {}

func ImageButtonV(str_id string, tex_ref TextureRef, image_size, uv0, uv1 Vec2, bg_col, tint_col Vec4) bool {
	var r0 bool
	return r0
}

func InternalImageButtonExV(id ID, tex_ref TextureRef, image_size, uv0, uv1 Vec2, bg_col, tint_col Vec4, flags ButtonFlags) bool {
	var r0 bool
	return r0
}

func ImageWithBgV(tex_ref TextureRef, image_size, uv0, uv1 Vec2, bg_col, tint_col Vec4) {}

func InternalInitialize() {}

func InputDoubleV(label string, v *float64, step, step_fast float64, format string, flags InputTextFlags) bool {
	var r0 bool
	return r0
}

func InputFloatV(label string, v *float32, step, step_fast float32, format string, flags InputTextFlags) bool {
	var r0 bool
	return r0
}

func InputFloat2V(label string, v *[2]float32, format string, flags InputTextFlags) bool {
	var r0 bool
	return r0
}

func InputFloat3V(label string, v *[3]float32, format string, flags InputTextFlags) bool {
	var r0 bool
	return r0
}

func InputFloat4V(label string, v *[4]float32, format string, flags InputTextFlags) bool {
	var r0 bool
	return r0
}

func InputIntV(label string, v *int32, step, step_fast int32, flags InputTextFlags) bool {
	var r0 bool
	return r0
}

func InputInt2V(label string, v *[2]int32, flags InputTextFlags) bool { var r0 bool; return r0 }

func InputInt3V(label string, v *[3]int32, flags InputTextFlags) bool { var r0 bool; return r0 }

func InputInt4V(label string, v *[4]int32, flags InputTextFlags) bool { var r0 bool; return r0 }

func InputScalarV(label string, data_type DataType, p_data, p_step, p_step_fast uintptr, format string, flags InputTextFlags) bool {
	var r0 bool
	return r0
}

func InputScalarNV(label string, data_type DataType, p_data uintptr, components int32, p_step, p_step_fast uintptr, format string, flags InputTextFlags) bool {
	var r0 bool
	return r0
}

func InternalInputTextDeactivateHook(id ID) {}

func InvisibleButtonV(str_id string, size Vec2, flags ButtonFlags) bool { var r0 bool; return r0 }

func InternalIsActiveIdUsingNavDir(dir Dir) bool { var r0 bool; return r0 }

func InternalIsAliasKey(key Key) bool { var r0 bool; return r0 }

func IsAnyMouseDown() bool { var r0 bool; return r0 }

func InternalIsClippedEx(bb Rect, id ID) bool { var r0 bool; return r0 }

func InternalIsDragDropActive() bool { var r0 bool; return r0 }

func InternalIsDragDropPayloadBeingAccepted() bool { var r0 bool; return r0 }

func InternalIsGamepadKey(key Key) bool { var r0 bool; return r0 }

func InternalIsItemActiveAsInputText() bool { var r0 bool; return r0 }

func IsItemClickedV(mouse_button MouseButton) bool { var r0 bool; return r0 }

func IsItemHoveredV(flags HoveredFlags) bool { var r0 bool; return r0 }

func InternalIsKeyChordPressedInputFlagsV(key_chord KeyChord, flags InputFlags, owner_id ID) bool {
	var r0 bool
	return r0
}

func IsKeyChordPressed(key_chord KeyChord) bool { var r0 bool; return r0 }

func InternalIsKeyDownID(key Key, owner_id ID) bool { var r0 bool; return r0 }

func IsKeyDown(key Key) bool { var r0 bool; return r0 }

func IsKeyPressedBoolV(key Key, repeat bool) bool { var r0 bool; return r0 }

func InternalIsKeyPressedInputFlagsV(key Key, flags InputFlags, owner_id ID) bool {
	var r0 bool
	return r0
}

func InternalIsKeyReleasedID(key Key, owner_id ID) bool { var r0 bool; return r0 }

func IsKeyReleased(key Key) bool { var r0 bool; return r0 }

func InternalIsKeyboardKey(key Key) bool { var r0 bool; return r0 }

func InternalIsLRModKey(key Key) bool { var r0 bool; return r0 }

func InternalIsLegacyKey(key Key) bool { var r0 bool; return r0 }

func IsMouseClickedBoolV(button MouseButton, repeat bool) bool { var r0 bool; return r0 }

func InternalIsMouseClickedInputFlagsV(button MouseButton, flags InputFlags, owner_id ID) bool {
	var r0 bool
	return r0
}

func InternalIsMouseDoubleClickedID(button MouseButton, owner_id ID) bool { var r0 bool; return r0 }

func IsMouseDoubleClicked(button MouseButton) bool { var r0 bool; return r0 }

func InternalIsMouseDownID(button MouseButton, owner_id ID) bool { var r0 bool; return r0 }

func IsMouseDown(button MouseButton) bool { var r0 bool; return r0 }

func InternalIsMouseDragPastThresholdV(button MouseButton, lock_threshold float32) bool {
	var r0 bool
	return r0
}

func IsMouseDraggingV(button MouseButton, lock_threshold float32) bool { var r0 bool; return r0 }

func IsMouseHoveringRectV(r_min, r_max Vec2, clip bool) bool { var r0 bool; return r0 }

func InternalIsMouseKey(key Key) bool { var r0 bool; return r0 }

func IsMousePosValidV(mouse_pos *Vec2) bool { var r0 bool; return r0 }

func IsMouseReleasedWithDelay(button MouseButton, delay float32) bool { var r0 bool; return r0 }

func InternalIsMouseReleasedID(button MouseButton, owner_id ID) bool { var r0 bool; return r0 }

func IsMouseReleased(button MouseButton) bool { var r0 bool; return r0 }

func InternalIsNamedKey(key Key) bool { var r0 bool; return r0 }

func InternalIsNamedKeyOrMod(key Key) bool { var r0 bool; return r0 }

func InternalIsPopupOpenID(id ID, popup_flags PopupFlags) bool { var r0 bool; return r0 }

func IsPopupOpenStrV(str_id string, flags PopupFlags) bool { var r0 bool; return r0 }

func IsRectVisible(size Vec2) bool { var r0 bool; return r0 }

func IsRectVisibleVec2(rect_min, rect_max Vec2) bool { var r0 bool; return r0 }

func InternalIsWindowAbove(potential_above, potential_below *Window) bool { var r0 bool; return r0 }

func InternalIsWindowChildOf(window, potential_parent *Window, popup_hierarchy, dock_hierarchy bool) bool {
	var r0 bool
	return r0
}

func InternalIsWindowContentHoverableV(window *Window, flags HoveredFlags) bool {
	var r0 bool
	return r0
}

func IsWindowDocked() bool { var r0 bool; return r0 }

func IsWindowFocusedV(flags FocusedFlags) bool { var r0 bool; return r0 }

func IsWindowHoveredV(flags HoveredFlags) bool { var r0 bool; return r0 }

func InternalIsWindowNavFocusable(window *Window) bool { var r0 bool; return r0 }

func InternalIsWindowWithinBeginStackOf(window, potential_parent *Window) bool {
	var r0 bool
	return r0
}

func InternalItemAddV(bb Rect, id ID, nav_bb *Rect, extra_flags ItemFlags) bool {
	var r0 bool
	return r0
}

func InternalItemHoverable(bb Rect, id ID, item_flags ItemFlags) bool { var r0 bool; return r0 }

func InternalItemSizeRectV(bb Rect, text_baseline_y float32) {}

func InternalItemSizeVec2V(size Vec2, text_baseline_y float32) {}

func InternalKeepAliveID(id ID) {}

func LabelText(label, fmt string) {}

func ListBoxStrarrV(label string, current_item *int32, items []string, items_count, height_in_items int32) bool {
	var r0 bool
	return r0
}

func LoadIniSettingsFromDisk(ini_filename string) {}

func LoadIniSettingsFromMemoryV(ini_data string, ini_size uint64) {}

func InternalLocalizeGetMsg(key LocKey) string { var r0 string; return r0 }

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

func MemAlloc(size uint64) uintptr { var r0 uintptr; return r0 }

func MemFree(ptr uintptr) {}

func InternalMenuItemExV(label, icon, shortcut string, selected, enabled bool) bool {
	var r0 bool
	return r0
}

func MenuItemBoolV(label, shortcut string, selected, enabled bool) bool { var r0 bool; return r0 }

func MenuItemBoolPtrV(label, shortcut string, p_selected *bool, enabled bool) bool {
	var r0 bool
	return r0
}

func InternalMouseButtonToKey(button MouseButton) Key { var r0 Key; return r0 }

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

func InternalNavMoveRequestButNoResultYet() bool { var r0 bool; return r0 }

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

func PopItemFlag() {}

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

func PushIDPtr(ptr_id uintptr) {}

func PushIDStrStr(str_id_begin, str_id_end string) {}

func PushItemFlag(option ItemFlags, enabled bool) {}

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

func RadioButtonIntPtr(label string, v *int32, v_button int32) bool { var r0 bool; return r0 }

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

func SaveIniSettingsToMemoryV(out_ini_size *uint64) string { var r0 string; return r0 }

func InternalScaleWindowsInViewport(viewport *ViewportP, scale float32) {}

func InternalScrollToBringRectIntoView(window *Window, rect Rect) {}

func InternalScrollToItemV(flags ScrollFlags) {}

func InternalScrollToRectV(window *Window, rect Rect, flags ScrollFlags) {}

func InternalScrollToRectExV(window *Window, rect Rect, flags ScrollFlags) Vec2 {
	var r0 Vec2
	return r0
}

func InternalScrollbar(axis Axis) {}

func InternalScrollbarExV(bb Rect, id ID, axis Axis, p_scroll_v *int64, avail_v, contents_v int64, draw_rounding_flags DrawFlags) bool {
	var r0 bool
	return r0
}

func SelectableBoolV(label string, selected bool, flags SelectableFlags, size Vec2) bool {
	var r0 bool
	return r0
}

func SelectableBoolPtrV(label string, p_selected *bool, flags SelectableFlags, size Vec2) bool {
	var r0 bool
	return r0
}

func InternalSeparatorExV(flags SeparatorFlags, thickness float32) {}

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

func SetDragDropPayloadV(typeArg string, data uintptr, sz uint64, cond Cond) bool {
	var r0 bool
	return r0
}

func InternalSetFocusID(id ID, window *Window) {}

func InternalSetFontRasterizerDensity(rasterizer_density float32) {}

func InternalSetHoveredID(id ID) {}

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

func InternalSetScrollXWindowPtr(window *Window, scroll_x float32) {}

func InternalSetScrollYWindowPtr(window *Window, scroll_y float32) {}

func InternalSetShortcutRouting(key_chord KeyChord, flags InputFlags, owner_id ID) bool {
	var r0 bool
	return r0
}

func SetStateStorage(storage *Storage) {}

func SetTabItemClosed(tab_or_docked_window_label string) {}

func InternalSetWindowClipRectBeforeSetChannel(window *Window, clip_rect Rect) {}

func SetWindowCollapsedBoolV(collapsed bool, cond Cond) {}

func SetWindowCollapsedStrV(name string, collapsed bool, cond Cond) {}

func InternalSetWindowCollapsedWindowPtrV(window *Window, collapsed bool, cond Cond) {}

func InternalSetWindowDock(window *Window, dock_id ID, cond Cond) {}

func SetWindowFocus() {}

func SetWindowFocusStr(name string) {}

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

func InternalShortcutID(key_chord KeyChord, flags InputFlags, owner_id ID) bool {
	var r0 bool
	return r0
}

func ShortcutNilV(key_chord KeyChord, flags InputFlags) bool { var r0 bool; return r0 }

func ShowAboutWindowV(p_open *bool) {}

func ShowDebugLogWindowV(p_open *bool) {}

func ShowDemoWindowV(p_open *bool) {}

func InternalShowFontAtlas(atlas *FontAtlas) {}

func ShowFontSelector(label string) {}

func ShowIDStackToolWindowV(p_open *bool) {}

func ShowMetricsWindowV(p_open *bool) {}

func ShowStyleEditorV(ref *Style) {}

func ShowStyleSelector(label string) bool { var r0 bool; return r0 }

func ShowUserGuide() {}

func InternalShrinkWidths(items *ShrinkWidthItem, count int32, width_excess, width_min float32) {}

func InternalShutdown() {}

func SliderAngleV(label string, v_rad *float32, v_degrees_min, v_degrees_max float32, format string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func InternalSliderBehavior(bb Rect, id ID, data_type DataType, p_v, p_min, p_max uintptr, format string, flags SliderFlags, out_grab_bb *Rect) bool {
	var r0 bool
	return r0
}

func SliderFloatV(label string, v *float32, v_min, v_max float32, format string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func SliderFloat2V(label string, v *[2]float32, v_min, v_max float32, format string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func SliderFloat3V(label string, v *[3]float32, v_min, v_max float32, format string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func SliderFloat4V(label string, v *[4]float32, v_min, v_max float32, format string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func SliderIntV(label string, v *int32, v_min, v_max int32, format string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func SliderInt2V(label string, v *[2]int32, v_min, v_max int32, format string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func SliderInt3V(label string, v *[3]int32, v_min, v_max int32, format string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func SliderInt4V(label string, v *[4]int32, v_min, v_max int32, format string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func SliderScalarV(label string, data_type DataType, p_data, p_min, p_max uintptr, format string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func SliderScalarNV(label string, data_type DataType, p_data uintptr, components int32, p_min, p_max uintptr, format string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func InternalSplitterBehaviorV(bb Rect, id ID, axis Axis, size1, size2 *float32, min_size1, min_size2, hover_extend, hover_visibility_delay float32, bg_col uint32) bool {
	var r0 bool
	return r0
}

func InternalStartMouseMovingWindow(window *Window) {}

func InternalStartMouseMovingWindowOrNode(window *Window, node *DockNode, undock bool) {}

func InternalStopMouseMovingWindow() {}

func StyleColorsClassicV(dst *Style) {}

func StyleColorsDarkV(dst *Style) {}

func StyleColorsLightV(dst *Style) {}

func InternalTabBarAddTab(tab_bar *TabBar, tab_flags TabItemFlags, window *Window) {}

func InternalTabBarCloseTab(tab_bar *TabBar, tab *TabItem) {}

func InternalTabBarFindByID(id ID) *TabBar { var r0 *TabBar; return r0 }

func InternalTabBarFindMostRecentlySelectedTabForActiveWindow(tab_bar *TabBar) *TabItem {
	var r0 *TabItem
	return r0
}

func InternalTabBarFindTabByID(tab_bar *TabBar, tab_id ID) *TabItem { var r0 *TabItem; return r0 }

func InternalTabBarFindTabByOrder(tab_bar *TabBar, order int32) *TabItem { var r0 *TabItem; return r0 }

func InternalTabBarGetCurrentTab(tab_bar *TabBar) *TabItem { var r0 *TabItem; return r0 }

func InternalTabBarGetTabName(tab_bar *TabBar, tab *TabItem) string { var r0 string; return r0 }

func InternalTabBarGetTabOrder(tab_bar *TabBar, tab *TabItem) int32 { var r0 int32; return r0 }

func InternalTabBarProcessReorder(tab_bar *TabBar) bool { var r0 bool; return r0 }

func InternalTabBarQueueFocusStr(tab_bar *TabBar, tab_name string) {}

func InternalTabBarQueueFocusTabItemPtr(tab_bar *TabBar, tab *TabItem) {}

func InternalTabBarQueueReorder(tab_bar *TabBar, tab *TabItem, offset int32) {}

func InternalTabBarQueueReorderFromMousePos(tab_bar *TabBar, tab *TabItem, mouse_pos Vec2) {}

func InternalTabBarRemove(tab_bar *TabBar) {}

func InternalTabBarRemoveTab(tab_bar *TabBar, tab_id ID) {}

func InternalTabItemBackground(draw_list *DrawList, bb Rect, flags TabItemFlags, col uint32) {}

func TabItemButtonV(label string, flags TabItemFlags) bool { var r0 bool; return r0 }

func InternalTabItemCalcSizeStr(label string, has_close_button_or_unsaved_marker bool) Vec2 {
	var r0 Vec2
	return r0
}

func InternalTabItemCalcSizeWindowPtr(window *Window) Vec2 { var r0 Vec2; return r0 }

func InternalTabItemEx(tab_bar *TabBar, label string, p_open *bool, flags TabItemFlags, docked_window *Window) bool {
	var r0 bool
	return r0
}

func InternalTabItemLabelAndCloseButton(draw_list *DrawList, bb Rect, flags TabItemFlags, frame_padding Vec2, label string, tab_id, close_button_id ID, is_contents_visible bool, out_just_closed, out_text_clipped *bool) {
}

func InternalTabItemSpacing(str_id string, flags TabItemFlags, width float32) {}

func TableAngledHeadersRow() {}

func InternalTableAngledHeadersRowEx(row_id ID, angle, max_label_width float32, data *TableHeaderData, data_count int32) {
}

func InternalTableBeginApplyRequests(table *Table) {}

func InternalTableBeginCell(table *Table, column_n int32) {}

func InternalTableBeginContextMenuPopup(table *Table) bool { var r0 bool; return r0 }

func InternalTableBeginInitMemory(table *Table, columns_count int32) {}

func InternalTableBeginRow(table *Table) {}

func InternalTableCalcMaxColumnWidth(table *Table, column_n int32) float32 { var r0 float32; return r0 }

func InternalTableDrawBorders(table *Table) {}

func InternalTableDrawDefaultContextMenu(table *Table, flags_for_section_to_display TableFlags) {}

func InternalTableEndCell(table *Table) {}

func InternalTableEndRow(table *Table) {}

func InternalTableFindByID(id ID) *Table { var r0 *Table; return r0 }

func InternalTableFixColumnSortDirection(table *Table, column *TableColumn) {}

func InternalTableGcCompactSettings() {}

func InternalTableGcCompactTransientBuffersTablePtr(table *Table) {}

func InternalTableGcCompactTransientBuffersTableTempDataPtr(table *TableTempData) {}

func InternalTableGetBoundSettings(table *Table) *TableSettings { var r0 *TableSettings; return r0 }

func InternalTableGetCellBgRect(table *Table, column_n int32) Rect { var r0 Rect; return r0 }

func TableGetColumnCount() int32 { var r0 int32; return r0 }

func TableGetColumnFlagsV(column_n int32) TableColumnFlags { var r0 TableColumnFlags; return r0 }

func TableGetColumnIndex() int32 { var r0 int32; return r0 }

func TableGetColumnNameIntV(column_n int32) string { var r0 string; return r0 }

func InternalTableGetColumnNameTablePtr(table *Table, column_n int32) string {
	var r0 string
	return r0
}

func InternalTableGetColumnNextSortDirection(column *TableColumn) SortDirection {
	var r0 SortDirection
	return r0
}

func InternalTableGetColumnResizeIDV(table *Table, column_n, instance_no int32) ID {
	var r0 ID
	return r0
}

func InternalTableGetColumnWidthAuto(table *Table, column *TableColumn) float32 {
	var r0 float32
	return r0
}

func InternalTableGetHeaderAngledMaxLabelWidth() float32 { var r0 float32; return r0 }

func InternalTableGetHeaderRowHeight() float32 { var r0 float32; return r0 }

func TableGetHoveredColumn() int32 { var r0 int32; return r0 }

func InternalTableGetHoveredRow() int32 { var r0 int32; return r0 }

func InternalTableGetInstanceData(table *Table, instance_no int32) *TableInstanceData {
	var r0 *TableInstanceData
	return r0
}

func InternalTableGetInstanceID(table *Table, instance_no int32) ID { var r0 ID; return r0 }

func TableGetRowIndex() int32 { var r0 int32; return r0 }

func TableGetSortSpecs() *TableSortSpecs { var r0 *TableSortSpecs; return r0 }

func TableHeader(label string) {}

func InternalTableLoadSettings(table *Table) {}

func InternalTableMergeDrawChannels(table *Table) {}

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

func TableSetColumnIndex(column_n int32) bool { var r0 bool; return r0 }

func InternalTableSetColumnSortDirection(column_n int32, sort_direction SortDirection, append_to_sort_specs bool) {
}

func InternalTableSetColumnWidth(column_n int32, width float32) {}

func InternalTableSetColumnWidthAutoAll(table *Table) {}

func InternalTableSetColumnWidthAutoSingle(table *Table, column_n int32) {}

func InternalTableSettingsAddSettingsHandler() {}

func InternalTableSettingsCreate(id ID, columns_count int32) *TableSettings {
	var r0 *TableSettings
	return r0
}

func InternalTableSettingsFindByID(id ID) *TableSettings { var r0 *TableSettings; return r0 }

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

func InternalTempInputIsActive(id ID) bool { var r0 bool; return r0 }

func InternalTempInputScalarV(bb Rect, id ID, label string, data_type DataType, p_data uintptr, format string, p_clamp_min, p_clamp_max uintptr) bool {
	var r0 bool
	return r0
}

func InternalTempInputText(bb Rect, id ID, label, buf string, buf_size int32, flags InputTextFlags) bool {
	var r0 bool
	return r0
}

func InternalTestKeyOwner(key Key, owner_id ID) bool { var r0 bool; return r0 }

func InternalTestShortcutRouting(key_chord KeyChord, owner_id ID) bool { var r0 bool; return r0 }

func InternalTextAligned(align_x, size_x float32, fmt string) {}

func TextColored(col Vec4, fmt string) {}

func InternalTextExV(text string, flags TextFlags) {}

func TextLink(label string) bool { var r0 bool; return r0 }

func TextLinkOpenURLV(label, url string) bool { var r0 bool; return r0 }

func TextUnformattedV(text string) {}

func InternalTranslateWindowsInViewport(viewport *ViewportP, old_pos, new_pos, old_size, new_size Vec2) {
}

func InternalTreeNodeBehaviorV(id ID, flags TreeNodeFlags, label, label_end string) bool {
	var r0 bool
	return r0
}

func InternalTreeNodeDrawLineToChildNode(target_pos Vec2) {}

func InternalTreeNodeDrawLineToTreePop(data *TreeNodeStackData) {}

func TreeNodeExPtr(ptr_id uintptr, flags TreeNodeFlags, fmt string) bool { var r0 bool; return r0 }

func TreeNodeExStrV(label string, flags TreeNodeFlags) bool { var r0 bool; return r0 }

func TreeNodeExStrStr(str_id string, flags TreeNodeFlags, fmt string) bool { var r0 bool; return r0 }

func InternalTreeNodeGetOpen(storage_id ID) bool { var r0 bool; return r0 }

func InternalTreeNodeSetOpen(storage_id ID, open bool) {}

func InternalTreeNodeUpdateNextOpen(storage_id ID, flags TreeNodeFlags) bool { var r0 bool; return r0 }

func TreeNodePtr(ptr_id uintptr, fmt string) bool { var r0 bool; return r0 }

func TreeNodeStrStr(str_id, fmt string) bool { var r0 bool; return r0 }

func InternalTreePushOverrideID(id ID) {}

func TreePushPtr(ptr_id uintptr) {}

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

func VSliderFloatV(label string, size Vec2, v *float32, v_min, v_max float32, format string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func VSliderIntV(label string, size Vec2, v *int32, v_min, v_max int32, format string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func VSliderScalarV(label string, size Vec2, data_type DataType, p_data, p_min, p_max uintptr, format string, flags SliderFlags) bool {
	var r0 bool
	return r0
}

func ValueBool(prefix string, b bool) {}

func ValueFloatV(prefix string, v float32, float_format string) {}

func ValueInt(prefix string, v int32) {}

func ValueUint(prefix string, v uint32) {}

func InternalWindowPosAbsToRel(window *Window, p Vec2) Vec2 { var r0 Vec2; return r0 }

func InternalWindowPosRelToAbs(window *Window, p Vec2) Vec2 { var r0 Vec2; return r0 }

func InternalWindowRectAbsToRel(window *Window, r Rect) Rect { var r0 Rect; return r0 }

func InternalWindowRectRelToAbs(window *Window, r Rect) Rect { var r0 Rect; return r0 }

func ColorHSV(h, s, v float32) Color { var r0 Color; return r0 }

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

func (self *FontAtlas) AddCustomRect(width, height int32) FontAtlasRectId {
	var r0 FontAtlasRectId
	return r0
}

func (self *FontAtlas) AddFontDefault() *Font { var r0 *Font; return r0 }

func (self *FontAtlas) AddFontFromFileTTF(filename string) *Font { var r0 *Font; return r0 }

func (self *FontAtlas) AddFontFromMemoryCompressedBase85TTF(compressed_font_data_base85 string) *Font {
	var r0 *Font
	return r0
}

func (self *FontAtlas) AddFontFromMemoryCompressedTTF(compressed_font_data uintptr, compressed_font_data_size int32) *Font {
	var r0 *Font
	return r0
}

func (self *FontAtlas) AddFontFromMemoryTTF(font_data uintptr, font_data_size int32) *Font {
	var r0 *Font
	return r0
}

func (self *FontGlyphRangesBuilder) AddText(text string) {}

func (self *Font) CalcTextSizeA(size, max_width, wrap_width float32, text_begin string) Vec2 {
	var r0 Vec2
	return r0
}

func (self *Font) FontBaked(font_size float32) *FontBaked { var r0 *FontBaked; return r0 }

func (self *Font) RenderChar(draw_list *DrawList, size float32, pos Vec2, col uint32, c Wchar) {}

func (self *Font) RenderText(draw_list *DrawList, size float32, pos Vec2, col uint32, clip_rect Vec4, text_begin string) {
}

func (self *IO) SetKeyEventNativeData(key Key, native_keycode, native_scancode int32) {}

func (self *InputTextCallbackData) InsertChars(pos int32, text string) {}

func (self *ListClipper) Begin(items_count int32) {}

func (self *Storage) Bool(key ID) bool { var r0 bool; return r0 }

func (self *Storage) BoolRef(key ID) *bool { var r0 *bool; return r0 }

func (self *Storage) Float(key ID) float32 { var r0 float32; return r0 }

func (self *Storage) FloatRef(key ID) *float32 { var r0 *float32; return r0 }

func (self *Storage) Int(key ID) int32 { var r0 int32; return r0 }

func (self *Storage) IntRef(key ID) *int32 { var r0 *int32; return r0 }

func (self *TextBuffer) Append(str string) {}

func (self *TextFilter) Draw() bool { var r0 bool; return r0 }

func (self *TextFilter) PassFilter(text string) bool { var r0 bool; return r0 }

func (self *Window) InternalIDStr(str string) ID { var r0 ID; return r0 }

func AcceptDragDropPayload(typeArg string) *Payload { var r0 *Payload; return r0 }

func InternalArrowButtonEx(str_id string, dir Dir, size_arg Vec2) bool { var r0 bool; return r0 }

func BeginChildID(id ID) bool { var r0 bool; return r0 }

func InternalBeginColumns(str_id string, count int32) {}

func BeginCombo(label, preview_value string) bool { var r0 bool; return r0 }

func BeginDragDropSource() bool { var r0 bool; return r0 }

func InternalBeginDragDropTargetViewport(viewport *Viewport) bool { var r0 bool; return r0 }

func InternalBeginMenuEx(label, icon string) bool { var r0 bool; return r0 }

func BeginMultiSelect(flags MultiSelectFlags) *MultiSelectIO { var r0 *MultiSelectIO; return r0 }

func BeginPopupContextItem() bool { var r0 bool; return r0 }

func BeginPopupContextVoid() bool { var r0 bool; return r0 }

func BeginPopupContextWindow() bool { var r0 bool; return r0 }

func BeginPopupModal(name string) bool { var r0 bool; return r0 }

func InternalBeginTableEx(name string, id ID, columns_count int32) bool { var r0 bool; return r0 }

func InternalButtonBehavior(bb Rect, id ID, out_hovered, out_held *bool) bool { var r0 bool; return r0 }

func InternalButtonEx(label string) bool { var r0 bool; return r0 }

func CalcTextSize(text string) Vec2 { var r0 Vec2; return r0 }

func CollapsingHeaderBoolPtr(label string, p_visible *bool) bool { var r0 bool; return r0 }

func ColorButton(desc_id string, col Vec4) bool { var r0 bool; return r0 }

func ColorEdit3(label string, col *[3]float32) bool { var r0 bool; return r0 }

func ColorEdit4(label string, col *[4]float32) bool { var r0 bool; return r0 }

func ColorPicker3(label string, col *[3]float32) bool { var r0 bool; return r0 }

func ColorPicker4(label string, col *[4]float32) bool { var r0 bool; return r0 }

func Columns() {}

func ComboStr(label string, current_item *int32, items_separated_by_zeros string) bool {
	var r0 bool
	return r0
}

func ComboStrarr(label string, current_item *int32, items []string, items_count int32) bool {
	var r0 bool
	return r0
}

func CreateContext() *Context { var r0 *Context; return r0 }

func InternalDataTypeApplyFromText(buf string, data_type DataType, p_data uintptr, format string) bool {
	var r0 bool
	return r0
}

func InternalDebugDrawCursorPos() {}

func InternalDebugDrawItemRect() {}

func InternalDebugDrawLineExtents() {}

func InternalDebugNodeTexture(tex *TextureData, int_id int32) {}

func DestroyContext() {}

func InternalDockBuilderAddNode() ID { var r0 ID; return r0 }

func InternalDockBuilderRemoveNodeDockedWindows(node_id ID) {}

func InternalDockContextProcessUndockWindow(ctx *Context, window *Window) {}

func DockSpace(dockspace_id ID) ID { var r0 ID; return r0 }

func DockSpaceOverViewport() ID { var r0 ID; return r0 }

func DragFloat2(label string, v *[2]float32) bool { var r0 bool; return r0 }

func DragFloat3(label string, v *[3]float32) bool { var r0 bool; return r0 }

func DragFloat4(label string, v *[4]float32) bool { var r0 bool; return r0 }

func DragFloatRange2(label string, v_current_min, v_current_max *float32) bool {
	var r0 bool
	return r0
}

func DragInt2(label string, v *[2]int32) bool { var r0 bool; return r0 }

func DragInt3(label string, v *[3]int32) bool { var r0 bool; return r0 }

func DragInt4(label string, v *[4]int32) bool { var r0 bool; return r0 }

func DragIntRange2(label string, v_current_min, v_current_max *int32) bool { var r0 bool; return r0 }

func DragScalar(label string, data_type DataType, p_data uintptr) bool { var r0 bool; return r0 }

func DragScalarN(label string, data_type DataType, p_data uintptr, components int32) bool {
	var r0 bool
	return r0
}

func InternalFindRenderedTextEnd(text string) string { var r0 string; return r0 }

func InternalFocusWindow(window *Window) {}

func BackgroundDrawList() *DrawList { var r0 *DrawList; return r0 }

func ColorU32Col(idx Col) uint32 { var r0 uint32; return r0 }

func ColorU32U32(col uint32) uint32 { var r0 uint32; return r0 }

func ColumnOffset() float32 { var r0 float32; return r0 }

func ColumnWidth() float32 { var r0 float32; return r0 }

func ForegroundDrawListViewportPtr() *DrawList { var r0 *DrawList; return r0 }

func MouseDragDelta() Vec2 { var r0 Vec2; return r0 }

func InternalTypingSelectRequest() *TypingSelectRequest { var r0 *TypingSelectRequest; return r0 }

func InternalImFileLoadToMemory(filename, mode string) uintptr { var r0 uintptr; return r0 }

func InternalImFontAtlasPackAddRect(atlas *FontAtlas, w, h int32) FontAtlasRectId {
	var r0 FontAtlasRectId
	return r0
}

func InternalImFontAtlasTextureGrow(atlas *FontAtlas) {}

func InternalImFontCalcWordWrapPositionEx(font *Font, size float32, text string, wrap_width float32) string {
	var r0 string
	return r0
}

func InternalImHashData(data uintptr, data_size uint64) ID { var r0 ID; return r0 }

func InternalImHashStr(data string) ID { var r0 ID; return r0 }

func InternalImTextCalcWordWrapNextLineStart(text string) string { var r0 string; return r0 }

func InternalImTextStrFromUtf8(out_buf *Wchar, out_buf_size int32, in_text, in_text_end string) int32 {
	var r0 int32
	return r0
}

func ImageButton(str_id string, tex_ref TextureRef, image_size Vec2) bool { var r0 bool; return r0 }

func InternalImageButtonEx(id ID, tex_ref TextureRef, image_size, uv0, uv1 Vec2, bg_col, tint_col Vec4) bool {
	var r0 bool
	return r0
}

func ImageWithBg(tex_ref TextureRef, image_size Vec2) {}

func InputDouble(label string, v *float64) bool { var r0 bool; return r0 }

func InputFloat2(label string, v *[2]float32) bool { var r0 bool; return r0 }

func InputFloat3(label string, v *[3]float32) bool { var r0 bool; return r0 }

func InputFloat4(label string, v *[4]float32) bool { var r0 bool; return r0 }

func InputInt2(label string, v *[2]int32) bool { var r0 bool; return r0 }

func InputInt3(label string, v *[3]int32) bool { var r0 bool; return r0 }

func InputInt4(label string, v *[4]int32) bool { var r0 bool; return r0 }

func InputScalar(label string, data_type DataType, p_data uintptr) bool { var r0 bool; return r0 }

func InputScalarN(label string, data_type DataType, p_data uintptr, components int32) bool {
	var r0 bool
	return r0
}

func InternalInputTextEx(label, hint, buf string, buf_size int32, size_arg Vec2, flags InputTextFlags) bool {
	var r0 bool
	return r0
}

func InvisibleButton(str_id string, size Vec2) bool { var r0 bool; return r0 }

func InternalIsKeyChordPressedInputFlags(key_chord KeyChord, flags InputFlags) bool {
	var r0 bool
	return r0
}

func IsKeyPressedBool(key Key) bool { var r0 bool; return r0 }

func InternalIsKeyPressedInputFlags(key Key, flags InputFlags) bool { var r0 bool; return r0 }

func IsMouseClickedBool(button MouseButton) bool { var r0 bool; return r0 }

func InternalIsMouseClickedInputFlags(button MouseButton, flags InputFlags) bool {
	var r0 bool
	return r0
}

func InternalIsMouseDragPastThreshold(button MouseButton) bool { var r0 bool; return r0 }

func IsMouseDragging(button MouseButton) bool { var r0 bool; return r0 }

func IsMouseHoveringRect(r_min, r_max Vec2) bool { var r0 bool; return r0 }

func IsMousePosValid() bool { var r0 bool; return r0 }

func IsPopupOpenStr(str_id string) bool { var r0 bool; return r0 }

func InternalIsWindowContentHoverable(window *Window) bool { var r0 bool; return r0 }

func InternalItemAdd(bb Rect, id ID) bool { var r0 bool; return r0 }

func InternalItemSizeRect(bb Rect) {}

func InternalItemSizeVec2(size Vec2) {}

func ListBoxStrarr(label string, current_item *int32, items []string, items_count int32) bool {
	var r0 bool
	return r0
}

func LoadIniSettingsFromMemory(ini_data string) {}

func InternalLogRenderedText(ref_pos *Vec2, text string) {}

func InternalLogToBuffer() {}

func LogToClipboard() {}

func LogToFile() {}

func LogToTTY() {}

func InternalMenuItemEx(label, icon string) bool { var r0 bool; return r0 }

func MenuItemBoolPtr(label, shortcut string, p_selected *bool) bool { var r0 bool; return r0 }

func InternalOpenPopupEx(id ID) {}

func OpenPopupOnItemClick() {}

func OpenPopupID(id ID) {}

func PlotHistogramFloatPtr(label string, values *float32, values_count int32) {}

func PlotLinesFloatPtr(label string, values *float32, values_count int32) {}

func PopStyleColor() {}

func PopStyleVar() {}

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

func SaveIniSettingsToMemory() string { var r0 string; return r0 }

func InternalScrollToItem() {}

func InternalScrollToRect(window *Window, rect Rect) {}

func InternalScrollToRectEx(window *Window, rect Rect) Vec2 { var r0 Vec2; return r0 }

func InternalScrollbarEx(bb Rect, id ID, axis Axis, p_scroll_v *int64, avail_v, contents_v int64) bool {
	var r0 bool
	return r0
}

func SelectableBoolPtr(label string, p_selected *bool) bool { var r0 bool; return r0 }

func InternalSeparatorEx(flags SeparatorFlags) {}

func SetAllocatorFunctions(alloc_func MemAllocFunc, free_func MemFreeFunc) {}

func SetDragDropPayload(typeArg string, data uintptr, sz uint64) bool { var r0 bool; return r0 }

func InternalSetKeyOwner(key Key, owner_id ID) {}

func InternalSetKeyOwnersForKeyChord(key KeyChord, owner_id ID) {}

func SetNextItemShortcut(key_chord KeyChord) {}

func SetNextWindowCollapsed(collapsed bool) {}

func SetNextWindowDockID(dock_id ID) {}

func SetNextWindowPos(pos Vec2) {}

func SetNextWindowSizeConstraints(size_min, size_max Vec2) {}

func SetScrollFromPosXFloat(local_x float32) {}

func SetScrollFromPosYFloat(local_y float32) {}

func SetWindowCollapsedBool(collapsed bool) {}

func SetWindowCollapsedStr(name string, collapsed bool) {}

func InternalSetWindowCollapsedWindowPtr(window *Window, collapsed bool) {}

func SetWindowPosStr(name string, pos Vec2) {}

func SetWindowPosVec2(pos Vec2) {}

func InternalSetWindowPosWindowPtr(window *Window, pos Vec2) {}

func SetWindowSizeStr(name string, size Vec2) {}

func SetWindowSizeVec2(size Vec2) {}

func InternalSetWindowSizeWindowPtr(window *Window, size Vec2) {}

func Shortcut(key_chord KeyChord) bool { var r0 bool; return r0 }

func ShowAboutWindow() {}

func ShowDebugLogWindow() {}

func ShowDemoWindow() {}

func ShowIDStackToolWindow() {}

func ShowMetricsWindow() {}

func ShowStyleEditor() {}

func SliderAngle(label string, v_rad *float32) bool { var r0 bool; return r0 }

func SliderFloat2(label string, v *[2]float32, v_min, v_max float32) bool { var r0 bool; return r0 }

func SliderFloat3(label string, v *[3]float32, v_min, v_max float32) bool { var r0 bool; return r0 }

func SliderFloat4(label string, v *[4]float32, v_min, v_max float32) bool { var r0 bool; return r0 }

func SliderInt2(label string, v *[2]int32, v_min, v_max int32) bool { var r0 bool; return r0 }

func SliderInt3(label string, v *[3]int32, v_min, v_max int32) bool { var r0 bool; return r0 }

func SliderInt4(label string, v *[4]int32, v_min, v_max int32) bool { var r0 bool; return r0 }

func SliderScalar(label string, data_type DataType, p_data, p_min, p_max uintptr) bool {
	var r0 bool
	return r0
}

func SliderScalarN(label string, data_type DataType, p_data uintptr, components int32, p_min, p_max uintptr) bool {
	var r0 bool
	return r0
}

func InternalSplitterBehavior(bb Rect, id ID, axis Axis, size1, size2 *float32, min_size1, min_size2 float32) bool {
	var r0 bool
	return r0
}

func StyleColorsClassic() {}

func StyleColorsDark() {}

func StyleColorsLight() {}

func TabItemButton(label string) bool { var r0 bool; return r0 }

func TableGetColumnFlags() TableColumnFlags { var r0 TableColumnFlags; return r0 }

func TableGetColumnNameInt() string { var r0 string; return r0 }

func InternalTableGetColumnResizeID(table *Table, column_n int32) ID { var r0 ID; return r0 }

func InternalTableOpenContextMenu() {}

func TableSetBgColor(target TableBgTarget, color uint32) {}

func InternalTempInputScalar(bb Rect, id ID, label string, data_type DataType, p_data uintptr, format string) bool {
	var r0 bool
	return r0
}

func InternalTextEx(text string) {}

func TextLinkOpenURL(label string) bool { var r0 bool; return r0 }

func InternalTreeNodeBehavior(id ID, flags TreeNodeFlags, label string) bool { var r0 bool; return r0 }

func VSliderFloat(label string, size Vec2, v *float32, v_min, v_max float32) bool {
	var r0 bool
	return r0
}

func VSliderInt(label string, size Vec2, v *int32, v_min, v_max int32) bool { var r0 bool; return r0 }

func VSliderScalar(label string, size Vec2, data_type DataType, p_data, p_min, p_max uintptr) bool {
	var r0 bool
	return r0
}

func ValueFloat(prefix string, v float32) {}

func (self BitVector) SetStorage(v vectors.Vector[uint32]) {}

func (self *BitVector) Storage() vectors.Vector[uint32] { var r0 vectors.Vector[uint32]; return r0 }

func (self *Color) Value() Vec4 { var r0 Vec4; return r0 }

func (self DrawChannel) SetCmdBuffer(v vectors.Vector[DrawCmd]) {}

func (self DrawChannel) SetIdxBuffer(v vectors.Vector[DrawIdx]) {}

func (self *DrawChannel) CmdBuffer() vectors.Vector[DrawCmd] {
	var r0 vectors.Vector[DrawCmd]
	return r0
}

func (self *DrawChannel) IdxBuffer() vectors.Vector[DrawIdx] {
	var r0 vectors.Vector[DrawIdx]
	return r0
}

func (self DrawCmd) SetClipRect(v Vec4) {}

func (self DrawCmd) SetTexRef(v TextureRef) {}

func (self DrawCmd) SetVtxOffset(v uint32) {}

func (self DrawCmd) SetIdxOffset(v uint32) {}

func (self DrawCmd) SetElemCount(v uint32) {}

func (self DrawCmd) SetUserCallback(v DrawCallback) {}

func (self DrawCmd) SetUserCallbackData(v uintptr) {}

func (self DrawCmd) SetUserCallbackDataSize(v int32) {}

func (self DrawCmd) SetUserCallbackDataOffset(v int32) {}

func (self *DrawCmd) ClipRect() Vec4 { var r0 Vec4; return r0 }

func (self *DrawCmd) TexRef() TextureRef { var r0 TextureRef; return r0 }

func (self *DrawCmd) VtxOffset() uint32 { var r0 uint32; return r0 }

func (self *DrawCmd) IdxOffset() uint32 { var r0 uint32; return r0 }

func (self *DrawCmd) ElemCount() uint32 { var r0 uint32; return r0 }

func (self *DrawCmd) UserCallback() DrawCallback { var r0 DrawCallback; return r0 }

func (self *DrawCmd) UserCallbackData() uintptr { var r0 uintptr; return r0 }

func (self *DrawCmd) UserCallbackDataSize() int32 { var r0 int32; return r0 }

func (self *DrawCmd) UserCallbackDataOffset() int32 { var r0 int32; return r0 }

func (self DrawCmdHeader) SetClipRect(v Vec4) {}

func (self DrawCmdHeader) SetTexRef(v TextureRef) {}

func (self DrawCmdHeader) SetVtxOffset(v uint32) {}

func (self *DrawCmdHeader) ClipRect() Vec4 { var r0 Vec4; return r0 }

func (self *DrawCmdHeader) TexRef() TextureRef { var r0 TextureRef; return r0 }

func (self *DrawCmdHeader) VtxOffset() uint32 { var r0 uint32; return r0 }

func (self DrawData) SetValid(v bool) {}

func (self DrawData) SetCmdListsCount(v int32) {}

func (self DrawData) SetTotalIdxCount(v int32) {}

func (self DrawData) SetTotalVtxCount(v int32) {}

func (self DrawData) SetDisplayPos(v Vec2) {}

func (self DrawData) SetDisplaySize(v Vec2) {}

func (self DrawData) SetFramebufferScale(v Vec2) {}

func (self DrawData) SetOwnerViewport(v *Viewport) {}

func (self *DrawData) Valid() bool { var r0 bool; return r0 }

func (self *DrawData) CmdListsCount() int32 { var r0 int32; return r0 }

func (self *DrawData) TotalIdxCount() int32 { var r0 int32; return r0 }

func (self *DrawData) TotalVtxCount() int32 { var r0 int32; return r0 }

func (self *DrawData) CmdLists() vectors.Vector[DrawList] { var r0 vectors.Vector[DrawList]; return r0 }

func (self *DrawData) DisplayPos() Vec2 { var r0 Vec2; return r0 }

func (self *DrawData) DisplaySize() Vec2 { var r0 Vec2; return r0 }

func (self *DrawData) FramebufferScale() Vec2 { var r0 Vec2; return r0 }

func (self *DrawData) OwnerViewport() *Viewport { var r0 *Viewport; return r0 }

func (self *DrawData) Textures() vectors.Vector[TextureData] {
	var r0 vectors.Vector[TextureData]
	return r0
}

func (self *DrawDataBuilder) Layers() [2]vectors.Vector[DrawList] {
	var r0 [2]vectors.Vector[DrawList]
	return r0
}

func (self *DrawDataBuilder) LayerData1() vectors.Vector[DrawList] {
	var r0 vectors.Vector[DrawList]
	return r0
}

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

func (self *DrawList) CmdBuffer() vectors.Vector[DrawCmd] { var r0 vectors.Vector[DrawCmd]; return r0 }

func (self *DrawList) IdxBuffer() vectors.Vector[DrawIdx] { var r0 vectors.Vector[DrawIdx]; return r0 }

func (self *DrawList) VtxBuffer() vectors.Vector[DrawVert] {
	var r0 vectors.Vector[DrawVert]
	return r0
}

func (self *DrawList) Flags() DrawListFlags { var r0 DrawListFlags; return r0 }

func (self *DrawList) VtxCurrentIdx() uint32 { var r0 uint32; return r0 }

func (self *DrawList) Data() *DrawListSharedData { var r0 *DrawListSharedData; return r0 }

func (self *DrawList) VtxWritePtr() *DrawVert { var r0 *DrawVert; return r0 }

func (self *DrawList) IdxWritePtr() *DrawIdx { var r0 *DrawIdx; return r0 }

func (self *DrawList) CmdHeader() DrawCmdHeader { var r0 DrawCmdHeader; return r0 }

func (self *DrawList) Splitter() DrawListSplitter { var r0 DrawListSplitter; return r0 }

func (self *DrawList) ClipRectStack() vectors.Vector[Vec4] { var r0 vectors.Vector[Vec4]; return r0 }

func (self *DrawList) TextureStack() vectors.Vector[TextureRef] {
	var r0 vectors.Vector[TextureRef]
	return r0
}

func (self *DrawList) CallbacksDataBuf() vectors.Vector[byte] { var r0 vectors.Vector[byte]; return r0 }

func (self *DrawList) FringeScale() float32 { var r0 float32; return r0 }

func (self *DrawList) OwnerName() string { var r0 string; return r0 }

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

func (self *DrawListSharedData) TexUvWhitePixel() Vec2 { var r0 Vec2; return r0 }

func (self *DrawListSharedData) TexUvLines() *Vec4 { var r0 *Vec4; return r0 }

func (self *DrawListSharedData) FontAtlas() *FontAtlas { var r0 *FontAtlas; return r0 }

func (self *DrawListSharedData) Font() *Font { var r0 *Font; return r0 }

func (self *DrawListSharedData) FontSize() float32 { var r0 float32; return r0 }

func (self *DrawListSharedData) FontScale() float32 { var r0 float32; return r0 }

func (self *DrawListSharedData) CurveTessellationTol() float32 { var r0 float32; return r0 }

func (self *DrawListSharedData) CircleSegmentMaxError() float32 { var r0 float32; return r0 }

func (self *DrawListSharedData) InitialFringeScale() float32 { var r0 float32; return r0 }

func (self *DrawListSharedData) InitialFlags() DrawListFlags { var r0 DrawListFlags; return r0 }

func (self *DrawListSharedData) ClipRectFullscreen() Vec4 { var r0 Vec4; return r0 }

func (self *DrawListSharedData) DrawLists() vectors.Vector[DrawList] {
	var r0 vectors.Vector[DrawList]
	return r0
}

func (self *DrawListSharedData) Context() *Context { var r0 *Context; return r0 }

func (self *DrawListSharedData) ArcFastVtx() [48]Vec2 { var r0 [48]Vec2; return r0 }

func (self *DrawListSharedData) ArcFastRadiusCutoff() float32 { var r0 float32; return r0 }

func (self *DrawListSharedData) CircleSegmentCounts() [64](byte) { var r0 [64](byte); return r0 }

func (self DrawListSplitter) SetCurrent(v int32) {}

func (self DrawListSplitter) SetCount(v int32) {}

func (self DrawListSplitter) SetChannels(v vectors.Vector[DrawChannel]) {}

func (self *DrawListSplitter) Current() int32 { var r0 int32; return r0 }

func (self *DrawListSplitter) Count() int32 { var r0 int32; return r0 }

func (self *DrawListSplitter) Channels() vectors.Vector[DrawChannel] {
	var r0 vectors.Vector[DrawChannel]
	return r0
}

func (self DrawVert) SetPos(v Vec2) {}

func (self DrawVert) SetUv(v Vec2) {}

func (self DrawVert) SetCol(v uint32) {}

func (self *DrawVert) Pos() Vec2 { var r0 Vec2; return r0 }

func (self *DrawVert) Uv() Vec2 { var r0 Vec2; return r0 }

func (self *DrawVert) Col() uint32 { var r0 uint32; return r0 }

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

func (self *Font) LastBaked() *FontBaked { var r0 *FontBaked; return r0 }

func (self *Font) ContainerAtlas() *FontAtlas { var r0 *FontAtlas; return r0 }

func (self *Font) Flags() FontFlags { var r0 FontFlags; return r0 }

func (self *Font) CurrentRasterizerDensity() float32 { var r0 float32; return r0 }

func (self *Font) FontId() ID { var r0 ID; return r0 }

func (self *Font) LegacySize() float32 { var r0 float32; return r0 }

func (self *Font) Sources() vectors.Vector[FontConfig] { var r0 vectors.Vector[FontConfig]; return r0 }

func (self *Font) EllipsisChar() Wchar { var r0 Wchar; return r0 }

func (self *Font) FallbackChar() Wchar { var r0 Wchar; return r0 }

func (self *Font) Used8kPagesMap() [1](byte) { var r0 [1](byte); return r0 }

func (self *Font) EllipsisAutoBake() bool { var r0 bool; return r0 }

func (self *Font) RemapPairs() Storage { var r0 Storage; return r0 }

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

func (self *FontAtlas) Flags() FontAtlasFlags { var r0 FontAtlasFlags; return r0 }

func (self *FontAtlas) TexDesiredFormat() TextureFormat { var r0 TextureFormat; return r0 }

func (self *FontAtlas) TexGlyphPadding() int32 { var r0 int32; return r0 }

func (self *FontAtlas) TexMinWidth() int32 { var r0 int32; return r0 }

func (self *FontAtlas) TexMinHeight() int32 { var r0 int32; return r0 }

func (self *FontAtlas) TexMaxWidth() int32 { var r0 int32; return r0 }

func (self *FontAtlas) TexMaxHeight() int32 { var r0 int32; return r0 }

func (self *FontAtlas) UserData() uintptr { var r0 uintptr; return r0 }

func (self *FontAtlas) TexRef() TextureRef { var r0 TextureRef; return r0 }

func (self *FontAtlas) TexData() *TextureData { var r0 *TextureData; return r0 }

func (self *FontAtlas) TexList() vectors.Vector[TextureData] {
	var r0 vectors.Vector[TextureData]
	return r0
}

func (self *FontAtlas) Locked() bool { var r0 bool; return r0 }

func (self *FontAtlas) RendererHasTextures() bool { var r0 bool; return r0 }

func (self *FontAtlas) TexIsBuilt() bool { var r0 bool; return r0 }

func (self *FontAtlas) TexPixelsUseColors() bool { var r0 bool; return r0 }

func (self *FontAtlas) TexUvScale() Vec2 { var r0 Vec2; return r0 }

func (self *FontAtlas) TexUvWhitePixel() Vec2 { var r0 Vec2; return r0 }

func (self *FontAtlas) Fonts() vectors.Vector[Font] { var r0 vectors.Vector[Font]; return r0 }

func (self *FontAtlas) Sources() vectors.Vector[FontConfig] {
	var r0 vectors.Vector[FontConfig]
	return r0
}

func (self *FontAtlas) TexUvLines() [33]Vec4 { var r0 [33]Vec4; return r0 }

func (self *FontAtlas) TexNextUniqueID() int32 { var r0 int32; return r0 }

func (self *FontAtlas) FontNextUniqueID() int32 { var r0 int32; return r0 }

func (self *FontAtlas) DrawListSharedDatas() vectors.Vector[DrawListSharedData] {
	var r0 vectors.Vector[DrawListSharedData]
	return r0
}

func (self *FontAtlas) Builder() *FontAtlasBuilder { var r0 *FontAtlasBuilder; return r0 }

func (self *FontAtlas) FontLoader() *FontLoader { var r0 *FontLoader; return r0 }

func (self *FontAtlas) FontLoaderName() string { var r0 string; return r0 }

func (self *FontAtlas) FontLoaderData() uintptr { var r0 uintptr; return r0 }

func (self *FontAtlas) FontLoaderFlags() uint32 { var r0 uint32; return r0 }

func (self *FontAtlas) RefCount() int32 { var r0 int32; return r0 }

func (self *FontAtlas) OwnerContext() *Context { var r0 *Context; return r0 }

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

func (self *FontAtlasBuilder) PackContext() stbrpcontextopaque { var r0 stbrpcontextopaque; return r0 }

func (self *FontAtlasBuilder) Rects() vectors.Vector[TextureRect] {
	var r0 vectors.Vector[TextureRect]
	return r0
}

func (self *FontAtlasBuilder) RectsIndex() vectors.Vector[FontAtlasRectEntry] {
	var r0 vectors.Vector[FontAtlasRectEntry]
	return r0
}

func (self *FontAtlasBuilder) RectsIndexFreeListStart() int32 { var r0 int32; return r0 }

func (self *FontAtlasBuilder) RectsPackedCount() int32 { var r0 int32; return r0 }

func (self *FontAtlasBuilder) RectsPackedSurface() int32 { var r0 int32; return r0 }

func (self *FontAtlasBuilder) RectsDiscardedCount() int32 { var r0 int32; return r0 }

func (self *FontAtlasBuilder) RectsDiscardedSurface() int32 { var r0 int32; return r0 }

func (self *FontAtlasBuilder) FrameCount() int32 { var r0 int32; return r0 }

func (self *FontAtlasBuilder) MaxRectSize() Vec2i { var r0 Vec2i; return r0 }

func (self *FontAtlasBuilder) MaxRectBounds() Vec2i { var r0 Vec2i; return r0 }

func (self *FontAtlasBuilder) LockDisableResize() bool { var r0 bool; return r0 }

func (self *FontAtlasBuilder) PreloadedAllGlyphsRanges() bool { var r0 bool; return r0 }

func (self *FontAtlasBuilder) BakedMap() Storage { var r0 Storage; return r0 }

func (self *FontAtlasBuilder) BakedDiscardedCount() int32 { var r0 int32; return r0 }

func (self *FontAtlasBuilder) PackIdMouseCursors() FontAtlasRectId { var r0 FontAtlasRectId; return r0 }

func (self *FontAtlasBuilder) PackIdLinesTexData() FontAtlasRectId { var r0 FontAtlasRectId; return r0 }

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

func (self *FontAtlasPostProcessData) FontAtlas() *FontAtlas { var r0 *FontAtlas; return r0 }

func (self *FontAtlasPostProcessData) Font() *Font { var r0 *Font; return r0 }

func (self *FontAtlasPostProcessData) FontSrc() *FontConfig { var r0 *FontConfig; return r0 }

func (self *FontAtlasPostProcessData) FontBaked() *FontBaked { var r0 *FontBaked; return r0 }

func (self *FontAtlasPostProcessData) Glyph() *FontGlyph { var r0 *FontGlyph; return r0 }

func (self *FontAtlasPostProcessData) Pixels() uintptr { var r0 uintptr; return r0 }

func (self *FontAtlasPostProcessData) Format() TextureFormat { var r0 TextureFormat; return r0 }

func (self *FontAtlasPostProcessData) Pitch() int32 { var r0 int32; return r0 }

func (self *FontAtlasPostProcessData) Width() int32 { var r0 int32; return r0 }

func (self *FontAtlasPostProcessData) Height() int32 { var r0 int32; return r0 }

func (self FontAtlasRect) SetX(v uint16) {}

func (self FontAtlasRect) SetY(v uint16) {}

func (self FontAtlasRect) SetW(v uint16) {}

func (self FontAtlasRect) SetH(v uint16) {}

func (self FontAtlasRect) SetUv0(v Vec2) {}

func (self FontAtlasRect) SetUv1(v Vec2) {}

func (self *FontAtlasRect) X() uint16 { var r0 uint16; return r0 }

func (self *FontAtlasRect) Y() uint16 { var r0 uint16; return r0 }

func (self *FontAtlasRect) W() uint16 { var r0 uint16; return r0 }

func (self *FontAtlasRect) H() uint16 { var r0 uint16; return r0 }

func (self *FontAtlasRect) Uv0() Vec2 { var r0 Vec2; return r0 }

func (self *FontAtlasRect) Uv1() Vec2 { var r0 Vec2; return r0 }

func (self FontAtlasRectEntry) SetTargetIndex(v int32) {}

func (self FontAtlasRectEntry) SetGeneration(v uint32) {}

func (self FontAtlasRectEntry) SetIsUsed(v uint32) {}

func (self *FontAtlasRectEntry) TargetIndex() int32 { var r0 int32; return r0 }

func (self *FontAtlasRectEntry) Generation() uint32 { var r0 uint32; return r0 }

func (self *FontAtlasRectEntry) IsUsed() uint32 { var r0 uint32; return r0 }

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

func (self *FontBaked) IndexAdvanceX() vectors.Vector[float32] {
	var r0 vectors.Vector[float32]
	return r0
}

func (self *FontBaked) FallbackAdvanceX() float32 { var r0 float32; return r0 }

func (self *FontBaked) Size() float32 { var r0 float32; return r0 }

func (self *FontBaked) RasterizerDensity() float32 { var r0 float32; return r0 }

func (self *FontBaked) IndexLookup() vectors.Vector[uint16] { var r0 vectors.Vector[uint16]; return r0 }

func (self *FontBaked) Glyphs() vectors.Vector[FontGlyph] {
	var r0 vectors.Vector[FontGlyph]
	return r0
}

func (self *FontBaked) FallbackGlyphIndex() int32 { var r0 int32; return r0 }

func (self *FontBaked) Ascent() float32 { var r0 float32; return r0 }

func (self *FontBaked) Descent() float32 { var r0 float32; return r0 }

func (self *FontBaked) MetricsTotalSurface() uint32 { var r0 uint32; return r0 }

func (self *FontBaked) WantDestroy() uint32 { var r0 uint32; return r0 }

func (self *FontBaked) LoadNoFallback() uint32 { var r0 uint32; return r0 }

func (self *FontBaked) LoadNoRenderOnLayout() uint32 { var r0 uint32; return r0 }

func (self *FontBaked) LastUsedFrame() int32 { var r0 int32; return r0 }

func (self *FontBaked) BakedId() ID { var r0 ID; return r0 }

func (self *FontBaked) ContainerFont() *Font { var r0 *Font; return r0 }

func (self *FontBaked) FontLoaderDatas() uintptr { var r0 uintptr; return r0 }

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

func (self *FontConfig) Name() [40]rune { var r0 [40]rune; return r0 }

func (self *FontConfig) FontData() uintptr { var r0 uintptr; return r0 }

func (self *FontConfig) FontDataSize() int32 { var r0 int32; return r0 }

func (self *FontConfig) FontDataOwnedByAtlas() bool { var r0 bool; return r0 }

func (self *FontConfig) MergeMode() bool { var r0 bool; return r0 }

func (self *FontConfig) PixelSnapH() bool { var r0 bool; return r0 }

func (self *FontConfig) PixelSnapV() bool { var r0 bool; return r0 }

func (self *FontConfig) OversampleH() int { var r0 int; return r0 }

func (self *FontConfig) OversampleV() int { var r0 int; return r0 }

func (self *FontConfig) EllipsisChar() Wchar { var r0 Wchar; return r0 }

func (self *FontConfig) SizePixels() float32 { var r0 float32; return r0 }

func (self *FontConfig) GlyphRanges() *Wchar { var r0 *Wchar; return r0 }

func (self *FontConfig) GlyphExcludeRanges() *Wchar { var r0 *Wchar; return r0 }

func (self *FontConfig) GlyphOffset() Vec2 { var r0 Vec2; return r0 }

func (self *FontConfig) GlyphMinAdvanceX() float32 { var r0 float32; return r0 }

func (self *FontConfig) GlyphMaxAdvanceX() float32 { var r0 float32; return r0 }

func (self *FontConfig) GlyphExtraAdvanceX() float32 { var r0 float32; return r0 }

func (self *FontConfig) FontNo() uint32 { var r0 uint32; return r0 }

func (self *FontConfig) FontLoaderFlags() uint32 { var r0 uint32; return r0 }

func (self *FontConfig) RasterizerMultiply() float32 { var r0 float32; return r0 }

func (self *FontConfig) RasterizerDensity() float32 { var r0 float32; return r0 }

func (self *FontConfig) Flags() FontFlags { var r0 FontFlags; return r0 }

func (self *FontConfig) DstFont() *Font { var r0 *Font; return r0 }

func (self *FontConfig) FontLoader() *FontLoader { var r0 *FontLoader; return r0 }

func (self *FontConfig) FontLoaderData() uintptr { var r0 uintptr; return r0 }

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

func (self *FontGlyph) Colored() uint32 { var r0 uint32; return r0 }

func (self *FontGlyph) Visible() uint32 { var r0 uint32; return r0 }

func (self *FontGlyph) SourceIdx() uint32 { var r0 uint32; return r0 }

func (self *FontGlyph) Codepoint() uint32 { var r0 uint32; return r0 }

func (self *FontGlyph) AdvanceX() float32 { var r0 float32; return r0 }

func (self *FontGlyph) X0() float32 { var r0 float32; return r0 }

func (self *FontGlyph) Y0() float32 { var r0 float32; return r0 }

func (self *FontGlyph) X1() float32 { var r0 float32; return r0 }

func (self *FontGlyph) Y1() float32 { var r0 float32; return r0 }

func (self *FontGlyph) U0() float32 { var r0 float32; return r0 }

func (self *FontGlyph) V0() float32 { var r0 float32; return r0 }

func (self *FontGlyph) U1() float32 { var r0 float32; return r0 }

func (self *FontGlyph) V1() float32 { var r0 float32; return r0 }

func (self *FontGlyph) PackId() int32 { var r0 int32; return r0 }

func (self FontGlyphRangesBuilder) SetUsedChars(v vectors.Vector[uint32]) {}

func (self *FontGlyphRangesBuilder) UsedChars() vectors.Vector[uint32] {
	var r0 vectors.Vector[uint32]
	return r0
}

func (self FontLoader) SetName(v string) {}

func (self FontLoader) SetFontBakedSrcLoaderDataSize(v uint64) {}

func (self *FontLoader) Name() string { var r0 string; return r0 }

func (self *FontLoader) FontBakedSrcLoaderDataSize() uint64 { var r0 uint64; return r0 }

func (self FontStackData) SetFont(v *Font) {}

func (self FontStackData) SetFontSizeBeforeScaling(v float32) {}

func (self FontStackData) SetFontSizeAfterScaling(v float32) {}

func (self *FontStackData) Font() *Font { var r0 *Font; return r0 }

func (self *FontStackData) FontSizeBeforeScaling() float32 { var r0 float32; return r0 }

func (self *FontStackData) FontSizeAfterScaling() float32 { var r0 float32; return r0 }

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

func (self *BoxSelectState) ID() ID { var r0 ID; return r0 }

func (self *BoxSelectState) IsActive() bool { var r0 bool; return r0 }

func (self *BoxSelectState) IsStarting() bool { var r0 bool; return r0 }

func (self *BoxSelectState) IsStartedFromVoid() bool { var r0 bool; return r0 }

func (self *BoxSelectState) IsStartedSetNavIdOnce() bool { var r0 bool; return r0 }

func (self *BoxSelectState) RequestClear() bool { var r0 bool; return r0 }

func (self *BoxSelectState) KeyMods() KeyChord { var r0 KeyChord; return r0 }

func (self *BoxSelectState) StartPosRel() Vec2 { var r0 Vec2; return r0 }

func (self *BoxSelectState) EndPosRel() Vec2 { var r0 Vec2; return r0 }

func (self *BoxSelectState) ScrollAccum() Vec2 { var r0 Vec2; return r0 }

func (self *BoxSelectState) Window() *Window { var r0 *Window; return r0 }

func (self *BoxSelectState) UnclipMode() bool { var r0 bool; return r0 }

func (self *BoxSelectState) UnclipRect() Rect { var r0 Rect; return r0 }

func (self *BoxSelectState) BoxSelectRectPrev() Rect { var r0 Rect; return r0 }

func (self *BoxSelectState) BoxSelectRectCurr() Rect { var r0 Rect; return r0 }

func (self ColorMod) SetCol(v Col) {}

func (self ColorMod) SetBackupValue(v Vec4) {}

func (self *ColorMod) Col() Col { var r0 Col; return r0 }

func (self *ColorMod) BackupValue() Vec4 { var r0 Vec4; return r0 }

func (self ComboPreviewData) SetPreviewRect(v Rect) {}

func (self ComboPreviewData) SetBackupCursorPos(v Vec2) {}

func (self ComboPreviewData) SetBackupCursorMaxPos(v Vec2) {}

func (self ComboPreviewData) SetBackupCursorPosPrevLine(v Vec2) {}

func (self ComboPreviewData) SetBackupPrevLineTextBaseOffset(v float32) {}

func (self ComboPreviewData) SetBackupLayout(v LayoutType) {}

func (self *ComboPreviewData) PreviewRect() Rect { var r0 Rect; return r0 }

func (self *ComboPreviewData) BackupCursorPos() Vec2 { var r0 Vec2; return r0 }

func (self *ComboPreviewData) BackupCursorMaxPos() Vec2 { var r0 Vec2; return r0 }

func (self *ComboPreviewData) BackupCursorPosPrevLine() Vec2 { var r0 Vec2; return r0 }

func (self *ComboPreviewData) BackupPrevLineTextBaseOffset() float32 { var r0 float32; return r0 }

func (self *ComboPreviewData) BackupLayout() LayoutType { var r0 LayoutType; return r0 }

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

func (self *Context) Initialized() bool { var r0 bool; return r0 }

func (self *Context) IO() IO { var r0 IO; return r0 }

func (self *Context) PlatformIO() PlatformIO { var r0 PlatformIO; return r0 }

func (self *Context) Style() Style { var r0 Style; return r0 }

func (self *Context) ConfigFlagsCurrFrame() ConfigFlags { var r0 ConfigFlags; return r0 }

func (self *Context) ConfigFlagsLastFrame() ConfigFlags { var r0 ConfigFlags; return r0 }

func (self *Context) FontAtlases() vectors.Vector[FontAtlas] {
	var r0 vectors.Vector[FontAtlas]
	return r0
}

func (self *Context) Font() *Font { var r0 *Font; return r0 }

func (self *Context) FontBaked() *FontBaked { var r0 *FontBaked; return r0 }

func (self *Context) FontSize() float32 { var r0 float32; return r0 }

func (self *Context) FontSizeBase() float32 { var r0 float32; return r0 }

func (self *Context) FontBakedScale() float32 { var r0 float32; return r0 }

func (self *Context) FontRasterizerDensity() float32 { var r0 float32; return r0 }

func (self *Context) CurrentDpiScale() float32 { var r0 float32; return r0 }

func (self *Context) DrawListSharedData() DrawListSharedData { var r0 DrawListSharedData; return r0 }

func (self *Context) Time() float64 { var r0 float64; return r0 }

func (self *Context) FrameCount() int32 { var r0 int32; return r0 }

func (self *Context) FrameCountEnded() int32 { var r0 int32; return r0 }

func (self *Context) FrameCountPlatformEnded() int32 { var r0 int32; return r0 }

func (self *Context) FrameCountRendered() int32 { var r0 int32; return r0 }

func (self *Context) WithinEndChildID() ID { var r0 ID; return r0 }

func (self *Context) WithinFrameScope() bool { var r0 bool; return r0 }

func (self *Context) WithinFrameScopeWithImplicitWindow() bool { var r0 bool; return r0 }

func (self *Context) GcCompactAll() bool { var r0 bool; return r0 }

func (self *Context) TestEngineHookItems() bool { var r0 bool; return r0 }

func (self *Context) TestEngine() uintptr { var r0 uintptr; return r0 }

func (self *Context) ContextName() [16]rune { var r0 [16]rune; return r0 }

func (self *Context) InputEventsQueue() vectors.Vector[InputEvent] {
	var r0 vectors.Vector[InputEvent]
	return r0
}

func (self *Context) InputEventsTrail() vectors.Vector[InputEvent] {
	var r0 vectors.Vector[InputEvent]
	return r0
}

func (self *Context) InputEventsNextMouseSource() MouseSource { var r0 MouseSource; return r0 }

func (self *Context) InputEventsNextEventId() uint32 { var r0 uint32; return r0 }

func (self *Context) Windows() vectors.Vector[Window] { var r0 vectors.Vector[Window]; return r0 }

func (self *Context) WindowsFocusOrder() vectors.Vector[Window] {
	var r0 vectors.Vector[Window]
	return r0
}

func (self *Context) WindowsTempSortBuffer() vectors.Vector[Window] {
	var r0 vectors.Vector[Window]
	return r0
}

func (self *Context) CurrentWindowStack() vectors.Vector[WindowStackData] {
	var r0 vectors.Vector[WindowStackData]
	return r0
}

func (self *Context) WindowsById() Storage { var r0 Storage; return r0 }

func (self *Context) WindowsActiveCount() int32 { var r0 int32; return r0 }

func (self *Context) WindowsBorderHoverPadding() float32 { var r0 float32; return r0 }

func (self *Context) DebugBreakInWindow() ID { var r0 ID; return r0 }

func (self *Context) CurrentWindow() *Window { var r0 *Window; return r0 }

func (self *Context) HoveredWindow() *Window { var r0 *Window; return r0 }

func (self *Context) HoveredWindowUnderMovingWindow() *Window { var r0 *Window; return r0 }

func (self *Context) HoveredWindowBeforeClear() *Window { var r0 *Window; return r0 }

func (self *Context) MovingWindow() *Window { var r0 *Window; return r0 }

func (self *Context) WheelingWindow() *Window { var r0 *Window; return r0 }

func (self *Context) WheelingWindowRefMousePos() Vec2 { var r0 Vec2; return r0 }

func (self *Context) WheelingWindowStartFrame() int32 { var r0 int32; return r0 }

func (self *Context) WheelingWindowScrolledFrame() int32 { var r0 int32; return r0 }

func (self *Context) WheelingWindowReleaseTimer() float32 { var r0 float32; return r0 }

func (self *Context) WheelingWindowWheelRemainder() Vec2 { var r0 Vec2; return r0 }

func (self *Context) WheelingAxisAvg() Vec2 { var r0 Vec2; return r0 }

func (self *Context) DebugDrawIdConflictsId() ID { var r0 ID; return r0 }

func (self *Context) DebugHookIdInfoId() ID { var r0 ID; return r0 }

func (self *Context) HoveredId() ID { var r0 ID; return r0 }

func (self *Context) HoveredIdPreviousFrame() ID { var r0 ID; return r0 }

func (self *Context) HoveredIdPreviousFrameItemCount() int32 { var r0 int32; return r0 }

func (self *Context) HoveredIdTimer() float32 { var r0 float32; return r0 }

func (self *Context) HoveredIdNotActiveTimer() float32 { var r0 float32; return r0 }

func (self *Context) HoveredIdAllowOverlap() bool { var r0 bool; return r0 }

func (self *Context) HoveredIdIsDisabled() bool { var r0 bool; return r0 }

func (self *Context) ItemUnclipByLog() bool { var r0 bool; return r0 }

func (self *Context) ActiveId() ID { var r0 ID; return r0 }

func (self *Context) ActiveIdIsAlive() ID { var r0 ID; return r0 }

func (self *Context) ActiveIdTimer() float32 { var r0 float32; return r0 }

func (self *Context) ActiveIdIsJustActivated() bool { var r0 bool; return r0 }

func (self *Context) ActiveIdAllowOverlap() bool { var r0 bool; return r0 }

func (self *Context) ActiveIdNoClearOnFocusLoss() bool { var r0 bool; return r0 }

func (self *Context) ActiveIdHasBeenPressedBefore() bool { var r0 bool; return r0 }

func (self *Context) ActiveIdHasBeenEditedBefore() bool { var r0 bool; return r0 }

func (self *Context) ActiveIdHasBeenEditedThisFrame() bool { var r0 bool; return r0 }

func (self *Context) ActiveIdFromShortcut() bool { var r0 bool; return r0 }

func (self *Context) ActiveIdDisabledId() ID { var r0 ID; return r0 }

func (self *Context) ActiveIdMouseButton() int32 { var r0 int32; return r0 }

func (self *Context) ActiveIdClickOffset() Vec2 { var r0 Vec2; return r0 }

func (self *Context) ActiveIdWindow() *Window { var r0 *Window; return r0 }

func (self *Context) ActiveIdSource() InputSource { var r0 InputSource; return r0 }

func (self *Context) ActiveIdPreviousFrame() ID { var r0 ID; return r0 }

func (self *Context) DeactivatedItemData() DeactivatedItemData { var r0 DeactivatedItemData; return r0 }

func (self *Context) ActiveIdValueOnActivation() DataTypeStorage { var r0 DataTypeStorage; return r0 }

func (self *Context) LastActiveId() ID { var r0 ID; return r0 }

func (self *Context) LastActiveIdTimer() float32 { var r0 float32; return r0 }

func (self *Context) LastKeyModsChangeTime() float64 { var r0 float64; return r0 }

func (self *Context) LastKeyModsChangeFromNoneTime() float64 { var r0 float64; return r0 }

func (self *Context) LastKeyboardKeyPressTime() float64 { var r0 float64; return r0 }

func (self *Context) KeysMayBeCharInput() BitArrayForNamedKeys {
	var r0 BitArrayForNamedKeys
	return r0
}

func (self *Context) KeysOwnerData() [155]KeyOwnerData { var r0 [155]KeyOwnerData; return r0 }

func (self *Context) KeysRoutingTable() KeyRoutingTable { var r0 KeyRoutingTable; return r0 }

func (self *Context) ActiveIdUsingNavDirMask() uint32 { var r0 uint32; return r0 }

func (self *Context) ActiveIdUsingAllKeyboardKeys() bool { var r0 bool; return r0 }

func (self *Context) DebugBreakInShortcutRouting() KeyChord { var r0 KeyChord; return r0 }

func (self *Context) CurrentFocusScopeId() ID { var r0 ID; return r0 }

func (self *Context) CurrentItemFlags() ItemFlags { var r0 ItemFlags; return r0 }

func (self *Context) DebugLocateId() ID { var r0 ID; return r0 }

func (self *Context) NextItemData() NextItemData { var r0 NextItemData; return r0 }

func (self *Context) LastItemData() LastItemData { var r0 LastItemData; return r0 }

func (self *Context) NextWindowData() NextWindowData { var r0 NextWindowData; return r0 }

func (self *Context) DebugShowGroupRects() bool { var r0 bool; return r0 }

func (self *Context) DebugFlashStyleColorIdx() Col { var r0 Col; return r0 }

func (self *Context) ColorStack() vectors.Vector[ColorMod] {
	var r0 vectors.Vector[ColorMod]
	return r0
}

func (self *Context) StyleVarStack() vectors.Vector[StyleMod] {
	var r0 vectors.Vector[StyleMod]
	return r0
}

func (self *Context) FontStack() vectors.Vector[FontStackData] {
	var r0 vectors.Vector[FontStackData]
	return r0
}

func (self *Context) FocusScopeStack() vectors.Vector[FocusScopeData] {
	var r0 vectors.Vector[FocusScopeData]
	return r0
}

func (self *Context) ItemFlagsStack() vectors.Vector[ItemFlags] {
	var r0 vectors.Vector[ItemFlags]
	return r0
}

func (self *Context) GroupStack() vectors.Vector[GroupData] {
	var r0 vectors.Vector[GroupData]
	return r0
}

func (self *Context) OpenPopupStack() vectors.Vector[PopupData] {
	var r0 vectors.Vector[PopupData]
	return r0
}

func (self *Context) BeginPopupStack() vectors.Vector[PopupData] {
	var r0 vectors.Vector[PopupData]
	return r0
}

func (self *Context) TreeNodeStack() vectors.Vector[TreeNodeStackData] {
	var r0 vectors.Vector[TreeNodeStackData]
	return r0
}

func (self *Context) Viewports() vectors.Vector[ViewportP] {
	var r0 vectors.Vector[ViewportP]
	return r0
}

func (self *Context) CurrentViewport() *ViewportP { var r0 *ViewportP; return r0 }

func (self *Context) MouseViewport() *ViewportP { var r0 *ViewportP; return r0 }

func (self *Context) MouseLastHoveredViewport() *ViewportP { var r0 *ViewportP; return r0 }

func (self *Context) PlatformLastFocusedViewportId() ID { var r0 ID; return r0 }

func (self *Context) FallbackMonitor() PlatformMonitor { var r0 PlatformMonitor; return r0 }

func (self *Context) PlatformMonitorsFullWorkRect() Rect { var r0 Rect; return r0 }

func (self *Context) ViewportCreatedCount() int32 { var r0 int32; return r0 }

func (self *Context) PlatformWindowsCreatedCount() int32 { var r0 int32; return r0 }

func (self *Context) ViewportFocusedStampCount() int32 { var r0 int32; return r0 }

func (self *Context) NavCursorVisible() bool { var r0 bool; return r0 }

func (self *Context) NavHighlightItemUnderNav() bool { var r0 bool; return r0 }

func (self *Context) NavMousePosDirty() bool { var r0 bool; return r0 }

func (self *Context) NavIdIsAlive() bool { var r0 bool; return r0 }

func (self *Context) NavId() ID { var r0 ID; return r0 }

func (self *Context) NavWindow() *Window { var r0 *Window; return r0 }

func (self *Context) NavFocusScopeId() ID { var r0 ID; return r0 }

func (self *Context) NavLayer() NavLayer { var r0 NavLayer; return r0 }

func (self *Context) NavActivateId() ID { var r0 ID; return r0 }

func (self *Context) NavActivateDownId() ID { var r0 ID; return r0 }

func (self *Context) NavActivatePressedId() ID { var r0 ID; return r0 }

func (self *Context) NavActivateFlags() ActivateFlags { var r0 ActivateFlags; return r0 }

func (self *Context) NavFocusRoute() vectors.Vector[FocusScopeData] {
	var r0 vectors.Vector[FocusScopeData]
	return r0
}

func (self *Context) NavHighlightActivatedId() ID { var r0 ID; return r0 }

func (self *Context) NavHighlightActivatedTimer() float32 { var r0 float32; return r0 }

func (self *Context) NavNextActivateId() ID { var r0 ID; return r0 }

func (self *Context) NavNextActivateFlags() ActivateFlags { var r0 ActivateFlags; return r0 }

func (self *Context) NavInputSource() InputSource { var r0 InputSource; return r0 }

func (self *Context) NavLastValidSelectionUserData() SelectionUserData {
	var r0 SelectionUserData
	return r0
}

func (self *Context) NavCursorHideFrames() int { var r0 int; return r0 }

func (self *Context) NavAnyRequest() bool { var r0 bool; return r0 }

func (self *Context) NavInitRequest() bool { var r0 bool; return r0 }

func (self *Context) NavInitRequestFromMove() bool { var r0 bool; return r0 }

func (self *Context) NavInitResult() NavItemData { var r0 NavItemData; return r0 }

func (self *Context) NavMoveSubmitted() bool { var r0 bool; return r0 }

func (self *Context) NavMoveScoringItems() bool { var r0 bool; return r0 }

func (self *Context) NavMoveForwardToNextFrame() bool { var r0 bool; return r0 }

func (self *Context) NavMoveFlags() NavMoveFlags { var r0 NavMoveFlags; return r0 }

func (self *Context) NavMoveScrollFlags() ScrollFlags { var r0 ScrollFlags; return r0 }

func (self *Context) NavMoveKeyMods() KeyChord { var r0 KeyChord; return r0 }

func (self *Context) NavMoveDir() Dir { var r0 Dir; return r0 }

func (self *Context) NavMoveDirForDebug() Dir { var r0 Dir; return r0 }

func (self *Context) NavMoveClipDir() Dir { var r0 Dir; return r0 }

func (self *Context) NavScoringRect() Rect { var r0 Rect; return r0 }

func (self *Context) NavScoringNoClipRect() Rect { var r0 Rect; return r0 }

func (self *Context) NavScoringDebugCount() int32 { var r0 int32; return r0 }

func (self *Context) NavTabbingDir() int32 { var r0 int32; return r0 }

func (self *Context) NavTabbingCounter() int32 { var r0 int32; return r0 }

func (self *Context) NavMoveResultLocal() NavItemData { var r0 NavItemData; return r0 }

func (self *Context) NavMoveResultLocalVisible() NavItemData { var r0 NavItemData; return r0 }

func (self *Context) NavMoveResultOther() NavItemData { var r0 NavItemData; return r0 }

func (self *Context) NavTabbingResultFirst() NavItemData { var r0 NavItemData; return r0 }

func (self *Context) NavJustMovedFromFocusScopeId() ID { var r0 ID; return r0 }

func (self *Context) NavJustMovedToId() ID { var r0 ID; return r0 }

func (self *Context) NavJustMovedToFocusScopeId() ID { var r0 ID; return r0 }

func (self *Context) NavJustMovedToKeyMods() KeyChord { var r0 KeyChord; return r0 }

func (self *Context) NavJustMovedToIsTabbing() bool { var r0 bool; return r0 }

func (self *Context) NavJustMovedToHasSelectionData() bool { var r0 bool; return r0 }

func (self *Context) ConfigNavWindowingWithGamepad() bool { var r0 bool; return r0 }

func (self *Context) ConfigNavWindowingKeyNext() KeyChord { var r0 KeyChord; return r0 }

func (self *Context) ConfigNavWindowingKeyPrev() KeyChord { var r0 KeyChord; return r0 }

func (self *Context) NavWindowingTarget() *Window { var r0 *Window; return r0 }

func (self *Context) NavWindowingTargetAnim() *Window { var r0 *Window; return r0 }

func (self *Context) NavWindowingListWindow() *Window { var r0 *Window; return r0 }

func (self *Context) NavWindowingTimer() float32 { var r0 float32; return r0 }

func (self *Context) NavWindowingHighlightAlpha() float32 { var r0 float32; return r0 }

func (self *Context) NavWindowingInputSource() InputSource { var r0 InputSource; return r0 }

func (self *Context) NavWindowingToggleLayer() bool { var r0 bool; return r0 }

func (self *Context) NavWindowingToggleKey() Key { var r0 Key; return r0 }

func (self *Context) NavWindowingAccumDeltaPos() Vec2 { var r0 Vec2; return r0 }

func (self *Context) NavWindowingAccumDeltaSize() Vec2 { var r0 Vec2; return r0 }

func (self *Context) DimBgRatio() float32 { var r0 float32; return r0 }

func (self *Context) DragDropActive() bool { var r0 bool; return r0 }

func (self *Context) DragDropWithinSource() bool { var r0 bool; return r0 }

func (self *Context) DragDropWithinTarget() bool { var r0 bool; return r0 }

func (self *Context) DragDropSourceFlags() DragDropFlags { var r0 DragDropFlags; return r0 }

func (self *Context) DragDropSourceFrameCount() int32 { var r0 int32; return r0 }

func (self *Context) DragDropMouseButton() int32 { var r0 int32; return r0 }

func (self *Context) DragDropPayload() Payload { var r0 Payload; return r0 }

func (self *Context) DragDropTargetRect() Rect { var r0 Rect; return r0 }

func (self *Context) DragDropTargetClipRect() Rect { var r0 Rect; return r0 }

func (self *Context) DragDropTargetId() ID { var r0 ID; return r0 }

func (self *Context) DragDropTargetFullViewport() ID { var r0 ID; return r0 }

func (self *Context) DragDropAcceptFlags() DragDropFlags { var r0 DragDropFlags; return r0 }

func (self *Context) DragDropAcceptIdCurrRectSurface() float32 { var r0 float32; return r0 }

func (self *Context) DragDropAcceptIdCurr() ID { var r0 ID; return r0 }

func (self *Context) DragDropAcceptIdPrev() ID { var r0 ID; return r0 }

func (self *Context) DragDropAcceptFrameCount() int32 { var r0 int32; return r0 }

func (self *Context) DragDropHoldJustPressedId() ID { var r0 ID; return r0 }

func (self *Context) DragDropPayloadBufLocal() [16]uint { var r0 [16]uint; return r0 }

func (self *Context) ClipperTempDataStacked() int32 { var r0 int32; return r0 }

func (self *Context) ClipperTempData() vectors.Vector[ListClipperData] {
	var r0 vectors.Vector[ListClipperData]
	return r0
}

func (self *Context) CurrentTable() *Table { var r0 *Table; return r0 }

func (self *Context) DebugBreakInTable() ID { var r0 ID; return r0 }

func (self *Context) TablesTempDataStacked() int32 { var r0 int32; return r0 }

func (self *Context) TablesTempData() vectors.Vector[TableTempData] {
	var r0 vectors.Vector[TableTempData]
	return r0
}

func (self *Context) TablesLastTimeActive() vectors.Vector[float32] {
	var r0 vectors.Vector[float32]
	return r0
}

func (self *Context) DrawChannelsTempMergeBuffer() vectors.Vector[DrawChannel] {
	var r0 vectors.Vector[DrawChannel]
	return r0
}

func (self *Context) CurrentTabBar() *TabBar { var r0 *TabBar; return r0 }

func (self *Context) CurrentTabBarStack() vectors.Vector[PtrOrIndex] {
	var r0 vectors.Vector[PtrOrIndex]
	return r0
}

func (self *Context) ShrinkWidthBuffer() vectors.Vector[ShrinkWidthItem] {
	var r0 vectors.Vector[ShrinkWidthItem]
	return r0
}

func (self *Context) BoxSelectState() BoxSelectState { var r0 BoxSelectState; return r0 }

func (self *Context) CurrentMultiSelect() *MultiSelectTempData {
	var r0 *MultiSelectTempData
	return r0
}

func (self *Context) MultiSelectTempDataStacked() int32 { var r0 int32; return r0 }

func (self *Context) MultiSelectTempData() vectors.Vector[MultiSelectTempData] {
	var r0 vectors.Vector[MultiSelectTempData]
	return r0
}

func (self *Context) HoverItemDelayId() ID { var r0 ID; return r0 }

func (self *Context) HoverItemDelayIdPreviousFrame() ID { var r0 ID; return r0 }

func (self *Context) HoverItemDelayTimer() float32 { var r0 float32; return r0 }

func (self *Context) HoverItemDelayClearTimer() float32 { var r0 float32; return r0 }

func (self *Context) HoverItemUnlockedStationaryId() ID { var r0 ID; return r0 }

func (self *Context) HoverWindowUnlockedStationaryId() ID { var r0 ID; return r0 }

func (self *Context) MouseCursor() MouseCursor { var r0 MouseCursor; return r0 }

func (self *Context) MouseStationaryTimer() float32 { var r0 float32; return r0 }

func (self *Context) MouseLastValidPos() Vec2 { var r0 Vec2; return r0 }

func (self *Context) InputTextState() InputTextState { var r0 InputTextState; return r0 }

func (self *Context) InputTextLineIndex() TextIndex { var r0 TextIndex; return r0 }

func (self *Context) InputTextDeactivatedState() InputTextDeactivatedState {
	var r0 InputTextDeactivatedState
	return r0
}

func (self *Context) InputTextPasswordFontBackupBaked() FontBaked { var r0 FontBaked; return r0 }

func (self *Context) InputTextPasswordFontBackupFlags() FontFlags { var r0 FontFlags; return r0 }

func (self *Context) TempInputId() ID { var r0 ID; return r0 }

func (self *Context) DataTypeZeroValue() DataTypeStorage { var r0 DataTypeStorage; return r0 }

func (self *Context) BeginMenuDepth() int32 { var r0 int32; return r0 }

func (self *Context) BeginComboDepth() int32 { var r0 int32; return r0 }

func (self *Context) ColorEditOptions() ColorEditFlags { var r0 ColorEditFlags; return r0 }

func (self *Context) ColorEditCurrentID() ID { var r0 ID; return r0 }

func (self *Context) ColorEditSavedID() ID { var r0 ID; return r0 }

func (self *Context) ColorEditSavedHue() float32 { var r0 float32; return r0 }

func (self *Context) ColorEditSavedSat() float32 { var r0 float32; return r0 }

func (self *Context) ColorEditSavedColor() uint32 { var r0 uint32; return r0 }

func (self *Context) ColorPickerRef() Vec4 { var r0 Vec4; return r0 }

func (self *Context) ComboPreviewData() ComboPreviewData { var r0 ComboPreviewData; return r0 }

func (self *Context) WindowResizeBorderExpectedRect() Rect { var r0 Rect; return r0 }

func (self *Context) WindowResizeRelativeMode() bool { var r0 bool; return r0 }

func (self *Context) ScrollbarSeekMode() int16 { var r0 int16; return r0 }

func (self *Context) ScrollbarClickDeltaToGrabCenter() float32 { var r0 float32; return r0 }

func (self *Context) SliderGrabClickOffset() float32 { var r0 float32; return r0 }

func (self *Context) SliderCurrentAccum() float32 { var r0 float32; return r0 }

func (self *Context) SliderCurrentAccumDirty() bool { var r0 bool; return r0 }

func (self *Context) DragCurrentAccumDirty() bool { var r0 bool; return r0 }

func (self *Context) DragCurrentAccum() float32 { var r0 float32; return r0 }

func (self *Context) DragSpeedDefaultRatio() float32 { var r0 float32; return r0 }

func (self *Context) DisabledAlphaBackup() float32 { var r0 float32; return r0 }

func (self *Context) DisabledStackSize() int16 { var r0 int16; return r0 }

func (self *Context) TooltipOverrideCount() int16 { var r0 int16; return r0 }

func (self *Context) TooltipPreviousWindow() *Window { var r0 *Window; return r0 }

func (self *Context) ClipboardHandlerData() vectors.Vector[int8] {
	var r0 vectors.Vector[int8]
	return r0
}

func (self *Context) MenusIdSubmittedThisFrame() vectors.Vector[ID] {
	var r0 vectors.Vector[ID]
	return r0
}

func (self *Context) TypingSelectState() TypingSelectState { var r0 TypingSelectState; return r0 }

func (self *Context) PlatformImeData() PlatformImeData { var r0 PlatformImeData; return r0 }

func (self *Context) PlatformImeDataPrev() PlatformImeData { var r0 PlatformImeData; return r0 }

func (self *Context) UserTextures() vectors.Vector[TextureData] {
	var r0 vectors.Vector[TextureData]
	return r0
}

func (self *Context) DockContext() DockContext { var r0 DockContext; return r0 }

func (self *Context) SettingsLoaded() bool { var r0 bool; return r0 }

func (self *Context) SettingsDirtyTimer() float32 { var r0 float32; return r0 }

func (self *Context) SettingsIniData() TextBuffer { var r0 TextBuffer; return r0 }

func (self *Context) SettingsHandlers() vectors.Vector[SettingsHandler] {
	var r0 vectors.Vector[SettingsHandler]
	return r0
}

func (self *Context) Hooks() vectors.Vector[ContextHook] {
	var r0 vectors.Vector[ContextHook]
	return r0
}

func (self *Context) HookIdNext() ID { var r0 ID; return r0 }

func (self *Context) LocalizationTable() [13]string { var r0 [13]string; return r0 }

func (self *Context) LogEnabled() bool { var r0 bool; return r0 }

func (self *Context) LogFlags() LogFlags { var r0 LogFlags; return r0 }

func (self *Context) LogWindow() *Window { var r0 *Window; return r0 }

func (self *Context) LogBuffer() TextBuffer { var r0 TextBuffer; return r0 }

func (self *Context) LogNextPrefix() string { var r0 string; return r0 }

func (self *Context) LogNextSuffix() string { var r0 string; return r0 }

func (self *Context) LogLinePosY() float32 { var r0 float32; return r0 }

func (self *Context) LogLineFirstItem() bool { var r0 bool; return r0 }

func (self *Context) LogDepthRef() int32 { var r0 int32; return r0 }

func (self *Context) LogDepthToExpand() int32 { var r0 int32; return r0 }

func (self *Context) LogDepthToExpandDefault() int32 { var r0 int32; return r0 }

func (self *Context) ErrorCallback() ErrorCallback { var r0 ErrorCallback; return r0 }

func (self *Context) ErrorCallbackUserData() uintptr { var r0 uintptr; return r0 }

func (self *Context) ErrorTooltipLockedPos() Vec2 { var r0 Vec2; return r0 }

func (self *Context) ErrorFirst() bool { var r0 bool; return r0 }

func (self *Context) ErrorCountCurrentFrame() int32 { var r0 int32; return r0 }

func (self *Context) StackSizesInNewFrame() ErrorRecoveryState { var r0 ErrorRecoveryState; return r0 }

func (self *Context) StackSizesInBeginForCurrentWindow() *ErrorRecoveryState {
	var r0 *ErrorRecoveryState
	return r0
}

func (self *Context) DebugDrawIdConflictsCount() int32 { var r0 int32; return r0 }

func (self *Context) DebugLogFlags() DebugLogFlags { var r0 DebugLogFlags; return r0 }

func (self *Context) DebugLogBuf() TextBuffer { var r0 TextBuffer; return r0 }

func (self *Context) DebugLogIndex() TextIndex { var r0 TextIndex; return r0 }

func (self *Context) DebugLogSkippedErrors() int32 { var r0 int32; return r0 }

func (self *Context) DebugLogAutoDisableFlags() DebugLogFlags { var r0 DebugLogFlags; return r0 }

func (self *Context) DebugLogAutoDisableFrames() byte { var r0 byte; return r0 }

func (self *Context) DebugLocateFrames() byte { var r0 byte; return r0 }

func (self *Context) DebugBreakInLocateId() bool { var r0 bool; return r0 }

func (self *Context) DebugBreakKeyChord() KeyChord { var r0 KeyChord; return r0 }

func (self *Context) DebugBeginReturnValueCullDepth() int { var r0 int; return r0 }

func (self *Context) DebugItemPickerActive() bool { var r0 bool; return r0 }

func (self *Context) DebugItemPickerMouseButton() byte { var r0 byte; return r0 }

func (self *Context) DebugItemPickerBreakId() ID { var r0 ID; return r0 }

func (self *Context) DebugFlashStyleColorTime() float32 { var r0 float32; return r0 }

func (self *Context) DebugFlashStyleColorBackup() Vec4 { var r0 Vec4; return r0 }

func (self *Context) DebugMetricsConfig() MetricsConfig { var r0 MetricsConfig; return r0 }

func (self *Context) DebugIDStackTool() IDStackTool { var r0 IDStackTool; return r0 }

func (self *Context) DebugAllocInfo() DebugAllocInfo { var r0 DebugAllocInfo; return r0 }

func (self *Context) DebugHoveredDockNode() *DockNode { var r0 *DockNode; return r0 }

func (self *Context) FramerateSecPerFrame() [60]float32 { var r0 [60]float32; return r0 }

func (self *Context) FramerateSecPerFrameIdx() int32 { var r0 int32; return r0 }

func (self *Context) FramerateSecPerFrameCount() int32 { var r0 int32; return r0 }

func (self *Context) FramerateSecPerFrameAccum() float32 { var r0 float32; return r0 }

func (self *Context) WantCaptureMouseNextFrame() int32 { var r0 int32; return r0 }

func (self *Context) WantCaptureKeyboardNextFrame() int32 { var r0 int32; return r0 }

func (self *Context) WantTextInputNextFrame() int32 { var r0 int32; return r0 }

func (self *Context) TempBuffer() vectors.Vector[int8] { var r0 vectors.Vector[int8]; return r0 }

func (self *Context) TempKeychordName() [64]rune { var r0 [64]rune; return r0 }

func (self ContextHook) SetHookId(v ID) {}

func (self ContextHook) SetType(v ContextHookType) {}

func (self ContextHook) SetOwner(v ID) {}

func (self ContextHook) SetCallback(v ContextHookCallback) {}

func (self ContextHook) SetUserData(v uintptr) {}

func (self *ContextHook) HookId() ID { var r0 ID; return r0 }

func (self *ContextHook) Type() ContextHookType { var r0 ContextHookType; return r0 }

func (self *ContextHook) Owner() ID { var r0 ID; return r0 }

func (self *ContextHook) Callback() ContextHookCallback { var r0 ContextHookCallback; return r0 }

func (self *ContextHook) UserData() uintptr { var r0 uintptr; return r0 }

func (self DataTypeInfo) SetSize(v uint64) {}

func (self DataTypeInfo) SetName(v string) {}

func (self DataTypeInfo) SetPrintFmt(v string) {}

func (self DataTypeInfo) SetScanFmt(v string) {}

func (self *DataTypeInfo) Size() uint64 { var r0 uint64; return r0 }

func (self *DataTypeInfo) Name() string { var r0 string; return r0 }

func (self *DataTypeInfo) PrintFmt() string { var r0 string; return r0 }

func (self *DataTypeInfo) ScanFmt() string { var r0 string; return r0 }

func (self DataTypeStorage) SetData(v *[8]byte) {}

func (self *DataTypeStorage) Data() [8](byte) { var r0 [8](byte); return r0 }

func (self DeactivatedItemData) SetID(v ID) {}

func (self DeactivatedItemData) SetElapseFrame(v int32) {}

func (self DeactivatedItemData) SetHasBeenEditedBefore(v bool) {}

func (self DeactivatedItemData) SetIsAlive(v bool) {}

func (self *DeactivatedItemData) ID() ID { var r0 ID; return r0 }

func (self *DeactivatedItemData) ElapseFrame() int32 { var r0 int32; return r0 }

func (self *DeactivatedItemData) HasBeenEditedBefore() bool { var r0 bool; return r0 }

func (self *DeactivatedItemData) IsAlive() bool { var r0 bool; return r0 }

func (self DebugAllocEntry) SetFrameCount(v int32) {}

func (self DebugAllocEntry) SetAllocCount(v int16) {}

func (self DebugAllocEntry) SetFreeCount(v int16) {}

func (self *DebugAllocEntry) FrameCount() int32 { var r0 int32; return r0 }

func (self *DebugAllocEntry) AllocCount() int16 { var r0 int16; return r0 }

func (self *DebugAllocEntry) FreeCount() int16 { var r0 int16; return r0 }

func (self DebugAllocInfo) SetTotalAllocCount(v int32) {}

func (self DebugAllocInfo) SetTotalFreeCount(v int32) {}

func (self DebugAllocInfo) SetLastEntriesIdx(v int16) {}

func (self DebugAllocInfo) SetLastEntriesBuf(v *[6]DebugAllocEntry) {}

func (self *DebugAllocInfo) TotalAllocCount() int32 { var r0 int32; return r0 }

func (self *DebugAllocInfo) TotalFreeCount() int32 { var r0 int32; return r0 }

func (self *DebugAllocInfo) LastEntriesIdx() int16 { var r0 int16; return r0 }

func (self *DebugAllocInfo) LastEntriesBuf() [6]DebugAllocEntry { var r0 [6]DebugAllocEntry; return r0 }

func (self DockContext) SetNodes(v Storage) {}

func (self DockContext) SetRequests(v vectors.Vector[DockRequest]) {}

func (self DockContext) SetNodesSettings(v vectors.Vector[DockNodeSettings]) {}

func (self DockContext) SetWantFullRebuild(v bool) {}

func (self *DockContext) Nodes() Storage { var r0 Storage; return r0 }

func (self *DockContext) Requests() vectors.Vector[DockRequest] {
	var r0 vectors.Vector[DockRequest]
	return r0
}

func (self *DockContext) NodesSettings() vectors.Vector[DockNodeSettings] {
	var r0 vectors.Vector[DockNodeSettings]
	return r0
}

func (self *DockContext) WantFullRebuild() bool { var r0 bool; return r0 }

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

func (self *DockNode) ID() ID { var r0 ID; return r0 }

func (self *DockNode) SharedFlags() DockNodeFlags { var r0 DockNodeFlags; return r0 }

func (self *DockNode) LocalFlags() DockNodeFlags { var r0 DockNodeFlags; return r0 }

func (self *DockNode) LocalFlagsInWindows() DockNodeFlags { var r0 DockNodeFlags; return r0 }

func (self *DockNode) MergedFlags() DockNodeFlags { var r0 DockNodeFlags; return r0 }

func (self *DockNode) State() DockNodeState { var r0 DockNodeState; return r0 }

func (self *DockNode) ParentNode() *DockNode { var r0 *DockNode; return r0 }

func (self *DockNode) ChildNodes() [2]*DockNode { var r0 [2]*DockNode; return r0 }

func (self *DockNode) Windows() vectors.Vector[Window] { var r0 vectors.Vector[Window]; return r0 }

func (self *DockNode) TabBar() *TabBar { var r0 *TabBar; return r0 }

func (self *DockNode) Pos() Vec2 { var r0 Vec2; return r0 }

func (self *DockNode) Size() Vec2 { var r0 Vec2; return r0 }

func (self *DockNode) SizeRef() Vec2 { var r0 Vec2; return r0 }

func (self *DockNode) SplitAxis() Axis { var r0 Axis; return r0 }

func (self *DockNode) WindowClass() WindowClass { var r0 WindowClass; return r0 }

func (self *DockNode) LastBgColor() uint32 { var r0 uint32; return r0 }

func (self *DockNode) HostWindow() *Window { var r0 *Window; return r0 }

func (self *DockNode) VisibleWindow() *Window { var r0 *Window; return r0 }

func (self *DockNode) CentralNode() *DockNode { var r0 *DockNode; return r0 }

func (self *DockNode) OnlyNodeWithWindows() *DockNode { var r0 *DockNode; return r0 }

func (self *DockNode) CountNodeWithWindows() int32 { var r0 int32; return r0 }

func (self *DockNode) LastFrameAlive() int32 { var r0 int32; return r0 }

func (self *DockNode) LastFrameActive() int32 { var r0 int32; return r0 }

func (self *DockNode) LastFrameFocused() int32 { var r0 int32; return r0 }

func (self *DockNode) LastFocusedNodeId() ID { var r0 ID; return r0 }

func (self *DockNode) SelectedTabId() ID { var r0 ID; return r0 }

func (self *DockNode) WantCloseTabId() ID { var r0 ID; return r0 }

func (self *DockNode) RefViewportId() ID { var r0 ID; return r0 }

func (self *DockNode) AuthorityForPos() DataAuthority { var r0 DataAuthority; return r0 }

func (self *DockNode) AuthorityForSize() DataAuthority { var r0 DataAuthority; return r0 }

func (self *DockNode) AuthorityForViewport() DataAuthority { var r0 DataAuthority; return r0 }

func (self *DockNode) IsVisible() bool { var r0 bool; return r0 }

func (self *DockNode) IsFocused() bool { var r0 bool; return r0 }

func (self *DockNode) IsBgDrawnThisFrame() bool { var r0 bool; return r0 }

func (self *DockNode) HasCloseButton() bool { var r0 bool; return r0 }

func (self *DockNode) HasWindowMenuButton() bool { var r0 bool; return r0 }

func (self *DockNode) HasCentralNodeChild() bool { var r0 bool; return r0 }

func (self *DockNode) WantCloseAll() bool { var r0 bool; return r0 }

func (self *DockNode) WantLockSizeOnce() bool { var r0 bool; return r0 }

func (self *DockNode) WantMouseMove() bool { var r0 bool; return r0 }

func (self *DockNode) WantHiddenTabBarUpdate() bool { var r0 bool; return r0 }

func (self *DockNode) WantHiddenTabBarToggle() bool { var r0 bool; return r0 }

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

func (self *ErrorRecoveryState) SizeOfWindowStack() int16 { var r0 int16; return r0 }

func (self *ErrorRecoveryState) SizeOfIDStack() int16 { var r0 int16; return r0 }

func (self *ErrorRecoveryState) SizeOfTreeStack() int16 { var r0 int16; return r0 }

func (self *ErrorRecoveryState) SizeOfColorStack() int16 { var r0 int16; return r0 }

func (self *ErrorRecoveryState) SizeOfStyleVarStack() int16 { var r0 int16; return r0 }

func (self *ErrorRecoveryState) SizeOfFontStack() int16 { var r0 int16; return r0 }

func (self *ErrorRecoveryState) SizeOfFocusScopeStack() int16 { var r0 int16; return r0 }

func (self *ErrorRecoveryState) SizeOfGroupStack() int16 { var r0 int16; return r0 }

func (self *ErrorRecoveryState) SizeOfItemFlagsStack() int16 { var r0 int16; return r0 }

func (self *ErrorRecoveryState) SizeOfBeginPopupStack() int16 { var r0 int16; return r0 }

func (self *ErrorRecoveryState) SizeOfDisabledStack() int16 { var r0 int16; return r0 }

func (self FocusScopeData) SetID(v ID) {}

func (self FocusScopeData) SetWindowID(v ID) {}

func (self *FocusScopeData) ID() ID { var r0 ID; return r0 }

func (self *FocusScopeData) WindowID() ID { var r0 ID; return r0 }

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

func (self *GroupData) WindowID() ID { var r0 ID; return r0 }

func (self *GroupData) BackupCursorPos() Vec2 { var r0 Vec2; return r0 }

func (self *GroupData) BackupCursorMaxPos() Vec2 { var r0 Vec2; return r0 }

func (self *GroupData) BackupCursorPosPrevLine() Vec2 { var r0 Vec2; return r0 }

func (self *GroupData) BackupIndent() Vec1 { var r0 Vec1; return r0 }

func (self *GroupData) BackupGroupOffset() Vec1 { var r0 Vec1; return r0 }

func (self *GroupData) BackupCurrLineSize() Vec2 { var r0 Vec2; return r0 }

func (self *GroupData) BackupCurrLineTextBaseOffset() float32 { var r0 float32; return r0 }

func (self *GroupData) BackupActiveIdIsAlive() ID { var r0 ID; return r0 }

func (self *GroupData) BackupDeactivatedIdIsAlive() bool { var r0 bool; return r0 }

func (self *GroupData) BackupHoveredIdIsAlive() bool { var r0 bool; return r0 }

func (self *GroupData) BackupIsSameLine() bool { var r0 bool; return r0 }

func (self *GroupData) EmitItem() bool { var r0 bool; return r0 }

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

func (self *IDStackTool) LastActiveFrame() int32 { var r0 int32; return r0 }

func (self *IDStackTool) StackLevel() int32 { var r0 int32; return r0 }

func (self *IDStackTool) QueryMainId() ID { var r0 ID; return r0 }

func (self *IDStackTool) Results() vectors.Vector[StackLevelInfo] {
	var r0 vectors.Vector[StackLevelInfo]
	return r0
}

func (self *IDStackTool) QueryHookActive() bool { var r0 bool; return r0 }

func (self *IDStackTool) OptHexEncodeNonAsciiChars() bool { var r0 bool; return r0 }

func (self *IDStackTool) OptCopyToClipboardOnCtrlC() bool { var r0 bool; return r0 }

func (self *IDStackTool) CopyToClipboardLastTime() float32 { var r0 float32; return r0 }

func (self *IDStackTool) ResultPathsBuf() TextBuffer { var r0 TextBuffer; return r0 }

func (self *IDStackTool) ResultTempBuf() TextBuffer { var r0 TextBuffer; return r0 }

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

func (self *IO) ConfigFlags() ConfigFlags { var r0 ConfigFlags; return r0 }

func (self *IO) BackendFlags() BackendFlags { var r0 BackendFlags; return r0 }

func (self *IO) DisplaySize() Vec2 { var r0 Vec2; return r0 }

func (self *IO) DisplayFramebufferScale() Vec2 { var r0 Vec2; return r0 }

func (self *IO) DeltaTime() float32 { var r0 float32; return r0 }

func (self *IO) IniSavingRate() float32 { var r0 float32; return r0 }

func (self *IO) IniFilename() string { var r0 string; return r0 }

func (self *IO) LogFilename() string { var r0 string; return r0 }

func (self *IO) UserData() uintptr { var r0 uintptr; return r0 }

func (self *IO) Fonts() *FontAtlas { var r0 *FontAtlas; return r0 }

func (self *IO) FontDefault() *Font { var r0 *Font; return r0 }

func (self *IO) FontAllowUserScaling() bool { var r0 bool; return r0 }

func (self *IO) ConfigNavSwapGamepadButtons() bool { var r0 bool; return r0 }

func (self *IO) ConfigNavMoveSetMousePos() bool { var r0 bool; return r0 }

func (self *IO) ConfigNavCaptureKeyboard() bool { var r0 bool; return r0 }

func (self *IO) ConfigNavEscapeClearFocusItem() bool { var r0 bool; return r0 }

func (self *IO) ConfigNavEscapeClearFocusWindow() bool { var r0 bool; return r0 }

func (self *IO) ConfigNavCursorVisibleAuto() bool { var r0 bool; return r0 }

func (self *IO) ConfigNavCursorVisibleAlways() bool { var r0 bool; return r0 }

func (self *IO) ConfigDockingNoSplit() bool { var r0 bool; return r0 }

func (self *IO) ConfigDockingWithShift() bool { var r0 bool; return r0 }

func (self *IO) ConfigDockingAlwaysTabBar() bool { var r0 bool; return r0 }

func (self *IO) ConfigDockingTransparentPayload() bool { var r0 bool; return r0 }

func (self *IO) ConfigViewportsNoAutoMerge() bool { var r0 bool; return r0 }

func (self *IO) ConfigViewportsNoTaskBarIcon() bool { var r0 bool; return r0 }

func (self *IO) ConfigViewportsNoDecoration() bool { var r0 bool; return r0 }

func (self *IO) ConfigViewportsNoDefaultParent() bool { var r0 bool; return r0 }

func (self *IO) ConfigViewportsPlatformFocusSetsImGuiFocus() bool { var r0 bool; return r0 }

func (self *IO) ConfigDpiScaleFonts() bool { var r0 bool; return r0 }

func (self *IO) ConfigDpiScaleViewports() bool { var r0 bool; return r0 }

func (self *IO) MouseDrawCursor() bool { var r0 bool; return r0 }

func (self *IO) ConfigMacOSXBehaviors() bool { var r0 bool; return r0 }

func (self *IO) ConfigInputTrickleEventQueue() bool { var r0 bool; return r0 }

func (self *IO) ConfigInputTextCursorBlink() bool { var r0 bool; return r0 }

func (self *IO) ConfigInputTextEnterKeepActive() bool { var r0 bool; return r0 }

func (self *IO) ConfigDragClickToInputText() bool { var r0 bool; return r0 }

func (self *IO) ConfigWindowsResizeFromEdges() bool { var r0 bool; return r0 }

func (self *IO) ConfigWindowsMoveFromTitleBarOnly() bool { var r0 bool; return r0 }

func (self *IO) ConfigWindowsCopyContentsWithCtrlC() bool { var r0 bool; return r0 }

func (self *IO) ConfigScrollbarScrollByPage() bool { var r0 bool; return r0 }

func (self *IO) ConfigMemoryCompactTimer() float32 { var r0 float32; return r0 }

func (self *IO) MouseDoubleClickTime() float32 { var r0 float32; return r0 }

func (self *IO) MouseDoubleClickMaxDist() float32 { var r0 float32; return r0 }

func (self *IO) MouseDragThreshold() float32 { var r0 float32; return r0 }

func (self *IO) KeyRepeatDelay() float32 { var r0 float32; return r0 }

func (self *IO) KeyRepeatRate() float32 { var r0 float32; return r0 }

func (self *IO) ConfigErrorRecovery() bool { var r0 bool; return r0 }

func (self *IO) ConfigErrorRecoveryEnableAssert() bool { var r0 bool; return r0 }

func (self *IO) ConfigErrorRecoveryEnableDebugLog() bool { var r0 bool; return r0 }

func (self *IO) ConfigErrorRecoveryEnableTooltip() bool { var r0 bool; return r0 }

func (self *IO) ConfigDebugIsDebuggerPresent() bool { var r0 bool; return r0 }

func (self *IO) ConfigDebugHighlightIdConflicts() bool { var r0 bool; return r0 }

func (self *IO) ConfigDebugHighlightIdConflictsShowItemPicker() bool { var r0 bool; return r0 }

func (self *IO) ConfigDebugBeginReturnValueOnce() bool { var r0 bool; return r0 }

func (self *IO) ConfigDebugBeginReturnValueLoop() bool { var r0 bool; return r0 }

func (self *IO) ConfigDebugIgnoreFocusLoss() bool { var r0 bool; return r0 }

func (self *IO) ConfigDebugIniSettings() bool { var r0 bool; return r0 }

func (self *IO) BackendPlatformName() string { var r0 string; return r0 }

func (self *IO) BackendRendererName() string { var r0 string; return r0 }

func (self *IO) BackendPlatformUserData() uintptr { var r0 uintptr; return r0 }

func (self *IO) BackendRendererUserData() uintptr { var r0 uintptr; return r0 }

func (self *IO) BackendLanguageUserData() uintptr { var r0 uintptr; return r0 }

func (self *IO) WantCaptureMouse() bool { var r0 bool; return r0 }

func (self *IO) WantCaptureKeyboard() bool { var r0 bool; return r0 }

func (self *IO) WantTextInput() bool { var r0 bool; return r0 }

func (self *IO) WantSetMousePos() bool { var r0 bool; return r0 }

func (self *IO) WantSaveIniSettings() bool { var r0 bool; return r0 }

func (self *IO) NavActive() bool { var r0 bool; return r0 }

func (self *IO) NavVisible() bool { var r0 bool; return r0 }

func (self *IO) Framerate() float32 { var r0 float32; return r0 }

func (self *IO) MetricsRenderVertices() int32 { var r0 int32; return r0 }

func (self *IO) MetricsRenderIndices() int32 { var r0 int32; return r0 }

func (self *IO) MetricsRenderWindows() int32 { var r0 int32; return r0 }

func (self *IO) MetricsActiveWindows() int32 { var r0 int32; return r0 }

func (self *IO) MouseDelta() Vec2 { var r0 Vec2; return r0 }

func (self *IO) Ctx() *Context { var r0 *Context; return r0 }

func (self *IO) MousePos() Vec2 { var r0 Vec2; return r0 }

func (self *IO) MouseDown() [5]bool { var r0 [5]bool; return r0 }

func (self *IO) MouseWheel() float32 { var r0 float32; return r0 }

func (self *IO) MouseWheelH() float32 { var r0 float32; return r0 }

func (self *IO) MouseSource() MouseSource { var r0 MouseSource; return r0 }

func (self *IO) MouseHoveredViewport() ID { var r0 ID; return r0 }

func (self *IO) KeyCtrl() bool { var r0 bool; return r0 }

func (self *IO) KeyShift() bool { var r0 bool; return r0 }

func (self *IO) KeyAlt() bool { var r0 bool; return r0 }

func (self *IO) KeySuper() bool { var r0 bool; return r0 }

func (self *IO) KeyMods() KeyChord { var r0 KeyChord; return r0 }

func (self *IO) KeysData() [155]KeyData { var r0 [155]KeyData; return r0 }

func (self *IO) WantCaptureMouseUnlessPopupClose() bool { var r0 bool; return r0 }

func (self *IO) MousePosPrev() Vec2 { var r0 Vec2; return r0 }

func (self *IO) MouseClickedPos() [5]Vec2 { var r0 [5]Vec2; return r0 }

func (self *IO) MouseClickedTime() [5]float64 { var r0 [5]float64; return r0 }

func (self *IO) MouseClicked() [5]bool { var r0 [5]bool; return r0 }

func (self *IO) MouseDoubleClicked() [5]bool { var r0 [5]bool; return r0 }

func (self *IO) MouseClickedCount() [5](uint16) { var r0 [5](uint16); return r0 }

func (self *IO) MouseClickedLastCount() [5](uint16) { var r0 [5](uint16); return r0 }

func (self *IO) MouseReleased() [5]bool { var r0 [5]bool; return r0 }

func (self *IO) MouseReleasedTime() [5]float64 { var r0 [5]float64; return r0 }

func (self *IO) MouseDownOwned() [5]bool { var r0 [5]bool; return r0 }

func (self *IO) MouseDownOwnedUnlessPopupClose() [5]bool { var r0 [5]bool; return r0 }

func (self *IO) MouseWheelRequestAxisSwap() bool { var r0 bool; return r0 }

func (self *IO) MouseCtrlLeftAsRightClick() bool { var r0 bool; return r0 }

func (self *IO) MouseDownDuration() [5]float32 { var r0 [5]float32; return r0 }

func (self *IO) MouseDownDurationPrev() [5]float32 { var r0 [5]float32; return r0 }

func (self *IO) MouseDragMaxDistanceAbs() [5]Vec2 { var r0 [5]Vec2; return r0 }

func (self *IO) MouseDragMaxDistanceSqr() [5]float32 { var r0 [5]float32; return r0 }

func (self *IO) PenPressure() float32 { var r0 float32; return r0 }

func (self *IO) AppFocusLost() bool { var r0 bool; return r0 }

func (self *IO) AppAcceptingEvents() bool { var r0 bool; return r0 }

func (self *IO) InputQueueSurrogate() uint16 { var r0 uint16; return r0 }

func (self *IO) InputQueueCharacters() vectors.Vector[(Wchar)] {
	var r0 vectors.Vector[(Wchar)]
	return r0
}

func (self InputEvent) SetType(v InputEventType) {}

func (self InputEvent) SetSource(v InputSource) {}

func (self InputEvent) SetEventId(v uint32) {}

func (self InputEvent) SetAddedByTestEngine(v bool) {}

func (self *InputEvent) Type() InputEventType { var r0 InputEventType; return r0 }

func (self *InputEvent) Source() InputSource { var r0 InputSource; return r0 }

func (self *InputEvent) EventId() uint32 { var r0 uint32; return r0 }

func (self *InputEvent) AddedByTestEngine() bool { var r0 bool; return r0 }

func (self InputEventAppFocused) SetFocused(v bool) {}

func (self *InputEventAppFocused) Focused() bool { var r0 bool; return r0 }

func (self InputEventKey) SetKey(v Key) {}

func (self InputEventKey) SetDown(v bool) {}

func (self InputEventKey) SetAnalogValue(v float32) {}

func (self *InputEventKey) Key() Key { var r0 Key; return r0 }

func (self *InputEventKey) Down() bool { var r0 bool; return r0 }

func (self *InputEventKey) AnalogValue() float32 { var r0 float32; return r0 }

func (self InputEventMouseButton) SetButton(v int32) {}

func (self InputEventMouseButton) SetDown(v bool) {}

func (self InputEventMouseButton) SetMouseSource(v MouseSource) {}

func (self *InputEventMouseButton) Button() int32 { var r0 int32; return r0 }

func (self *InputEventMouseButton) Down() bool { var r0 bool; return r0 }

func (self *InputEventMouseButton) MouseSource() MouseSource { var r0 MouseSource; return r0 }

func (self InputEventMousePos) SetPosX(v float32) {}

func (self InputEventMousePos) SetPosY(v float32) {}

func (self InputEventMousePos) SetMouseSource(v MouseSource) {}

func (self *InputEventMousePos) PosX() float32 { var r0 float32; return r0 }

func (self *InputEventMousePos) PosY() float32 { var r0 float32; return r0 }

func (self *InputEventMousePos) MouseSource() MouseSource { var r0 MouseSource; return r0 }

func (self InputEventMouseViewport) SetHoveredViewportID(v ID) {}

func (self *InputEventMouseViewport) HoveredViewportID() ID { var r0 ID; return r0 }

func (self InputEventMouseWheel) SetWheelX(v float32) {}

func (self InputEventMouseWheel) SetWheelY(v float32) {}

func (self InputEventMouseWheel) SetMouseSource(v MouseSource) {}

func (self *InputEventMouseWheel) WheelX() float32 { var r0 float32; return r0 }

func (self *InputEventMouseWheel) WheelY() float32 { var r0 float32; return r0 }

func (self *InputEventMouseWheel) MouseSource() MouseSource { var r0 MouseSource; return r0 }

func (self InputEventText) SetChar(v uint32) {}

func (self *InputEventText) Char() uint32 { var r0 uint32; return r0 }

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

func (self *InputTextCallbackData) Ctx() *Context { var r0 *Context; return r0 }

func (self *InputTextCallbackData) EventFlag() InputTextFlags { var r0 InputTextFlags; return r0 }

func (self *InputTextCallbackData) Flags() InputTextFlags { var r0 InputTextFlags; return r0 }

func (self *InputTextCallbackData) UserData() uintptr { var r0 uintptr; return r0 }

func (self *InputTextCallbackData) EventChar() Wchar { var r0 Wchar; return r0 }

func (self *InputTextCallbackData) EventKey() Key { var r0 Key; return r0 }

func (self *InputTextCallbackData) Buf() string { var r0 string; return r0 }

func (self *InputTextCallbackData) BufTextLen() int32 { var r0 int32; return r0 }

func (self *InputTextCallbackData) BufSize() int32 { var r0 int32; return r0 }

func (self *InputTextCallbackData) BufDirty() bool { var r0 bool; return r0 }

func (self *InputTextCallbackData) CursorPos() int32 { var r0 int32; return r0 }

func (self *InputTextCallbackData) SelectionStart() int32 { var r0 int32; return r0 }

func (self *InputTextCallbackData) SelectionEnd() int32 { var r0 int32; return r0 }

func (self InputTextDeactivatedState) SetID(v ID) {}

func (self InputTextDeactivatedState) SetTextA(v vectors.Vector[int8]) {}

func (self *InputTextDeactivatedState) ID() ID { var r0 ID; return r0 }

func (self *InputTextDeactivatedState) TextA() vectors.Vector[int8] {
	var r0 vectors.Vector[int8]
	return r0
}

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

func (self *InputTextState) Ctx() *Context { var r0 *Context; return r0 }

func (self *InputTextState) Flags() InputTextFlags { var r0 InputTextFlags; return r0 }

func (self *InputTextState) ID() ID { var r0 ID; return r0 }

func (self *InputTextState) TextLen() int32 { var r0 int32; return r0 }

func (self *InputTextState) TextSrc() string { var r0 string; return r0 }

func (self *InputTextState) TextA() vectors.Vector[int8] { var r0 vectors.Vector[int8]; return r0 }

func (self *InputTextState) TextToRevertTo() vectors.Vector[int8] {
	var r0 vectors.Vector[int8]
	return r0
}

func (self *InputTextState) CallbackTextBackup() vectors.Vector[int8] {
	var r0 vectors.Vector[int8]
	return r0
}

func (self *InputTextState) BufCapacity() int32 { var r0 int32; return r0 }

func (self *InputTextState) Scroll() Vec2 { var r0 Vec2; return r0 }

func (self *InputTextState) LineCount() int32 { var r0 int32; return r0 }

func (self *InputTextState) WrapWidth() float32 { var r0 float32; return r0 }

func (self *InputTextState) CursorAnim() float32 { var r0 float32; return r0 }

func (self *InputTextState) CursorFollow() bool { var r0 bool; return r0 }

func (self *InputTextState) CursorCenterY() bool { var r0 bool; return r0 }

func (self *InputTextState) SelectedAllMouseLock() bool { var r0 bool; return r0 }

func (self *InputTextState) Edited() bool { var r0 bool; return r0 }

func (self *InputTextState) WantReloadUserBuf() bool { var r0 bool; return r0 }

func (self *InputTextState) LastMoveDirectionLR() int { var r0 int; return r0 }

func (self *InputTextState) ReloadSelectionStart() int32 { var r0 int32; return r0 }

func (self *InputTextState) ReloadSelectionEnd() int32 { var r0 int32; return r0 }

func (self KeyData) SetDown(v bool) {}

func (self KeyData) SetDownDuration(v float32) {}

func (self KeyData) SetDownDurationPrev(v float32) {}

func (self KeyData) SetAnalogValue(v float32) {}

func (self *KeyData) Down() bool { var r0 bool; return r0 }

func (self *KeyData) DownDuration() float32 { var r0 float32; return r0 }

func (self *KeyData) DownDurationPrev() float32 { var r0 float32; return r0 }

func (self *KeyData) AnalogValue() float32 { var r0 float32; return r0 }

func (self KeyOwnerData) SetOwnerCurr(v ID) {}

func (self KeyOwnerData) SetOwnerNext(v ID) {}

func (self KeyOwnerData) SetLockThisFrame(v bool) {}

func (self KeyOwnerData) SetLockUntilRelease(v bool) {}

func (self *KeyOwnerData) OwnerCurr() ID { var r0 ID; return r0 }

func (self *KeyOwnerData) OwnerNext() ID { var r0 ID; return r0 }

func (self *KeyOwnerData) LockThisFrame() bool { var r0 bool; return r0 }

func (self *KeyOwnerData) LockUntilRelease() bool { var r0 bool; return r0 }

func (self KeyRoutingData) SetNextEntryIndex(v KeyRoutingIndex) {}

func (self KeyRoutingData) SetMods(v uint16) {}

func (self KeyRoutingData) SetRoutingCurrScore(v uint16) {}

func (self KeyRoutingData) SetRoutingNextScore(v uint16) {}

func (self KeyRoutingData) SetRoutingCurr(v ID) {}

func (self KeyRoutingData) SetRoutingNext(v ID) {}

func (self *KeyRoutingData) NextEntryIndex() KeyRoutingIndex { var r0 KeyRoutingIndex; return r0 }

func (self *KeyRoutingData) Mods() uint16 { var r0 uint16; return r0 }

func (self *KeyRoutingData) RoutingCurrScore() uint16 { var r0 uint16; return r0 }

func (self *KeyRoutingData) RoutingNextScore() uint16 { var r0 uint16; return r0 }

func (self *KeyRoutingData) RoutingCurr() ID { var r0 ID; return r0 }

func (self *KeyRoutingData) RoutingNext() ID { var r0 ID; return r0 }

func (self KeyRoutingTable) SetIndex(v *[155]KeyRoutingIndex) {}

func (self KeyRoutingTable) SetEntries(v vectors.Vector[KeyRoutingData]) {}

func (self KeyRoutingTable) SetEntriesNext(v vectors.Vector[KeyRoutingData]) {}

func (self *KeyRoutingTable) Index() [155]KeyRoutingIndex { var r0 [155]KeyRoutingIndex; return r0 }

func (self *KeyRoutingTable) Entries() vectors.Vector[KeyRoutingData] {
	var r0 vectors.Vector[KeyRoutingData]
	return r0
}

func (self *KeyRoutingTable) EntriesNext() vectors.Vector[KeyRoutingData] {
	var r0 vectors.Vector[KeyRoutingData]
	return r0
}

func (self LastItemData) SetID(v ID) {}

func (self LastItemData) SetItemFlags(v ItemFlags) {}

func (self LastItemData) SetStatusFlags(v ItemStatusFlags) {}

func (self LastItemData) SetRect(v Rect) {}

func (self LastItemData) SetNavRect(v Rect) {}

func (self LastItemData) SetDisplayRect(v Rect) {}

func (self LastItemData) SetClipRect(v Rect) {}

func (self LastItemData) SetShortcut(v KeyChord) {}

func (self *LastItemData) ID() ID { var r0 ID; return r0 }

func (self *LastItemData) ItemFlags() ItemFlags { var r0 ItemFlags; return r0 }

func (self *LastItemData) StatusFlags() ItemStatusFlags { var r0 ItemStatusFlags; return r0 }

func (self *LastItemData) Rect() Rect { var r0 Rect; return r0 }

func (self *LastItemData) NavRect() Rect { var r0 Rect; return r0 }

func (self *LastItemData) DisplayRect() Rect { var r0 Rect; return r0 }

func (self *LastItemData) ClipRect() Rect { var r0 Rect; return r0 }

func (self *LastItemData) Shortcut() KeyChord { var r0 KeyChord; return r0 }

func (self ListClipper) SetCtx(v *Context) {}

func (self ListClipper) SetDisplayStart(v int32) {}

func (self ListClipper) SetDisplayEnd(v int32) {}

func (self ListClipper) SetItemsCount(v int32) {}

func (self ListClipper) SetItemsHeight(v float32) {}

func (self ListClipper) SetStartPosY(v float64) {}

func (self ListClipper) SetStartSeekOffsetY(v float64) {}

func (self ListClipper) SetTempData(v uintptr) {}

func (self ListClipper) SetFlags(v ListClipperFlags) {}

func (self *ListClipper) Ctx() *Context { var r0 *Context; return r0 }

func (self *ListClipper) DisplayStart() int32 { var r0 int32; return r0 }

func (self *ListClipper) DisplayEnd() int32 { var r0 int32; return r0 }

func (self *ListClipper) ItemsCount() int32 { var r0 int32; return r0 }

func (self *ListClipper) ItemsHeight() float32 { var r0 float32; return r0 }

func (self *ListClipper) StartPosY() float64 { var r0 float64; return r0 }

func (self *ListClipper) StartSeekOffsetY() float64 { var r0 float64; return r0 }

func (self *ListClipper) TempData() uintptr { var r0 uintptr; return r0 }

func (self *ListClipper) Flags() ListClipperFlags { var r0 ListClipperFlags; return r0 }

func (self ListClipperData) SetListClipper(v *ListClipper) {}

func (self ListClipperData) SetLossynessOffset(v float32) {}

func (self ListClipperData) SetStepNo(v int32) {}

func (self ListClipperData) SetItemsFrozen(v int32) {}

func (self ListClipperData) SetRanges(v vectors.Vector[ListClipperRange]) {}

func (self *ListClipperData) ListClipper() *ListClipper { var r0 *ListClipper; return r0 }

func (self *ListClipperData) LossynessOffset() float32 { var r0 float32; return r0 }

func (self *ListClipperData) StepNo() int32 { var r0 int32; return r0 }

func (self *ListClipperData) ItemsFrozen() int32 { var r0 int32; return r0 }

func (self *ListClipperData) Ranges() vectors.Vector[ListClipperRange] {
	var r0 vectors.Vector[ListClipperRange]
	return r0
}

func (self ListClipperRange) SetMin(v int32) {}

func (self ListClipperRange) SetMax(v int32) {}

func (self ListClipperRange) SetPosToIndexConvert(v bool) {}

func (self ListClipperRange) SetPosToIndexOffsetMin(v int) {}

func (self ListClipperRange) SetPosToIndexOffsetMax(v int) {}

func (self *ListClipperRange) Min() int32 { var r0 int32; return r0 }

func (self *ListClipperRange) Max() int32 { var r0 int32; return r0 }

func (self *ListClipperRange) PosToIndexConvert() bool { var r0 bool; return r0 }

func (self *ListClipperRange) PosToIndexOffsetMin() int { var r0 int; return r0 }

func (self *ListClipperRange) PosToIndexOffsetMax() int { var r0 int; return r0 }

func (self LocEntry) SetKey(v LocKey) {}

func (self LocEntry) SetText(v string) {}

func (self *LocEntry) Key() LocKey { var r0 LocKey; return r0 }

func (self *LocEntry) Text() string { var r0 string; return r0 }

func (self MenuColumns) SetTotalWidth(v uint32) {}

func (self MenuColumns) SetNextTotalWidth(v uint32) {}

func (self MenuColumns) SetSpacing(v uint16) {}

func (self MenuColumns) SetOffsetIcon(v uint16) {}

func (self MenuColumns) SetOffsetLabel(v uint16) {}

func (self MenuColumns) SetOffsetShortcut(v uint16) {}

func (self MenuColumns) SetOffsetMark(v uint16) {}

func (self MenuColumns) SetWidths(v *[4]uint16) {}

func (self *MenuColumns) TotalWidth() uint32 { var r0 uint32; return r0 }

func (self *MenuColumns) NextTotalWidth() uint32 { var r0 uint32; return r0 }

func (self *MenuColumns) Spacing() uint16 { var r0 uint16; return r0 }

func (self *MenuColumns) OffsetIcon() uint16 { var r0 uint16; return r0 }

func (self *MenuColumns) OffsetLabel() uint16 { var r0 uint16; return r0 }

func (self *MenuColumns) OffsetShortcut() uint16 { var r0 uint16; return r0 }

func (self *MenuColumns) OffsetMark() uint16 { var r0 uint16; return r0 }

func (self *MenuColumns) Widths() [4](uint16) { var r0 [4](uint16); return r0 }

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

func (self *MetricsConfig) ShowDebugLog() bool { var r0 bool; return r0 }

func (self *MetricsConfig) ShowIDStackTool() bool { var r0 bool; return r0 }

func (self *MetricsConfig) ShowWindowsRects() bool { var r0 bool; return r0 }

func (self *MetricsConfig) ShowWindowsBeginOrder() bool { var r0 bool; return r0 }

func (self *MetricsConfig) ShowTablesRects() bool { var r0 bool; return r0 }

func (self *MetricsConfig) ShowDrawCmdMesh() bool { var r0 bool; return r0 }

func (self *MetricsConfig) ShowDrawCmdBoundingBoxes() bool { var r0 bool; return r0 }

func (self *MetricsConfig) ShowTextEncodingViewer() bool { var r0 bool; return r0 }

func (self *MetricsConfig) ShowTextureUsedRect() bool { var r0 bool; return r0 }

func (self *MetricsConfig) ShowDockingNodes() bool { var r0 bool; return r0 }

func (self *MetricsConfig) ShowWindowsRectsType() int32 { var r0 int32; return r0 }

func (self *MetricsConfig) ShowTablesRectsType() int32 { var r0 int32; return r0 }

func (self *MetricsConfig) HighlightMonitorIdx() int32 { var r0 int32; return r0 }

func (self *MetricsConfig) HighlightViewportID() ID { var r0 ID; return r0 }

func (self *MetricsConfig) ShowFontPreview() bool { var r0 bool; return r0 }

func (self MultiSelectIO) SetRequests(v vectors.Vector[SelectionRequest]) {}

func (self MultiSelectIO) SetRangeSrcItem(v SelectionUserData) {}

func (self MultiSelectIO) SetNavIdItem(v SelectionUserData) {}

func (self MultiSelectIO) SetNavIdSelected(v bool) {}

func (self MultiSelectIO) SetRangeSrcReset(v bool) {}

func (self MultiSelectIO) SetItemsCount(v int32) {}

func (self *MultiSelectIO) Requests() vectors.Vector[SelectionRequest] {
	var r0 vectors.Vector[SelectionRequest]
	return r0
}

func (self *MultiSelectIO) RangeSrcItem() SelectionUserData { var r0 SelectionUserData; return r0 }

func (self *MultiSelectIO) NavIdItem() SelectionUserData { var r0 SelectionUserData; return r0 }

func (self *MultiSelectIO) NavIdSelected() bool { var r0 bool; return r0 }

func (self *MultiSelectIO) RangeSrcReset() bool { var r0 bool; return r0 }

func (self *MultiSelectIO) ItemsCount() int32 { var r0 int32; return r0 }

func (self MultiSelectState) SetWindow(v *Window) {}

func (self MultiSelectState) SetID(v ID) {}

func (self MultiSelectState) SetLastFrameActive(v int32) {}

func (self MultiSelectState) SetLastSelectionSize(v int32) {}

func (self MultiSelectState) SetRangeSelected(v int) {}

func (self MultiSelectState) SetNavIdSelected(v int) {}

func (self MultiSelectState) SetRangeSrcItem(v SelectionUserData) {}

func (self MultiSelectState) SetNavIdItem(v SelectionUserData) {}

func (self *MultiSelectState) Window() *Window { var r0 *Window; return r0 }

func (self *MultiSelectState) ID() ID { var r0 ID; return r0 }

func (self *MultiSelectState) LastFrameActive() int32 { var r0 int32; return r0 }

func (self *MultiSelectState) LastSelectionSize() int32 { var r0 int32; return r0 }

func (self *MultiSelectState) RangeSelected() int { var r0 int; return r0 }

func (self *MultiSelectState) NavIdSelected() int { var r0 int; return r0 }

func (self *MultiSelectState) RangeSrcItem() SelectionUserData { var r0 SelectionUserData; return r0 }

func (self *MultiSelectState) NavIdItem() SelectionUserData { var r0 SelectionUserData; return r0 }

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

func (self *MultiSelectTempData) IO() MultiSelectIO { var r0 MultiSelectIO; return r0 }

func (self *MultiSelectTempData) Storage() *MultiSelectState { var r0 *MultiSelectState; return r0 }

func (self *MultiSelectTempData) FocusScopeId() ID { var r0 ID; return r0 }

func (self *MultiSelectTempData) Flags() MultiSelectFlags { var r0 MultiSelectFlags; return r0 }

func (self *MultiSelectTempData) ScopeRectMin() Vec2 { var r0 Vec2; return r0 }

func (self *MultiSelectTempData) BackupCursorMaxPos() Vec2 { var r0 Vec2; return r0 }

func (self *MultiSelectTempData) LastSubmittedItem() SelectionUserData {
	var r0 SelectionUserData
	return r0
}

func (self *MultiSelectTempData) BoxSelectId() ID { var r0 ID; return r0 }

func (self *MultiSelectTempData) KeyMods() KeyChord { var r0 KeyChord; return r0 }

func (self *MultiSelectTempData) LoopRequestSetAll() int { var r0 int; return r0 }

func (self *MultiSelectTempData) IsEndIO() bool { var r0 bool; return r0 }

func (self *MultiSelectTempData) IsFocused() bool { var r0 bool; return r0 }

func (self *MultiSelectTempData) IsKeyboardSetRange() bool { var r0 bool; return r0 }

func (self *MultiSelectTempData) NavIdPassedBy() bool { var r0 bool; return r0 }

func (self *MultiSelectTempData) RangeSrcPassedBy() bool { var r0 bool; return r0 }

func (self *MultiSelectTempData) RangeDstPassedBy() bool { var r0 bool; return r0 }

func (self NavItemData) SetWindow(v *Window) {}

func (self NavItemData) SetID(v ID) {}

func (self NavItemData) SetFocusScopeId(v ID) {}

func (self NavItemData) SetRectRel(v Rect) {}

func (self NavItemData) SetItemFlags(v ItemFlags) {}

func (self NavItemData) SetDistBox(v float32) {}

func (self NavItemData) SetDistCenter(v float32) {}

func (self NavItemData) SetDistAxial(v float32) {}

func (self NavItemData) SetSelectionUserData(v SelectionUserData) {}

func (self *NavItemData) Window() *Window { var r0 *Window; return r0 }

func (self *NavItemData) ID() ID { var r0 ID; return r0 }

func (self *NavItemData) FocusScopeId() ID { var r0 ID; return r0 }

func (self *NavItemData) RectRel() Rect { var r0 Rect; return r0 }

func (self *NavItemData) ItemFlags() ItemFlags { var r0 ItemFlags; return r0 }

func (self *NavItemData) DistBox() float32 { var r0 float32; return r0 }

func (self *NavItemData) DistCenter() float32 { var r0 float32; return r0 }

func (self *NavItemData) DistAxial() float32 { var r0 float32; return r0 }

func (self *NavItemData) SelectionUserData() SelectionUserData { var r0 SelectionUserData; return r0 }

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

func (self *NextItemData) HasFlags() NextItemDataFlags { var r0 NextItemDataFlags; return r0 }

func (self *NextItemData) ItemFlags() ItemFlags { var r0 ItemFlags; return r0 }

func (self *NextItemData) FocusScopeId() ID { var r0 ID; return r0 }

func (self *NextItemData) SelectionUserData() SelectionUserData { var r0 SelectionUserData; return r0 }

func (self *NextItemData) Width() float32 { var r0 float32; return r0 }

func (self *NextItemData) Shortcut() KeyChord { var r0 KeyChord; return r0 }

func (self *NextItemData) ShortcutFlags() InputFlags { var r0 InputFlags; return r0 }

func (self *NextItemData) OpenVal() bool { var r0 bool; return r0 }

func (self *NextItemData) OpenCond() byte { var r0 byte; return r0 }

func (self *NextItemData) RefVal() DataTypeStorage { var r0 DataTypeStorage; return r0 }

func (self *NextItemData) StorageId() ID { var r0 ID; return r0 }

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

func (self *NextWindowData) HasFlags() NextWindowDataFlags { var r0 NextWindowDataFlags; return r0 }

func (self *NextWindowData) PosCond() Cond { var r0 Cond; return r0 }

func (self *NextWindowData) SizeCond() Cond { var r0 Cond; return r0 }

func (self *NextWindowData) CollapsedCond() Cond { var r0 Cond; return r0 }

func (self *NextWindowData) DockCond() Cond { var r0 Cond; return r0 }

func (self *NextWindowData) PosVal() Vec2 { var r0 Vec2; return r0 }

func (self *NextWindowData) PosPivotVal() Vec2 { var r0 Vec2; return r0 }

func (self *NextWindowData) SizeVal() Vec2 { var r0 Vec2; return r0 }

func (self *NextWindowData) ContentSizeVal() Vec2 { var r0 Vec2; return r0 }

func (self *NextWindowData) ScrollVal() Vec2 { var r0 Vec2; return r0 }

func (self *NextWindowData) WindowFlags() WindowFlags { var r0 WindowFlags; return r0 }

func (self *NextWindowData) ChildFlags() ChildFlags { var r0 ChildFlags; return r0 }

func (self *NextWindowData) PosUndock() bool { var r0 bool; return r0 }

func (self *NextWindowData) CollapsedVal() bool { var r0 bool; return r0 }

func (self *NextWindowData) SizeConstraintRect() Rect { var r0 Rect; return r0 }

func (self *NextWindowData) SizeCallback() SizeCallback { var r0 SizeCallback; return r0 }

func (self *NextWindowData) SizeCallbackUserData() uintptr { var r0 uintptr; return r0 }

func (self *NextWindowData) BgAlphaVal() float32 { var r0 float32; return r0 }

func (self *NextWindowData) ViewportId() ID { var r0 ID; return r0 }

func (self *NextWindowData) DockId() ID { var r0 ID; return r0 }

func (self *NextWindowData) WindowClass() WindowClass { var r0 WindowClass; return r0 }

func (self *NextWindowData) MenuBarOffsetMinVal() Vec2 { var r0 Vec2; return r0 }

func (self *NextWindowData) RefreshFlagsVal() WindowRefreshFlags {
	var r0 WindowRefreshFlags
	return r0
}

func (self OldColumnData) SetOffsetNorm(v float32) {}

func (self OldColumnData) SetOffsetNormBeforeResize(v float32) {}

func (self OldColumnData) SetFlags(v OldColumnFlags) {}

func (self OldColumnData) SetClipRect(v Rect) {}

func (self *OldColumnData) OffsetNorm() float32 { var r0 float32; return r0 }

func (self *OldColumnData) OffsetNormBeforeResize() float32 { var r0 float32; return r0 }

func (self *OldColumnData) Flags() OldColumnFlags { var r0 OldColumnFlags; return r0 }

func (self *OldColumnData) ClipRect() Rect { var r0 Rect; return r0 }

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

func (self *OldColumns) ID() ID { var r0 ID; return r0 }

func (self *OldColumns) Flags() OldColumnFlags { var r0 OldColumnFlags; return r0 }

func (self *OldColumns) IsFirstFrame() bool { var r0 bool; return r0 }

func (self *OldColumns) IsBeingResized() bool { var r0 bool; return r0 }

func (self *OldColumns) Current() int32 { var r0 int32; return r0 }

func (self *OldColumns) Count() int32 { var r0 int32; return r0 }

func (self *OldColumns) OffMinX() float32 { var r0 float32; return r0 }

func (self *OldColumns) OffMaxX() float32 { var r0 float32; return r0 }

func (self *OldColumns) LineMinY() float32 { var r0 float32; return r0 }

func (self *OldColumns) LineMaxY() float32 { var r0 float32; return r0 }

func (self *OldColumns) HostCursorPosY() float32 { var r0 float32; return r0 }

func (self *OldColumns) HostCursorMaxPosX() float32 { var r0 float32; return r0 }

func (self *OldColumns) HostInitialClipRect() Rect { var r0 Rect; return r0 }

func (self *OldColumns) HostBackupClipRect() Rect { var r0 Rect; return r0 }

func (self *OldColumns) HostBackupParentWorkRect() Rect { var r0 Rect; return r0 }

func (self *OldColumns) Columns() vectors.Vector[OldColumnData] {
	var r0 vectors.Vector[OldColumnData]
	return r0
}

func (self *OldColumns) Splitter() DrawListSplitter { var r0 DrawListSplitter; return r0 }

func (self OnceUponAFrame) SetRefFrame(v int32) {}

func (self *OnceUponAFrame) RefFrame() int32 { var r0 int32; return r0 }

func (self Payload) SetData(v uintptr) {}

func (self Payload) SetDataSize(v int32) {}

func (self Payload) SetSourceId(v ID) {}

func (self Payload) SetSourceParentId(v ID) {}

func (self Payload) SetDataFrameCount(v int32) {}

func (self Payload) SetDataType(v *[33]rune) {}

func (self Payload) SetPreview(v bool) {}

func (self Payload) SetDelivery(v bool) {}

func (self *Payload) Data() uintptr { var r0 uintptr; return r0 }

func (self *Payload) DataSize() int32 { var r0 int32; return r0 }

func (self *Payload) SourceId() ID { var r0 ID; return r0 }

func (self *Payload) SourceParentId() ID { var r0 ID; return r0 }

func (self *Payload) DataFrameCount() int32 { var r0 int32; return r0 }

func (self *Payload) DataType() [33]rune { var r0 [33]rune; return r0 }

func (self *Payload) Preview() bool { var r0 bool; return r0 }

func (self *Payload) Delivery() bool { var r0 bool; return r0 }

func (self PlatformIO) SetPlatformClipboardUserData(v uintptr) {}

func (self PlatformIO) SetPlatformOpenInShellUserData(v uintptr) {}

func (self PlatformIO) SetPlatformImeUserData(v uintptr) {}

func (self PlatformIO) SetPlatformLocaleDecimalPoint(v Wchar) {}

func (self PlatformIO) SetRendererTextureMaxWidth(v int32) {}

func (self PlatformIO) SetRendererTextureMaxHeight(v int32) {}

func (self PlatformIO) SetRendererRenderState(v uintptr) {}

func (self PlatformIO) SetMonitors(v vectors.Vector[PlatformMonitor]) {}

func (self *PlatformIO) PlatformClipboardUserData() uintptr { var r0 uintptr; return r0 }

func (self *PlatformIO) PlatformOpenInShellUserData() uintptr { var r0 uintptr; return r0 }

func (self *PlatformIO) PlatformImeUserData() uintptr { var r0 uintptr; return r0 }

func (self *PlatformIO) PlatformLocaleDecimalPoint() Wchar { var r0 Wchar; return r0 }

func (self *PlatformIO) RendererTextureMaxWidth() int32 { var r0 int32; return r0 }

func (self *PlatformIO) RendererTextureMaxHeight() int32 { var r0 int32; return r0 }

func (self *PlatformIO) RendererRenderState() uintptr { var r0 uintptr; return r0 }

func (self *PlatformIO) Monitors() vectors.Vector[PlatformMonitor] {
	var r0 vectors.Vector[PlatformMonitor]
	return r0
}

func (self *PlatformIO) Textures() vectors.Vector[TextureData] {
	var r0 vectors.Vector[TextureData]
	return r0
}

func (self *PlatformIO) Viewports() vectors.Vector[Viewport] {
	var r0 vectors.Vector[Viewport]
	return r0
}

func (self PlatformImeData) SetWantVisible(v bool) {}

func (self PlatformImeData) SetWantTextInput(v bool) {}

func (self PlatformImeData) SetInputPos(v Vec2) {}

func (self PlatformImeData) SetInputLineHeight(v float32) {}

func (self PlatformImeData) SetViewportId(v ID) {}

func (self *PlatformImeData) WantVisible() bool { var r0 bool; return r0 }

func (self *PlatformImeData) WantTextInput() bool { var r0 bool; return r0 }

func (self *PlatformImeData) InputPos() Vec2 { var r0 Vec2; return r0 }

func (self *PlatformImeData) InputLineHeight() float32 { var r0 float32; return r0 }

func (self *PlatformImeData) ViewportId() ID { var r0 ID; return r0 }

func (self PlatformMonitor) SetMainPos(v Vec2) {}

func (self PlatformMonitor) SetMainSize(v Vec2) {}

func (self PlatformMonitor) SetWorkPos(v Vec2) {}

func (self PlatformMonitor) SetWorkSize(v Vec2) {}

func (self PlatformMonitor) SetDpiScale(v float32) {}

func (self PlatformMonitor) SetPlatformHandle(v uintptr) {}

func (self *PlatformMonitor) MainPos() Vec2 { var r0 Vec2; return r0 }

func (self *PlatformMonitor) MainSize() Vec2 { var r0 Vec2; return r0 }

func (self *PlatformMonitor) WorkPos() Vec2 { var r0 Vec2; return r0 }

func (self *PlatformMonitor) WorkSize() Vec2 { var r0 Vec2; return r0 }

func (self *PlatformMonitor) DpiScale() float32 { var r0 float32; return r0 }

func (self *PlatformMonitor) PlatformHandle() uintptr { var r0 uintptr; return r0 }

func (self PopupData) SetPopupId(v ID) {}

func (self PopupData) SetWindow(v *Window) {}

func (self PopupData) SetRestoreNavWindow(v *Window) {}

func (self PopupData) SetParentNavLayer(v int32) {}

func (self PopupData) SetOpenFrameCount(v int32) {}

func (self PopupData) SetOpenParentId(v ID) {}

func (self PopupData) SetOpenPopupPos(v Vec2) {}

func (self PopupData) SetOpenMousePos(v Vec2) {}

func (self *PopupData) PopupId() ID { var r0 ID; return r0 }

func (self *PopupData) Window() *Window { var r0 *Window; return r0 }

func (self *PopupData) RestoreNavWindow() *Window { var r0 *Window; return r0 }

func (self *PopupData) ParentNavLayer() int32 { var r0 int32; return r0 }

func (self *PopupData) OpenFrameCount() int32 { var r0 int32; return r0 }

func (self *PopupData) OpenParentId() ID { var r0 ID; return r0 }

func (self *PopupData) OpenPopupPos() Vec2 { var r0 Vec2; return r0 }

func (self *PopupData) OpenMousePos() Vec2 { var r0 Vec2; return r0 }

func (self PtrOrIndex) SetPtr(v uintptr) {}

func (self PtrOrIndex) SetIndex(v int32) {}

func (self *PtrOrIndex) Ptr() uintptr { var r0 uintptr; return r0 }

func (self *PtrOrIndex) Index() int32 { var r0 int32; return r0 }

func (self SelectionBasicStorage) SetSize(v int32) {}

func (self SelectionBasicStorage) SetPreserveOrder(v bool) {}

func (self SelectionBasicStorage) SetUserData(v uintptr) {}

func (self SelectionBasicStorage) SetSelectionOrder(v int32) {}

func (self SelectionBasicStorage) SetStorage(v Storage) {}

func (self *SelectionBasicStorage) Size() int32 { var r0 int32; return r0 }

func (self *SelectionBasicStorage) PreserveOrder() bool { var r0 bool; return r0 }

func (self *SelectionBasicStorage) UserData() uintptr { var r0 uintptr; return r0 }

func (self *SelectionBasicStorage) SelectionOrder() int32 { var r0 int32; return r0 }

func (self *SelectionBasicStorage) Storage() Storage { var r0 Storage; return r0 }

func (self SelectionExternalStorage) SetUserData(v uintptr) {}

func (self *SelectionExternalStorage) UserData() uintptr { var r0 uintptr; return r0 }

func (self SelectionRequest) SetType(v SelectionRequestType) {}

func (self SelectionRequest) SetSelected(v bool) {}

func (self SelectionRequest) SetRangeDirection(v int) {}

func (self SelectionRequest) SetRangeFirstItem(v SelectionUserData) {}

func (self SelectionRequest) SetRangeLastItem(v SelectionUserData) {}

func (self *SelectionRequest) Type() SelectionRequestType { var r0 SelectionRequestType; return r0 }

func (self *SelectionRequest) Selected() bool { var r0 bool; return r0 }

func (self *SelectionRequest) RangeDirection() int { var r0 int; return r0 }

func (self *SelectionRequest) RangeFirstItem() SelectionUserData { var r0 SelectionUserData; return r0 }

func (self *SelectionRequest) RangeLastItem() SelectionUserData { var r0 SelectionUserData; return r0 }

func (self SettingsHandler) SetTypeName(v string) {}

func (self SettingsHandler) SetTypeHash(v ID) {}

func (self SettingsHandler) SetUserData(v uintptr) {}

func (self *SettingsHandler) TypeName() string { var r0 string; return r0 }

func (self *SettingsHandler) TypeHash() ID { var r0 ID; return r0 }

func (self *SettingsHandler) UserData() uintptr { var r0 uintptr; return r0 }

func (self ShrinkWidthItem) SetIndex(v int32) {}

func (self ShrinkWidthItem) SetWidth(v float32) {}

func (self ShrinkWidthItem) SetInitialWidth(v float32) {}

func (self *ShrinkWidthItem) Index() int32 { var r0 int32; return r0 }

func (self *ShrinkWidthItem) Width() float32 { var r0 float32; return r0 }

func (self *ShrinkWidthItem) InitialWidth() float32 { var r0 float32; return r0 }

func (self SizeCallbackData) SetUserData(v uintptr) {}

func (self SizeCallbackData) SetPos(v Vec2) {}

func (self SizeCallbackData) SetCurrentSize(v Vec2) {}

func (self SizeCallbackData) SetDesiredSize(v Vec2) {}

func (self *SizeCallbackData) UserData() uintptr { var r0 uintptr; return r0 }

func (self *SizeCallbackData) Pos() Vec2 { var r0 Vec2; return r0 }

func (self *SizeCallbackData) CurrentSize() Vec2 { var r0 Vec2; return r0 }

func (self *SizeCallbackData) DesiredSize() Vec2 { var r0 Vec2; return r0 }

func (self StackLevelInfo) SetID(v ID) {}

func (self StackLevelInfo) SetQueryFrameCount(v int) {}

func (self StackLevelInfo) SetQuerySuccess(v bool) {}

func (self StackLevelInfo) SetDataType(v int) {}

func (self StackLevelInfo) SetDescOffset(v int32) {}

func (self *StackLevelInfo) ID() ID { var r0 ID; return r0 }

func (self *StackLevelInfo) QueryFrameCount() int { var r0 int; return r0 }

func (self *StackLevelInfo) QuerySuccess() bool { var r0 bool; return r0 }

func (self *StackLevelInfo) DataType() int { var r0 int; return r0 }

func (self *StackLevelInfo) DescOffset() int32 { var r0 int32; return r0 }

func (self Storage) SetData(v vectors.Vector[StoragePair]) {}

func (self *Storage) Data() vectors.Vector[StoragePair] {
	var r0 vectors.Vector[StoragePair]
	return r0
}

func (self StoragePair) SetKey(v ID) {}

func (self *StoragePair) Key() ID { var r0 ID; return r0 }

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

func (self *Style) FontSizeBase() float32 { var r0 float32; return r0 }

func (self *Style) FontScaleMain() float32 { var r0 float32; return r0 }

func (self *Style) FontScaleDpi() float32 { var r0 float32; return r0 }

func (self *Style) Alpha() float32 { var r0 float32; return r0 }

func (self *Style) DisabledAlpha() float32 { var r0 float32; return r0 }

func (self *Style) WindowPadding() Vec2 { var r0 Vec2; return r0 }

func (self *Style) WindowRounding() float32 { var r0 float32; return r0 }

func (self *Style) WindowBorderSize() float32 { var r0 float32; return r0 }

func (self *Style) WindowBorderHoverPadding() float32 { var r0 float32; return r0 }

func (self *Style) WindowMinSize() Vec2 { var r0 Vec2; return r0 }

func (self *Style) WindowTitleAlign() Vec2 { var r0 Vec2; return r0 }

func (self *Style) WindowMenuButtonPosition() Dir { var r0 Dir; return r0 }

func (self *Style) ChildRounding() float32 { var r0 float32; return r0 }

func (self *Style) ChildBorderSize() float32 { var r0 float32; return r0 }

func (self *Style) PopupRounding() float32 { var r0 float32; return r0 }

func (self *Style) PopupBorderSize() float32 { var r0 float32; return r0 }

func (self *Style) FramePadding() Vec2 { var r0 Vec2; return r0 }

func (self *Style) FrameRounding() float32 { var r0 float32; return r0 }

func (self *Style) FrameBorderSize() float32 { var r0 float32; return r0 }

func (self *Style) ItemSpacing() Vec2 { var r0 Vec2; return r0 }

func (self *Style) ItemInnerSpacing() Vec2 { var r0 Vec2; return r0 }

func (self *Style) CellPadding() Vec2 { var r0 Vec2; return r0 }

func (self *Style) TouchExtraPadding() Vec2 { var r0 Vec2; return r0 }

func (self *Style) IndentSpacing() float32 { var r0 float32; return r0 }

func (self *Style) ColumnsMinSpacing() float32 { var r0 float32; return r0 }

func (self *Style) ScrollbarSize() float32 { var r0 float32; return r0 }

func (self *Style) ScrollbarRounding() float32 { var r0 float32; return r0 }

func (self *Style) ScrollbarPadding() float32 { var r0 float32; return r0 }

func (self *Style) GrabMinSize() float32 { var r0 float32; return r0 }

func (self *Style) GrabRounding() float32 { var r0 float32; return r0 }

func (self *Style) LogSliderDeadzone() float32 { var r0 float32; return r0 }

func (self *Style) ImageBorderSize() float32 { var r0 float32; return r0 }

func (self *Style) TabRounding() float32 { var r0 float32; return r0 }

func (self *Style) TabBorderSize() float32 { var r0 float32; return r0 }

func (self *Style) TabMinWidthBase() float32 { var r0 float32; return r0 }

func (self *Style) TabMinWidthShrink() float32 { var r0 float32; return r0 }

func (self *Style) TabCloseButtonMinWidthSelected() float32 { var r0 float32; return r0 }

func (self *Style) TabCloseButtonMinWidthUnselected() float32 { var r0 float32; return r0 }

func (self *Style) TabBarBorderSize() float32 { var r0 float32; return r0 }

func (self *Style) TabBarOverlineSize() float32 { var r0 float32; return r0 }

func (self *Style) TableAngledHeadersAngle() float32 { var r0 float32; return r0 }

func (self *Style) TableAngledHeadersTextAlign() Vec2 { var r0 Vec2; return r0 }

func (self *Style) TreeLinesFlags() TreeNodeFlags { var r0 TreeNodeFlags; return r0 }

func (self *Style) TreeLinesSize() float32 { var r0 float32; return r0 }

func (self *Style) TreeLinesRounding() float32 { var r0 float32; return r0 }

func (self *Style) ColorButtonPosition() Dir { var r0 Dir; return r0 }

func (self *Style) ButtonTextAlign() Vec2 { var r0 Vec2; return r0 }

func (self *Style) SelectableTextAlign() Vec2 { var r0 Vec2; return r0 }

func (self *Style) SeparatorTextBorderSize() float32 { var r0 float32; return r0 }

func (self *Style) SeparatorTextAlign() Vec2 { var r0 Vec2; return r0 }

func (self *Style) SeparatorTextPadding() Vec2 { var r0 Vec2; return r0 }

func (self *Style) DisplayWindowPadding() Vec2 { var r0 Vec2; return r0 }

func (self *Style) DisplaySafeAreaPadding() Vec2 { var r0 Vec2; return r0 }

func (self *Style) DockingNodeHasCloseButton() bool { var r0 bool; return r0 }

func (self *Style) DockingSeparatorSize() float32 { var r0 float32; return r0 }

func (self *Style) MouseCursorScale() float32 { var r0 float32; return r0 }

func (self *Style) AntiAliasedLines() bool { var r0 bool; return r0 }

func (self *Style) AntiAliasedLinesUseTex() bool { var r0 bool; return r0 }

func (self *Style) AntiAliasedFill() bool { var r0 bool; return r0 }

func (self *Style) CurveTessellationTol() float32 { var r0 float32; return r0 }

func (self *Style) CircleTessellationMaxError() float32 { var r0 float32; return r0 }

func (self *Style) Colors() [61]Vec4 { var r0 [61]Vec4; return r0 }

func (self *Style) HoverStationaryDelay() float32 { var r0 float32; return r0 }

func (self *Style) HoverDelayShort() float32 { var r0 float32; return r0 }

func (self *Style) HoverDelayNormal() float32 { var r0 float32; return r0 }

func (self *Style) HoverFlagsForTooltipMouse() HoveredFlags { var r0 HoveredFlags; return r0 }

func (self *Style) HoverFlagsForTooltipNav() HoveredFlags { var r0 HoveredFlags; return r0 }

func (self *Style) MainScale() float32 { var r0 float32; return r0 }

func (self *Style) NextFrameFontSizeBase() float32 { var r0 float32; return r0 }

func (self StyleMod) SetVarIdx(v StyleVar) {}

func (self *StyleMod) VarIdx() StyleVar { var r0 StyleVar; return r0 }

func (self StyleVarInfo) SetCount(v uint32) {}

func (self StyleVarInfo) SetDataType(v DataType) {}

func (self StyleVarInfo) SetOffset(v uint32) {}

func (self *StyleVarInfo) Count() uint32 { var r0 uint32; return r0 }

func (self *StyleVarInfo) DataType() DataType { var r0 DataType; return r0 }

func (self *StyleVarInfo) Offset() uint32 { var r0 uint32; return r0 }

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

func (self *TabBar) Window() *Window { var r0 *Window; return r0 }

func (self *TabBar) Tabs() vectors.Vector[TabItem] { var r0 vectors.Vector[TabItem]; return r0 }

func (self *TabBar) Flags() TabBarFlags { var r0 TabBarFlags; return r0 }

func (self *TabBar) ID() ID { var r0 ID; return r0 }

func (self *TabBar) SelectedTabId() ID { var r0 ID; return r0 }

func (self *TabBar) NextSelectedTabId() ID { var r0 ID; return r0 }

func (self *TabBar) VisibleTabId() ID { var r0 ID; return r0 }

func (self *TabBar) CurrFrameVisible() int32 { var r0 int32; return r0 }

func (self *TabBar) PrevFrameVisible() int32 { var r0 int32; return r0 }

func (self *TabBar) BarRect() Rect { var r0 Rect; return r0 }

func (self *TabBar) BarRectPrevWidth() float32 { var r0 float32; return r0 }

func (self *TabBar) CurrTabsContentsHeight() float32 { var r0 float32; return r0 }

func (self *TabBar) PrevTabsContentsHeight() float32 { var r0 float32; return r0 }

func (self *TabBar) WidthAllTabs() float32 { var r0 float32; return r0 }

func (self *TabBar) WidthAllTabsIdeal() float32 { var r0 float32; return r0 }

func (self *TabBar) ScrollingAnim() float32 { var r0 float32; return r0 }

func (self *TabBar) ScrollingTarget() float32 { var r0 float32; return r0 }

func (self *TabBar) ScrollingTargetDistToVisibility() float32 { var r0 float32; return r0 }

func (self *TabBar) ScrollingSpeed() float32 { var r0 float32; return r0 }

func (self *TabBar) ScrollingRectMinX() float32 { var r0 float32; return r0 }

func (self *TabBar) ScrollingRectMaxX() float32 { var r0 float32; return r0 }

func (self *TabBar) SeparatorMinX() float32 { var r0 float32; return r0 }

func (self *TabBar) SeparatorMaxX() float32 { var r0 float32; return r0 }

func (self *TabBar) ReorderRequestTabId() ID { var r0 ID; return r0 }

func (self *TabBar) ReorderRequestOffset() int16 { var r0 int16; return r0 }

func (self *TabBar) BeginCount() int { var r0 int; return r0 }

func (self *TabBar) WantLayout() bool { var r0 bool; return r0 }

func (self *TabBar) VisibleTabWasSubmitted() bool { var r0 bool; return r0 }

func (self *TabBar) TabsAddedNew() bool { var r0 bool; return r0 }

func (self *TabBar) ScrollButtonEnabled() bool { var r0 bool; return r0 }

func (self *TabBar) TabsActiveCount() int16 { var r0 int16; return r0 }

func (self *TabBar) LastTabItemIdx() int16 { var r0 int16; return r0 }

func (self *TabBar) ItemSpacingY() float32 { var r0 float32; return r0 }

func (self *TabBar) FramePadding() Vec2 { var r0 Vec2; return r0 }

func (self *TabBar) BackupCursorPos() Vec2 { var r0 Vec2; return r0 }

func (self *TabBar) TabsNames() TextBuffer { var r0 TextBuffer; return r0 }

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

func (self *TabItem) ID() ID { var r0 ID; return r0 }

func (self *TabItem) Flags() TabItemFlags { var r0 TabItemFlags; return r0 }

func (self *TabItem) Window() *Window { var r0 *Window; return r0 }

func (self *TabItem) LastFrameVisible() int32 { var r0 int32; return r0 }

func (self *TabItem) LastFrameSelected() int32 { var r0 int32; return r0 }

func (self *TabItem) Offset() float32 { var r0 float32; return r0 }

func (self *TabItem) Width() float32 { var r0 float32; return r0 }

func (self *TabItem) ContentWidth() float32 { var r0 float32; return r0 }

func (self *TabItem) RequestedWidth() float32 { var r0 float32; return r0 }

func (self *TabItem) NameOffset() int { var r0 int; return r0 }

func (self *TabItem) BeginOrder() int16 { var r0 int16; return r0 }

func (self *TabItem) IndexDuringLayout() int16 { var r0 int16; return r0 }

func (self *TabItem) WantClose() bool { var r0 bool; return r0 }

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

func (self *Table) ID() ID { var r0 ID; return r0 }

func (self *Table) Flags() TableFlags { var r0 TableFlags; return r0 }

func (self *Table) RawData() uintptr { var r0 uintptr; return r0 }

func (self *Table) TempData() *TableTempData { var r0 *TableTempData; return r0 }

func (self *Table) EnabledMaskByDisplayOrder() BitArrayPtr { var r0 BitArrayPtr; return r0 }

func (self *Table) EnabledMaskByIndex() BitArrayPtr { var r0 BitArrayPtr; return r0 }

func (self *Table) VisibleMaskByIndex() BitArrayPtr { var r0 BitArrayPtr; return r0 }

func (self *Table) SettingsLoadedFlags() TableFlags { var r0 TableFlags; return r0 }

func (self *Table) SettingsOffset() int32 { var r0 int32; return r0 }

func (self *Table) LastFrameActive() int32 { var r0 int32; return r0 }

func (self *Table) ColumnsCount() int32 { var r0 int32; return r0 }

func (self *Table) CurrentRow() int32 { var r0 int32; return r0 }

func (self *Table) CurrentColumn() int32 { var r0 int32; return r0 }

func (self *Table) InstanceCurrent() int16 { var r0 int16; return r0 }

func (self *Table) InstanceInteracted() int16 { var r0 int16; return r0 }

func (self *Table) RowPosY1() float32 { var r0 float32; return r0 }

func (self *Table) RowPosY2() float32 { var r0 float32; return r0 }

func (self *Table) RowMinHeight() float32 { var r0 float32; return r0 }

func (self *Table) RowCellPaddingY() float32 { var r0 float32; return r0 }

func (self *Table) RowTextBaseline() float32 { var r0 float32; return r0 }

func (self *Table) RowIndentOffsetX() float32 { var r0 float32; return r0 }

func (self *Table) RowFlags() TableRowFlags { var r0 TableRowFlags; return r0 }

func (self *Table) LastRowFlags() TableRowFlags { var r0 TableRowFlags; return r0 }

func (self *Table) RowBgColorCounter() int32 { var r0 int32; return r0 }

func (self *Table) RowBgColor() [2](uint32) { var r0 [2](uint32); return r0 }

func (self *Table) BorderColorStrong() uint32 { var r0 uint32; return r0 }

func (self *Table) BorderColorLight() uint32 { var r0 uint32; return r0 }

func (self *Table) BorderX1() float32 { var r0 float32; return r0 }

func (self *Table) BorderX2() float32 { var r0 float32; return r0 }

func (self *Table) HostIndentX() float32 { var r0 float32; return r0 }

func (self *Table) MinColumnWidth() float32 { var r0 float32; return r0 }

func (self *Table) OuterPaddingX() float32 { var r0 float32; return r0 }

func (self *Table) CellPaddingX() float32 { var r0 float32; return r0 }

func (self *Table) CellSpacingX1() float32 { var r0 float32; return r0 }

func (self *Table) CellSpacingX2() float32 { var r0 float32; return r0 }

func (self *Table) InnerWidth() float32 { var r0 float32; return r0 }

func (self *Table) ColumnsGivenWidth() float32 { var r0 float32; return r0 }

func (self *Table) ColumnsAutoFitWidth() float32 { var r0 float32; return r0 }

func (self *Table) ColumnsStretchSumWeights() float32 { var r0 float32; return r0 }

func (self *Table) ResizedColumnNextWidth() float32 { var r0 float32; return r0 }

func (self *Table) ResizeLockMinContentsX2() float32 { var r0 float32; return r0 }

func (self *Table) RefScale() float32 { var r0 float32; return r0 }

func (self *Table) AngledHeadersHeight() float32 { var r0 float32; return r0 }

func (self *Table) AngledHeadersSlope() float32 { var r0 float32; return r0 }

func (self *Table) OuterRect() Rect { var r0 Rect; return r0 }

func (self *Table) InnerRect() Rect { var r0 Rect; return r0 }

func (self *Table) WorkRect() Rect { var r0 Rect; return r0 }

func (self *Table) InnerClipRect() Rect { var r0 Rect; return r0 }

func (self *Table) BgClipRect() Rect { var r0 Rect; return r0 }

func (self *Table) Bg0ClipRectForDrawCmd() Rect { var r0 Rect; return r0 }

func (self *Table) Bg2ClipRectForDrawCmd() Rect { var r0 Rect; return r0 }

func (self *Table) HostClipRect() Rect { var r0 Rect; return r0 }

func (self *Table) HostBackupInnerClipRect() Rect { var r0 Rect; return r0 }

func (self *Table) OuterWindow() *Window { var r0 *Window; return r0 }

func (self *Table) InnerWindow() *Window { var r0 *Window; return r0 }

func (self *Table) ColumnsNames() TextBuffer { var r0 TextBuffer; return r0 }

func (self *Table) DrawSplitter() *DrawListSplitter { var r0 *DrawListSplitter; return r0 }

func (self *Table) InstanceDataFirst() TableInstanceData { var r0 TableInstanceData; return r0 }

func (self *Table) InstanceDataExtra() vectors.Vector[TableInstanceData] {
	var r0 vectors.Vector[TableInstanceData]
	return r0
}

func (self *Table) SortSpecsSingle() TableColumnSortSpecs { var r0 TableColumnSortSpecs; return r0 }

func (self *Table) SortSpecsMulti() vectors.Vector[TableColumnSortSpecs] {
	var r0 vectors.Vector[TableColumnSortSpecs]
	return r0
}

func (self *Table) SortSpecs() TableSortSpecs { var r0 TableSortSpecs; return r0 }

func (self *Table) SortSpecsCount() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *Table) ColumnsEnabledCount() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *Table) ColumnsEnabledFixedCount() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *Table) DeclColumnsCount() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *Table) AngledHeadersCount() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *Table) HoveredColumnBody() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *Table) HoveredColumnBorder() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *Table) HighlightColumnHeader() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *Table) AutoFitSingleColumn() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *Table) ResizedColumn() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *Table) LastResizedColumn() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *Table) HeldHeaderColumn() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *Table) ReorderColumn() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *Table) ReorderColumnDir() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *Table) LeftMostEnabledColumn() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *Table) RightMostEnabledColumn() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *Table) LeftMostStretchedColumn() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *Table) RightMostStretchedColumn() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *Table) ContextPopupColumn() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *Table) FreezeRowsRequest() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *Table) FreezeRowsCount() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *Table) FreezeColumnsRequest() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *Table) FreezeColumnsCount() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *Table) RowCellDataCurrent() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *Table) DummyDrawChannel() TableDrawChannelIdx { var r0 TableDrawChannelIdx; return r0 }

func (self *Table) Bg2DrawChannelCurrent() TableDrawChannelIdx { var r0 TableDrawChannelIdx; return r0 }

func (self *Table) Bg2DrawChannelUnfrozen() TableDrawChannelIdx {
	var r0 TableDrawChannelIdx
	return r0
}

func (self *Table) NavLayer() int { var r0 int; return r0 }

func (self *Table) IsLayoutLocked() bool { var r0 bool; return r0 }

func (self *Table) IsInsideRow() bool { var r0 bool; return r0 }

func (self *Table) IsInitializing() bool { var r0 bool; return r0 }

func (self *Table) IsSortSpecsDirty() bool { var r0 bool; return r0 }

func (self *Table) IsUsingHeaders() bool { var r0 bool; return r0 }

func (self *Table) IsContextPopupOpen() bool { var r0 bool; return r0 }

func (self *Table) DisableDefaultContextMenu() bool { var r0 bool; return r0 }

func (self *Table) IsSettingsRequestLoad() bool { var r0 bool; return r0 }

func (self *Table) IsSettingsDirty() bool { var r0 bool; return r0 }

func (self *Table) IsDefaultDisplayOrder() bool { var r0 bool; return r0 }

func (self *Table) IsResetAllRequest() bool { var r0 bool; return r0 }

func (self *Table) IsResetDisplayOrderRequest() bool { var r0 bool; return r0 }

func (self *Table) IsUnfrozenRows() bool { var r0 bool; return r0 }

func (self *Table) IsDefaultSizingPolicy() bool { var r0 bool; return r0 }

func (self *Table) IsActiveIdAliveBeforeTable() bool { var r0 bool; return r0 }

func (self *Table) IsActiveIdInTable() bool { var r0 bool; return r0 }

func (self *Table) HasScrollbarYCurr() bool { var r0 bool; return r0 }

func (self *Table) HasScrollbarYPrev() bool { var r0 bool; return r0 }

func (self *Table) MemoryCompacted() bool { var r0 bool; return r0 }

func (self *Table) HostSkipItems() bool { var r0 bool; return r0 }

func (self TableCellData) SetBgColor(v uint32) {}

func (self TableCellData) SetColumn(v TableColumnIdx) {}

func (self *TableCellData) BgColor() uint32 { var r0 uint32; return r0 }

func (self *TableCellData) Column() TableColumnIdx { var r0 TableColumnIdx; return r0 }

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

func (self *TableColumn) Flags() TableColumnFlags { var r0 TableColumnFlags; return r0 }

func (self *TableColumn) WidthGiven() float32 { var r0 float32; return r0 }

func (self *TableColumn) MinX() float32 { var r0 float32; return r0 }

func (self *TableColumn) MaxX() float32 { var r0 float32; return r0 }

func (self *TableColumn) WidthRequest() float32 { var r0 float32; return r0 }

func (self *TableColumn) WidthAuto() float32 { var r0 float32; return r0 }

func (self *TableColumn) WidthMax() float32 { var r0 float32; return r0 }

func (self *TableColumn) StretchWeight() float32 { var r0 float32; return r0 }

func (self *TableColumn) InitStretchWeightOrWidth() float32 { var r0 float32; return r0 }

func (self *TableColumn) ClipRect() Rect { var r0 Rect; return r0 }

func (self *TableColumn) UserID() ID { var r0 ID; return r0 }

func (self *TableColumn) WorkMinX() float32 { var r0 float32; return r0 }

func (self *TableColumn) WorkMaxX() float32 { var r0 float32; return r0 }

func (self *TableColumn) ItemWidth() float32 { var r0 float32; return r0 }

func (self *TableColumn) ContentMaxXFrozen() float32 { var r0 float32; return r0 }

func (self *TableColumn) ContentMaxXUnfrozen() float32 { var r0 float32; return r0 }

func (self *TableColumn) ContentMaxXHeadersUsed() float32 { var r0 float32; return r0 }

func (self *TableColumn) ContentMaxXHeadersIdeal() float32 { var r0 float32; return r0 }

func (self *TableColumn) NameOffset() int16 { var r0 int16; return r0 }

func (self *TableColumn) DisplayOrder() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *TableColumn) IndexWithinEnabledSet() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *TableColumn) PrevEnabledColumn() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *TableColumn) NextEnabledColumn() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *TableColumn) SortOrder() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *TableColumn) DrawChannelCurrent() TableDrawChannelIdx {
	var r0 TableDrawChannelIdx
	return r0
}

func (self *TableColumn) DrawChannelFrozen() TableDrawChannelIdx {
	var r0 TableDrawChannelIdx
	return r0
}

func (self *TableColumn) DrawChannelUnfrozen() TableDrawChannelIdx {
	var r0 TableDrawChannelIdx
	return r0
}

func (self *TableColumn) IsEnabled() bool { var r0 bool; return r0 }

func (self *TableColumn) IsUserEnabled() bool { var r0 bool; return r0 }

func (self *TableColumn) IsUserEnabledNextFrame() bool { var r0 bool; return r0 }

func (self *TableColumn) IsVisibleX() bool { var r0 bool; return r0 }

func (self *TableColumn) IsVisibleY() bool { var r0 bool; return r0 }

func (self *TableColumn) IsRequestOutput() bool { var r0 bool; return r0 }

func (self *TableColumn) IsSkipItems() bool { var r0 bool; return r0 }

func (self *TableColumn) IsPreserveWidthAuto() bool { var r0 bool; return r0 }

func (self *TableColumn) NavLayerCurrent() int { var r0 int; return r0 }

func (self *TableColumn) AutoFitQueue() byte { var r0 byte; return r0 }

func (self *TableColumn) CannotSkipItemsQueue() byte { var r0 byte; return r0 }

func (self *TableColumn) SortDirection() byte { var r0 byte; return r0 }

func (self *TableColumn) SortDirectionsAvailCount() byte { var r0 byte; return r0 }

func (self *TableColumn) SortDirectionsAvailMask() byte { var r0 byte; return r0 }

func (self *TableColumn) SortDirectionsAvailList() byte { var r0 byte; return r0 }

func (self TableColumnSettings) SetWidthOrWeight(v float32) {}

func (self TableColumnSettings) SetUserID(v ID) {}

func (self TableColumnSettings) SetIndex(v TableColumnIdx) {}

func (self TableColumnSettings) SetDisplayOrder(v TableColumnIdx) {}

func (self TableColumnSettings) SetSortOrder(v TableColumnIdx) {}

func (self TableColumnSettings) SetSortDirection(v byte) {}

func (self TableColumnSettings) SetIsEnabled(v int) {}

func (self TableColumnSettings) SetIsStretch(v byte) {}

func (self *TableColumnSettings) WidthOrWeight() float32 { var r0 float32; return r0 }

func (self *TableColumnSettings) UserID() ID { var r0 ID; return r0 }

func (self *TableColumnSettings) Index() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *TableColumnSettings) DisplayOrder() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *TableColumnSettings) SortOrder() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *TableColumnSettings) SortDirection() byte { var r0 byte; return r0 }

func (self *TableColumnSettings) IsEnabled() int { var r0 int; return r0 }

func (self *TableColumnSettings) IsStretch() byte { var r0 byte; return r0 }

func (self TableColumnSortSpecs) SetColumnUserID(v ID) {}

func (self TableColumnSortSpecs) SetColumnIndex(v int16) {}

func (self TableColumnSortSpecs) SetSortOrder(v int16) {}

func (self TableColumnSortSpecs) SetSortDirection(v SortDirection) {}

func (self *TableColumnSortSpecs) ColumnUserID() ID { var r0 ID; return r0 }

func (self *TableColumnSortSpecs) ColumnIndex() int16 { var r0 int16; return r0 }

func (self *TableColumnSortSpecs) SortOrder() int16 { var r0 int16; return r0 }

func (self *TableColumnSortSpecs) SortDirection() SortDirection { var r0 SortDirection; return r0 }

func (self TableHeaderData) SetIndex(v TableColumnIdx) {}

func (self TableHeaderData) SetTextColor(v uint32) {}

func (self TableHeaderData) SetBgColor0(v uint32) {}

func (self TableHeaderData) SetBgColor1(v uint32) {}

func (self *TableHeaderData) Index() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *TableHeaderData) TextColor() uint32 { var r0 uint32; return r0 }

func (self *TableHeaderData) BgColor0() uint32 { var r0 uint32; return r0 }

func (self *TableHeaderData) BgColor1() uint32 { var r0 uint32; return r0 }

func (self TableInstanceData) SetTableInstanceID(v ID) {}

func (self TableInstanceData) SetLastOuterHeight(v float32) {}

func (self TableInstanceData) SetLastTopHeadersRowHeight(v float32) {}

func (self TableInstanceData) SetLastFrozenHeight(v float32) {}

func (self TableInstanceData) SetHoveredRowLast(v int32) {}

func (self TableInstanceData) SetHoveredRowNext(v int32) {}

func (self *TableInstanceData) TableInstanceID() ID { var r0 ID; return r0 }

func (self *TableInstanceData) LastOuterHeight() float32 { var r0 float32; return r0 }

func (self *TableInstanceData) LastTopHeadersRowHeight() float32 { var r0 float32; return r0 }

func (self *TableInstanceData) LastFrozenHeight() float32 { var r0 float32; return r0 }

func (self *TableInstanceData) HoveredRowLast() int32 { var r0 int32; return r0 }

func (self *TableInstanceData) HoveredRowNext() int32 { var r0 int32; return r0 }

func (self TableSettings) SetID(v ID) {}

func (self TableSettings) SetSaveFlags(v TableFlags) {}

func (self TableSettings) SetRefScale(v float32) {}

func (self TableSettings) SetColumnsCount(v TableColumnIdx) {}

func (self TableSettings) SetColumnsCountMax(v TableColumnIdx) {}

func (self TableSettings) SetWantApply(v bool) {}

func (self *TableSettings) ID() ID { var r0 ID; return r0 }

func (self *TableSettings) SaveFlags() TableFlags { var r0 TableFlags; return r0 }

func (self *TableSettings) RefScale() float32 { var r0 float32; return r0 }

func (self *TableSettings) ColumnsCount() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *TableSettings) ColumnsCountMax() TableColumnIdx { var r0 TableColumnIdx; return r0 }

func (self *TableSettings) WantApply() bool { var r0 bool; return r0 }

func (self TableSortSpecs) SetSpecs(v *TableColumnSortSpecs) {}

func (self TableSortSpecs) SetSpecsCount(v int32) {}

func (self TableSortSpecs) SetSpecsDirty(v bool) {}

func (self *TableSortSpecs) Specs() *TableColumnSortSpecs { var r0 *TableColumnSortSpecs; return r0 }

func (self *TableSortSpecs) SpecsCount() int32 { var r0 int32; return r0 }

func (self *TableSortSpecs) SpecsDirty() bool { var r0 bool; return r0 }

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

func (self *TableTempData) TableIndex() int32 { var r0 int32; return r0 }

func (self *TableTempData) LastTimeActive() float32 { var r0 float32; return r0 }

func (self *TableTempData) AngledHeadersExtraWidth() float32 { var r0 float32; return r0 }

func (self *TableTempData) AngledHeadersRequests() vectors.Vector[TableHeaderData] {
	var r0 vectors.Vector[TableHeaderData]
	return r0
}

func (self *TableTempData) UserOuterSize() Vec2 { var r0 Vec2; return r0 }

func (self *TableTempData) DrawSplitter() DrawListSplitter { var r0 DrawListSplitter; return r0 }

func (self *TableTempData) HostBackupWorkRect() Rect { var r0 Rect; return r0 }

func (self *TableTempData) HostBackupParentWorkRect() Rect { var r0 Rect; return r0 }

func (self *TableTempData) HostBackupPrevLineSize() Vec2 { var r0 Vec2; return r0 }

func (self *TableTempData) HostBackupCurrLineSize() Vec2 { var r0 Vec2; return r0 }

func (self *TableTempData) HostBackupCursorMaxPos() Vec2 { var r0 Vec2; return r0 }

func (self *TableTempData) HostBackupColumnsOffset() Vec1 { var r0 Vec1; return r0 }

func (self *TableTempData) HostBackupItemWidth() float32 { var r0 float32; return r0 }

func (self *TableTempData) HostBackupItemWidthStackSize() int32 { var r0 int32; return r0 }

func (self TextBuffer) SetBuf(v vectors.Vector[int8]) {}

func (self *TextBuffer) Buf() vectors.Vector[int8] { var r0 vectors.Vector[int8]; return r0 }

func (self TextFilter) SetInputBuf(v *[256]rune) {}

func (self TextFilter) SetFilters(v vectors.Vector[TextRange]) {}

func (self TextFilter) SetCountGrep(v int32) {}

func (self *TextFilter) InputBuf() [256]rune { var r0 [256]rune; return r0 }

func (self *TextFilter) Filters() vectors.Vector[TextRange] {
	var r0 vectors.Vector[TextRange]
	return r0
}

func (self *TextFilter) CountGrep() int32 { var r0 int32; return r0 }

func (self TextIndex) SetOffsets(v vectors.Vector[int32]) {}

func (self TextIndex) SetEndOffset(v int32) {}

func (self *TextIndex) Offsets() vectors.Vector[int32] { var r0 vectors.Vector[int32]; return r0 }

func (self *TextIndex) EndOffset() int32 { var r0 int32; return r0 }

func (self TextRange) SetB(v string) {}

func (self TextRange) SetE(v string) {}

func (self *TextRange) B() string { var r0 string; return r0 }

func (self *TextRange) E() string { var r0 string; return r0 }

func (self TreeNodeStackData) SetID(v ID) {}

func (self TreeNodeStackData) SetTreeFlags(v TreeNodeFlags) {}

func (self TreeNodeStackData) SetItemFlags(v ItemFlags) {}

func (self TreeNodeStackData) SetNavRect(v Rect) {}

func (self TreeNodeStackData) SetDrawLinesX1(v float32) {}

func (self TreeNodeStackData) SetDrawLinesToNodesY2(v float32) {}

func (self TreeNodeStackData) SetDrawLinesTableColumn(v TableColumnIdx) {}

func (self *TreeNodeStackData) ID() ID { var r0 ID; return r0 }

func (self *TreeNodeStackData) TreeFlags() TreeNodeFlags { var r0 TreeNodeFlags; return r0 }

func (self *TreeNodeStackData) ItemFlags() ItemFlags { var r0 ItemFlags; return r0 }

func (self *TreeNodeStackData) NavRect() Rect { var r0 Rect; return r0 }

func (self *TreeNodeStackData) DrawLinesX1() float32 { var r0 float32; return r0 }

func (self *TreeNodeStackData) DrawLinesToNodesY2() float32 { var r0 float32; return r0 }

func (self *TreeNodeStackData) DrawLinesTableColumn() TableColumnIdx {
	var r0 TableColumnIdx
	return r0
}

func (self TypingSelectRequest) SetFlags(v TypingSelectFlags) {}

func (self TypingSelectRequest) SetSearchBufferLen(v int32) {}

func (self TypingSelectRequest) SetSearchBuffer(v string) {}

func (self TypingSelectRequest) SetSelectRequest(v bool) {}

func (self TypingSelectRequest) SetSingleCharMode(v bool) {}

func (self TypingSelectRequest) SetSingleCharSize(v int) {}

func (self *TypingSelectRequest) Flags() TypingSelectFlags { var r0 TypingSelectFlags; return r0 }

func (self *TypingSelectRequest) SearchBufferLen() int32 { var r0 int32; return r0 }

func (self *TypingSelectRequest) SearchBuffer() string { var r0 string; return r0 }

func (self *TypingSelectRequest) SelectRequest() bool { var r0 bool; return r0 }

func (self *TypingSelectRequest) SingleCharMode() bool { var r0 bool; return r0 }

func (self *TypingSelectRequest) SingleCharSize() int { var r0 int; return r0 }

func (self TypingSelectState) SetRequest(v TypingSelectRequest) {}

func (self TypingSelectState) SetSearchBuffer(v *[64]rune) {}

func (self TypingSelectState) SetFocusScope(v ID) {}

func (self TypingSelectState) SetLastRequestFrame(v int32) {}

func (self TypingSelectState) SetLastRequestTime(v float32) {}

func (self TypingSelectState) SetSingleCharModeLock(v bool) {}

func (self *TypingSelectState) Request() TypingSelectRequest { var r0 TypingSelectRequest; return r0 }

func (self *TypingSelectState) SearchBuffer() [64]rune { var r0 [64]rune; return r0 }

func (self *TypingSelectState) FocusScope() ID { var r0 ID; return r0 }

func (self *TypingSelectState) LastRequestFrame() int32 { var r0 int32; return r0 }

func (self *TypingSelectState) LastRequestTime() float32 { var r0 float32; return r0 }

func (self *TypingSelectState) SingleCharModeLock() bool { var r0 bool; return r0 }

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

func (self *Viewport) ID() ID { var r0 ID; return r0 }

func (self *Viewport) Flags() ViewportFlags { var r0 ViewportFlags; return r0 }

func (self *Viewport) Pos() Vec2 { var r0 Vec2; return r0 }

func (self *Viewport) Size() Vec2 { var r0 Vec2; return r0 }

func (self *Viewport) FramebufferScale() Vec2 { var r0 Vec2; return r0 }

func (self *Viewport) WorkPos() Vec2 { var r0 Vec2; return r0 }

func (self *Viewport) WorkSize() Vec2 { var r0 Vec2; return r0 }

func (self *Viewport) DpiScale() float32 { var r0 float32; return r0 }

func (self *Viewport) ParentViewportId() ID { var r0 ID; return r0 }

func (self *Viewport) ParentViewport() *Viewport { var r0 *Viewport; return r0 }

func (self *Viewport) DrawData() *DrawData { var r0 *DrawData; return r0 }

func (self *Viewport) RendererUserData() uintptr { var r0 uintptr; return r0 }

func (self *Viewport) PlatformUserData() uintptr { var r0 uintptr; return r0 }

func (self *Viewport) PlatformHandle() uintptr { var r0 uintptr; return r0 }

func (self *Viewport) PlatformHandleRaw() uintptr { var r0 uintptr; return r0 }

func (self *Viewport) PlatformWindowCreated() bool { var r0 bool; return r0 }

func (self *Viewport) PlatformRequestMove() bool { var r0 bool; return r0 }

func (self *Viewport) PlatformRequestResize() bool { var r0 bool; return r0 }

func (self *Viewport) PlatformRequestClose() bool { var r0 bool; return r0 }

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

func (self *ViewportP) ImGuiViewport() Viewport { var r0 Viewport; return r0 }

func (self *ViewportP) Window() *Window { var r0 *Window; return r0 }

func (self *ViewportP) Idx() int32 { var r0 int32; return r0 }

func (self *ViewportP) LastFrameActive() int32 { var r0 int32; return r0 }

func (self *ViewportP) LastFocusedStampCount() int32 { var r0 int32; return r0 }

func (self *ViewportP) LastNameHash() ID { var r0 ID; return r0 }

func (self *ViewportP) LastPos() Vec2 { var r0 Vec2; return r0 }

func (self *ViewportP) LastSize() Vec2 { var r0 Vec2; return r0 }

func (self *ViewportP) Alpha() float32 { var r0 float32; return r0 }

func (self *ViewportP) LastAlpha() float32 { var r0 float32; return r0 }

func (self *ViewportP) LastFocusedHadNavWindow() bool { var r0 bool; return r0 }

func (self *ViewportP) PlatformMonitor() int16 { var r0 int16; return r0 }

func (self *ViewportP) BgFgDrawListsLastFrame() [2]int32 { var r0 [2]int32; return r0 }

func (self *ViewportP) BgFgDrawLists() [2]*DrawList { var r0 [2]*DrawList; return r0 }

func (self *ViewportP) DrawDataP() DrawData { var r0 DrawData; return r0 }

func (self *ViewportP) DrawDataBuilder() DrawDataBuilder { var r0 DrawDataBuilder; return r0 }

func (self *ViewportP) LastPlatformPos() Vec2 { var r0 Vec2; return r0 }

func (self *ViewportP) LastPlatformSize() Vec2 { var r0 Vec2; return r0 }

func (self *ViewportP) LastRendererSize() Vec2 { var r0 Vec2; return r0 }

func (self *ViewportP) WorkInsetMin() Vec2 { var r0 Vec2; return r0 }

func (self *ViewportP) WorkInsetMax() Vec2 { var r0 Vec2; return r0 }

func (self *ViewportP) BuildWorkInsetMin() Vec2 { var r0 Vec2; return r0 }

func (self *ViewportP) BuildWorkInsetMax() Vec2 { var r0 Vec2; return r0 }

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

func (self *Window) Ctx() *Context { var r0 *Context; return r0 }

func (self *Window) Name() string { var r0 string; return r0 }

func (self *Window) ID() ID { var r0 ID; return r0 }

func (self *Window) Flags() WindowFlags { var r0 WindowFlags; return r0 }

func (self *Window) FlagsPreviousFrame() WindowFlags { var r0 WindowFlags; return r0 }

func (self *Window) ChildFlags() ChildFlags { var r0 ChildFlags; return r0 }

func (self *Window) WindowClass() WindowClass { var r0 WindowClass; return r0 }

func (self *Window) Viewport() *ViewportP { var r0 *ViewportP; return r0 }

func (self *Window) ViewportId() ID { var r0 ID; return r0 }

func (self *Window) ViewportPos() Vec2 { var r0 Vec2; return r0 }

func (self *Window) ViewportAllowPlatformMonitorExtend() int32 { var r0 int32; return r0 }

func (self *Window) Pos() Vec2 { var r0 Vec2; return r0 }

func (self *Window) Size() Vec2 { var r0 Vec2; return r0 }

func (self *Window) SizeFull() Vec2 { var r0 Vec2; return r0 }

func (self *Window) ContentSize() Vec2 { var r0 Vec2; return r0 }

func (self *Window) ContentSizeIdeal() Vec2 { var r0 Vec2; return r0 }

func (self *Window) ContentSizeExplicit() Vec2 { var r0 Vec2; return r0 }

func (self *Window) WindowPadding() Vec2 { var r0 Vec2; return r0 }

func (self *Window) WindowRounding() float32 { var r0 float32; return r0 }

func (self *Window) WindowBorderSize() float32 { var r0 float32; return r0 }

func (self *Window) TitleBarHeight() float32 { var r0 float32; return r0 }

func (self *Window) MenuBarHeight() float32 { var r0 float32; return r0 }

func (self *Window) DecoOuterSizeX1() float32 { var r0 float32; return r0 }

func (self *Window) DecoOuterSizeY1() float32 { var r0 float32; return r0 }

func (self *Window) DecoOuterSizeX2() float32 { var r0 float32; return r0 }

func (self *Window) DecoOuterSizeY2() float32 { var r0 float32; return r0 }

func (self *Window) DecoInnerSizeX1() float32 { var r0 float32; return r0 }

func (self *Window) DecoInnerSizeY1() float32 { var r0 float32; return r0 }

func (self *Window) NameBufLen() int32 { var r0 int32; return r0 }

func (self *Window) MoveId() ID { var r0 ID; return r0 }

func (self *Window) TabId() ID { var r0 ID; return r0 }

func (self *Window) ChildId() ID { var r0 ID; return r0 }

func (self *Window) PopupId() ID { var r0 ID; return r0 }

func (self *Window) Scroll() Vec2 { var r0 Vec2; return r0 }

func (self *Window) ScrollMax() Vec2 { var r0 Vec2; return r0 }

func (self *Window) ScrollTarget() Vec2 { var r0 Vec2; return r0 }

func (self *Window) ScrollTargetCenterRatio() Vec2 { var r0 Vec2; return r0 }

func (self *Window) ScrollTargetEdgeSnapDist() Vec2 { var r0 Vec2; return r0 }

func (self *Window) ScrollbarSizes() Vec2 { var r0 Vec2; return r0 }

func (self *Window) ScrollbarX() bool { var r0 bool; return r0 }

func (self *Window) ScrollbarY() bool { var r0 bool; return r0 }

func (self *Window) ScrollbarXStabilizeEnabled() bool { var r0 bool; return r0 }

func (self *Window) ScrollbarXStabilizeToggledHistory() byte { var r0 byte; return r0 }

func (self *Window) ViewportOwned() bool { var r0 bool; return r0 }

func (self *Window) Active() bool { var r0 bool; return r0 }

func (self *Window) WasActive() bool { var r0 bool; return r0 }

func (self *Window) WriteAccessed() bool { var r0 bool; return r0 }

func (self *Window) Collapsed() bool { var r0 bool; return r0 }

func (self *Window) WantCollapseToggle() bool { var r0 bool; return r0 }

func (self *Window) SkipItems() bool { var r0 bool; return r0 }

func (self *Window) SkipRefresh() bool { var r0 bool; return r0 }

func (self *Window) Appearing() bool { var r0 bool; return r0 }

func (self *Window) Hidden() bool { var r0 bool; return r0 }

func (self *Window) IsFallbackWindow() bool { var r0 bool; return r0 }

func (self *Window) IsExplicitChild() bool { var r0 bool; return r0 }

func (self *Window) HasCloseButton() bool { var r0 bool; return r0 }

func (self *Window) BeginCount() int16 { var r0 int16; return r0 }

func (self *Window) BeginCountPreviousFrame() int16 { var r0 int16; return r0 }

func (self *Window) BeginOrderWithinParent() int16 { var r0 int16; return r0 }

func (self *Window) BeginOrderWithinContext() int16 { var r0 int16; return r0 }

func (self *Window) FocusOrder() int16 { var r0 int16; return r0 }

func (self *Window) AutoFitFramesX() int { var r0 int; return r0 }

func (self *Window) AutoFitFramesY() int { var r0 int; return r0 }

func (self *Window) AutoFitOnlyGrows() bool { var r0 bool; return r0 }

func (self *Window) AutoPosLastDirection() Dir { var r0 Dir; return r0 }

func (self *Window) HiddenFramesCanSkipItems() int { var r0 int; return r0 }

func (self *Window) HiddenFramesCannotSkipItems() int { var r0 int; return r0 }

func (self *Window) HiddenFramesForRenderOnly() int { var r0 int; return r0 }

func (self *Window) DisableInputsFrames() int { var r0 int; return r0 }

func (self *Window) SetWindowPosAllowFlags() Cond { var r0 Cond; return r0 }

func (self *Window) SetWindowSizeAllowFlags() Cond { var r0 Cond; return r0 }

func (self *Window) SetWindowCollapsedAllowFlags() Cond { var r0 Cond; return r0 }

func (self *Window) SetWindowDockAllowFlags() Cond { var r0 Cond; return r0 }

func (self *Window) SetWindowPosVal() Vec2 { var r0 Vec2; return r0 }

func (self *Window) SetWindowPosPivot() Vec2 { var r0 Vec2; return r0 }

func (self *Window) IDStack() vectors.Vector[ID] { var r0 vectors.Vector[ID]; return r0 }

func (self *Window) DC() WindowTempData { var r0 WindowTempData; return r0 }

func (self *Window) OuterRectClipped() Rect { var r0 Rect; return r0 }

func (self *Window) InnerRect() Rect { var r0 Rect; return r0 }

func (self *Window) InnerClipRect() Rect { var r0 Rect; return r0 }

func (self *Window) WorkRect() Rect { var r0 Rect; return r0 }

func (self *Window) ParentWorkRect() Rect { var r0 Rect; return r0 }

func (self *Window) ClipRect() Rect { var r0 Rect; return r0 }

func (self *Window) ContentRegionRect() Rect { var r0 Rect; return r0 }

func (self *Window) LastFrameActive() int32 { var r0 int32; return r0 }

func (self *Window) LastFrameJustFocused() int32 { var r0 int32; return r0 }

func (self *Window) LastTimeActive() float32 { var r0 float32; return r0 }

func (self *Window) ItemWidthDefault() float32 { var r0 float32; return r0 }

func (self *Window) StateStorage() Storage { var r0 Storage; return r0 }

func (self *Window) ColumnsStorage() vectors.Vector[OldColumns] {
	var r0 vectors.Vector[OldColumns]
	return r0
}

func (self *Window) FontWindowScale() float32 { var r0 float32; return r0 }

func (self *Window) FontWindowScaleParents() float32 { var r0 float32; return r0 }

func (self *Window) FontRefSize() float32 { var r0 float32; return r0 }

func (self *Window) SettingsOffset() int32 { var r0 int32; return r0 }

func (self *Window) DrawList() *DrawList { var r0 *DrawList; return r0 }

func (self *Window) DrawListInst() DrawList { var r0 DrawList; return r0 }

func (self *Window) ParentWindow() *Window { var r0 *Window; return r0 }

func (self *Window) ParentWindowInBeginStack() *Window { var r0 *Window; return r0 }

func (self *Window) RootWindow() *Window { var r0 *Window; return r0 }

func (self *Window) RootWindowPopupTree() *Window { var r0 *Window; return r0 }

func (self *Window) RootWindowDockTree() *Window { var r0 *Window; return r0 }

func (self *Window) RootWindowForTitleBarHighlight() *Window { var r0 *Window; return r0 }

func (self *Window) RootWindowForNav() *Window { var r0 *Window; return r0 }

func (self *Window) ParentWindowForFocusRoute() *Window { var r0 *Window; return r0 }

func (self *Window) NavLastChildNavWindow() *Window { var r0 *Window; return r0 }

func (self *Window) NavLastIds() [2]ID { var r0 [2]ID; return r0 }

func (self *Window) NavRectRel() [2]Rect { var r0 [2]Rect; return r0 }

func (self *Window) NavPreferredScoringPosRel() [2]Vec2 { var r0 [2]Vec2; return r0 }

func (self *Window) NavRootFocusScopeId() ID { var r0 ID; return r0 }

func (self *Window) MemoryDrawListIdxCapacity() int32 { var r0 int32; return r0 }

func (self *Window) MemoryDrawListVtxCapacity() int32 { var r0 int32; return r0 }

func (self *Window) MemoryCompacted() bool { var r0 bool; return r0 }

func (self *Window) DockIsActive() bool { var r0 bool; return r0 }

func (self *Window) DockNodeIsVisible() bool { var r0 bool; return r0 }

func (self *Window) DockTabIsVisible() bool { var r0 bool; return r0 }

func (self *Window) DockTabWantClose() bool { var r0 bool; return r0 }

func (self *Window) DockOrder() int16 { var r0 int16; return r0 }

func (self *Window) DockStyle() WindowDockStyle { var r0 WindowDockStyle; return r0 }

func (self *Window) DockNode() *DockNode { var r0 *DockNode; return r0 }

func (self *Window) DockNodeAsHost() *DockNode { var r0 *DockNode; return r0 }

func (self *Window) DockId() ID { var r0 ID; return r0 }

func (self WindowClass) SetClassId(v ID) {}

func (self WindowClass) SetParentViewportId(v ID) {}

func (self WindowClass) SetFocusRouteParentWindowId(v ID) {}

func (self WindowClass) SetViewportFlagsOverrideSet(v ViewportFlags) {}

func (self WindowClass) SetViewportFlagsOverrideClear(v ViewportFlags) {}

func (self WindowClass) SetTabItemFlagsOverrideSet(v TabItemFlags) {}

func (self WindowClass) SetDockNodeFlagsOverrideSet(v DockNodeFlags) {}

func (self WindowClass) SetDockingAlwaysTabBar(v bool) {}

func (self WindowClass) SetDockingAllowUnclassed(v bool) {}

func (self *WindowClass) ClassId() ID { var r0 ID; return r0 }

func (self *WindowClass) ParentViewportId() ID { var r0 ID; return r0 }

func (self *WindowClass) FocusRouteParentWindowId() ID { var r0 ID; return r0 }

func (self *WindowClass) ViewportFlagsOverrideSet() ViewportFlags { var r0 ViewportFlags; return r0 }

func (self *WindowClass) ViewportFlagsOverrideClear() ViewportFlags { var r0 ViewportFlags; return r0 }

func (self *WindowClass) TabItemFlagsOverrideSet() TabItemFlags { var r0 TabItemFlags; return r0 }

func (self *WindowClass) DockNodeFlagsOverrideSet() DockNodeFlags { var r0 DockNodeFlags; return r0 }

func (self *WindowClass) DockingAlwaysTabBar() bool { var r0 bool; return r0 }

func (self *WindowClass) DockingAllowUnclassed() bool { var r0 bool; return r0 }

func (self WindowDockStyle) SetColors(v *[8]uint32) {}

func (self *WindowDockStyle) Colors() [8](uint32) { var r0 [8](uint32); return r0 }

func (self WindowSettings) SetID(v ID) {}

func (self WindowSettings) SetViewportId(v ID) {}

func (self WindowSettings) SetDockId(v ID) {}

func (self WindowSettings) SetClassId(v ID) {}

func (self WindowSettings) SetDockOrder(v int16) {}

func (self WindowSettings) SetCollapsed(v bool) {}

func (self WindowSettings) SetIsChild(v bool) {}

func (self WindowSettings) SetWantApply(v bool) {}

func (self WindowSettings) SetWantDelete(v bool) {}

func (self *WindowSettings) ID() ID { var r0 ID; return r0 }

func (self *WindowSettings) ViewportId() ID { var r0 ID; return r0 }

func (self *WindowSettings) DockId() ID { var r0 ID; return r0 }

func (self *WindowSettings) ClassId() ID { var r0 ID; return r0 }

func (self *WindowSettings) DockOrder() int16 { var r0 int16; return r0 }

func (self *WindowSettings) Collapsed() bool { var r0 bool; return r0 }

func (self *WindowSettings) IsChild() bool { var r0 bool; return r0 }

func (self *WindowSettings) WantApply() bool { var r0 bool; return r0 }

func (self *WindowSettings) WantDelete() bool { var r0 bool; return r0 }

func (self WindowStackData) SetWindow(v *Window) {}

func (self WindowStackData) SetParentLastItemDataBackup(v LastItemData) {}

func (self WindowStackData) SetStackSizesInBegin(v ErrorRecoveryState) {}

func (self WindowStackData) SetDisabledOverrideReenable(v bool) {}

func (self WindowStackData) SetDisabledOverrideReenableAlphaBackup(v float32) {}

func (self *WindowStackData) Window() *Window { var r0 *Window; return r0 }

func (self *WindowStackData) ParentLastItemDataBackup() LastItemData { var r0 LastItemData; return r0 }

func (self *WindowStackData) StackSizesInBegin() ErrorRecoveryState {
	var r0 ErrorRecoveryState
	return r0
}

func (self *WindowStackData) DisabledOverrideReenable() bool { var r0 bool; return r0 }

func (self *WindowStackData) DisabledOverrideReenableAlphaBackup() float32 { var r0 float32; return r0 }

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

func (self *WindowTempData) CursorPos() Vec2 { var r0 Vec2; return r0 }

func (self *WindowTempData) CursorPosPrevLine() Vec2 { var r0 Vec2; return r0 }

func (self *WindowTempData) CursorStartPos() Vec2 { var r0 Vec2; return r0 }

func (self *WindowTempData) CursorMaxPos() Vec2 { var r0 Vec2; return r0 }

func (self *WindowTempData) IdealMaxPos() Vec2 { var r0 Vec2; return r0 }

func (self *WindowTempData) CurrLineSize() Vec2 { var r0 Vec2; return r0 }

func (self *WindowTempData) PrevLineSize() Vec2 { var r0 Vec2; return r0 }

func (self *WindowTempData) CurrLineTextBaseOffset() float32 { var r0 float32; return r0 }

func (self *WindowTempData) PrevLineTextBaseOffset() float32 { var r0 float32; return r0 }

func (self *WindowTempData) IsSameLine() bool { var r0 bool; return r0 }

func (self *WindowTempData) IsSetPos() bool { var r0 bool; return r0 }

func (self *WindowTempData) Indent() Vec1 { var r0 Vec1; return r0 }

func (self *WindowTempData) ColumnsOffset() Vec1 { var r0 Vec1; return r0 }

func (self *WindowTempData) GroupOffset() Vec1 { var r0 Vec1; return r0 }

func (self *WindowTempData) CursorStartPosLossyness() Vec2 { var r0 Vec2; return r0 }

func (self *WindowTempData) NavLayerCurrent() NavLayer { var r0 NavLayer; return r0 }

func (self *WindowTempData) NavLayersActiveMask() int16 { var r0 int16; return r0 }

func (self *WindowTempData) NavLayersActiveMaskNext() int16 { var r0 int16; return r0 }

func (self *WindowTempData) NavIsScrollPushableX() bool { var r0 bool; return r0 }

func (self *WindowTempData) NavHideHighlightOneFrame() bool { var r0 bool; return r0 }

func (self *WindowTempData) NavWindowHasScrollY() bool { var r0 bool; return r0 }

func (self *WindowTempData) MenuBarAppending() bool { var r0 bool; return r0 }

func (self *WindowTempData) MenuBarOffset() Vec2 { var r0 Vec2; return r0 }

func (self *WindowTempData) MenuColumns() MenuColumns { var r0 MenuColumns; return r0 }

func (self *WindowTempData) TreeDepth() int32 { var r0 int32; return r0 }

func (self *WindowTempData) TreeHasStackDataDepthMask() uint32 { var r0 uint32; return r0 }

func (self *WindowTempData) TreeRecordsClippedNodesY2Mask() uint32 { var r0 uint32; return r0 }

func (self *WindowTempData) ChildWindows() vectors.Vector[Window] {
	var r0 vectors.Vector[Window]
	return r0
}

func (self *WindowTempData) StateStorage() *Storage { var r0 *Storage; return r0 }

func (self *WindowTempData) CurrentColumns() *OldColumns { var r0 *OldColumns; return r0 }

func (self *WindowTempData) CurrentTableIdx() int32 { var r0 int32; return r0 }

func (self *WindowTempData) LayoutType() LayoutType { var r0 LayoutType; return r0 }

func (self *WindowTempData) ParentLayoutType() LayoutType { var r0 LayoutType; return r0 }

func (self *WindowTempData) ModalDimBgColor() uint32 { var r0 uint32; return r0 }

func (self *WindowTempData) WindowItemStatusFlags() ItemStatusFlags {
	var r0 ItemStatusFlags
	return r0
}

func (self *WindowTempData) ChildItemStatusFlags() ItemStatusFlags { var r0 ItemStatusFlags; return r0 }

func (self *WindowTempData) DockTabItemStatusFlags() ItemStatusFlags {
	var r0 ItemStatusFlags
	return r0
}

func (self *WindowTempData) DockTabItemRect() Rect { var r0 Rect; return r0 }

func (self *WindowTempData) ItemWidth() float32 { var r0 float32; return r0 }

func (self *WindowTempData) TextWrapPos() float32 { var r0 float32; return r0 }

func (self *WindowTempData) ItemWidthStack() vectors.Vector[float32] {
	var r0 vectors.Vector[float32]
	return r0
}

func (self *WindowTempData) TextWrapPosStack() vectors.Vector[float32] {
	var r0 vectors.Vector[float32]
	return r0
}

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

func (self *TextureData) UniqueID() int32 { var r0 int32; return r0 }

func (self *TextureData) Status() TextureStatus { var r0 TextureStatus; return r0 }

func (self *TextureData) BackendUserData() uintptr { var r0 uintptr; return r0 }

func (self *TextureData) Format() TextureFormat { var r0 TextureFormat; return r0 }

func (self *TextureData) Width() int32 { var r0 int32; return r0 }

func (self *TextureData) Height() int32 { var r0 int32; return r0 }

func (self *TextureData) BytesPerPixel() int32 { var r0 int32; return r0 }

func (self *TextureData) UsedRect() TextureRect { var r0 TextureRect; return r0 }

func (self *TextureData) UpdateRect() TextureRect { var r0 TextureRect; return r0 }

func (self *TextureData) Updates() vectors.Vector[TextureRect] {
	var r0 vectors.Vector[TextureRect]
	return r0
}

func (self *TextureData) UnusedFrames() int32 { var r0 int32; return r0 }

func (self *TextureData) RefCount() uint16 { var r0 uint16; return r0 }

func (self *TextureData) UseColors() bool { var r0 bool; return r0 }

func (self *TextureData) WantDestroyNextFrame() bool { var r0 bool; return r0 }

func (self TextureRect) SetX(v uint16) {}

func (self TextureRect) SetY(v uint16) {}

func (self TextureRect) SetW(v uint16) {}

func (self TextureRect) SetH(v uint16) {}

func (self *TextureRect) X() uint16 { var r0 uint16; return r0 }

func (self *TextureRect) Y() uint16 { var r0 uint16; return r0 }

func (self *TextureRect) W() uint16 { var r0 uint16; return r0 }

func (self *TextureRect) H() uint16 { var r0 uint16; return r0 }

func (self TextureRef) SetTexData(v *TextureData) {}

func (self TextureRef) SetTexID(v TextureID) {}

func (self *TextureRef) TexData() *TextureData { var r0 *TextureData; return r0 }

func (self *TextureRef) GetTexID() TextureID { var r0 TextureID; return r0 }

func (self Vec2i) SetX(v int32) {}

func (self Vec2i) SetY(v int32) {}

func (self *Vec2i) X() int32 { var r0 int32; return r0 }

func (self *Vec2i) Y() int32 { var r0 int32; return r0 }

func (self *stbrpcontextopaque) ContextopaqueGetData() [80]rune { var r0 [80]rune; return r0 }
