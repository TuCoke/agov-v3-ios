// Code generated from Android ARM64 Go export data. DO NOT EDIT.
package imgui

import pkg0 "gomaton.dev/sdk/imgui/utils/vectors"

func AcceptDragDropPayload(typeArg string) *Payload                       { panic("Android SDK") }
func AcceptDragDropPayloadV(typeArg string, flags DragDropFlags) *Payload { panic("Android SDK") }
func AlignTextToFramePadding()                                            { panic("Android SDK") }
func ArrowButton(str_id string, dir Dir) bool                             { panic("Android SDK") }
func BackgroundDrawList() *DrawList                                       { panic("Android SDK") }
func BackgroundDrawListV(viewport *Viewport) *DrawList                    { panic("Android SDK") }
func Begin(name string) bool                                              { panic("Android SDK") }
func BeginChildID(id ID) bool                                             { panic("Android SDK") }
func BeginChildIDV(id ID, size Vec2, child_flags ChildFlags, window_flags WindowFlags) bool {
	panic("Android SDK")
}
func BeginChildStr(str_id string) bool { panic("Android SDK") }
func BeginChildStrV(str_id string, size Vec2, child_flags ChildFlags, window_flags WindowFlags) bool {
	panic("Android SDK")
}
func BeginCombo(label string, preview_value string) bool                    { panic("Android SDK") }
func BeginComboV(label string, preview_value string, flags ComboFlags) bool { panic("Android SDK") }
func BeginDisabled()                                                        { panic("Android SDK") }
func BeginDisabledV(disabled bool)                                          { panic("Android SDK") }
func BeginDragDropSource() bool                                             { panic("Android SDK") }
func BeginDragDropSourceV(flags DragDropFlags) bool                         { panic("Android SDK") }
func BeginDragDropTarget() bool                                             { panic("Android SDK") }
func BeginGroup()                                                           { panic("Android SDK") }
func BeginItemTooltip() bool                                                { panic("Android SDK") }
func BeginListBox(label string) bool                                        { panic("Android SDK") }
func BeginListBoxV(label string, size Vec2) bool                            { panic("Android SDK") }
func BeginMainMenuBar() bool                                                { panic("Android SDK") }
func BeginMenu(label string) bool                                           { panic("Android SDK") }
func BeginMenuBar() bool                                                    { panic("Android SDK") }
func BeginMenuV(label string, enabled bool) bool                            { panic("Android SDK") }
func BeginMultiSelect(flags MultiSelectFlags) *MultiSelectIO                { panic("Android SDK") }
func BeginMultiSelectV(flags MultiSelectFlags, selection_size int32, items_count int32) *MultiSelectIO {
	panic("Android SDK")
}
func BeginPopup(str_id string) bool                                       { panic("Android SDK") }
func BeginPopupContextItem() bool                                         { panic("Android SDK") }
func BeginPopupContextItemV(str_id string, popup_flags PopupFlags) bool   { panic("Android SDK") }
func BeginPopupContextVoid() bool                                         { panic("Android SDK") }
func BeginPopupContextVoidV(str_id string, popup_flags PopupFlags) bool   { panic("Android SDK") }
func BeginPopupContextWindow() bool                                       { panic("Android SDK") }
func BeginPopupContextWindowV(str_id string, popup_flags PopupFlags) bool { panic("Android SDK") }
func BeginPopupModal(name string) bool                                    { panic("Android SDK") }
func BeginPopupModalV(name string, p_open *bool, flags WindowFlags) bool  { panic("Android SDK") }
func BeginPopupV(str_id string, flags WindowFlags) bool                   { panic("Android SDK") }
func BeginTabBar(str_id string) bool                                      { panic("Android SDK") }
func BeginTabBarV(str_id string, flags TabBarFlags) bool                  { panic("Android SDK") }
func BeginTabItem(label string) bool                                      { panic("Android SDK") }
func BeginTabItemV(label string, p_open *bool, flags TabItemFlags) bool   { panic("Android SDK") }
func BeginTable(str_id string, columns int32) bool                        { panic("Android SDK") }
func BeginTableV(str_id string, columns int32, flags TableFlags, outer_size Vec2, inner_width float32) bool {
	panic("Android SDK")
}
func BeginTooltip() bool                                       { panic("Android SDK") }
func BeginV(name string, p_open *bool, flags WindowFlags) bool { panic("Android SDK") }
func (*BitVector) InternalClear()                              { panic("Android SDK") }
func (*BitVector) InternalClearBit(n int32)                    { panic("Android SDK") }
func (*BitVector) InternalCreate(sz int32)                     { panic("Android SDK") }
func (*BitVector) InternalSetBit(n int32)                      { panic("Android SDK") }
func (*BitVector) InternalTestBit(n int32) bool                { panic("Android SDK") }
func (BitVector) SetStorage(v pkg0.Vector[uint32])             { panic("Android SDK") }
func (*BitVector) Storage() pkg0.Vector[uint32]                { panic("Android SDK") }
func (*BoxSelectState) InternalDestroy()                       { panic("Android SDK") }
func (BoxSelectState) SetID(v ID)                              { panic("Android SDK") }
func (BoxSelectState) SetIsActive(v bool)                      { panic("Android SDK") }
func (BoxSelectState) SetIsStarting(v bool)                    { panic("Android SDK") }
func (BoxSelectState) SetIsStartedFromVoid(v bool)             { panic("Android SDK") }
func (BoxSelectState) SetIsStartedSetNavIdOnce(v bool)         { panic("Android SDK") }
func (BoxSelectState) SetRequestClear(v bool)                  { panic("Android SDK") }
func (BoxSelectState) SetKeyMods(v KeyChord)                   { panic("Android SDK") }
func (BoxSelectState) SetStartPosRel(v Vec2)                   { panic("Android SDK") }
func (BoxSelectState) SetEndPosRel(v Vec2)                     { panic("Android SDK") }
func (BoxSelectState) SetScrollAccum(v Vec2)                   { panic("Android SDK") }
func (BoxSelectState) SetWindow(v *Window)                     { panic("Android SDK") }
func (BoxSelectState) SetUnclipMode(v bool)                    { panic("Android SDK") }
func (BoxSelectState) SetUnclipRect(v Rect)                    { panic("Android SDK") }
func (BoxSelectState) SetBoxSelectRectPrev(v Rect)             { panic("Android SDK") }
func (BoxSelectState) SetBoxSelectRectCurr(v Rect)             { panic("Android SDK") }
func (*BoxSelectState) ID() ID                                 { panic("Android SDK") }
func (*BoxSelectState) IsActive() bool                         { panic("Android SDK") }
func (*BoxSelectState) IsStarting() bool                       { panic("Android SDK") }
func (*BoxSelectState) IsStartedFromVoid() bool                { panic("Android SDK") }
func (*BoxSelectState) IsStartedSetNavIdOnce() bool            { panic("Android SDK") }
func (*BoxSelectState) RequestClear() bool                     { panic("Android SDK") }
func (*BoxSelectState) KeyMods() KeyChord                      { panic("Android SDK") }
func (*BoxSelectState) StartPosRel() Vec2                      { panic("Android SDK") }
func (*BoxSelectState) EndPosRel() Vec2                        { panic("Android SDK") }
func (*BoxSelectState) ScrollAccum() Vec2                      { panic("Android SDK") }
func (*BoxSelectState) Window() *Window                        { panic("Android SDK") }
func (*BoxSelectState) UnclipMode() bool                       { panic("Android SDK") }
func (*BoxSelectState) UnclipRect() Rect                       { panic("Android SDK") }
func (*BoxSelectState) BoxSelectRectPrev() Rect                { panic("Android SDK") }
func (*BoxSelectState) BoxSelectRectCurr() Rect                { panic("Android SDK") }
func Bullet()                                                  { panic("Android SDK") }
func BulletText(fmt string)                                    { panic("Android SDK") }
func Button(label string) bool                                 { panic("Android SDK") }
func ButtonV(label string, size Vec2) bool                     { panic("Android SDK") }
func CalcItemWidth() float32                                   { panic("Android SDK") }
func CalcTextSize(text string) Vec2                            { panic("Android SDK") }
func CalcTextSizeV(text string, hide_text_after_double_hash bool, wrap_width float32) Vec2 {
	panic("Android SDK")
}
func Checkbox(label string, v *bool) bool                                       { panic("Android SDK") }
func CheckboxFlagsIntPtr(label string, flags *int32, flags_value int32) bool    { panic("Android SDK") }
func CheckboxFlagsUintPtr(label string, flags *uint32, flags_value uint32) bool { panic("Android SDK") }
func ClipboardText() string                                                     { panic("Android SDK") }
func CloseCurrentPopup()                                                        { panic("Android SDK") }
func CollapsingHeaderBoolPtr(label string, p_visible *bool) bool                { panic("Android SDK") }
func CollapsingHeaderBoolPtrV(label string, p_visible *bool, flags TreeNodeFlags) bool {
	panic("Android SDK")
}
func CollapsingHeaderTreeNodeFlags(label string) bool                       { panic("Android SDK") }
func CollapsingHeaderTreeNodeFlagsV(label string, flags TreeNodeFlags) bool { panic("Android SDK") }
func (*Color) SetHSVV(h float32, s float32, v float32, a float32)           { panic("Android SDK") }
func (*Color) Destroy()                                                     { panic("Android SDK") }
func (*Color) SetHSV(h float32, s float32, v float32)                       { panic("Android SDK") }
func (*Color) Value() Vec4                                                  { panic("Android SDK") }
func ColorButton(desc_id string, col Vec4) bool                             { panic("Android SDK") }
func ColorButtonV(desc_id string, col Vec4, flags ColorEditFlags, size Vec2) bool {
	panic("Android SDK")
}
func ColorConvertFloat4ToU32(in Vec4) uint32 { panic("Android SDK") }
func ColorConvertHSVtoRGB(h float32, s float32, v float32, out_r *float32, out_g *float32, out_b *float32) {
	panic("Android SDK")
}
func ColorConvertRGBtoHSV(r float32, g float32, b float32, out_h *float32, out_s *float32, out_v *float32) {
	panic("Android SDK")
}
func ColorConvertU32ToFloat4(in uint32) Vec4                                 { panic("Android SDK") }
func ColorEdit3(label string, col *[3]float32) bool                          { panic("Android SDK") }
func ColorEdit3V(label string, col *[3]float32, flags ColorEditFlags) bool   { panic("Android SDK") }
func ColorEdit4(label string, col *[4]float32) bool                          { panic("Android SDK") }
func ColorEdit4V(label string, col *[4]float32, flags ColorEditFlags) bool   { panic("Android SDK") }
func ColorHSV(h float32, s float32, v float32) Color                         { panic("Android SDK") }
func ColorHSVV(h float32, s float32, v float32, a float32) Color             { panic("Android SDK") }
func (ColorMod) SetCol(v Col)                                                { panic("Android SDK") }
func (ColorMod) SetBackupValue(v Vec4)                                       { panic("Android SDK") }
func (*ColorMod) Col() Col                                                   { panic("Android SDK") }
func (*ColorMod) BackupValue() Vec4                                          { panic("Android SDK") }
func ColorPicker3(label string, col *[3]float32) bool                        { panic("Android SDK") }
func ColorPicker3V(label string, col *[3]float32, flags ColorEditFlags) bool { panic("Android SDK") }
func ColorPicker4(label string, col *[4]float32) bool                        { panic("Android SDK") }
func ColorPicker4V(label string, col *[4]float32, flags ColorEditFlags, ref_col *float32) bool {
	panic("Android SDK")
}
func ColorU32Col(idx Col) uint32                                   { panic("Android SDK") }
func ColorU32ColV(idx Col, alpha_mul float32) uint32               { panic("Android SDK") }
func ColorU32U32(col uint32) uint32                                { panic("Android SDK") }
func ColorU32U32V(col uint32, alpha_mul float32) uint32            { panic("Android SDK") }
func ColorU32Vec4(col Vec4) uint32                                 { panic("Android SDK") }
func ColumnIndex() int32                                           { panic("Android SDK") }
func ColumnOffset() float32                                        { panic("Android SDK") }
func ColumnOffsetV(column_index int32) float32                     { panic("Android SDK") }
func ColumnWidth() float32                                         { panic("Android SDK") }
func ColumnWidthV(column_index int32) float32                      { panic("Android SDK") }
func Columns()                                                     { panic("Android SDK") }
func ColumnsCount() int32                                          { panic("Android SDK") }
func ColumnsV(count int32, id string, borders bool)                { panic("Android SDK") }
func (*ComboPreviewData) InternalDestroy()                         { panic("Android SDK") }
func (ComboPreviewData) SetPreviewRect(v Rect)                     { panic("Android SDK") }
func (ComboPreviewData) SetBackupCursorPos(v Vec2)                 { panic("Android SDK") }
func (ComboPreviewData) SetBackupCursorMaxPos(v Vec2)              { panic("Android SDK") }
func (ComboPreviewData) SetBackupCursorPosPrevLine(v Vec2)         { panic("Android SDK") }
func (ComboPreviewData) SetBackupPrevLineTextBaseOffset(v float32) { panic("Android SDK") }
func (ComboPreviewData) SetBackupLayout(v LayoutType)              { panic("Android SDK") }
func (*ComboPreviewData) PreviewRect() Rect                        { panic("Android SDK") }
func (*ComboPreviewData) BackupCursorPos() Vec2                    { panic("Android SDK") }
func (*ComboPreviewData) BackupCursorMaxPos() Vec2                 { panic("Android SDK") }
func (*ComboPreviewData) BackupCursorPosPrevLine() Vec2            { panic("Android SDK") }
func (*ComboPreviewData) BackupPrevLineTextBaseOffset() float32    { panic("Android SDK") }
func (*ComboPreviewData) BackupLayout() LayoutType                 { panic("Android SDK") }
func ComboStr(label string, current_item *int32, items_separated_by_zeros string) bool {
	panic("Android SDK")
}
func ComboStrV(label string, current_item *int32, items_separated_by_zeros string, popup_max_height_in_items int32) bool {
	panic("Android SDK")
}
func ComboStrarr(label string, current_item *int32, items []string, items_count int32) bool {
	panic("Android SDK")
}
func ComboStrarrV(label string, current_item *int32, items []string, items_count int32, popup_max_height_in_items int32) bool {
	panic("Android SDK")
}
func ContentRegionAvail() Vec2                                             { panic("Android SDK") }
func (*Context) InternalDestroy()                                          { panic("Android SDK") }
func (Context) SetInitialized(v bool)                                      { panic("Android SDK") }
func (Context) SetIO(v IO)                                                 { panic("Android SDK") }
func (Context) SetPlatformIO(v PlatformIO)                                 { panic("Android SDK") }
func (Context) SetStyle(v Style)                                           { panic("Android SDK") }
func (Context) SetConfigFlagsCurrFrame(v ConfigFlags)                      { panic("Android SDK") }
func (Context) SetConfigFlagsLastFrame(v ConfigFlags)                      { panic("Android SDK") }
func (Context) SetFont(v *Font)                                            { panic("Android SDK") }
func (Context) SetFontBaked(v *FontBaked)                                  { panic("Android SDK") }
func (Context) SetFontSize(v float32)                                      { panic("Android SDK") }
func (Context) SetFontSizeBase(v float32)                                  { panic("Android SDK") }
func (Context) SetFontBakedScale(v float32)                                { panic("Android SDK") }
func (Context) SetFontRasterizerDensity(v float32)                         { panic("Android SDK") }
func (Context) SetCurrentDpiScale(v float32)                               { panic("Android SDK") }
func (Context) SetDrawListSharedData(v DrawListSharedData)                 { panic("Android SDK") }
func (Context) SetTime(v float64)                                          { panic("Android SDK") }
func (Context) SetFrameCount(v int32)                                      { panic("Android SDK") }
func (Context) SetFrameCountEnded(v int32)                                 { panic("Android SDK") }
func (Context) SetFrameCountPlatformEnded(v int32)                         { panic("Android SDK") }
func (Context) SetFrameCountRendered(v int32)                              { panic("Android SDK") }
func (Context) SetWithinEndChildID(v ID)                                   { panic("Android SDK") }
func (Context) SetWithinFrameScope(v bool)                                 { panic("Android SDK") }
func (Context) SetWithinFrameScopeWithImplicitWindow(v bool)               { panic("Android SDK") }
func (Context) SetGcCompactAll(v bool)                                     { panic("Android SDK") }
func (Context) SetTestEngineHookItems(v bool)                              { panic("Android SDK") }
func (Context) SetTestEngine(v uintptr)                                    { panic("Android SDK") }
func (Context) SetContextName(v *[16]rune)                                 { panic("Android SDK") }
func (Context) SetInputEventsQueue(v pkg0.Vector[InputEvent])              { panic("Android SDK") }
func (Context) SetInputEventsTrail(v pkg0.Vector[InputEvent])              { panic("Android SDK") }
func (Context) SetInputEventsNextMouseSource(v MouseSource)                { panic("Android SDK") }
func (Context) SetInputEventsNextEventId(v uint32)                         { panic("Android SDK") }
func (Context) SetCurrentWindowStack(v pkg0.Vector[WindowStackData])       { panic("Android SDK") }
func (Context) SetWindowsById(v Storage)                                   { panic("Android SDK") }
func (Context) SetWindowsActiveCount(v int32)                              { panic("Android SDK") }
func (Context) SetWindowsBorderHoverPadding(v float32)                     { panic("Android SDK") }
func (Context) SetDebugBreakInWindow(v ID)                                 { panic("Android SDK") }
func (Context) SetCurrentWindow(v *Window)                                 { panic("Android SDK") }
func (Context) SetHoveredWindow(v *Window)                                 { panic("Android SDK") }
func (Context) SetHoveredWindowUnderMovingWindow(v *Window)                { panic("Android SDK") }
func (Context) SetHoveredWindowBeforeClear(v *Window)                      { panic("Android SDK") }
func (Context) SetMovingWindow(v *Window)                                  { panic("Android SDK") }
func (Context) SetWheelingWindow(v *Window)                                { panic("Android SDK") }
func (Context) SetWheelingWindowRefMousePos(v Vec2)                        { panic("Android SDK") }
func (Context) SetWheelingWindowStartFrame(v int32)                        { panic("Android SDK") }
func (Context) SetWheelingWindowScrolledFrame(v int32)                     { panic("Android SDK") }
func (Context) SetWheelingWindowReleaseTimer(v float32)                    { panic("Android SDK") }
func (Context) SetWheelingWindowWheelRemainder(v Vec2)                     { panic("Android SDK") }
func (Context) SetWheelingAxisAvg(v Vec2)                                  { panic("Android SDK") }
func (Context) SetDebugDrawIdConflictsId(v ID)                             { panic("Android SDK") }
func (Context) SetDebugHookIdInfoId(v ID)                                  { panic("Android SDK") }
func (Context) SetHoveredId(v ID)                                          { panic("Android SDK") }
func (Context) SetHoveredIdPreviousFrame(v ID)                             { panic("Android SDK") }
func (Context) SetHoveredIdPreviousFrameItemCount(v int32)                 { panic("Android SDK") }
func (Context) SetHoveredIdTimer(v float32)                                { panic("Android SDK") }
func (Context) SetHoveredIdNotActiveTimer(v float32)                       { panic("Android SDK") }
func (Context) SetHoveredIdAllowOverlap(v bool)                            { panic("Android SDK") }
func (Context) SetHoveredIdIsDisabled(v bool)                              { panic("Android SDK") }
func (Context) SetItemUnclipByLog(v bool)                                  { panic("Android SDK") }
func (Context) SetActiveId(v ID)                                           { panic("Android SDK") }
func (Context) SetActiveIdIsAlive(v ID)                                    { panic("Android SDK") }
func (Context) SetActiveIdTimer(v float32)                                 { panic("Android SDK") }
func (Context) SetActiveIdIsJustActivated(v bool)                          { panic("Android SDK") }
func (Context) SetActiveIdAllowOverlap(v bool)                             { panic("Android SDK") }
func (Context) SetActiveIdNoClearOnFocusLoss(v bool)                       { panic("Android SDK") }
func (Context) SetActiveIdHasBeenPressedBefore(v bool)                     { panic("Android SDK") }
func (Context) SetActiveIdHasBeenEditedBefore(v bool)                      { panic("Android SDK") }
func (Context) SetActiveIdHasBeenEditedThisFrame(v bool)                   { panic("Android SDK") }
func (Context) SetActiveIdFromShortcut(v bool)                             { panic("Android SDK") }
func (Context) SetActiveIdDisabledId(v ID)                                 { panic("Android SDK") }
func (Context) SetActiveIdMouseButton(v int32)                             { panic("Android SDK") }
func (Context) SetActiveIdClickOffset(v Vec2)                              { panic("Android SDK") }
func (Context) SetActiveIdWindow(v *Window)                                { panic("Android SDK") }
func (Context) SetActiveIdSource(v InputSource)                            { panic("Android SDK") }
func (Context) SetActiveIdPreviousFrame(v ID)                              { panic("Android SDK") }
func (Context) SetDeactivatedItemData(v DeactivatedItemData)               { panic("Android SDK") }
func (Context) SetActiveIdValueOnActivation(v DataTypeStorage)             { panic("Android SDK") }
func (Context) SetLastActiveId(v ID)                                       { panic("Android SDK") }
func (Context) SetLastActiveIdTimer(v float32)                             { panic("Android SDK") }
func (Context) SetLastKeyModsChangeTime(v float64)                         { panic("Android SDK") }
func (Context) SetLastKeyModsChangeFromNoneTime(v float64)                 { panic("Android SDK") }
func (Context) SetLastKeyboardKeyPressTime(v float64)                      { panic("Android SDK") }
func (Context) SetKeysMayBeCharInput(v BitArrayForNamedKeys)               { panic("Android SDK") }
func (Context) SetKeysOwnerData(v *[155]KeyOwnerData)                      { panic("Android SDK") }
func (Context) SetKeysRoutingTable(v KeyRoutingTable)                      { panic("Android SDK") }
func (Context) SetActiveIdUsingNavDirMask(v uint32)                        { panic("Android SDK") }
func (Context) SetActiveIdUsingAllKeyboardKeys(v bool)                     { panic("Android SDK") }
func (Context) SetDebugBreakInShortcutRouting(v KeyChord)                  { panic("Android SDK") }
func (Context) SetCurrentFocusScopeId(v ID)                                { panic("Android SDK") }
func (Context) SetCurrentItemFlags(v ItemFlags)                            { panic("Android SDK") }
func (Context) SetDebugLocateId(v ID)                                      { panic("Android SDK") }
func (Context) SetNextItemData(v NextItemData)                             { panic("Android SDK") }
func (Context) SetLastItemData(v LastItemData)                             { panic("Android SDK") }
func (Context) SetNextWindowData(v NextWindowData)                         { panic("Android SDK") }
func (Context) SetDebugShowGroupRects(v bool)                              { panic("Android SDK") }
func (Context) SetDebugFlashStyleColorIdx(v Col)                           { panic("Android SDK") }
func (Context) SetColorStack(v pkg0.Vector[ColorMod])                      { panic("Android SDK") }
func (Context) SetStyleVarStack(v pkg0.Vector[StyleMod])                   { panic("Android SDK") }
func (Context) SetFontStack(v pkg0.Vector[FontStackData])                  { panic("Android SDK") }
func (Context) SetFocusScopeStack(v pkg0.Vector[FocusScopeData])           { panic("Android SDK") }
func (Context) SetItemFlagsStack(v pkg0.Vector[ItemFlags])                 { panic("Android SDK") }
func (Context) SetGroupStack(v pkg0.Vector[GroupData])                     { panic("Android SDK") }
func (Context) SetOpenPopupStack(v pkg0.Vector[PopupData])                 { panic("Android SDK") }
func (Context) SetBeginPopupStack(v pkg0.Vector[PopupData])                { panic("Android SDK") }
func (Context) SetTreeNodeStack(v pkg0.Vector[TreeNodeStackData])          { panic("Android SDK") }
func (Context) SetCurrentViewport(v *ViewportP)                            { panic("Android SDK") }
func (Context) SetMouseViewport(v *ViewportP)                              { panic("Android SDK") }
func (Context) SetMouseLastHoveredViewport(v *ViewportP)                   { panic("Android SDK") }
func (Context) SetPlatformLastFocusedViewportId(v ID)                      { panic("Android SDK") }
func (Context) SetFallbackMonitor(v PlatformMonitor)                       { panic("Android SDK") }
func (Context) SetPlatformMonitorsFullWorkRect(v Rect)                     { panic("Android SDK") }
func (Context) SetViewportCreatedCount(v int32)                            { panic("Android SDK") }
func (Context) SetPlatformWindowsCreatedCount(v int32)                     { panic("Android SDK") }
func (Context) SetViewportFocusedStampCount(v int32)                       { panic("Android SDK") }
func (Context) SetNavCursorVisible(v bool)                                 { panic("Android SDK") }
func (Context) SetNavHighlightItemUnderNav(v bool)                         { panic("Android SDK") }
func (Context) SetNavMousePosDirty(v bool)                                 { panic("Android SDK") }
func (Context) SetNavIdIsAlive(v bool)                                     { panic("Android SDK") }
func (Context) SetNavId(v ID)                                              { panic("Android SDK") }
func (Context) SetNavWindow(v *Window)                                     { panic("Android SDK") }
func (Context) SetNavFocusScopeId(v ID)                                    { panic("Android SDK") }
func (Context) SetNavLayer(v NavLayer)                                     { panic("Android SDK") }
func (Context) SetNavActivateId(v ID)                                      { panic("Android SDK") }
func (Context) SetNavActivateDownId(v ID)                                  { panic("Android SDK") }
func (Context) SetNavActivatePressedId(v ID)                               { panic("Android SDK") }
func (Context) SetNavActivateFlags(v ActivateFlags)                        { panic("Android SDK") }
func (Context) SetNavFocusRoute(v pkg0.Vector[FocusScopeData])             { panic("Android SDK") }
func (Context) SetNavHighlightActivatedId(v ID)                            { panic("Android SDK") }
func (Context) SetNavHighlightActivatedTimer(v float32)                    { panic("Android SDK") }
func (Context) SetNavNextActivateId(v ID)                                  { panic("Android SDK") }
func (Context) SetNavNextActivateFlags(v ActivateFlags)                    { panic("Android SDK") }
func (Context) SetNavInputSource(v InputSource)                            { panic("Android SDK") }
func (Context) SetNavLastValidSelectionUserData(v SelectionUserData)       { panic("Android SDK") }
func (Context) SetNavCursorHideFrames(v int)                               { panic("Android SDK") }
func (Context) SetNavAnyRequest(v bool)                                    { panic("Android SDK") }
func (Context) SetNavInitRequest(v bool)                                   { panic("Android SDK") }
func (Context) SetNavInitRequestFromMove(v bool)                           { panic("Android SDK") }
func (Context) SetNavInitResult(v NavItemData)                             { panic("Android SDK") }
func (Context) SetNavMoveSubmitted(v bool)                                 { panic("Android SDK") }
func (Context) SetNavMoveScoringItems(v bool)                              { panic("Android SDK") }
func (Context) SetNavMoveForwardToNextFrame(v bool)                        { panic("Android SDK") }
func (Context) SetNavMoveFlags(v NavMoveFlags)                             { panic("Android SDK") }
func (Context) SetNavMoveScrollFlags(v ScrollFlags)                        { panic("Android SDK") }
func (Context) SetNavMoveKeyMods(v KeyChord)                               { panic("Android SDK") }
func (Context) SetNavMoveDir(v Dir)                                        { panic("Android SDK") }
func (Context) SetNavMoveDirForDebug(v Dir)                                { panic("Android SDK") }
func (Context) SetNavMoveClipDir(v Dir)                                    { panic("Android SDK") }
func (Context) SetNavScoringRect(v Rect)                                   { panic("Android SDK") }
func (Context) SetNavScoringNoClipRect(v Rect)                             { panic("Android SDK") }
func (Context) SetNavScoringDebugCount(v int32)                            { panic("Android SDK") }
func (Context) SetNavTabbingDir(v int32)                                   { panic("Android SDK") }
func (Context) SetNavTabbingCounter(v int32)                               { panic("Android SDK") }
func (Context) SetNavMoveResultLocal(v NavItemData)                        { panic("Android SDK") }
func (Context) SetNavMoveResultLocalVisible(v NavItemData)                 { panic("Android SDK") }
func (Context) SetNavMoveResultOther(v NavItemData)                        { panic("Android SDK") }
func (Context) SetNavTabbingResultFirst(v NavItemData)                     { panic("Android SDK") }
func (Context) SetNavJustMovedFromFocusScopeId(v ID)                       { panic("Android SDK") }
func (Context) SetNavJustMovedToId(v ID)                                   { panic("Android SDK") }
func (Context) SetNavJustMovedToFocusScopeId(v ID)                         { panic("Android SDK") }
func (Context) SetNavJustMovedToKeyMods(v KeyChord)                        { panic("Android SDK") }
func (Context) SetNavJustMovedToIsTabbing(v bool)                          { panic("Android SDK") }
func (Context) SetNavJustMovedToHasSelectionData(v bool)                   { panic("Android SDK") }
func (Context) SetConfigNavWindowingWithGamepad(v bool)                    { panic("Android SDK") }
func (Context) SetConfigNavWindowingKeyNext(v KeyChord)                    { panic("Android SDK") }
func (Context) SetConfigNavWindowingKeyPrev(v KeyChord)                    { panic("Android SDK") }
func (Context) SetNavWindowingTarget(v *Window)                            { panic("Android SDK") }
func (Context) SetNavWindowingTargetAnim(v *Window)                        { panic("Android SDK") }
func (Context) SetNavWindowingListWindow(v *Window)                        { panic("Android SDK") }
func (Context) SetNavWindowingTimer(v float32)                             { panic("Android SDK") }
func (Context) SetNavWindowingHighlightAlpha(v float32)                    { panic("Android SDK") }
func (Context) SetNavWindowingInputSource(v InputSource)                   { panic("Android SDK") }
func (Context) SetNavWindowingToggleLayer(v bool)                          { panic("Android SDK") }
func (Context) SetNavWindowingToggleKey(v Key)                             { panic("Android SDK") }
func (Context) SetNavWindowingAccumDeltaPos(v Vec2)                        { panic("Android SDK") }
func (Context) SetNavWindowingAccumDeltaSize(v Vec2)                       { panic("Android SDK") }
func (Context) SetDimBgRatio(v float32)                                    { panic("Android SDK") }
func (Context) SetDragDropActive(v bool)                                   { panic("Android SDK") }
func (Context) SetDragDropWithinSource(v bool)                             { panic("Android SDK") }
func (Context) SetDragDropWithinTarget(v bool)                             { panic("Android SDK") }
func (Context) SetDragDropSourceFlags(v DragDropFlags)                     { panic("Android SDK") }
func (Context) SetDragDropSourceFrameCount(v int32)                        { panic("Android SDK") }
func (Context) SetDragDropMouseButton(v int32)                             { panic("Android SDK") }
func (Context) SetDragDropPayload(v Payload)                               { panic("Android SDK") }
func (Context) SetDragDropTargetRect(v Rect)                               { panic("Android SDK") }
func (Context) SetDragDropTargetClipRect(v Rect)                           { panic("Android SDK") }
func (Context) SetDragDropTargetId(v ID)                                   { panic("Android SDK") }
func (Context) SetDragDropTargetFullViewport(v ID)                         { panic("Android SDK") }
func (Context) SetDragDropAcceptFlags(v DragDropFlags)                     { panic("Android SDK") }
func (Context) SetDragDropAcceptIdCurrRectSurface(v float32)               { panic("Android SDK") }
func (Context) SetDragDropAcceptIdCurr(v ID)                               { panic("Android SDK") }
func (Context) SetDragDropAcceptIdPrev(v ID)                               { panic("Android SDK") }
func (Context) SetDragDropAcceptFrameCount(v int32)                        { panic("Android SDK") }
func (Context) SetDragDropHoldJustPressedId(v ID)                          { panic("Android SDK") }
func (Context) SetDragDropPayloadBufLocal(v *[16]uint)                     { panic("Android SDK") }
func (Context) SetClipperTempDataStacked(v int32)                          { panic("Android SDK") }
func (Context) SetClipperTempData(v pkg0.Vector[ListClipperData])          { panic("Android SDK") }
func (Context) SetCurrentTable(v *Table)                                   { panic("Android SDK") }
func (Context) SetDebugBreakInTable(v ID)                                  { panic("Android SDK") }
func (Context) SetTablesTempDataStacked(v int32)                           { panic("Android SDK") }
func (Context) SetTablesTempData(v pkg0.Vector[TableTempData])             { panic("Android SDK") }
func (Context) SetTablesLastTimeActive(v pkg0.Vector[float32])             { panic("Android SDK") }
func (Context) SetDrawChannelsTempMergeBuffer(v pkg0.Vector[DrawChannel])  { panic("Android SDK") }
func (Context) SetCurrentTabBar(v *TabBar)                                 { panic("Android SDK") }
func (Context) SetCurrentTabBarStack(v pkg0.Vector[PtrOrIndex])            { panic("Android SDK") }
func (Context) SetShrinkWidthBuffer(v pkg0.Vector[ShrinkWidthItem])        { panic("Android SDK") }
func (Context) SetBoxSelectState(v BoxSelectState)                         { panic("Android SDK") }
func (Context) SetCurrentMultiSelect(v *MultiSelectTempData)               { panic("Android SDK") }
func (Context) SetMultiSelectTempDataStacked(v int32)                      { panic("Android SDK") }
func (Context) SetMultiSelectTempData(v pkg0.Vector[MultiSelectTempData])  { panic("Android SDK") }
func (Context) SetHoverItemDelayId(v ID)                                   { panic("Android SDK") }
func (Context) SetHoverItemDelayIdPreviousFrame(v ID)                      { panic("Android SDK") }
func (Context) SetHoverItemDelayTimer(v float32)                           { panic("Android SDK") }
func (Context) SetHoverItemDelayClearTimer(v float32)                      { panic("Android SDK") }
func (Context) SetHoverItemUnlockedStationaryId(v ID)                      { panic("Android SDK") }
func (Context) SetHoverWindowUnlockedStationaryId(v ID)                    { panic("Android SDK") }
func (Context) SetMouseCursor(v MouseCursor)                               { panic("Android SDK") }
func (Context) SetMouseStationaryTimer(v float32)                          { panic("Android SDK") }
func (Context) SetMouseLastValidPos(v Vec2)                                { panic("Android SDK") }
func (Context) SetInputTextState(v InputTextState)                         { panic("Android SDK") }
func (Context) SetInputTextLineIndex(v TextIndex)                          { panic("Android SDK") }
func (Context) SetInputTextDeactivatedState(v InputTextDeactivatedState)   { panic("Android SDK") }
func (Context) SetInputTextPasswordFontBackupBaked(v FontBaked)            { panic("Android SDK") }
func (Context) SetInputTextPasswordFontBackupFlags(v FontFlags)            { panic("Android SDK") }
func (Context) SetTempInputId(v ID)                                        { panic("Android SDK") }
func (Context) SetDataTypeZeroValue(v DataTypeStorage)                     { panic("Android SDK") }
func (Context) SetBeginMenuDepth(v int32)                                  { panic("Android SDK") }
func (Context) SetBeginComboDepth(v int32)                                 { panic("Android SDK") }
func (Context) SetColorEditOptions(v ColorEditFlags)                       { panic("Android SDK") }
func (Context) SetColorEditCurrentID(v ID)                                 { panic("Android SDK") }
func (Context) SetColorEditSavedID(v ID)                                   { panic("Android SDK") }
func (Context) SetColorEditSavedHue(v float32)                             { panic("Android SDK") }
func (Context) SetColorEditSavedSat(v float32)                             { panic("Android SDK") }
func (Context) SetColorEditSavedColor(v uint32)                            { panic("Android SDK") }
func (Context) SetColorPickerRef(v Vec4)                                   { panic("Android SDK") }
func (Context) SetComboPreviewData(v ComboPreviewData)                     { panic("Android SDK") }
func (Context) SetWindowResizeBorderExpectedRect(v Rect)                   { panic("Android SDK") }
func (Context) SetWindowResizeRelativeMode(v bool)                         { panic("Android SDK") }
func (Context) SetScrollbarSeekMode(v int16)                               { panic("Android SDK") }
func (Context) SetScrollbarClickDeltaToGrabCenter(v float32)               { panic("Android SDK") }
func (Context) SetSliderGrabClickOffset(v float32)                         { panic("Android SDK") }
func (Context) SetSliderCurrentAccum(v float32)                            { panic("Android SDK") }
func (Context) SetSliderCurrentAccumDirty(v bool)                          { panic("Android SDK") }
func (Context) SetDragCurrentAccumDirty(v bool)                            { panic("Android SDK") }
func (Context) SetDragCurrentAccum(v float32)                              { panic("Android SDK") }
func (Context) SetDragSpeedDefaultRatio(v float32)                         { panic("Android SDK") }
func (Context) SetDisabledAlphaBackup(v float32)                           { panic("Android SDK") }
func (Context) SetDisabledStackSize(v int16)                               { panic("Android SDK") }
func (Context) SetTooltipOverrideCount(v int16)                            { panic("Android SDK") }
func (Context) SetTooltipPreviousWindow(v *Window)                         { panic("Android SDK") }
func (Context) SetClipboardHandlerData(v pkg0.Vector[int8])                { panic("Android SDK") }
func (Context) SetMenusIdSubmittedThisFrame(v pkg0.Vector[ID])             { panic("Android SDK") }
func (Context) SetTypingSelectState(v TypingSelectState)                   { panic("Android SDK") }
func (Context) SetPlatformImeData(v PlatformImeData)                       { panic("Android SDK") }
func (Context) SetPlatformImeDataPrev(v PlatformImeData)                   { panic("Android SDK") }
func (Context) SetDockContext(v DockContext)                               { panic("Android SDK") }
func (Context) SetSettingsLoaded(v bool)                                   { panic("Android SDK") }
func (Context) SetSettingsDirtyTimer(v float32)                            { panic("Android SDK") }
func (Context) SetSettingsIniData(v TextBuffer)                            { panic("Android SDK") }
func (Context) SetSettingsHandlers(v pkg0.Vector[SettingsHandler])         { panic("Android SDK") }
func (Context) SetHooks(v pkg0.Vector[ContextHook])                        { panic("Android SDK") }
func (Context) SetHookIdNext(v ID)                                         { panic("Android SDK") }
func (Context) SetLocalizationTable(v *[13]string)                         { panic("Android SDK") }
func (Context) SetLogEnabled(v bool)                                       { panic("Android SDK") }
func (Context) SetLogFlags(v LogFlags)                                     { panic("Android SDK") }
func (Context) SetLogWindow(v *Window)                                     { panic("Android SDK") }
func (Context) SetLogBuffer(v TextBuffer)                                  { panic("Android SDK") }
func (Context) SetLogNextPrefix(v string)                                  { panic("Android SDK") }
func (Context) SetLogNextSuffix(v string)                                  { panic("Android SDK") }
func (Context) SetLogLinePosY(v float32)                                   { panic("Android SDK") }
func (Context) SetLogLineFirstItem(v bool)                                 { panic("Android SDK") }
func (Context) SetLogDepthRef(v int32)                                     { panic("Android SDK") }
func (Context) SetLogDepthToExpand(v int32)                                { panic("Android SDK") }
func (Context) SetLogDepthToExpandDefault(v int32)                         { panic("Android SDK") }
func (Context) SetErrorCallback(v ErrorCallback)                           { panic("Android SDK") }
func (Context) SetErrorCallbackUserData(v uintptr)                         { panic("Android SDK") }
func (Context) SetErrorTooltipLockedPos(v Vec2)                            { panic("Android SDK") }
func (Context) SetErrorFirst(v bool)                                       { panic("Android SDK") }
func (Context) SetErrorCountCurrentFrame(v int32)                          { panic("Android SDK") }
func (Context) SetStackSizesInNewFrame(v ErrorRecoveryState)               { panic("Android SDK") }
func (Context) SetStackSizesInBeginForCurrentWindow(v *ErrorRecoveryState) { panic("Android SDK") }
func (Context) SetDebugDrawIdConflictsCount(v int32)                       { panic("Android SDK") }
func (Context) SetDebugLogFlags(v DebugLogFlags)                           { panic("Android SDK") }
func (Context) SetDebugLogBuf(v TextBuffer)                                { panic("Android SDK") }
func (Context) SetDebugLogIndex(v TextIndex)                               { panic("Android SDK") }
func (Context) SetDebugLogSkippedErrors(v int32)                           { panic("Android SDK") }
func (Context) SetDebugLogAutoDisableFlags(v DebugLogFlags)                { panic("Android SDK") }
func (Context) SetDebugLogAutoDisableFrames(v byte)                        { panic("Android SDK") }
func (Context) SetDebugLocateFrames(v byte)                                { panic("Android SDK") }
func (Context) SetDebugBreakInLocateId(v bool)                             { panic("Android SDK") }
func (Context) SetDebugBreakKeyChord(v KeyChord)                           { panic("Android SDK") }
func (Context) SetDebugBeginReturnValueCullDepth(v int)                    { panic("Android SDK") }
func (Context) SetDebugItemPickerActive(v bool)                            { panic("Android SDK") }
func (Context) SetDebugItemPickerMouseButton(v byte)                       { panic("Android SDK") }
func (Context) SetDebugItemPickerBreakId(v ID)                             { panic("Android SDK") }
func (Context) SetDebugFlashStyleColorTime(v float32)                      { panic("Android SDK") }
func (Context) SetDebugFlashStyleColorBackup(v Vec4)                       { panic("Android SDK") }
func (Context) SetDebugMetricsConfig(v MetricsConfig)                      { panic("Android SDK") }
func (Context) SetDebugIDStackTool(v IDStackTool)                          { panic("Android SDK") }
func (Context) SetDebugAllocInfo(v DebugAllocInfo)                         { panic("Android SDK") }
func (Context) SetDebugHoveredDockNode(v *DockNode)                        { panic("Android SDK") }
func (Context) SetFramerateSecPerFrame(v *[60]float32)                     { panic("Android SDK") }
func (Context) SetFramerateSecPerFrameIdx(v int32)                         { panic("Android SDK") }
func (Context) SetFramerateSecPerFrameCount(v int32)                       { panic("Android SDK") }
func (Context) SetFramerateSecPerFrameAccum(v float32)                     { panic("Android SDK") }
func (Context) SetWantCaptureMouseNextFrame(v int32)                       { panic("Android SDK") }
func (Context) SetWantCaptureKeyboardNextFrame(v int32)                    { panic("Android SDK") }
func (Context) SetWantTextInputNextFrame(v int32)                          { panic("Android SDK") }
func (Context) SetTempBuffer(v pkg0.Vector[int8])                          { panic("Android SDK") }
func (Context) SetTempKeychordName(v *[64]rune)                            { panic("Android SDK") }
func (*Context) Initialized() bool                                         { panic("Android SDK") }
func (*Context) IO() IO                                                    { panic("Android SDK") }
func (*Context) PlatformIO() PlatformIO                                    { panic("Android SDK") }
func (*Context) Style() Style                                              { panic("Android SDK") }
func (*Context) ConfigFlagsCurrFrame() ConfigFlags                         { panic("Android SDK") }
func (*Context) ConfigFlagsLastFrame() ConfigFlags                         { panic("Android SDK") }
func (*Context) FontAtlases() pkg0.Vector[FontAtlas]                       { panic("Android SDK") }
func (*Context) Font() *Font                                               { panic("Android SDK") }
func (*Context) FontBaked() *FontBaked                                     { panic("Android SDK") }
func (*Context) FontSize() float32                                         { panic("Android SDK") }
func (*Context) FontSizeBase() float32                                     { panic("Android SDK") }
func (*Context) FontBakedScale() float32                                   { panic("Android SDK") }
func (*Context) FontRasterizerDensity() float32                            { panic("Android SDK") }
func (*Context) CurrentDpiScale() float32                                  { panic("Android SDK") }
func (*Context) DrawListSharedData() DrawListSharedData                    { panic("Android SDK") }
func (*Context) Time() float64                                             { panic("Android SDK") }
func (*Context) FrameCount() int32                                         { panic("Android SDK") }
func (*Context) FrameCountEnded() int32                                    { panic("Android SDK") }
func (*Context) FrameCountPlatformEnded() int32                            { panic("Android SDK") }
func (*Context) FrameCountRendered() int32                                 { panic("Android SDK") }
func (*Context) WithinEndChildID() ID                                      { panic("Android SDK") }
func (*Context) WithinFrameScope() bool                                    { panic("Android SDK") }
func (*Context) WithinFrameScopeWithImplicitWindow() bool                  { panic("Android SDK") }
func (*Context) GcCompactAll() bool                                        { panic("Android SDK") }
func (*Context) TestEngineHookItems() bool                                 { panic("Android SDK") }
func (*Context) TestEngine() uintptr                                       { panic("Android SDK") }
func (*Context) ContextName() [16]rune                                     { panic("Android SDK") }
func (*Context) InputEventsQueue() pkg0.Vector[InputEvent]                 { panic("Android SDK") }
func (*Context) InputEventsTrail() pkg0.Vector[InputEvent]                 { panic("Android SDK") }
func (*Context) InputEventsNextMouseSource() MouseSource                   { panic("Android SDK") }
func (*Context) InputEventsNextEventId() uint32                            { panic("Android SDK") }
func (*Context) Windows() pkg0.Vector[Window]                              { panic("Android SDK") }
func (*Context) WindowsFocusOrder() pkg0.Vector[Window]                    { panic("Android SDK") }
func (*Context) WindowsTempSortBuffer() pkg0.Vector[Window]                { panic("Android SDK") }
func (*Context) CurrentWindowStack() pkg0.Vector[WindowStackData]          { panic("Android SDK") }
func (*Context) WindowsById() Storage                                      { panic("Android SDK") }
func (*Context) WindowsActiveCount() int32                                 { panic("Android SDK") }
func (*Context) WindowsBorderHoverPadding() float32                        { panic("Android SDK") }
func (*Context) DebugBreakInWindow() ID                                    { panic("Android SDK") }
func (*Context) CurrentWindow() *Window                                    { panic("Android SDK") }
func (*Context) HoveredWindow() *Window                                    { panic("Android SDK") }
func (*Context) HoveredWindowUnderMovingWindow() *Window                   { panic("Android SDK") }
func (*Context) HoveredWindowBeforeClear() *Window                         { panic("Android SDK") }
func (*Context) MovingWindow() *Window                                     { panic("Android SDK") }
func (*Context) WheelingWindow() *Window                                   { panic("Android SDK") }
func (*Context) WheelingWindowRefMousePos() Vec2                           { panic("Android SDK") }
func (*Context) WheelingWindowStartFrame() int32                           { panic("Android SDK") }
func (*Context) WheelingWindowScrolledFrame() int32                        { panic("Android SDK") }
func (*Context) WheelingWindowReleaseTimer() float32                       { panic("Android SDK") }
func (*Context) WheelingWindowWheelRemainder() Vec2                        { panic("Android SDK") }
func (*Context) WheelingAxisAvg() Vec2                                     { panic("Android SDK") }
func (*Context) DebugDrawIdConflictsId() ID                                { panic("Android SDK") }
func (*Context) DebugHookIdInfoId() ID                                     { panic("Android SDK") }
func (*Context) HoveredId() ID                                             { panic("Android SDK") }
func (*Context) HoveredIdPreviousFrame() ID                                { panic("Android SDK") }
func (*Context) HoveredIdPreviousFrameItemCount() int32                    { panic("Android SDK") }
func (*Context) HoveredIdTimer() float32                                   { panic("Android SDK") }
func (*Context) HoveredIdNotActiveTimer() float32                          { panic("Android SDK") }
func (*Context) HoveredIdAllowOverlap() bool                               { panic("Android SDK") }
func (*Context) HoveredIdIsDisabled() bool                                 { panic("Android SDK") }
func (*Context) ItemUnclipByLog() bool                                     { panic("Android SDK") }
func (*Context) ActiveId() ID                                              { panic("Android SDK") }
func (*Context) ActiveIdIsAlive() ID                                       { panic("Android SDK") }
func (*Context) ActiveIdTimer() float32                                    { panic("Android SDK") }
func (*Context) ActiveIdIsJustActivated() bool                             { panic("Android SDK") }
func (*Context) ActiveIdAllowOverlap() bool                                { panic("Android SDK") }
func (*Context) ActiveIdNoClearOnFocusLoss() bool                          { panic("Android SDK") }
func (*Context) ActiveIdHasBeenPressedBefore() bool                        { panic("Android SDK") }
func (*Context) ActiveIdHasBeenEditedBefore() bool                         { panic("Android SDK") }
func (*Context) ActiveIdHasBeenEditedThisFrame() bool                      { panic("Android SDK") }
func (*Context) ActiveIdFromShortcut() bool                                { panic("Android SDK") }
func (*Context) ActiveIdDisabledId() ID                                    { panic("Android SDK") }
func (*Context) ActiveIdMouseButton() int32                                { panic("Android SDK") }
func (*Context) ActiveIdClickOffset() Vec2                                 { panic("Android SDK") }
func (*Context) ActiveIdWindow() *Window                                   { panic("Android SDK") }
func (*Context) ActiveIdSource() InputSource                               { panic("Android SDK") }
func (*Context) ActiveIdPreviousFrame() ID                                 { panic("Android SDK") }
func (*Context) DeactivatedItemData() DeactivatedItemData                  { panic("Android SDK") }
func (*Context) ActiveIdValueOnActivation() DataTypeStorage                { panic("Android SDK") }
func (*Context) LastActiveId() ID                                          { panic("Android SDK") }
func (*Context) LastActiveIdTimer() float32                                { panic("Android SDK") }
func (*Context) LastKeyModsChangeTime() float64                            { panic("Android SDK") }
func (*Context) LastKeyModsChangeFromNoneTime() float64                    { panic("Android SDK") }
func (*Context) LastKeyboardKeyPressTime() float64                         { panic("Android SDK") }
func (*Context) KeysMayBeCharInput() BitArrayForNamedKeys                  { panic("Android SDK") }
func (*Context) KeysOwnerData() [155]KeyOwnerData                          { panic("Android SDK") }
func (*Context) KeysRoutingTable() KeyRoutingTable                         { panic("Android SDK") }
func (*Context) ActiveIdUsingNavDirMask() uint32                           { panic("Android SDK") }
func (*Context) ActiveIdUsingAllKeyboardKeys() bool                        { panic("Android SDK") }
func (*Context) DebugBreakInShortcutRouting() KeyChord                     { panic("Android SDK") }
func (*Context) CurrentFocusScopeId() ID                                   { panic("Android SDK") }
func (*Context) CurrentItemFlags() ItemFlags                               { panic("Android SDK") }
func (*Context) DebugLocateId() ID                                         { panic("Android SDK") }
func (*Context) NextItemData() NextItemData                                { panic("Android SDK") }
func (*Context) LastItemData() LastItemData                                { panic("Android SDK") }
func (*Context) NextWindowData() NextWindowData                            { panic("Android SDK") }
func (*Context) DebugShowGroupRects() bool                                 { panic("Android SDK") }
func (*Context) DebugFlashStyleColorIdx() Col                              { panic("Android SDK") }
func (*Context) ColorStack() pkg0.Vector[ColorMod]                         { panic("Android SDK") }
func (*Context) StyleVarStack() pkg0.Vector[StyleMod]                      { panic("Android SDK") }
func (*Context) FontStack() pkg0.Vector[FontStackData]                     { panic("Android SDK") }
func (*Context) FocusScopeStack() pkg0.Vector[FocusScopeData]              { panic("Android SDK") }
func (*Context) ItemFlagsStack() pkg0.Vector[ItemFlags]                    { panic("Android SDK") }
func (*Context) GroupStack() pkg0.Vector[GroupData]                        { panic("Android SDK") }
func (*Context) OpenPopupStack() pkg0.Vector[PopupData]                    { panic("Android SDK") }
func (*Context) BeginPopupStack() pkg0.Vector[PopupData]                   { panic("Android SDK") }
func (*Context) TreeNodeStack() pkg0.Vector[TreeNodeStackData]             { panic("Android SDK") }
func (*Context) Viewports() pkg0.Vector[ViewportP]                         { panic("Android SDK") }
func (*Context) CurrentViewport() *ViewportP                               { panic("Android SDK") }
func (*Context) MouseViewport() *ViewportP                                 { panic("Android SDK") }
func (*Context) MouseLastHoveredViewport() *ViewportP                      { panic("Android SDK") }
func (*Context) PlatformLastFocusedViewportId() ID                         { panic("Android SDK") }
func (*Context) FallbackMonitor() PlatformMonitor                          { panic("Android SDK") }
func (*Context) PlatformMonitorsFullWorkRect() Rect                        { panic("Android SDK") }
func (*Context) ViewportCreatedCount() int32                               { panic("Android SDK") }
func (*Context) PlatformWindowsCreatedCount() int32                        { panic("Android SDK") }
func (*Context) ViewportFocusedStampCount() int32                          { panic("Android SDK") }
func (*Context) NavCursorVisible() bool                                    { panic("Android SDK") }
func (*Context) NavHighlightItemUnderNav() bool                            { panic("Android SDK") }
func (*Context) NavMousePosDirty() bool                                    { panic("Android SDK") }
func (*Context) NavIdIsAlive() bool                                        { panic("Android SDK") }
func (*Context) NavId() ID                                                 { panic("Android SDK") }
func (*Context) NavWindow() *Window                                        { panic("Android SDK") }
func (*Context) NavFocusScopeId() ID                                       { panic("Android SDK") }
func (*Context) NavLayer() NavLayer                                        { panic("Android SDK") }
func (*Context) NavActivateId() ID                                         { panic("Android SDK") }
func (*Context) NavActivateDownId() ID                                     { panic("Android SDK") }
func (*Context) NavActivatePressedId() ID                                  { panic("Android SDK") }
func (*Context) NavActivateFlags() ActivateFlags                           { panic("Android SDK") }
func (*Context) NavFocusRoute() pkg0.Vector[FocusScopeData]                { panic("Android SDK") }
func (*Context) NavHighlightActivatedId() ID                               { panic("Android SDK") }
func (*Context) NavHighlightActivatedTimer() float32                       { panic("Android SDK") }
func (*Context) NavNextActivateId() ID                                     { panic("Android SDK") }
func (*Context) NavNextActivateFlags() ActivateFlags                       { panic("Android SDK") }
func (*Context) NavInputSource() InputSource                               { panic("Android SDK") }
func (*Context) NavLastValidSelectionUserData() SelectionUserData          { panic("Android SDK") }
func (*Context) NavCursorHideFrames() int                                  { panic("Android SDK") }
func (*Context) NavAnyRequest() bool                                       { panic("Android SDK") }
func (*Context) NavInitRequest() bool                                      { panic("Android SDK") }
func (*Context) NavInitRequestFromMove() bool                              { panic("Android SDK") }
func (*Context) NavInitResult() NavItemData                                { panic("Android SDK") }
func (*Context) NavMoveSubmitted() bool                                    { panic("Android SDK") }
func (*Context) NavMoveScoringItems() bool                                 { panic("Android SDK") }
func (*Context) NavMoveForwardToNextFrame() bool                           { panic("Android SDK") }
func (*Context) NavMoveFlags() NavMoveFlags                                { panic("Android SDK") }
func (*Context) NavMoveScrollFlags() ScrollFlags                           { panic("Android SDK") }
func (*Context) NavMoveKeyMods() KeyChord                                  { panic("Android SDK") }
func (*Context) NavMoveDir() Dir                                           { panic("Android SDK") }
func (*Context) NavMoveDirForDebug() Dir                                   { panic("Android SDK") }
func (*Context) NavMoveClipDir() Dir                                       { panic("Android SDK") }
func (*Context) NavScoringRect() Rect                                      { panic("Android SDK") }
func (*Context) NavScoringNoClipRect() Rect                                { panic("Android SDK") }
func (*Context) NavScoringDebugCount() int32                               { panic("Android SDK") }
func (*Context) NavTabbingDir() int32                                      { panic("Android SDK") }
func (*Context) NavTabbingCounter() int32                                  { panic("Android SDK") }
func (*Context) NavMoveResultLocal() NavItemData                           { panic("Android SDK") }
func (*Context) NavMoveResultLocalVisible() NavItemData                    { panic("Android SDK") }
func (*Context) NavMoveResultOther() NavItemData                           { panic("Android SDK") }
func (*Context) NavTabbingResultFirst() NavItemData                        { panic("Android SDK") }
func (*Context) NavJustMovedFromFocusScopeId() ID                          { panic("Android SDK") }
func (*Context) NavJustMovedToId() ID                                      { panic("Android SDK") }
func (*Context) NavJustMovedToFocusScopeId() ID                            { panic("Android SDK") }
func (*Context) NavJustMovedToKeyMods() KeyChord                           { panic("Android SDK") }
func (*Context) NavJustMovedToIsTabbing() bool                             { panic("Android SDK") }
func (*Context) NavJustMovedToHasSelectionData() bool                      { panic("Android SDK") }
func (*Context) ConfigNavWindowingWithGamepad() bool                       { panic("Android SDK") }
func (*Context) ConfigNavWindowingKeyNext() KeyChord                       { panic("Android SDK") }
func (*Context) ConfigNavWindowingKeyPrev() KeyChord                       { panic("Android SDK") }
func (*Context) NavWindowingTarget() *Window                               { panic("Android SDK") }
func (*Context) NavWindowingTargetAnim() *Window                           { panic("Android SDK") }
func (*Context) NavWindowingListWindow() *Window                           { panic("Android SDK") }
func (*Context) NavWindowingTimer() float32                                { panic("Android SDK") }
func (*Context) NavWindowingHighlightAlpha() float32                       { panic("Android SDK") }
func (*Context) NavWindowingInputSource() InputSource                      { panic("Android SDK") }
func (*Context) NavWindowingToggleLayer() bool                             { panic("Android SDK") }
func (*Context) NavWindowingToggleKey() Key                                { panic("Android SDK") }
func (*Context) NavWindowingAccumDeltaPos() Vec2                           { panic("Android SDK") }
func (*Context) NavWindowingAccumDeltaSize() Vec2                          { panic("Android SDK") }
func (*Context) DimBgRatio() float32                                       { panic("Android SDK") }
func (*Context) DragDropActive() bool                                      { panic("Android SDK") }
func (*Context) DragDropWithinSource() bool                                { panic("Android SDK") }
func (*Context) DragDropWithinTarget() bool                                { panic("Android SDK") }
func (*Context) DragDropSourceFlags() DragDropFlags                        { panic("Android SDK") }
func (*Context) DragDropSourceFrameCount() int32                           { panic("Android SDK") }
func (*Context) DragDropMouseButton() int32                                { panic("Android SDK") }
func (*Context) DragDropPayload() Payload                                  { panic("Android SDK") }
func (*Context) DragDropTargetRect() Rect                                  { panic("Android SDK") }
func (*Context) DragDropTargetClipRect() Rect                              { panic("Android SDK") }
func (*Context) DragDropTargetId() ID                                      { panic("Android SDK") }
func (*Context) DragDropTargetFullViewport() ID                            { panic("Android SDK") }
func (*Context) DragDropAcceptFlags() DragDropFlags                        { panic("Android SDK") }
func (*Context) DragDropAcceptIdCurrRectSurface() float32                  { panic("Android SDK") }
func (*Context) DragDropAcceptIdCurr() ID                                  { panic("Android SDK") }
func (*Context) DragDropAcceptIdPrev() ID                                  { panic("Android SDK") }
func (*Context) DragDropAcceptFrameCount() int32                           { panic("Android SDK") }
func (*Context) DragDropHoldJustPressedId() ID                             { panic("Android SDK") }
func (*Context) DragDropPayloadBufLocal() [16]uint                         { panic("Android SDK") }
func (*Context) ClipperTempDataStacked() int32                             { panic("Android SDK") }
func (*Context) ClipperTempData() pkg0.Vector[ListClipperData]             { panic("Android SDK") }
func (*Context) CurrentTable() *Table                                      { panic("Android SDK") }
func (*Context) DebugBreakInTable() ID                                     { panic("Android SDK") }
func (*Context) TablesTempDataStacked() int32                              { panic("Android SDK") }
func (*Context) TablesTempData() pkg0.Vector[TableTempData]                { panic("Android SDK") }
func (*Context) TablesLastTimeActive() pkg0.Vector[float32]                { panic("Android SDK") }
func (*Context) DrawChannelsTempMergeBuffer() pkg0.Vector[DrawChannel]     { panic("Android SDK") }
func (*Context) CurrentTabBar() *TabBar                                    { panic("Android SDK") }
func (*Context) CurrentTabBarStack() pkg0.Vector[PtrOrIndex]               { panic("Android SDK") }
func (*Context) ShrinkWidthBuffer() pkg0.Vector[ShrinkWidthItem]           { panic("Android SDK") }
func (*Context) BoxSelectState() BoxSelectState                            { panic("Android SDK") }
func (*Context) CurrentMultiSelect() *MultiSelectTempData                  { panic("Android SDK") }
func (*Context) MultiSelectTempDataStacked() int32                         { panic("Android SDK") }
func (*Context) MultiSelectTempData() pkg0.Vector[MultiSelectTempData]     { panic("Android SDK") }
func (*Context) HoverItemDelayId() ID                                      { panic("Android SDK") }
func (*Context) HoverItemDelayIdPreviousFrame() ID                         { panic("Android SDK") }
func (*Context) HoverItemDelayTimer() float32                              { panic("Android SDK") }
func (*Context) HoverItemDelayClearTimer() float32                         { panic("Android SDK") }
func (*Context) HoverItemUnlockedStationaryId() ID                         { panic("Android SDK") }
func (*Context) HoverWindowUnlockedStationaryId() ID                       { panic("Android SDK") }
func (*Context) MouseCursor() MouseCursor                                  { panic("Android SDK") }
func (*Context) MouseStationaryTimer() float32                             { panic("Android SDK") }
func (*Context) MouseLastValidPos() Vec2                                   { panic("Android SDK") }
func (*Context) InputTextState() InputTextState                            { panic("Android SDK") }
func (*Context) InputTextLineIndex() TextIndex                             { panic("Android SDK") }
func (*Context) InputTextDeactivatedState() InputTextDeactivatedState      { panic("Android SDK") }
func (*Context) InputTextPasswordFontBackupBaked() FontBaked               { panic("Android SDK") }
func (*Context) InputTextPasswordFontBackupFlags() FontFlags               { panic("Android SDK") }
func (*Context) TempInputId() ID                                           { panic("Android SDK") }
func (*Context) DataTypeZeroValue() DataTypeStorage                        { panic("Android SDK") }
func (*Context) BeginMenuDepth() int32                                     { panic("Android SDK") }
func (*Context) BeginComboDepth() int32                                    { panic("Android SDK") }
func (*Context) ColorEditOptions() ColorEditFlags                          { panic("Android SDK") }
func (*Context) ColorEditCurrentID() ID                                    { panic("Android SDK") }
func (*Context) ColorEditSavedID() ID                                      { panic("Android SDK") }
func (*Context) ColorEditSavedHue() float32                                { panic("Android SDK") }
func (*Context) ColorEditSavedSat() float32                                { panic("Android SDK") }
func (*Context) ColorEditSavedColor() uint32                               { panic("Android SDK") }
func (*Context) ColorPickerRef() Vec4                                      { panic("Android SDK") }
func (*Context) ComboPreviewData() ComboPreviewData                        { panic("Android SDK") }
func (*Context) WindowResizeBorderExpectedRect() Rect                      { panic("Android SDK") }
func (*Context) WindowResizeRelativeMode() bool                            { panic("Android SDK") }
func (*Context) ScrollbarSeekMode() int16                                  { panic("Android SDK") }
func (*Context) ScrollbarClickDeltaToGrabCenter() float32                  { panic("Android SDK") }
func (*Context) SliderGrabClickOffset() float32                            { panic("Android SDK") }
func (*Context) SliderCurrentAccum() float32                               { panic("Android SDK") }
func (*Context) SliderCurrentAccumDirty() bool                             { panic("Android SDK") }
func (*Context) DragCurrentAccumDirty() bool                               { panic("Android SDK") }
func (*Context) DragCurrentAccum() float32                                 { panic("Android SDK") }
func (*Context) DragSpeedDefaultRatio() float32                            { panic("Android SDK") }
func (*Context) DisabledAlphaBackup() float32                              { panic("Android SDK") }
func (*Context) DisabledStackSize() int16                                  { panic("Android SDK") }
func (*Context) TooltipOverrideCount() int16                               { panic("Android SDK") }
func (*Context) TooltipPreviousWindow() *Window                            { panic("Android SDK") }
func (*Context) ClipboardHandlerData() pkg0.Vector[int8]                   { panic("Android SDK") }
func (*Context) MenusIdSubmittedThisFrame() pkg0.Vector[ID]                { panic("Android SDK") }
func (*Context) TypingSelectState() TypingSelectState                      { panic("Android SDK") }
func (*Context) PlatformImeData() PlatformImeData                          { panic("Android SDK") }
func (*Context) PlatformImeDataPrev() PlatformImeData                      { panic("Android SDK") }
func (*Context) UserTextures() pkg0.Vector[TextureData]                    { panic("Android SDK") }
func (*Context) DockContext() DockContext                                  { panic("Android SDK") }
func (*Context) SettingsLoaded() bool                                      { panic("Android SDK") }
func (*Context) SettingsDirtyTimer() float32                               { panic("Android SDK") }
func (*Context) SettingsIniData() TextBuffer                               { panic("Android SDK") }
func (*Context) SettingsHandlers() pkg0.Vector[SettingsHandler]            { panic("Android SDK") }
func (*Context) Hooks() pkg0.Vector[ContextHook]                           { panic("Android SDK") }
func (*Context) HookIdNext() ID                                            { panic("Android SDK") }
func (*Context) LocalizationTable() [13]string                             { panic("Android SDK") }
func (*Context) LogEnabled() bool                                          { panic("Android SDK") }
func (*Context) LogFlags() LogFlags                                        { panic("Android SDK") }
func (*Context) LogWindow() *Window                                        { panic("Android SDK") }
func (*Context) LogBuffer() TextBuffer                                     { panic("Android SDK") }
func (*Context) LogNextPrefix() string                                     { panic("Android SDK") }
func (*Context) LogNextSuffix() string                                     { panic("Android SDK") }
func (*Context) LogLinePosY() float32                                      { panic("Android SDK") }
func (*Context) LogLineFirstItem() bool                                    { panic("Android SDK") }
func (*Context) LogDepthRef() int32                                        { panic("Android SDK") }
func (*Context) LogDepthToExpand() int32                                   { panic("Android SDK") }
func (*Context) LogDepthToExpandDefault() int32                            { panic("Android SDK") }
func (*Context) ErrorCallback() ErrorCallback                              { panic("Android SDK") }
func (*Context) ErrorCallbackUserData() uintptr                            { panic("Android SDK") }
func (*Context) ErrorTooltipLockedPos() Vec2                               { panic("Android SDK") }
func (*Context) ErrorFirst() bool                                          { panic("Android SDK") }
func (*Context) ErrorCountCurrentFrame() int32                             { panic("Android SDK") }
func (*Context) StackSizesInNewFrame() ErrorRecoveryState                  { panic("Android SDK") }
func (*Context) StackSizesInBeginForCurrentWindow() *ErrorRecoveryState    { panic("Android SDK") }
func (*Context) DebugDrawIdConflictsCount() int32                          { panic("Android SDK") }
func (*Context) DebugLogFlags() DebugLogFlags                              { panic("Android SDK") }
func (*Context) DebugLogBuf() TextBuffer                                   { panic("Android SDK") }
func (*Context) DebugLogIndex() TextIndex                                  { panic("Android SDK") }
func (*Context) DebugLogSkippedErrors() int32                              { panic("Android SDK") }
func (*Context) DebugLogAutoDisableFlags() DebugLogFlags                   { panic("Android SDK") }
func (*Context) DebugLogAutoDisableFrames() byte                           { panic("Android SDK") }
func (*Context) DebugLocateFrames() byte                                   { panic("Android SDK") }
func (*Context) DebugBreakInLocateId() bool                                { panic("Android SDK") }
func (*Context) DebugBreakKeyChord() KeyChord                              { panic("Android SDK") }
func (*Context) DebugBeginReturnValueCullDepth() int                       { panic("Android SDK") }
func (*Context) DebugItemPickerActive() bool                               { panic("Android SDK") }
func (*Context) DebugItemPickerMouseButton() byte                          { panic("Android SDK") }
func (*Context) DebugItemPickerBreakId() ID                                { panic("Android SDK") }
func (*Context) DebugFlashStyleColorTime() float32                         { panic("Android SDK") }
func (*Context) DebugFlashStyleColorBackup() Vec4                          { panic("Android SDK") }
func (*Context) DebugMetricsConfig() MetricsConfig                         { panic("Android SDK") }
func (*Context) DebugIDStackTool() IDStackTool                             { panic("Android SDK") }
func (*Context) DebugAllocInfo() DebugAllocInfo                            { panic("Android SDK") }
func (*Context) DebugHoveredDockNode() *DockNode                           { panic("Android SDK") }
func (*Context) FramerateSecPerFrame() [60]float32                         { panic("Android SDK") }
func (*Context) FramerateSecPerFrameIdx() int32                            { panic("Android SDK") }
func (*Context) FramerateSecPerFrameCount() int32                          { panic("Android SDK") }
func (*Context) FramerateSecPerFrameAccum() float32                        { panic("Android SDK") }
func (*Context) WantCaptureMouseNextFrame() int32                          { panic("Android SDK") }
func (*Context) WantCaptureKeyboardNextFrame() int32                       { panic("Android SDK") }
func (*Context) WantTextInputNextFrame() int32                             { panic("Android SDK") }
func (*Context) TempBuffer() pkg0.Vector[int8]                             { panic("Android SDK") }
func (*Context) TempKeychordName() [64]rune                                { panic("Android SDK") }
func (*ContextHook) InternalDestroy()                                      { panic("Android SDK") }
func (ContextHook) SetHookId(v ID)                                         { panic("Android SDK") }
func (ContextHook) SetType(v ContextHookType)                              { panic("Android SDK") }
func (ContextHook) SetOwner(v ID)                                          { panic("Android SDK") }
func (ContextHook) SetCallback(v ContextHookCallback)                      { panic("Android SDK") }
func (ContextHook) SetUserData(v uintptr)                                  { panic("Android SDK") }
func (*ContextHook) HookId() ID                                            { panic("Android SDK") }
func (*ContextHook) Type() ContextHookType                                 { panic("Android SDK") }
func (*ContextHook) Owner() ID                                             { panic("Android SDK") }
func (*ContextHook) Callback() ContextHookCallback                         { panic("Android SDK") }
func (*ContextHook) UserData() uintptr                                     { panic("Android SDK") }
func CreateContext() *Context                                              { panic("Android SDK") }
func CreateContextV(shared_font_atlas *FontAtlas) *Context                 { panic("Android SDK") }
func CurrentContext() *Context                                             { panic("Android SDK") }
func CurrentDrawData() *DrawData                                           { panic("Android SDK") }
func CurrentDrawListSharedData() *DrawListSharedData                       { panic("Android SDK") }
func CurrentFont() *Font                                                   { panic("Android SDK") }
func CurrentIO() *IO                                                       { panic("Android SDK") }
func CurrentMouseCursor() MouseCursor                                      { panic("Android SDK") }
func CurrentPlatformIO() *PlatformIO                                       { panic("Android SDK") }
func CurrentStyle() *Style                                                 { panic("Android SDK") }
func CursorPos() Vec2                                                      { panic("Android SDK") }
func CursorPosX() float32                                                  { panic("Android SDK") }
func CursorPosY() float32                                                  { panic("Android SDK") }
func CursorScreenPos() Vec2                                                { panic("Android SDK") }
func CursorStartPos() Vec2                                                 { panic("Android SDK") }
func (DataTypeInfo) SetSize(v uint64)                                      { panic("Android SDK") }
func (DataTypeInfo) SetName(v string)                                      { panic("Android SDK") }
func (DataTypeInfo) SetPrintFmt(v string)                                  { panic("Android SDK") }
func (DataTypeInfo) SetScanFmt(v string)                                   { panic("Android SDK") }
func (*DataTypeInfo) Size() uint64                                         { panic("Android SDK") }
func (*DataTypeInfo) Name() string                                         { panic("Android SDK") }
func (*DataTypeInfo) PrintFmt() string                                     { panic("Android SDK") }
func (*DataTypeInfo) ScanFmt() string                                      { panic("Android SDK") }
func (DataTypeStorage) SetData(v *[8]byte)                                 { panic("Android SDK") }
func (*DataTypeStorage) Data() [8]byte                                     { panic("Android SDK") }
func (DeactivatedItemData) SetID(v ID)                                     { panic("Android SDK") }
func (DeactivatedItemData) SetElapseFrame(v int32)                         { panic("Android SDK") }
func (DeactivatedItemData) SetHasBeenEditedBefore(v bool)                  { panic("Android SDK") }
func (DeactivatedItemData) SetIsAlive(v bool)                              { panic("Android SDK") }
func (*DeactivatedItemData) ID() ID                                        { panic("Android SDK") }
func (*DeactivatedItemData) ElapseFrame() int32                            { panic("Android SDK") }
func (*DeactivatedItemData) HasBeenEditedBefore() bool                     { panic("Android SDK") }
func (*DeactivatedItemData) IsAlive() bool                                 { panic("Android SDK") }
func (DebugAllocEntry) SetFrameCount(v int32)                              { panic("Android SDK") }
func (DebugAllocEntry) SetAllocCount(v int16)                              { panic("Android SDK") }
func (DebugAllocEntry) SetFreeCount(v int16)                               { panic("Android SDK") }
func (*DebugAllocEntry) FrameCount() int32                                 { panic("Android SDK") }
func (*DebugAllocEntry) AllocCount() int16                                 { panic("Android SDK") }
func (*DebugAllocEntry) FreeCount() int16                                  { panic("Android SDK") }
func (*DebugAllocInfo) InternalDestroy()                                   { panic("Android SDK") }
func (DebugAllocInfo) SetTotalAllocCount(v int32)                          { panic("Android SDK") }
func (DebugAllocInfo) SetTotalFreeCount(v int32)                           { panic("Android SDK") }
func (DebugAllocInfo) SetLastEntriesIdx(v int16)                           { panic("Android SDK") }
func (DebugAllocInfo) SetLastEntriesBuf(v *[6]DebugAllocEntry)             { panic("Android SDK") }
func (*DebugAllocInfo) TotalAllocCount() int32                             { panic("Android SDK") }
func (*DebugAllocInfo) TotalFreeCount() int32                              { panic("Android SDK") }
func (*DebugAllocInfo) LastEntriesIdx() int16                              { panic("Android SDK") }
func (*DebugAllocInfo) LastEntriesBuf() [6]DebugAllocEntry                 { panic("Android SDK") }
func DebugCheckVersionAndDataLayout(version_str string, sz_io uint64, sz_style uint64, sz_vec2 uint64, sz_vec4 uint64, sz_drawvert uint64, sz_drawidx uint64) bool {
	panic("Android SDK")
}
func DebugFlashStyleColor(idx Col)                                   { panic("Android SDK") }
func DebugLog(fmt string)                                            { panic("Android SDK") }
func DebugStartItemPicker()                                          { panic("Android SDK") }
func DebugTextEncoding(text string)                                  { panic("Android SDK") }
func DestroyContext()                                                { panic("Android SDK") }
func DestroyContextV(ctx *Context)                                   { panic("Android SDK") }
func DestroyPlatformWindows()                                        { panic("Android SDK") }
func (*DockContext) InternalDestroy()                                { panic("Android SDK") }
func (DockContext) SetNodes(v Storage)                               { panic("Android SDK") }
func (DockContext) SetRequests(v pkg0.Vector[DockRequest])           { panic("Android SDK") }
func (DockContext) SetNodesSettings(v pkg0.Vector[DockNodeSettings]) { panic("Android SDK") }
func (DockContext) SetWantFullRebuild(v bool)                        { panic("Android SDK") }
func (*DockContext) Nodes() Storage                                  { panic("Android SDK") }
func (*DockContext) Requests() pkg0.Vector[DockRequest]              { panic("Android SDK") }
func (*DockContext) NodesSettings() pkg0.Vector[DockNodeSettings]    { panic("Android SDK") }
func (*DockContext) WantFullRebuild() bool                           { panic("Android SDK") }
func (*DockNode) InternalIsCentralNode() bool                        { panic("Android SDK") }
func (*DockNode) InternalIsDockSpace() bool                          { panic("Android SDK") }
func (*DockNode) InternalIsEmpty() bool                              { panic("Android SDK") }
func (*DockNode) InternalIsFloatingNode() bool                       { panic("Android SDK") }
func (*DockNode) InternalIsHiddenTabBar() bool                       { panic("Android SDK") }
func (*DockNode) InternalIsLeafNode() bool                           { panic("Android SDK") }
func (*DockNode) InternalIsNoTabBar() bool                           { panic("Android SDK") }
func (*DockNode) InternalIsRootNode() bool                           { panic("Android SDK") }
func (*DockNode) InternalIsSplitNode() bool                          { panic("Android SDK") }
func (*DockNode) InternalRect() Rect                                 { panic("Android SDK") }
func (*DockNode) InternalSetLocalFlags(flags DockNodeFlags)          { panic("Android SDK") }
func (*DockNode) InternalUpdateMergedFlags()                         { panic("Android SDK") }
func (*DockNode) InternalDestroy()                                   { panic("Android SDK") }
func (DockNode) SetID(v ID)                                          { panic("Android SDK") }
func (DockNode) SetSharedFlags(v DockNodeFlags)                      { panic("Android SDK") }
func (DockNode) SetLocalFlagsInWindows(v DockNodeFlags)              { panic("Android SDK") }
func (DockNode) SetMergedFlags(v DockNodeFlags)                      { panic("Android SDK") }
func (DockNode) SetState(v DockNodeState)                            { panic("Android SDK") }
func (DockNode) SetParentNode(v *DockNode)                           { panic("Android SDK") }
func (DockNode) SetChildNodes(v *[2]*DockNode)                       { panic("Android SDK") }
func (DockNode) SetTabBar(v *TabBar)                                 { panic("Android SDK") }
func (DockNode) SetPos(v Vec2)                                       { panic("Android SDK") }
func (DockNode) SetSize(v Vec2)                                      { panic("Android SDK") }
func (DockNode) SetSizeRef(v Vec2)                                   { panic("Android SDK") }
func (DockNode) SetSplitAxis(v Axis)                                 { panic("Android SDK") }
func (DockNode) SetWindowClass(v WindowClass)                        { panic("Android SDK") }
func (DockNode) SetLastBgColor(v uint32)                             { panic("Android SDK") }
func (DockNode) SetHostWindow(v *Window)                             { panic("Android SDK") }
func (DockNode) SetVisibleWindow(v *Window)                          { panic("Android SDK") }
func (DockNode) SetCentralNode(v *DockNode)                          { panic("Android SDK") }
func (DockNode) SetOnlyNodeWithWindows(v *DockNode)                  { panic("Android SDK") }
func (DockNode) SetCountNodeWithWindows(v int32)                     { panic("Android SDK") }
func (DockNode) SetLastFrameAlive(v int32)                           { panic("Android SDK") }
func (DockNode) SetLastFrameActive(v int32)                          { panic("Android SDK") }
func (DockNode) SetLastFrameFocused(v int32)                         { panic("Android SDK") }
func (DockNode) SetLastFocusedNodeId(v ID)                           { panic("Android SDK") }
func (DockNode) SetSelectedTabId(v ID)                               { panic("Android SDK") }
func (DockNode) SetWantCloseTabId(v ID)                              { panic("Android SDK") }
func (DockNode) SetRefViewportId(v ID)                               { panic("Android SDK") }
func (DockNode) SetAuthorityForPos(v DataAuthority)                  { panic("Android SDK") }
func (DockNode) SetAuthorityForSize(v DataAuthority)                 { panic("Android SDK") }
func (DockNode) SetAuthorityForViewport(v DataAuthority)             { panic("Android SDK") }
func (DockNode) SetIsVisible(v bool)                                 { panic("Android SDK") }
func (DockNode) SetIsFocused(v bool)                                 { panic("Android SDK") }
func (DockNode) SetIsBgDrawnThisFrame(v bool)                        { panic("Android SDK") }
func (DockNode) SetHasCloseButton(v bool)                            { panic("Android SDK") }
func (DockNode) SetHasWindowMenuButton(v bool)                       { panic("Android SDK") }
func (DockNode) SetHasCentralNodeChild(v bool)                       { panic("Android SDK") }
func (DockNode) SetWantCloseAll(v bool)                              { panic("Android SDK") }
func (DockNode) SetWantLockSizeOnce(v bool)                          { panic("Android SDK") }
func (DockNode) SetWantMouseMove(v bool)                             { panic("Android SDK") }
func (DockNode) SetWantHiddenTabBarUpdate(v bool)                    { panic("Android SDK") }
func (DockNode) SetWantHiddenTabBarToggle(v bool)                    { panic("Android SDK") }
func (*DockNode) ID() ID                                             { panic("Android SDK") }
func (*DockNode) SharedFlags() DockNodeFlags                         { panic("Android SDK") }
func (*DockNode) LocalFlags() DockNodeFlags                          { panic("Android SDK") }
func (*DockNode) LocalFlagsInWindows() DockNodeFlags                 { panic("Android SDK") }
func (*DockNode) MergedFlags() DockNodeFlags                         { panic("Android SDK") }
func (*DockNode) State() DockNodeState                               { panic("Android SDK") }
func (*DockNode) ParentNode() *DockNode                              { panic("Android SDK") }
func (*DockNode) ChildNodes() [2]*DockNode                           { panic("Android SDK") }
func (*DockNode) Windows() pkg0.Vector[Window]                       { panic("Android SDK") }
func (*DockNode) TabBar() *TabBar                                    { panic("Android SDK") }
func (*DockNode) Pos() Vec2                                          { panic("Android SDK") }
func (*DockNode) Size() Vec2                                         { panic("Android SDK") }
func (*DockNode) SizeRef() Vec2                                      { panic("Android SDK") }
func (*DockNode) SplitAxis() Axis                                    { panic("Android SDK") }
func (*DockNode) WindowClass() WindowClass                           { panic("Android SDK") }
func (*DockNode) LastBgColor() uint32                                { panic("Android SDK") }
func (*DockNode) HostWindow() *Window                                { panic("Android SDK") }
func (*DockNode) VisibleWindow() *Window                             { panic("Android SDK") }
func (*DockNode) CentralNode() *DockNode                             { panic("Android SDK") }
func (*DockNode) OnlyNodeWithWindows() *DockNode                     { panic("Android SDK") }
func (*DockNode) CountNodeWithWindows() int32                        { panic("Android SDK") }
func (*DockNode) LastFrameAlive() int32                              { panic("Android SDK") }
func (*DockNode) LastFrameActive() int32                             { panic("Android SDK") }
func (*DockNode) LastFrameFocused() int32                            { panic("Android SDK") }
func (*DockNode) LastFocusedNodeId() ID                              { panic("Android SDK") }
func (*DockNode) SelectedTabId() ID                                  { panic("Android SDK") }
func (*DockNode) WantCloseTabId() ID                                 { panic("Android SDK") }
func (*DockNode) RefViewportId() ID                                  { panic("Android SDK") }
func (*DockNode) AuthorityForPos() DataAuthority                     { panic("Android SDK") }
func (*DockNode) AuthorityForSize() DataAuthority                    { panic("Android SDK") }
func (*DockNode) AuthorityForViewport() DataAuthority                { panic("Android SDK") }
func (*DockNode) IsVisible() bool                                    { panic("Android SDK") }
func (*DockNode) IsFocused() bool                                    { panic("Android SDK") }
func (*DockNode) IsBgDrawnThisFrame() bool                           { panic("Android SDK") }
func (*DockNode) HasCloseButton() bool                               { panic("Android SDK") }
func (*DockNode) HasWindowMenuButton() bool                          { panic("Android SDK") }
func (*DockNode) HasCentralNodeChild() bool                          { panic("Android SDK") }
func (*DockNode) WantCloseAll() bool                                 { panic("Android SDK") }
func (*DockNode) WantLockSizeOnce() bool                             { panic("Android SDK") }
func (*DockNode) WantMouseMove() bool                                { panic("Android SDK") }
func (*DockNode) WantHiddenTabBarUpdate() bool                       { panic("Android SDK") }
func (*DockNode) WantHiddenTabBarToggle() bool                       { panic("Android SDK") }
func DockSpace(dockspace_id ID) ID                                   { panic("Android SDK") }
func DockSpaceOverViewport() ID                                      { panic("Android SDK") }
func DockSpaceOverViewportV(dockspace_id ID, viewport *Viewport, flags DockNodeFlags, window_class *WindowClass) ID {
	panic("Android SDK")
}
func DockSpaceV(dockspace_id ID, size Vec2, flags DockNodeFlags, window_class *WindowClass) ID {
	panic("Android SDK")
}
func DragDropPayload() *Payload                   { panic("Android SDK") }
func DragFloat(label string, v *float32) bool     { panic("Android SDK") }
func DragFloat2(label string, v *[2]float32) bool { panic("Android SDK") }
func DragFloat2V(label string, v *[2]float32, v_speed float32, v_min float32, v_max float32, format string, flags SliderFlags) bool {
	panic("Android SDK")
}
func DragFloat3(label string, v *[3]float32) bool { panic("Android SDK") }
func DragFloat3V(label string, v *[3]float32, v_speed float32, v_min float32, v_max float32, format string, flags SliderFlags) bool {
	panic("Android SDK")
}
func DragFloat4(label string, v *[4]float32) bool { panic("Android SDK") }
func DragFloat4V(label string, v *[4]float32, v_speed float32, v_min float32, v_max float32, format string, flags SliderFlags) bool {
	panic("Android SDK")
}
func DragFloatRange2(label string, v_current_min *float32, v_current_max *float32) bool {
	panic("Android SDK")
}
func DragFloatRange2V(label string, v_current_min *float32, v_current_max *float32, v_speed float32, v_min float32, v_max float32, format string, format_max string, flags SliderFlags) bool {
	panic("Android SDK")
}
func DragFloatV(label string, v *float32, v_speed float32, v_min float32, v_max float32, format string, flags SliderFlags) bool {
	panic("Android SDK")
}
func DragInt(label string, v *int32) bool     { panic("Android SDK") }
func DragInt2(label string, v *[2]int32) bool { panic("Android SDK") }
func DragInt2V(label string, v *[2]int32, v_speed float32, v_min int32, v_max int32, format string, flags SliderFlags) bool {
	panic("Android SDK")
}
func DragInt3(label string, v *[3]int32) bool { panic("Android SDK") }
func DragInt3V(label string, v *[3]int32, v_speed float32, v_min int32, v_max int32, format string, flags SliderFlags) bool {
	panic("Android SDK")
}
func DragInt4(label string, v *[4]int32) bool { panic("Android SDK") }
func DragInt4V(label string, v *[4]int32, v_speed float32, v_min int32, v_max int32, format string, flags SliderFlags) bool {
	panic("Android SDK")
}
func DragIntRange2(label string, v_current_min *int32, v_current_max *int32) bool {
	panic("Android SDK")
}
func DragIntRange2V(label string, v_current_min *int32, v_current_max *int32, v_speed float32, v_min int32, v_max int32, format string, format_max string, flags SliderFlags) bool {
	panic("Android SDK")
}
func DragIntV(label string, v *int32, v_speed float32, v_min int32, v_max int32, format string, flags SliderFlags) bool {
	panic("Android SDK")
}
func DragScalar(label string, data_type DataType, p_data uintptr) bool { panic("Android SDK") }
func DragScalarN(label string, data_type DataType, p_data uintptr, components int32) bool {
	panic("Android SDK")
}
func DragScalarNV(label string, data_type DataType, p_data uintptr, components int32, v_speed float32, p_min uintptr, p_max uintptr, format string, flags SliderFlags) bool {
	panic("Android SDK")
}
func DragScalarV(label string, data_type DataType, p_data uintptr, v_speed float32, p_min uintptr, p_max uintptr, format string, flags SliderFlags) bool {
	panic("Android SDK")
}
func (DrawChannel) SetCmdBuffer(v pkg0.Vector[DrawCmd])    { panic("Android SDK") }
func (DrawChannel) SetIdxBuffer(v pkg0.Vector[DrawIdx])    { panic("Android SDK") }
func (*DrawChannel) CmdBuffer() pkg0.Vector[DrawCmd]       { panic("Android SDK") }
func (*DrawChannel) IdxBuffer() pkg0.Vector[DrawIdx]       { panic("Android SDK") }
func (*DrawCmd) TexID() TextureID                          { panic("Android SDK") }
func (*DrawCmd) Destroy()                                  { panic("Android SDK") }
func (DrawCmd) SetClipRect(v Vec4)                         { panic("Android SDK") }
func (DrawCmd) SetTexRef(v TextureRef)                     { panic("Android SDK") }
func (DrawCmd) SetVtxOffset(v uint32)                      { panic("Android SDK") }
func (DrawCmd) SetIdxOffset(v uint32)                      { panic("Android SDK") }
func (DrawCmd) SetElemCount(v uint32)                      { panic("Android SDK") }
func (DrawCmd) SetUserCallback(v DrawCallback)             { panic("Android SDK") }
func (DrawCmd) SetUserCallbackData(v uintptr)              { panic("Android SDK") }
func (DrawCmd) SetUserCallbackDataSize(v int32)            { panic("Android SDK") }
func (DrawCmd) SetUserCallbackDataOffset(v int32)          { panic("Android SDK") }
func (*DrawCmd) ClipRect() Vec4                            { panic("Android SDK") }
func (*DrawCmd) TexRef() TextureRef                        { panic("Android SDK") }
func (*DrawCmd) VtxOffset() uint32                         { panic("Android SDK") }
func (*DrawCmd) IdxOffset() uint32                         { panic("Android SDK") }
func (*DrawCmd) ElemCount() uint32                         { panic("Android SDK") }
func (*DrawCmd) UserCallback() DrawCallback                { panic("Android SDK") }
func (*DrawCmd) UserCallbackData() uintptr                 { panic("Android SDK") }
func (*DrawCmd) UserCallbackDataSize() int32               { panic("Android SDK") }
func (*DrawCmd) UserCallbackDataOffset() int32             { panic("Android SDK") }
func (DrawCmdHeader) SetClipRect(v Vec4)                   { panic("Android SDK") }
func (DrawCmdHeader) SetTexRef(v TextureRef)               { panic("Android SDK") }
func (DrawCmdHeader) SetVtxOffset(v uint32)                { panic("Android SDK") }
func (*DrawCmdHeader) ClipRect() Vec4                      { panic("Android SDK") }
func (*DrawCmdHeader) TexRef() TextureRef                  { panic("Android SDK") }
func (*DrawCmdHeader) VtxOffset() uint32                   { panic("Android SDK") }
func (*DrawData) AddDrawList(draw_list *DrawList)          { panic("Android SDK") }
func (*DrawData) Clear()                                   { panic("Android SDK") }
func (*DrawData) DeIndexAllBuffers()                       { panic("Android SDK") }
func (*DrawData) ScaleClipRects(fb_scale Vec2)             { panic("Android SDK") }
func (*DrawData) Destroy()                                 { panic("Android SDK") }
func (DrawData) SetValid(v bool)                           { panic("Android SDK") }
func (DrawData) SetCmdListsCount(v int32)                  { panic("Android SDK") }
func (DrawData) SetTotalIdxCount(v int32)                  { panic("Android SDK") }
func (DrawData) SetTotalVtxCount(v int32)                  { panic("Android SDK") }
func (DrawData) SetDisplayPos(v Vec2)                      { panic("Android SDK") }
func (DrawData) SetDisplaySize(v Vec2)                     { panic("Android SDK") }
func (DrawData) SetFramebufferScale(v Vec2)                { panic("Android SDK") }
func (DrawData) SetOwnerViewport(v *Viewport)              { panic("Android SDK") }
func (*DrawData) Valid() bool                              { panic("Android SDK") }
func (*DrawData) CmdListsCount() int32                     { panic("Android SDK") }
func (*DrawData) TotalIdxCount() int32                     { panic("Android SDK") }
func (*DrawData) TotalVtxCount() int32                     { panic("Android SDK") }
func (*DrawData) CmdLists() pkg0.Vector[DrawList]          { panic("Android SDK") }
func (*DrawData) DisplayPos() Vec2                         { panic("Android SDK") }
func (*DrawData) DisplaySize() Vec2                        { panic("Android SDK") }
func (*DrawData) FramebufferScale() Vec2                   { panic("Android SDK") }
func (*DrawData) OwnerViewport() *Viewport                 { panic("Android SDK") }
func (*DrawData) Textures() pkg0.Vector[TextureData]       { panic("Android SDK") }
func (*DrawDataBuilder) InternalDestroy()                  { panic("Android SDK") }
func (*DrawDataBuilder) Layers() [2]pkg0.Vector[DrawList]  { panic("Android SDK") }
func (*DrawDataBuilder) LayerData1() pkg0.Vector[DrawList] { panic("Android SDK") }
func (*DrawList) AddBezierCubicV(p1 Vec2, p2 Vec2, p3 Vec2, p4 Vec2, col uint32, thickness float32, num_segments int32) {
	panic("Android SDK")
}
func (*DrawList) AddBezierQuadraticV(p1 Vec2, p2 Vec2, p3 Vec2, col uint32, thickness float32, num_segments int32) {
	panic("Android SDK")
}
func (*DrawList) AddCallbackV(callback DrawCallback, userdata uintptr, userdata_size uint64) {
	panic("Android SDK")
}
func (*DrawList) AddCircleV(center Vec2, radius float32, col uint32, num_segments int32, thickness float32) {
	panic("Android SDK")
}
func (*DrawList) AddCircleFilledV(center Vec2, radius float32, col uint32, num_segments int32) {
	panic("Android SDK")
}
func (*DrawList) AddConcavePolyFilled(points *Vec2, num_points int32, col uint32) {
	panic("Android SDK")
}
func (*DrawList) AddConvexPolyFilled(points *Vec2, num_points int32, col uint32) {
	panic("Android SDK")
}
func (*DrawList) AddDrawCmd() { panic("Android SDK") }
func (*DrawList) AddEllipseV(center Vec2, radius Vec2, col uint32, rot float32, num_segments int32, thickness float32) {
	panic("Android SDK")
}
func (*DrawList) AddEllipseFilledV(center Vec2, radius Vec2, col uint32, rot float32, num_segments int32) {
	panic("Android SDK")
}
func (*DrawList) AddImageV(tex_ref TextureRef, p_min Vec2, p_max Vec2, uv_min Vec2, uv_max Vec2, col uint32) {
	panic("Android SDK")
}
func (*DrawList) AddImageQuadV(tex_ref TextureRef, p1 Vec2, p2 Vec2, p3 Vec2, p4 Vec2, uv1 Vec2, uv2 Vec2, uv3 Vec2, uv4 Vec2, col uint32) {
	panic("Android SDK")
}
func (*DrawList) AddImageRoundedV(tex_ref TextureRef, p_min Vec2, p_max Vec2, uv_min Vec2, uv_max Vec2, col uint32, rounding float32, flags DrawFlags) {
	panic("Android SDK")
}
func (*DrawList) AddLineV(p1 Vec2, p2 Vec2, col uint32, thickness float32) { panic("Android SDK") }
func (*DrawList) AddNgonV(center Vec2, radius float32, col uint32, num_segments int32, thickness float32) {
	panic("Android SDK")
}
func (*DrawList) AddNgonFilled(center Vec2, radius float32, col uint32, num_segments int32) {
	panic("Android SDK")
}
func (*DrawList) AddPolyline(points *Vec2, num_points int32, col uint32, flags DrawFlags, thickness float32) {
	panic("Android SDK")
}
func (*DrawList) AddQuadV(p1 Vec2, p2 Vec2, p3 Vec2, p4 Vec2, col uint32, thickness float32) {
	panic("Android SDK")
}
func (*DrawList) AddQuadFilled(p1 Vec2, p2 Vec2, p3 Vec2, p4 Vec2, col uint32) { panic("Android SDK") }
func (*DrawList) AddRectV(p_min Vec2, p_max Vec2, col uint32, rounding float32, flags DrawFlags, thickness float32) {
	panic("Android SDK")
}
func (*DrawList) AddRectFilledV(p_min Vec2, p_max Vec2, col uint32, rounding float32, flags DrawFlags) {
	panic("Android SDK")
}
func (*DrawList) AddRectFilledMultiColor(p_min Vec2, p_max Vec2, col_upr_left uint32, col_upr_right uint32, col_bot_right uint32, col_bot_left uint32) {
	panic("Android SDK")
}
func (*DrawList) AddTextFontPtrV(font *Font, font_size float32, pos Vec2, col uint32, text_begin string, wrap_width float32, cpu_fine_clip_rect *Vec4) {
	panic("Android SDK")
}
func (*DrawList) AddTextVec2V(pos Vec2, col uint32, text_begin string) { panic("Android SDK") }
func (*DrawList) AddTriangleV(p1 Vec2, p2 Vec2, p3 Vec2, col uint32, thickness float32) {
	panic("Android SDK")
}
func (*DrawList) AddTriangleFilled(p1 Vec2, p2 Vec2, p3 Vec2, col uint32) { panic("Android SDK") }
func (*DrawList) ChannelsMerge()                                          { panic("Android SDK") }
func (*DrawList) ChannelsSetCurrent(n int32)                              { panic("Android SDK") }
func (*DrawList) ChannelsSplit(count int32)                               { panic("Android SDK") }
func (*DrawList) CloneOutput() *DrawList                                  { panic("Android SDK") }
func (*DrawList) ClipRectMax() Vec2                                       { panic("Android SDK") }
func (*DrawList) ClipRectMin() Vec2                                       { panic("Android SDK") }
func (*DrawList) PathArcToV(center Vec2, radius float32, a_min float32, a_max float32, num_segments int32) {
	panic("Android SDK")
}
func (*DrawList) PathArcToFast(center Vec2, radius float32, a_min_of_12 int32, a_max_of_12 int32) {
	panic("Android SDK")
}
func (*DrawList) PathBezierCubicCurveToV(p2 Vec2, p3 Vec2, p4 Vec2, num_segments int32) {
	panic("Android SDK")
}
func (*DrawList) PathBezierQuadraticCurveToV(p2 Vec2, p3 Vec2, num_segments int32) {
	panic("Android SDK")
}
func (*DrawList) PathClear() { panic("Android SDK") }
func (*DrawList) PathEllipticalArcToV(center Vec2, radius Vec2, rot float32, a_min float32, a_max float32, num_segments int32) {
	panic("Android SDK")
}
func (*DrawList) PathFillConcave(col uint32)        { panic("Android SDK") }
func (*DrawList) PathFillConvex(col uint32)         { panic("Android SDK") }
func (*DrawList) PathLineTo(pos Vec2)               { panic("Android SDK") }
func (*DrawList) PathLineToMergeDuplicate(pos Vec2) { panic("Android SDK") }
func (*DrawList) PathRectV(rect_min Vec2, rect_max Vec2, rounding float32, flags DrawFlags) {
	panic("Android SDK")
}
func (*DrawList) PathStrokeV(col uint32, flags DrawFlags, thickness float32) { panic("Android SDK") }
func (*DrawList) PopClipRect()                                               { panic("Android SDK") }
func (*DrawList) PopTexture()                                                { panic("Android SDK") }
func (*DrawList) PrimQuadUV(a Vec2, b Vec2, c Vec2, d Vec2, uv_a Vec2, uv_b Vec2, uv_c Vec2, uv_d Vec2, col uint32) {
	panic("Android SDK")
}
func (*DrawList) PrimRect(a Vec2, b Vec2, col uint32)                         { panic("Android SDK") }
func (*DrawList) PrimRectUV(a Vec2, b Vec2, uv_a Vec2, uv_b Vec2, col uint32) { panic("Android SDK") }
func (*DrawList) PrimReserve(idx_count int32, vtx_count int32)                { panic("Android SDK") }
func (*DrawList) PrimUnreserve(idx_count int32, vtx_count int32)              { panic("Android SDK") }
func (*DrawList) PrimVtx(pos Vec2, uv Vec2, col uint32)                       { panic("Android SDK") }
func (*DrawList) PrimWriteIdx(idx DrawIdx)                                    { panic("Android SDK") }
func (*DrawList) PrimWriteVtx(pos Vec2, uv Vec2, col uint32)                  { panic("Android SDK") }
func (*DrawList) PushClipRectV(clip_rect_min Vec2, clip_rect_max Vec2, intersect_with_current_clip_rect bool) {
	panic("Android SDK")
}
func (*DrawList) PushClipRectFullScreen()                         { panic("Android SDK") }
func (*DrawList) PushTexture(tex_ref TextureRef)                  { panic("Android SDK") }
func (*DrawList) CalcCircleAutoSegmentCount(radius float32) int32 { panic("Android SDK") }
func (*DrawList) ClearFreeMemory()                                { panic("Android SDK") }
func (*DrawList) OnChangedClipRect()                              { panic("Android SDK") }
func (*DrawList) OnChangedTexture()                               { panic("Android SDK") }
func (*DrawList) OnChangedVtxOffset()                             { panic("Android SDK") }
func (*DrawList) PathArcToFastEx(center Vec2, radius float32, a_min_sample int32, a_max_sample int32, a_step int32) {
	panic("Android SDK")
}
func (*DrawList) PathArcToN(center Vec2, radius float32, a_min float32, a_max float32, num_segments int32) {
	panic("Android SDK")
}
func (*DrawList) PopUnusedDrawCmd()                              { panic("Android SDK") }
func (*DrawList) ResetForNewFrame()                              { panic("Android SDK") }
func (*DrawList) SetDrawListSharedData(data *DrawListSharedData) { panic("Android SDK") }
func (*DrawList) SetTexture(tex_ref TextureRef)                  { panic("Android SDK") }
func (*DrawList) TryMergeDrawCmds()                              { panic("Android SDK") }
func (*DrawList) Destroy()                                       { panic("Android SDK") }
func (*DrawList) AddBezierCubic(p1 Vec2, p2 Vec2, p3 Vec2, p4 Vec2, col uint32, thickness float32) {
	panic("Android SDK")
}
func (*DrawList) AddBezierQuadratic(p1 Vec2, p2 Vec2, p3 Vec2, col uint32, thickness float32) {
	panic("Android SDK")
}
func (*DrawList) AddCallback(callback DrawCallback, userdata uintptr)     { panic("Android SDK") }
func (*DrawList) AddCircle(center Vec2, radius float32, col uint32)       { panic("Android SDK") }
func (*DrawList) AddCircleFilled(center Vec2, radius float32, col uint32) { panic("Android SDK") }
func (*DrawList) AddEllipse(center Vec2, radius Vec2, col uint32)         { panic("Android SDK") }
func (*DrawList) AddEllipseFilled(center Vec2, radius Vec2, col uint32)   { panic("Android SDK") }
func (*DrawList) AddImage(tex_ref TextureRef, p_min Vec2, p_max Vec2)     { panic("Android SDK") }
func (*DrawList) AddImageQuad(tex_ref TextureRef, p1 Vec2, p2 Vec2, p3 Vec2, p4 Vec2) {
	panic("Android SDK")
}
func (*DrawList) AddImageRounded(tex_ref TextureRef, p_min Vec2, p_max Vec2, uv_min Vec2, uv_max Vec2, col uint32, rounding float32) {
	panic("Android SDK")
}
func (*DrawList) AddLine(p1 Vec2, p2 Vec2, col uint32) { panic("Android SDK") }
func (*DrawList) AddNgon(center Vec2, radius float32, col uint32, num_segments int32) {
	panic("Android SDK")
}
func (*DrawList) AddQuad(p1 Vec2, p2 Vec2, p3 Vec2, p4 Vec2, col uint32) { panic("Android SDK") }
func (*DrawList) AddRect(p_min Vec2, p_max Vec2, col uint32)             { panic("Android SDK") }
func (*DrawList) AddRectFilled(p_min Vec2, p_max Vec2, col uint32)       { panic("Android SDK") }
func (*DrawList) AddTextFontPtr(font *Font, font_size float32, pos Vec2, col uint32, text_begin string) {
	panic("Android SDK")
}
func (*DrawList) AddTextVec2(pos Vec2, col uint32, text_begin string) { panic("Android SDK") }
func (*DrawList) AddTriangle(p1 Vec2, p2 Vec2, p3 Vec2, col uint32)   { panic("Android SDK") }
func (*DrawList) PathArcTo(center Vec2, radius float32, a_min float32, a_max float32) {
	panic("Android SDK")
}
func (*DrawList) PathBezierCubicCurveTo(p2 Vec2, p3 Vec2, p4 Vec2) { panic("Android SDK") }
func (*DrawList) PathBezierQuadraticCurveTo(p2 Vec2, p3 Vec2)      { panic("Android SDK") }
func (*DrawList) PathEllipticalArcTo(center Vec2, radius Vec2, rot float32, a_min float32, a_max float32) {
	panic("Android SDK")
}
func (*DrawList) PathRect(rect_min Vec2, rect_max Vec2)               { panic("Android SDK") }
func (*DrawList) PathStroke(col uint32)                               { panic("Android SDK") }
func (*DrawList) PushClipRect(clip_rect_min Vec2, clip_rect_max Vec2) { panic("Android SDK") }
func (DrawList) SetCmdBuffer(v pkg0.Vector[DrawCmd])                  { panic("Android SDK") }
func (DrawList) SetIdxBuffer(v pkg0.Vector[DrawIdx])                  { panic("Android SDK") }
func (DrawList) SetVtxBuffer(v pkg0.Vector[DrawVert])                 { panic("Android SDK") }
func (DrawList) SetFlags(v DrawListFlags)                             { panic("Android SDK") }
func (DrawList) SetVtxCurrentIdx(v uint32)                            { panic("Android SDK") }
func (DrawList) SetData(v *DrawListSharedData)                        { panic("Android SDK") }
func (DrawList) SetVtxWritePtr(v *DrawVert)                           { panic("Android SDK") }
func (DrawList) SetIdxWritePtr(v *DrawIdx)                            { panic("Android SDK") }
func (DrawList) SetPath(v pkg0.Vector[Vec2])                          { panic("Android SDK") }
func (DrawList) SetCmdHeader(v DrawCmdHeader)                         { panic("Android SDK") }
func (DrawList) SetSplitter(v DrawListSplitter)                       { panic("Android SDK") }
func (DrawList) SetClipRectStack(v pkg0.Vector[Vec4])                 { panic("Android SDK") }
func (DrawList) SetTextureStack(v pkg0.Vector[TextureRef])            { panic("Android SDK") }
func (DrawList) SetCallbacksDataBuf(v pkg0.Vector[byte])              { panic("Android SDK") }
func (DrawList) SetFringeScale(v float32)                             { panic("Android SDK") }
func (DrawList) SetOwnerName(v string)                                { panic("Android SDK") }
func (*DrawList) CmdBuffer() pkg0.Vector[DrawCmd]                     { panic("Android SDK") }
func (*DrawList) IdxBuffer() pkg0.Vector[DrawIdx]                     { panic("Android SDK") }
func (*DrawList) VtxBuffer() pkg0.Vector[DrawVert]                    { panic("Android SDK") }
func (*DrawList) Flags() DrawListFlags                                { panic("Android SDK") }
func (*DrawList) VtxCurrentIdx() uint32                               { panic("Android SDK") }
func (*DrawList) Data() *DrawListSharedData                           { panic("Android SDK") }
func (*DrawList) VtxWritePtr() *DrawVert                              { panic("Android SDK") }
func (*DrawList) IdxWritePtr() *DrawIdx                               { panic("Android SDK") }
func (*DrawList) CmdHeader() DrawCmdHeader                            { panic("Android SDK") }
func (*DrawList) Splitter() DrawListSplitter                          { panic("Android SDK") }
func (*DrawList) ClipRectStack() pkg0.Vector[Vec4]                    { panic("Android SDK") }
func (*DrawList) TextureStack() pkg0.Vector[TextureRef]               { panic("Android SDK") }
func (*DrawList) CallbacksDataBuf() pkg0.Vector[byte]                 { panic("Android SDK") }
func (*DrawList) FringeScale() float32                                { panic("Android SDK") }
func (*DrawList) OwnerName() string                                   { panic("Android SDK") }
func (*DrawListSharedData) InternalSetCircleTessellationMaxError(max_error float32) {
	panic("Android SDK")
}
func (*DrawListSharedData) InternalDestroy()                  { panic("Android SDK") }
func (DrawListSharedData) SetTexUvWhitePixel(v Vec2)          { panic("Android SDK") }
func (DrawListSharedData) SetTexUvLines(v *Vec4)              { panic("Android SDK") }
func (DrawListSharedData) SetFontAtlas(v *FontAtlas)          { panic("Android SDK") }
func (DrawListSharedData) SetFont(v *Font)                    { panic("Android SDK") }
func (DrawListSharedData) SetFontSize(v float32)              { panic("Android SDK") }
func (DrawListSharedData) SetFontScale(v float32)             { panic("Android SDK") }
func (DrawListSharedData) SetCurveTessellationTol(v float32)  { panic("Android SDK") }
func (DrawListSharedData) SetCircleSegmentMaxError(v float32) { panic("Android SDK") }
func (DrawListSharedData) SetInitialFringeScale(v float32)    { panic("Android SDK") }
func (DrawListSharedData) SetInitialFlags(v DrawListFlags)    { panic("Android SDK") }
func (DrawListSharedData) SetClipRectFullscreen(v Vec4)       { panic("Android SDK") }
func (DrawListSharedData) SetTempBuffer(v pkg0.Vector[Vec2])  { panic("Android SDK") }
func (DrawListSharedData) SetContext(v *Context)              { panic("Android SDK") }
func (DrawListSharedData) SetArcFastVtx(v *[48]Vec2)          { panic("Android SDK") }
func (DrawListSharedData) SetArcFastRadiusCutoff(v float32)   { panic("Android SDK") }
func (DrawListSharedData) SetCircleSegmentCounts(v *[64]byte) { panic("Android SDK") }
func (*DrawListSharedData) TexUvWhitePixel() Vec2             { panic("Android SDK") }
func (*DrawListSharedData) TexUvLines() *Vec4                 { panic("Android SDK") }
func (*DrawListSharedData) FontAtlas() *FontAtlas             { panic("Android SDK") }
func (*DrawListSharedData) Font() *Font                       { panic("Android SDK") }
func (*DrawListSharedData) FontSize() float32                 { panic("Android SDK") }
func (*DrawListSharedData) FontScale() float32                { panic("Android SDK") }
func (*DrawListSharedData) CurveTessellationTol() float32     { panic("Android SDK") }
func (*DrawListSharedData) CircleSegmentMaxError() float32    { panic("Android SDK") }
func (*DrawListSharedData) InitialFringeScale() float32       { panic("Android SDK") }
func (*DrawListSharedData) InitialFlags() DrawListFlags       { panic("Android SDK") }
func (*DrawListSharedData) ClipRectFullscreen() Vec4          { panic("Android SDK") }
func (*DrawListSharedData) DrawLists() pkg0.Vector[DrawList]  { panic("Android SDK") }
func (*DrawListSharedData) Context() *Context                 { panic("Android SDK") }
func (*DrawListSharedData) ArcFastVtx() [48]Vec2              { panic("Android SDK") }
func (*DrawListSharedData) ArcFastRadiusCutoff() float32      { panic("Android SDK") }
func (*DrawListSharedData) CircleSegmentCounts() [64]byte     { panic("Android SDK") }
func (*DrawListSplitter) Clear()                              { panic("Android SDK") }
func (*DrawListSplitter) ClearFreeMemory()                    { panic("Android SDK") }
func (*DrawListSplitter) Merge(draw_list *DrawList)           { panic("Android SDK") }
func (*DrawListSplitter) SetCurrentChannel(draw_list *DrawList, channel_idx int32) {
	panic("Android SDK")
}
func (*DrawListSplitter) Split(draw_list *DrawList, count int32)               { panic("Android SDK") }
func (*DrawListSplitter) Destroy()                                             { panic("Android SDK") }
func (DrawListSplitter) SetCurrent(v int32)                                    { panic("Android SDK") }
func (DrawListSplitter) SetCount(v int32)                                      { panic("Android SDK") }
func (DrawListSplitter) SetChannels(v pkg0.Vector[DrawChannel])                { panic("Android SDK") }
func (*DrawListSplitter) Current() int32                                       { panic("Android SDK") }
func (*DrawListSplitter) Count() int32                                         { panic("Android SDK") }
func (*DrawListSplitter) Channels() pkg0.Vector[DrawChannel]                   { panic("Android SDK") }
func DrawRect(x1 int, y1 int, x2 int, y2 int, color uint32, thickness float32) { panic("Android SDK") }
func (DrawVert) SetPos(v Vec2)                                                 { panic("Android SDK") }
func (DrawVert) SetUv(v Vec2)                                                  { panic("Android SDK") }
func (DrawVert) SetCol(v uint32)                                               { panic("Android SDK") }
func (*DrawVert) Pos() Vec2                                                    { panic("Android SDK") }
func (*DrawVert) Uv() Vec2                                                     { panic("Android SDK") }
func (*DrawVert) Col() uint32                                                  { panic("Android SDK") }
func Dummy(size Vec2)                                                          { panic("Android SDK") }
func End()                                                                     { panic("Android SDK") }
func EndChild()                                                                { panic("Android SDK") }
func EndCombo()                                                                { panic("Android SDK") }
func EndDisabled()                                                             { panic("Android SDK") }
func EndDragDropSource()                                                       { panic("Android SDK") }
func EndDragDropTarget()                                                       { panic("Android SDK") }
func EndFrame()                                                                { panic("Android SDK") }
func EndGroup()                                                                { panic("Android SDK") }
func EndListBox()                                                              { panic("Android SDK") }
func EndMainMenuBar()                                                          { panic("Android SDK") }
func EndMenu()                                                                 { panic("Android SDK") }
func EndMenuBar()                                                              { panic("Android SDK") }
func EndMultiSelect() *MultiSelectIO                                           { panic("Android SDK") }
func EndPopup()                                                                { panic("Android SDK") }
func EndTabBar()                                                               { panic("Android SDK") }
func EndTabItem()                                                              { panic("Android SDK") }
func EndTable()                                                                { panic("Android SDK") }
func EndTooltip()                                                              { panic("Android SDK") }
func (*ErrorRecoveryState) InternalDestroy()                                   { panic("Android SDK") }
func (ErrorRecoveryState) SetSizeOfWindowStack(v int16)                        { panic("Android SDK") }
func (ErrorRecoveryState) SetSizeOfIDStack(v int16)                            { panic("Android SDK") }
func (ErrorRecoveryState) SetSizeOfTreeStack(v int16)                          { panic("Android SDK") }
func (ErrorRecoveryState) SetSizeOfColorStack(v int16)                         { panic("Android SDK") }
func (ErrorRecoveryState) SetSizeOfStyleVarStack(v int16)                      { panic("Android SDK") }
func (ErrorRecoveryState) SetSizeOfFontStack(v int16)                          { panic("Android SDK") }
func (ErrorRecoveryState) SetSizeOfFocusScopeStack(v int16)                    { panic("Android SDK") }
func (ErrorRecoveryState) SetSizeOfGroupStack(v int16)                         { panic("Android SDK") }
func (ErrorRecoveryState) SetSizeOfItemFlagsStack(v int16)                     { panic("Android SDK") }
func (ErrorRecoveryState) SetSizeOfBeginPopupStack(v int16)                    { panic("Android SDK") }
func (ErrorRecoveryState) SetSizeOfDisabledStack(v int16)                      { panic("Android SDK") }
func (*ErrorRecoveryState) SizeOfWindowStack() int16                           { panic("Android SDK") }
func (*ErrorRecoveryState) SizeOfIDStack() int16                               { panic("Android SDK") }
func (*ErrorRecoveryState) SizeOfTreeStack() int16                             { panic("Android SDK") }
func (*ErrorRecoveryState) SizeOfColorStack() int16                            { panic("Android SDK") }
func (*ErrorRecoveryState) SizeOfStyleVarStack() int16                         { panic("Android SDK") }
func (*ErrorRecoveryState) SizeOfFontStack() int16                             { panic("Android SDK") }
func (*ErrorRecoveryState) SizeOfFocusScopeStack() int16                       { panic("Android SDK") }
func (*ErrorRecoveryState) SizeOfGroupStack() int16                            { panic("Android SDK") }
func (*ErrorRecoveryState) SizeOfItemFlagsStack() int16                        { panic("Android SDK") }
func (*ErrorRecoveryState) SizeOfBeginPopupStack() int16                       { panic("Android SDK") }
func (*ErrorRecoveryState) SizeOfDisabledStack() int16                         { panic("Android SDK") }
func FindViewportByID(id ID) *Viewport                                         { panic("Android SDK") }
func FindViewportByPlatformHandle(platform_handle uintptr) *Viewport           { panic("Android SDK") }
func (FocusScopeData) SetID(v ID)                                              { panic("Android SDK") }
func (FocusScopeData) SetWindowID(v ID)                                        { panic("Android SDK") }
func (*FocusScopeData) ID() ID                                                 { panic("Android SDK") }
func (*FocusScopeData) WindowID() ID                                           { panic("Android SDK") }
func (*Font) AddRemapChar(from_codepoint Wchar, to_codepoint Wchar)            { panic("Android SDK") }
func (*Font) CalcTextSizeAV(size float32, max_width float32, wrap_width float32, text_begin string, out_remaining []string) Vec2 {
	panic("Android SDK")
}
func (*Font) CalcWordWrapPosition(size float32, text string, wrap_width float32) string {
	panic("Android SDK")
}
func (*Font) ClearOutputData()                                         { panic("Android SDK") }
func (*Font) DebugName() string                                        { panic("Android SDK") }
func (*Font) FontBakedV(font_size float32, density float32) *FontBaked { panic("Android SDK") }
func (*Font) IsGlyphInFont(c Wchar) bool                               { panic("Android SDK") }
func (*Font) IsGlyphRangeUnused(c_begin uint32, c_last uint32) bool    { panic("Android SDK") }
func (*Font) IsLoaded() bool                                           { panic("Android SDK") }
func (*Font) RenderCharV(draw_list *DrawList, size float32, pos Vec2, col uint32, c Wchar, cpu_fine_clip *Vec4) {
	panic("Android SDK")
}
func (*Font) RenderTextV(draw_list *DrawList, size float32, pos Vec2, col uint32, clip_rect Vec4, text_begin string, wrap_width float32, flags DrawTextFlags) {
	panic("Android SDK")
}
func (*Font) Destroy() { panic("Android SDK") }
func (*Font) CalcTextSizeA(size float32, max_width float32, wrap_width float32, text_begin string) Vec2 {
	panic("Android SDK")
}
func (*Font) FontBaked(font_size float32) *FontBaked { panic("Android SDK") }
func (*Font) RenderChar(draw_list *DrawList, size float32, pos Vec2, col uint32, c Wchar) {
	panic("Android SDK")
}
func (*Font) RenderText(draw_list *DrawList, size float32, pos Vec2, col uint32, clip_rect Vec4, text_begin string) {
	panic("Android SDK")
}
func (Font) SetLastBaked(v *FontBaked)             { panic("Android SDK") }
func (Font) SetContainerAtlas(v *FontAtlas)        { panic("Android SDK") }
func (Font) SetFlags(v FontFlags)                  { panic("Android SDK") }
func (Font) SetCurrentRasterizerDensity(v float32) { panic("Android SDK") }
func (Font) SetFontId(v ID)                        { panic("Android SDK") }
func (Font) SetLegacySize(v float32)               { panic("Android SDK") }
func (Font) SetEllipsisChar(v Wchar)               { panic("Android SDK") }
func (Font) SetFallbackChar(v Wchar)               { panic("Android SDK") }
func (Font) SetUsed8kPagesMap(v *[1]byte)          { panic("Android SDK") }
func (Font) SetEllipsisAutoBake(v bool)            { panic("Android SDK") }
func (Font) SetRemapPairs(v Storage)               { panic("Android SDK") }
func (*Font) LastBaked() *FontBaked                { panic("Android SDK") }
func (*Font) ContainerAtlas() *FontAtlas           { panic("Android SDK") }
func (*Font) Flags() FontFlags                     { panic("Android SDK") }
func (*Font) CurrentRasterizerDensity() float32    { panic("Android SDK") }
func (*Font) FontId() ID                           { panic("Android SDK") }
func (*Font) LegacySize() float32                  { panic("Android SDK") }
func (*Font) Sources() pkg0.Vector[FontConfig]     { panic("Android SDK") }
func (*Font) EllipsisChar() Wchar                  { panic("Android SDK") }
func (*Font) FallbackChar() Wchar                  { panic("Android SDK") }
func (*Font) Used8kPagesMap() [1]byte              { panic("Android SDK") }
func (*Font) EllipsisAutoBake() bool               { panic("Android SDK") }
func (*Font) RemapPairs() Storage                  { panic("Android SDK") }
func (*FontAtlas) AddCustomRectV(width int32, height int32, out_r *FontAtlasRect) FontAtlasRectId {
	panic("Android SDK")
}
func (*FontAtlas) AddFont(font_cfg *FontConfig) *Font         { panic("Android SDK") }
func (*FontAtlas) AddFontDefaultV(font_cfg *FontConfig) *Font { panic("Android SDK") }
func (*FontAtlas) AddFontFromFileTTFV(filename string, size_pixels float32, font_cfg *FontConfig, glyph_ranges *Wchar) *Font {
	panic("Android SDK")
}
func (*FontAtlas) AddFontFromMemoryCompressedBase85TTFV(compressed_font_data_base85 string, size_pixels float32, font_cfg *FontConfig, glyph_ranges *Wchar) *Font {
	panic("Android SDK")
}
func (*FontAtlas) AddFontFromMemoryCompressedTTFV(compressed_font_data uintptr, compressed_font_data_size int32, size_pixels float32, font_cfg *FontConfig, glyph_ranges *Wchar) *Font {
	panic("Android SDK")
}
func (*FontAtlas) AddFontFromMemoryTTFV(font_data uintptr, font_data_size int32, size_pixels float32, font_cfg *FontConfig, glyph_ranges *Wchar) *Font {
	panic("Android SDK")
}
func (*FontAtlas) Clear()                                                   { panic("Android SDK") }
func (*FontAtlas) ClearFonts()                                              { panic("Android SDK") }
func (*FontAtlas) ClearInputData()                                          { panic("Android SDK") }
func (*FontAtlas) ClearTexData()                                            { panic("Android SDK") }
func (*FontAtlas) CompactCache()                                            { panic("Android SDK") }
func (*FontAtlas) CustomRect(id FontAtlasRectId, out_r *FontAtlasRect) bool { panic("Android SDK") }
func (*FontAtlas) GlyphRangesDefault() *Wchar                               { panic("Android SDK") }
func (*FontAtlas) RemoveCustomRect(id FontAtlasRectId)                      { panic("Android SDK") }
func (*FontAtlas) RemoveFont(font *Font)                                    { panic("Android SDK") }
func (*FontAtlas) SetFontLoader(font_loader *FontLoader)                    { panic("Android SDK") }
func (*FontAtlas) Destroy()                                                 { panic("Android SDK") }
func (*FontAtlas) AddCustomRect(width int32, height int32) FontAtlasRectId  { panic("Android SDK") }
func (*FontAtlas) AddFontDefault() *Font                                    { panic("Android SDK") }
func (*FontAtlas) AddFontFromFileTTF(filename string) *Font                 { panic("Android SDK") }
func (*FontAtlas) AddFontFromMemoryCompressedBase85TTF(compressed_font_data_base85 string) *Font {
	panic("Android SDK")
}
func (*FontAtlas) AddFontFromMemoryCompressedTTF(compressed_font_data uintptr, compressed_font_data_size int32) *Font {
	panic("Android SDK")
}
func (*FontAtlas) AddFontFromMemoryTTF(font_data uintptr, font_data_size int32) *Font {
	panic("Android SDK")
}
func (FontAtlas) SetFlags(v FontAtlasFlags)                              { panic("Android SDK") }
func (FontAtlas) SetTexDesiredFormat(v TextureFormat)                    { panic("Android SDK") }
func (FontAtlas) SetTexGlyphPadding(v int32)                             { panic("Android SDK") }
func (FontAtlas) SetTexMinWidth(v int32)                                 { panic("Android SDK") }
func (FontAtlas) SetTexMinHeight(v int32)                                { panic("Android SDK") }
func (FontAtlas) SetTexMaxWidth(v int32)                                 { panic("Android SDK") }
func (FontAtlas) SetTexMaxHeight(v int32)                                { panic("Android SDK") }
func (FontAtlas) SetUserData(v uintptr)                                  { panic("Android SDK") }
func (FontAtlas) SetTexRef(v TextureRef)                                 { panic("Android SDK") }
func (FontAtlas) SetTexData(v *TextureData)                              { panic("Android SDK") }
func (FontAtlas) SetLocked(v bool)                                       { panic("Android SDK") }
func (FontAtlas) SetRendererHasTextures(v bool)                          { panic("Android SDK") }
func (FontAtlas) SetTexIsBuilt(v bool)                                   { panic("Android SDK") }
func (FontAtlas) SetTexPixelsUseColors(v bool)                           { panic("Android SDK") }
func (FontAtlas) SetTexUvScale(v Vec2)                                   { panic("Android SDK") }
func (FontAtlas) SetTexUvWhitePixel(v Vec2)                              { panic("Android SDK") }
func (FontAtlas) SetSources(v pkg0.Vector[FontConfig])                   { panic("Android SDK") }
func (FontAtlas) SetTexUvLines(v *[33]Vec4)                              { panic("Android SDK") }
func (FontAtlas) SetTexNextUniqueID(v int32)                             { panic("Android SDK") }
func (FontAtlas) SetFontNextUniqueID(v int32)                            { panic("Android SDK") }
func (FontAtlas) SetBuilder(v *FontAtlasBuilder)                         { panic("Android SDK") }
func (FontAtlas) SetFontLoaderName(v string)                             { panic("Android SDK") }
func (FontAtlas) SetFontLoaderData(v uintptr)                            { panic("Android SDK") }
func (FontAtlas) SetFontLoaderFlags(v uint32)                            { panic("Android SDK") }
func (FontAtlas) SetRefCount(v int32)                                    { panic("Android SDK") }
func (FontAtlas) SetOwnerContext(v *Context)                             { panic("Android SDK") }
func (*FontAtlas) Flags() FontAtlasFlags                                 { panic("Android SDK") }
func (*FontAtlas) TexDesiredFormat() TextureFormat                       { panic("Android SDK") }
func (*FontAtlas) TexGlyphPadding() int32                                { panic("Android SDK") }
func (*FontAtlas) TexMinWidth() int32                                    { panic("Android SDK") }
func (*FontAtlas) TexMinHeight() int32                                   { panic("Android SDK") }
func (*FontAtlas) TexMaxWidth() int32                                    { panic("Android SDK") }
func (*FontAtlas) TexMaxHeight() int32                                   { panic("Android SDK") }
func (*FontAtlas) UserData() uintptr                                     { panic("Android SDK") }
func (*FontAtlas) TexRef() TextureRef                                    { panic("Android SDK") }
func (*FontAtlas) TexData() *TextureData                                 { panic("Android SDK") }
func (*FontAtlas) TexList() pkg0.Vector[TextureData]                     { panic("Android SDK") }
func (*FontAtlas) Locked() bool                                          { panic("Android SDK") }
func (*FontAtlas) RendererHasTextures() bool                             { panic("Android SDK") }
func (*FontAtlas) TexIsBuilt() bool                                      { panic("Android SDK") }
func (*FontAtlas) TexPixelsUseColors() bool                              { panic("Android SDK") }
func (*FontAtlas) TexUvScale() Vec2                                      { panic("Android SDK") }
func (*FontAtlas) TexUvWhitePixel() Vec2                                 { panic("Android SDK") }
func (*FontAtlas) Fonts() pkg0.Vector[Font]                              { panic("Android SDK") }
func (*FontAtlas) Sources() pkg0.Vector[FontConfig]                      { panic("Android SDK") }
func (*FontAtlas) TexUvLines() [33]Vec4                                  { panic("Android SDK") }
func (*FontAtlas) TexNextUniqueID() int32                                { panic("Android SDK") }
func (*FontAtlas) FontNextUniqueID() int32                               { panic("Android SDK") }
func (*FontAtlas) DrawListSharedDatas() pkg0.Vector[DrawListSharedData]  { panic("Android SDK") }
func (*FontAtlas) Builder() *FontAtlasBuilder                            { panic("Android SDK") }
func (*FontAtlas) FontLoader() *FontLoader                               { panic("Android SDK") }
func (*FontAtlas) FontLoaderName() string                                { panic("Android SDK") }
func (*FontAtlas) FontLoaderData() uintptr                               { panic("Android SDK") }
func (*FontAtlas) FontLoaderFlags() uint32                               { panic("Android SDK") }
func (*FontAtlas) RefCount() int32                                       { panic("Android SDK") }
func (*FontAtlas) OwnerContext() *Context                                { panic("Android SDK") }
func (*FontAtlasBuilder) InternalDestroy()                               { panic("Android SDK") }
func (FontAtlasBuilder) SetPackContext(v stbrpcontextopaque)             { panic("Android SDK") }
func (FontAtlasBuilder) SetRects(v pkg0.Vector[TextureRect])             { panic("Android SDK") }
func (FontAtlasBuilder) SetRectsIndex(v pkg0.Vector[FontAtlasRectEntry]) { panic("Android SDK") }
func (FontAtlasBuilder) SetRectsIndexFreeListStart(v int32)              { panic("Android SDK") }
func (FontAtlasBuilder) SetRectsPackedCount(v int32)                     { panic("Android SDK") }
func (FontAtlasBuilder) SetRectsPackedSurface(v int32)                   { panic("Android SDK") }
func (FontAtlasBuilder) SetRectsDiscardedCount(v int32)                  { panic("Android SDK") }
func (FontAtlasBuilder) SetRectsDiscardedSurface(v int32)                { panic("Android SDK") }
func (FontAtlasBuilder) SetFrameCount(v int32)                           { panic("Android SDK") }
func (FontAtlasBuilder) SetMaxRectSize(v Vec2i)                          { panic("Android SDK") }
func (FontAtlasBuilder) SetMaxRectBounds(v Vec2i)                        { panic("Android SDK") }
func (FontAtlasBuilder) SetLockDisableResize(v bool)                     { panic("Android SDK") }
func (FontAtlasBuilder) SetPreloadedAllGlyphsRanges(v bool)              { panic("Android SDK") }
func (FontAtlasBuilder) SetBakedMap(v Storage)                           { panic("Android SDK") }
func (FontAtlasBuilder) SetBakedDiscardedCount(v int32)                  { panic("Android SDK") }
func (FontAtlasBuilder) SetPackIdMouseCursors(v FontAtlasRectId)         { panic("Android SDK") }
func (FontAtlasBuilder) SetPackIdLinesTexData(v FontAtlasRectId)         { panic("Android SDK") }
func (*FontAtlasBuilder) PackContext() stbrpcontextopaque                { panic("Android SDK") }
func (*FontAtlasBuilder) Rects() pkg0.Vector[TextureRect]                { panic("Android SDK") }
func (*FontAtlasBuilder) RectsIndex() pkg0.Vector[FontAtlasRectEntry]    { panic("Android SDK") }
func (*FontAtlasBuilder) RectsIndexFreeListStart() int32                 { panic("Android SDK") }
func (*FontAtlasBuilder) RectsPackedCount() int32                        { panic("Android SDK") }
func (*FontAtlasBuilder) RectsPackedSurface() int32                      { panic("Android SDK") }
func (*FontAtlasBuilder) RectsDiscardedCount() int32                     { panic("Android SDK") }
func (*FontAtlasBuilder) RectsDiscardedSurface() int32                   { panic("Android SDK") }
func (*FontAtlasBuilder) FrameCount() int32                              { panic("Android SDK") }
func (*FontAtlasBuilder) MaxRectSize() Vec2i                             { panic("Android SDK") }
func (*FontAtlasBuilder) MaxRectBounds() Vec2i                           { panic("Android SDK") }
func (*FontAtlasBuilder) LockDisableResize() bool                        { panic("Android SDK") }
func (*FontAtlasBuilder) PreloadedAllGlyphsRanges() bool                 { panic("Android SDK") }
func (*FontAtlasBuilder) BakedMap() Storage                              { panic("Android SDK") }
func (*FontAtlasBuilder) BakedDiscardedCount() int32                     { panic("Android SDK") }
func (*FontAtlasBuilder) PackIdMouseCursors() FontAtlasRectId            { panic("Android SDK") }
func (*FontAtlasBuilder) PackIdLinesTexData() FontAtlasRectId            { panic("Android SDK") }
func (FontAtlasPostProcessData) SetFontAtlas(v *FontAtlas)               { panic("Android SDK") }
func (FontAtlasPostProcessData) SetFont(v *Font)                         { panic("Android SDK") }
func (FontAtlasPostProcessData) SetFontSrc(v *FontConfig)                { panic("Android SDK") }
func (FontAtlasPostProcessData) SetFontBaked(v *FontBaked)               { panic("Android SDK") }
func (FontAtlasPostProcessData) SetGlyph(v *FontGlyph)                   { panic("Android SDK") }
func (FontAtlasPostProcessData) SetPixels(v uintptr)                     { panic("Android SDK") }
func (FontAtlasPostProcessData) SetFormat(v TextureFormat)               { panic("Android SDK") }
func (FontAtlasPostProcessData) SetPitch(v int32)                        { panic("Android SDK") }
func (FontAtlasPostProcessData) SetWidth(v int32)                        { panic("Android SDK") }
func (FontAtlasPostProcessData) SetHeight(v int32)                       { panic("Android SDK") }
func (*FontAtlasPostProcessData) FontAtlas() *FontAtlas                  { panic("Android SDK") }
func (*FontAtlasPostProcessData) Font() *Font                            { panic("Android SDK") }
func (*FontAtlasPostProcessData) FontSrc() *FontConfig                   { panic("Android SDK") }
func (*FontAtlasPostProcessData) FontBaked() *FontBaked                  { panic("Android SDK") }
func (*FontAtlasPostProcessData) Glyph() *FontGlyph                      { panic("Android SDK") }
func (*FontAtlasPostProcessData) Pixels() uintptr                        { panic("Android SDK") }
func (*FontAtlasPostProcessData) Format() TextureFormat                  { panic("Android SDK") }
func (*FontAtlasPostProcessData) Pitch() int32                           { panic("Android SDK") }
func (*FontAtlasPostProcessData) Width() int32                           { panic("Android SDK") }
func (*FontAtlasPostProcessData) Height() int32                          { panic("Android SDK") }
func (*FontAtlasRect) Destroy()                                          { panic("Android SDK") }
func (FontAtlasRect) SetX(v uint16)                                      { panic("Android SDK") }
func (FontAtlasRect) SetY(v uint16)                                      { panic("Android SDK") }
func (FontAtlasRect) SetW(v uint16)                                      { panic("Android SDK") }
func (FontAtlasRect) SetH(v uint16)                                      { panic("Android SDK") }
func (FontAtlasRect) SetUv0(v Vec2)                                      { panic("Android SDK") }
func (FontAtlasRect) SetUv1(v Vec2)                                      { panic("Android SDK") }
func (*FontAtlasRect) X() uint16                                         { panic("Android SDK") }
func (*FontAtlasRect) Y() uint16                                         { panic("Android SDK") }
func (*FontAtlasRect) W() uint16                                         { panic("Android SDK") }
func (*FontAtlasRect) H() uint16                                         { panic("Android SDK") }
func (*FontAtlasRect) Uv0() Vec2                                         { panic("Android SDK") }
func (*FontAtlasRect) Uv1() Vec2                                         { panic("Android SDK") }
func (FontAtlasRectEntry) SetTargetIndex(v int32)                        { panic("Android SDK") }
func (FontAtlasRectEntry) SetGeneration(v uint32)                        { panic("Android SDK") }
func (FontAtlasRectEntry) SetIsUsed(v uint32)                            { panic("Android SDK") }
func (*FontAtlasRectEntry) TargetIndex() int32                           { panic("Android SDK") }
func (*FontAtlasRectEntry) Generation() uint32                           { panic("Android SDK") }
func (*FontAtlasRectEntry) IsUsed() uint32                               { panic("Android SDK") }
func (*FontBaked) ClearOutputData()                                      { panic("Android SDK") }
func (*FontBaked) FindGlyph(c Wchar) *FontGlyph                          { panic("Android SDK") }
func (*FontBaked) FindGlyphNoFallback(c Wchar) *FontGlyph                { panic("Android SDK") }
func (*FontBaked) CharAdvance(c Wchar) float32                           { panic("Android SDK") }
func (*FontBaked) IsGlyphLoaded(c Wchar) bool                            { panic("Android SDK") }
func (*FontBaked) Destroy()                                              { panic("Android SDK") }
func (FontBaked) SetIndexAdvanceX(v pkg0.Vector[float32])                { panic("Android SDK") }
func (FontBaked) SetFallbackAdvanceX(v float32)                          { panic("Android SDK") }
func (FontBaked) SetSize(v float32)                                      { panic("Android SDK") }
func (FontBaked) SetRasterizerDensity(v float32)                         { panic("Android SDK") }
func (FontBaked) SetIndexLookup(v pkg0.Vector[uint16])                   { panic("Android SDK") }
func (FontBaked) SetGlyphs(v pkg0.Vector[FontGlyph])                     { panic("Android SDK") }
func (FontBaked) SetFallbackGlyphIndex(v int32)                          { panic("Android SDK") }
func (FontBaked) SetAscent(v float32)                                    { panic("Android SDK") }
func (FontBaked) SetDescent(v float32)                                   { panic("Android SDK") }
func (FontBaked) SetMetricsTotalSurface(v uint32)                        { panic("Android SDK") }
func (FontBaked) SetWantDestroy(v uint32)                                { panic("Android SDK") }
func (FontBaked) SetLoadNoFallback(v uint32)                             { panic("Android SDK") }
func (FontBaked) SetLoadNoRenderOnLayout(v uint32)                       { panic("Android SDK") }
func (FontBaked) SetLastUsedFrame(v int32)                               { panic("Android SDK") }
func (FontBaked) SetBakedId(v ID)                                        { panic("Android SDK") }
func (FontBaked) SetContainerFont(v *Font)                               { panic("Android SDK") }
func (FontBaked) SetFontLoaderDatas(v uintptr)                           { panic("Android SDK") }
func (*FontBaked) IndexAdvanceX() pkg0.Vector[float32]                   { panic("Android SDK") }
func (*FontBaked) FallbackAdvanceX() float32                             { panic("Android SDK") }
func (*FontBaked) Size() float32                                         { panic("Android SDK") }
func (*FontBaked) RasterizerDensity() float32                            { panic("Android SDK") }
func (*FontBaked) IndexLookup() pkg0.Vector[uint16]                      { panic("Android SDK") }
func (*FontBaked) Glyphs() pkg0.Vector[FontGlyph]                        { panic("Android SDK") }
func (*FontBaked) FallbackGlyphIndex() int32                             { panic("Android SDK") }
func (*FontBaked) Ascent() float32                                       { panic("Android SDK") }
func (*FontBaked) Descent() float32                                      { panic("Android SDK") }
func (*FontBaked) MetricsTotalSurface() uint32                           { panic("Android SDK") }
func (*FontBaked) WantDestroy() uint32                                   { panic("Android SDK") }
func (*FontBaked) LoadNoFallback() uint32                                { panic("Android SDK") }
func (*FontBaked) LoadNoRenderOnLayout() uint32                          { panic("Android SDK") }
func (*FontBaked) LastUsedFrame() int32                                  { panic("Android SDK") }
func (*FontBaked) BakedId() ID                                           { panic("Android SDK") }
func (*FontBaked) ContainerFont() *Font                                  { panic("Android SDK") }
func (*FontBaked) FontLoaderDatas() uintptr                              { panic("Android SDK") }
func (*FontConfig) Destroy()                                             { panic("Android SDK") }
func (FontConfig) SetName(v *[40]rune)                                   { panic("Android SDK") }
func (FontConfig) SetFontData(v uintptr)                                 { panic("Android SDK") }
func (FontConfig) SetFontDataSize(v int32)                               { panic("Android SDK") }
func (FontConfig) SetFontDataOwnedByAtlas(v bool)                        { panic("Android SDK") }
func (FontConfig) SetMergeMode(v bool)                                   { panic("Android SDK") }
func (FontConfig) SetPixelSnapH(v bool)                                  { panic("Android SDK") }
func (FontConfig) SetPixelSnapV(v bool)                                  { panic("Android SDK") }
func (FontConfig) SetOversampleH(v int)                                  { panic("Android SDK") }
func (FontConfig) SetOversampleV(v int)                                  { panic("Android SDK") }
func (FontConfig) SetEllipsisChar(v Wchar)                               { panic("Android SDK") }
func (FontConfig) SetSizePixels(v float32)                               { panic("Android SDK") }
func (FontConfig) SetGlyphRanges(v *Wchar)                               { panic("Android SDK") }
func (FontConfig) SetGlyphExcludeRanges(v *Wchar)                        { panic("Android SDK") }
func (FontConfig) SetGlyphOffset(v Vec2)                                 { panic("Android SDK") }
func (FontConfig) SetGlyphMinAdvanceX(v float32)                         { panic("Android SDK") }
func (FontConfig) SetGlyphMaxAdvanceX(v float32)                         { panic("Android SDK") }
func (FontConfig) SetGlyphExtraAdvanceX(v float32)                       { panic("Android SDK") }
func (FontConfig) SetFontNo(v uint32)                                    { panic("Android SDK") }
func (FontConfig) SetFontLoaderFlags(v uint32)                           { panic("Android SDK") }
func (FontConfig) SetRasterizerMultiply(v float32)                       { panic("Android SDK") }
func (FontConfig) SetRasterizerDensity(v float32)                        { panic("Android SDK") }
func (FontConfig) SetFlags(v FontFlags)                                  { panic("Android SDK") }
func (FontConfig) SetDstFont(v *Font)                                    { panic("Android SDK") }
func (FontConfig) SetFontLoader(v *FontLoader)                           { panic("Android SDK") }
func (FontConfig) SetFontLoaderData(v uintptr)                           { panic("Android SDK") }
func (*FontConfig) Name() [40]rune                                       { panic("Android SDK") }
func (*FontConfig) FontData() uintptr                                    { panic("Android SDK") }
func (*FontConfig) FontDataSize() int32                                  { panic("Android SDK") }
func (*FontConfig) FontDataOwnedByAtlas() bool                           { panic("Android SDK") }
func (*FontConfig) MergeMode() bool                                      { panic("Android SDK") }
func (*FontConfig) PixelSnapH() bool                                     { panic("Android SDK") }
func (*FontConfig) PixelSnapV() bool                                     { panic("Android SDK") }
func (*FontConfig) OversampleH() int                                     { panic("Android SDK") }
func (*FontConfig) OversampleV() int                                     { panic("Android SDK") }
func (*FontConfig) EllipsisChar() Wchar                                  { panic("Android SDK") }
func (*FontConfig) SizePixels() float32                                  { panic("Android SDK") }
func (*FontConfig) GlyphRanges() *Wchar                                  { panic("Android SDK") }
func (*FontConfig) GlyphExcludeRanges() *Wchar                           { panic("Android SDK") }
func (*FontConfig) GlyphOffset() Vec2                                    { panic("Android SDK") }
func (*FontConfig) GlyphMinAdvanceX() float32                            { panic("Android SDK") }
func (*FontConfig) GlyphMaxAdvanceX() float32                            { panic("Android SDK") }
func (*FontConfig) GlyphExtraAdvanceX() float32                          { panic("Android SDK") }
func (*FontConfig) FontNo() uint32                                       { panic("Android SDK") }
func (*FontConfig) FontLoaderFlags() uint32                              { panic("Android SDK") }
func (*FontConfig) RasterizerMultiply() float32                          { panic("Android SDK") }
func (*FontConfig) RasterizerDensity() float32                           { panic("Android SDK") }
func (*FontConfig) Flags() FontFlags                                     { panic("Android SDK") }
func (*FontConfig) DstFont() *Font                                       { panic("Android SDK") }
func (*FontConfig) FontLoader() *FontLoader                              { panic("Android SDK") }
func (*FontConfig) FontLoaderData() uintptr                              { panic("Android SDK") }
func (*FontGlyph) Destroy()                                              { panic("Android SDK") }
func (FontGlyph) SetColored(v uint32)                                    { panic("Android SDK") }
func (FontGlyph) SetVisible(v uint32)                                    { panic("Android SDK") }
func (FontGlyph) SetSourceIdx(v uint32)                                  { panic("Android SDK") }
func (FontGlyph) SetCodepoint(v uint32)                                  { panic("Android SDK") }
func (FontGlyph) SetAdvanceX(v float32)                                  { panic("Android SDK") }
func (FontGlyph) SetX0(v float32)                                        { panic("Android SDK") }
func (FontGlyph) SetY0(v float32)                                        { panic("Android SDK") }
func (FontGlyph) SetX1(v float32)                                        { panic("Android SDK") }
func (FontGlyph) SetY1(v float32)                                        { panic("Android SDK") }
func (FontGlyph) SetU0(v float32)                                        { panic("Android SDK") }
func (FontGlyph) SetV0(v float32)                                        { panic("Android SDK") }
func (FontGlyph) SetU1(v float32)                                        { panic("Android SDK") }
func (FontGlyph) SetV1(v float32)                                        { panic("Android SDK") }
func (FontGlyph) SetPackId(v int32)                                      { panic("Android SDK") }
func (*FontGlyph) Colored() uint32                                       { panic("Android SDK") }
func (*FontGlyph) Visible() uint32                                       { panic("Android SDK") }
func (*FontGlyph) SourceIdx() uint32                                     { panic("Android SDK") }
func (*FontGlyph) Codepoint() uint32                                     { panic("Android SDK") }
func (*FontGlyph) AdvanceX() float32                                     { panic("Android SDK") }
func (*FontGlyph) X0() float32                                           { panic("Android SDK") }
func (*FontGlyph) Y0() float32                                           { panic("Android SDK") }
func (*FontGlyph) X1() float32                                           { panic("Android SDK") }
func (*FontGlyph) Y1() float32                                           { panic("Android SDK") }
func (*FontGlyph) U0() float32                                           { panic("Android SDK") }
func (*FontGlyph) V0() float32                                           { panic("Android SDK") }
func (*FontGlyph) U1() float32                                           { panic("Android SDK") }
func (*FontGlyph) V1() float32                                           { panic("Android SDK") }
func (*FontGlyph) PackId() int32                                         { panic("Android SDK") }
func (*FontGlyphRangesBuilder) AddChar(c Wchar)                          { panic("Android SDK") }
func (*FontGlyphRangesBuilder) AddRanges(ranges *Wchar)                  { panic("Android SDK") }
func (*FontGlyphRangesBuilder) AddTextV(text string)                     { panic("Android SDK") }
func (*FontGlyphRangesBuilder) Clear()                                   { panic("Android SDK") }
func (*FontGlyphRangesBuilder) Bit(n uint64) bool                        { panic("Android SDK") }
func (*FontGlyphRangesBuilder) SetBit(n uint64)                          { panic("Android SDK") }
func (*FontGlyphRangesBuilder) Destroy()                                 { panic("Android SDK") }
func (*FontGlyphRangesBuilder) AddText(text string)                      { panic("Android SDK") }
func (FontGlyphRangesBuilder) SetUsedChars(v pkg0.Vector[uint32])        { panic("Android SDK") }
func (*FontGlyphRangesBuilder) UsedChars() pkg0.Vector[uint32]           { panic("Android SDK") }
func (*FontLoader) InternalDestroy()                                     { panic("Android SDK") }
func (FontLoader) SetName(v string)                                      { panic("Android SDK") }
func (FontLoader) SetFontBakedSrcLoaderDataSize(v uint64)                { panic("Android SDK") }
func (*FontLoader) Name() string                                         { panic("Android SDK") }
func (*FontLoader) FontBakedSrcLoaderDataSize() uint64                   { panic("Android SDK") }
func FontSize() float32                                                  { panic("Android SDK") }
func (FontStackData) SetFont(v *Font)                                    { panic("Android SDK") }
func (FontStackData) SetFontSizeBeforeScaling(v float32)                 { panic("Android SDK") }
func (FontStackData) SetFontSizeAfterScaling(v float32)                  { panic("Android SDK") }
func (*FontStackData) Font() *Font                                       { panic("Android SDK") }
func (*FontStackData) FontSizeBeforeScaling() float32                    { panic("Android SDK") }
func (*FontStackData) FontSizeAfterScaling() float32                     { panic("Android SDK") }
func FontTexUvWhitePixel() Vec2                                          { panic("Android SDK") }
func ForegroundDrawListViewportPtr() *DrawList                           { panic("Android SDK") }
func ForegroundDrawListViewportPtrV(viewport *Viewport) *DrawList        { panic("Android SDK") }
func FrameCount() int32                                                  { panic("Android SDK") }
func FrameHeight() float32                                               { panic("Android SDK") }
func FrameHeightWithSpacing() float32                                    { panic("Android SDK") }
func GetFontBaked() *FontBaked                                           { panic("Android SDK") }
func (GroupData) SetWindowID(v ID)                                       { panic("Android SDK") }
func (GroupData) SetBackupCursorPos(v Vec2)                              { panic("Android SDK") }
func (GroupData) SetBackupCursorMaxPos(v Vec2)                           { panic("Android SDK") }
func (GroupData) SetBackupCursorPosPrevLine(v Vec2)                      { panic("Android SDK") }
func (GroupData) SetBackupIndent(v Vec1)                                 { panic("Android SDK") }
func (GroupData) SetBackupGroupOffset(v Vec1)                            { panic("Android SDK") }
func (GroupData) SetBackupCurrLineSize(v Vec2)                           { panic("Android SDK") }
func (GroupData) SetBackupCurrLineTextBaseOffset(v float32)              { panic("Android SDK") }
func (GroupData) SetBackupActiveIdIsAlive(v ID)                          { panic("Android SDK") }
func (GroupData) SetBackupDeactivatedIdIsAlive(v bool)                   { panic("Android SDK") }
func (GroupData) SetBackupHoveredIdIsAlive(v bool)                       { panic("Android SDK") }
func (GroupData) SetBackupIsSameLine(v bool)                             { panic("Android SDK") }
func (GroupData) SetEmitItem(v bool)                                     { panic("Android SDK") }
func (*GroupData) WindowID() ID                                          { panic("Android SDK") }
func (*GroupData) BackupCursorPos() Vec2                                 { panic("Android SDK") }
func (*GroupData) BackupCursorMaxPos() Vec2                              { panic("Android SDK") }
func (*GroupData) BackupCursorPosPrevLine() Vec2                         { panic("Android SDK") }
func (*GroupData) BackupIndent() Vec1                                    { panic("Android SDK") }
func (*GroupData) BackupGroupOffset() Vec1                               { panic("Android SDK") }
func (*GroupData) BackupCurrLineSize() Vec2                              { panic("Android SDK") }
func (*GroupData) BackupCurrLineTextBaseOffset() float32                 { panic("Android SDK") }
func (*GroupData) BackupActiveIdIsAlive() ID                             { panic("Android SDK") }
func (*GroupData) BackupDeactivatedIdIsAlive() bool                      { panic("Android SDK") }
func (*GroupData) BackupHoveredIdIsAlive() bool                          { panic("Android SDK") }
func (*GroupData) BackupIsSameLine() bool                                { panic("Android SDK") }
func (*GroupData) EmitItem() bool                                        { panic("Android SDK") }
func IDInt(int_id int32) ID                                              { panic("Android SDK") }
func IDPtr(ptr_id uintptr) ID                                            { panic("Android SDK") }
func (*IDStackTool) InternalDestroy()                                    { panic("Android SDK") }
func (IDStackTool) SetLastActiveFrame(v int32)                           { panic("Android SDK") }
func (IDStackTool) SetStackLevel(v int32)                                { panic("Android SDK") }
func (IDStackTool) SetQueryMainId(v ID)                                  { panic("Android SDK") }
func (IDStackTool) SetResults(v pkg0.Vector[StackLevelInfo])             { panic("Android SDK") }
func (IDStackTool) SetQueryHookActive(v bool)                            { panic("Android SDK") }
func (IDStackTool) SetOptHexEncodeNonAsciiChars(v bool)                  { panic("Android SDK") }
func (IDStackTool) SetOptCopyToClipboardOnCtrlC(v bool)                  { panic("Android SDK") }
func (IDStackTool) SetCopyToClipboardLastTime(v float32)                 { panic("Android SDK") }
func (IDStackTool) SetResultPathsBuf(v TextBuffer)                       { panic("Android SDK") }
func (IDStackTool) SetResultTempBuf(v TextBuffer)                        { panic("Android SDK") }
func (*IDStackTool) LastActiveFrame() int32                              { panic("Android SDK") }
func (*IDStackTool) StackLevel() int32                                   { panic("Android SDK") }
func (*IDStackTool) QueryMainId() ID                                     { panic("Android SDK") }
func (*IDStackTool) Results() pkg0.Vector[StackLevelInfo]                { panic("Android SDK") }
func (*IDStackTool) QueryHookActive() bool                               { panic("Android SDK") }
func (*IDStackTool) OptHexEncodeNonAsciiChars() bool                     { panic("Android SDK") }
func (*IDStackTool) OptCopyToClipboardOnCtrlC() bool                     { panic("Android SDK") }
func (*IDStackTool) CopyToClipboardLastTime() float32                    { panic("Android SDK") }
func (*IDStackTool) ResultPathsBuf() TextBuffer                          { panic("Android SDK") }
func (*IDStackTool) ResultTempBuf() TextBuffer                           { panic("Android SDK") }
func IDStr(str_id string) ID                                             { panic("Android SDK") }
func IDStrStr(str_id_begin string, str_id_end string) ID                 { panic("Android SDK") }
func (*IO) AddFocusEvent(focused bool)                                   { panic("Android SDK") }
func (*IO) AddInputCharacter(c uint32)                                   { panic("Android SDK") }
func (*IO) AddInputCharacterUTF16(c uint16)                              { panic("Android SDK") }
func (*IO) AddInputCharactersUTF8(str string)                            { panic("Android SDK") }
func (*IO) AddKeyAnalogEvent(key Key, down bool, v float32)              { panic("Android SDK") }
func (*IO) AddKeyEvent(key Key, down bool)                               { panic("Android SDK") }
func (*IO) AddMouseButtonEvent(button int32, down bool)                  { panic("Android SDK") }
func (*IO) AddMousePosEvent(x float32, y float32)                        { panic("Android SDK") }
func (*IO) AddMouseSourceEvent(source MouseSource)                       { panic("Android SDK") }
func (*IO) AddMouseViewportEvent(id ID)                                  { panic("Android SDK") }
func (*IO) AddMouseWheelEvent(wheel_x float32, wheel_y float32)          { panic("Android SDK") }
func (*IO) ClearEventsQueue()                                            { panic("Android SDK") }
func (*IO) ClearInputKeys()                                              { panic("Android SDK") }
func (*IO) ClearInputMouse()                                             { panic("Android SDK") }
func (*IO) SetAppAcceptingEvents(accepting_events bool)                  { panic("Android SDK") }
func (*IO) SetKeyEventNativeDataV(key Key, native_keycode int32, native_scancode int32, native_legacy_index int32) {
	panic("Android SDK")
}
func (*IO) Destroy() { panic("Android SDK") }
func (*IO) SetKeyEventNativeData(key Key, native_keycode int32, native_scancode int32) {
	panic("Android SDK")
}
func (IO) SetConfigFlags(v ConfigFlags)                                   { panic("Android SDK") }
func (IO) SetBackendFlags(v BackendFlags)                                 { panic("Android SDK") }
func (IO) SetDisplaySize(v Vec2)                                          { panic("Android SDK") }
func (IO) SetDisplayFramebufferScale(v Vec2)                              { panic("Android SDK") }
func (IO) SetDeltaTime(v float32)                                         { panic("Android SDK") }
func (IO) SetIniSavingRate(v float32)                                     { panic("Android SDK") }
func (IO) SetIniFilename(v string)                                        { panic("Android SDK") }
func (IO) SetLogFilename(v string)                                        { panic("Android SDK") }
func (IO) SetUserData(v uintptr)                                          { panic("Android SDK") }
func (IO) SetFonts(v *FontAtlas)                                          { panic("Android SDK") }
func (IO) SetFontDefault(v *Font)                                         { panic("Android SDK") }
func (IO) SetFontAllowUserScaling(v bool)                                 { panic("Android SDK") }
func (IO) SetConfigNavSwapGamepadButtons(v bool)                          { panic("Android SDK") }
func (IO) SetConfigNavMoveSetMousePos(v bool)                             { panic("Android SDK") }
func (IO) SetConfigNavCaptureKeyboard(v bool)                             { panic("Android SDK") }
func (IO) SetConfigNavEscapeClearFocusItem(v bool)                        { panic("Android SDK") }
func (IO) SetConfigNavEscapeClearFocusWindow(v bool)                      { panic("Android SDK") }
func (IO) SetConfigNavCursorVisibleAuto(v bool)                           { panic("Android SDK") }
func (IO) SetConfigNavCursorVisibleAlways(v bool)                         { panic("Android SDK") }
func (IO) SetConfigDockingNoSplit(v bool)                                 { panic("Android SDK") }
func (IO) SetConfigDockingWithShift(v bool)                               { panic("Android SDK") }
func (IO) SetConfigDockingAlwaysTabBar(v bool)                            { panic("Android SDK") }
func (IO) SetConfigDockingTransparentPayload(v bool)                      { panic("Android SDK") }
func (IO) SetConfigViewportsNoAutoMerge(v bool)                           { panic("Android SDK") }
func (IO) SetConfigViewportsNoTaskBarIcon(v bool)                         { panic("Android SDK") }
func (IO) SetConfigViewportsNoDecoration(v bool)                          { panic("Android SDK") }
func (IO) SetConfigViewportsNoDefaultParent(v bool)                       { panic("Android SDK") }
func (IO) SetConfigViewportsPlatformFocusSetsImGuiFocus(v bool)           { panic("Android SDK") }
func (IO) SetConfigDpiScaleFonts(v bool)                                  { panic("Android SDK") }
func (IO) SetConfigDpiScaleViewports(v bool)                              { panic("Android SDK") }
func (IO) SetMouseDrawCursor(v bool)                                      { panic("Android SDK") }
func (IO) SetConfigMacOSXBehaviors(v bool)                                { panic("Android SDK") }
func (IO) SetConfigInputTrickleEventQueue(v bool)                         { panic("Android SDK") }
func (IO) SetConfigInputTextCursorBlink(v bool)                           { panic("Android SDK") }
func (IO) SetConfigInputTextEnterKeepActive(v bool)                       { panic("Android SDK") }
func (IO) SetConfigDragClickToInputText(v bool)                           { panic("Android SDK") }
func (IO) SetConfigWindowsResizeFromEdges(v bool)                         { panic("Android SDK") }
func (IO) SetConfigWindowsMoveFromTitleBarOnly(v bool)                    { panic("Android SDK") }
func (IO) SetConfigWindowsCopyContentsWithCtrlC(v bool)                   { panic("Android SDK") }
func (IO) SetConfigScrollbarScrollByPage(v bool)                          { panic("Android SDK") }
func (IO) SetConfigMemoryCompactTimer(v float32)                          { panic("Android SDK") }
func (IO) SetMouseDoubleClickTime(v float32)                              { panic("Android SDK") }
func (IO) SetMouseDoubleClickMaxDist(v float32)                           { panic("Android SDK") }
func (IO) SetMouseDragThreshold(v float32)                                { panic("Android SDK") }
func (IO) SetKeyRepeatDelay(v float32)                                    { panic("Android SDK") }
func (IO) SetKeyRepeatRate(v float32)                                     { panic("Android SDK") }
func (IO) SetConfigErrorRecovery(v bool)                                  { panic("Android SDK") }
func (IO) SetConfigErrorRecoveryEnableAssert(v bool)                      { panic("Android SDK") }
func (IO) SetConfigErrorRecoveryEnableDebugLog(v bool)                    { panic("Android SDK") }
func (IO) SetConfigErrorRecoveryEnableTooltip(v bool)                     { panic("Android SDK") }
func (IO) SetConfigDebugIsDebuggerPresent(v bool)                         { panic("Android SDK") }
func (IO) SetConfigDebugHighlightIdConflicts(v bool)                      { panic("Android SDK") }
func (IO) SetConfigDebugHighlightIdConflictsShowItemPicker(v bool)        { panic("Android SDK") }
func (IO) SetConfigDebugBeginReturnValueOnce(v bool)                      { panic("Android SDK") }
func (IO) SetConfigDebugBeginReturnValueLoop(v bool)                      { panic("Android SDK") }
func (IO) SetConfigDebugIgnoreFocusLoss(v bool)                           { panic("Android SDK") }
func (IO) SetConfigDebugIniSettings(v bool)                               { panic("Android SDK") }
func (IO) SetBackendPlatformName(v string)                                { panic("Android SDK") }
func (IO) SetBackendRendererName(v string)                                { panic("Android SDK") }
func (IO) SetBackendPlatformUserData(v uintptr)                           { panic("Android SDK") }
func (IO) SetBackendRendererUserData(v uintptr)                           { panic("Android SDK") }
func (IO) SetBackendLanguageUserData(v uintptr)                           { panic("Android SDK") }
func (IO) SetWantCaptureMouse(v bool)                                     { panic("Android SDK") }
func (IO) SetWantCaptureKeyboard(v bool)                                  { panic("Android SDK") }
func (IO) SetWantTextInput(v bool)                                        { panic("Android SDK") }
func (IO) SetWantSetMousePos(v bool)                                      { panic("Android SDK") }
func (IO) SetWantSaveIniSettings(v bool)                                  { panic("Android SDK") }
func (IO) SetNavActive(v bool)                                            { panic("Android SDK") }
func (IO) SetNavVisible(v bool)                                           { panic("Android SDK") }
func (IO) SetFramerate(v float32)                                         { panic("Android SDK") }
func (IO) SetMetricsRenderVertices(v int32)                               { panic("Android SDK") }
func (IO) SetMetricsRenderIndices(v int32)                                { panic("Android SDK") }
func (IO) SetMetricsRenderWindows(v int32)                                { panic("Android SDK") }
func (IO) SetMetricsActiveWindows(v int32)                                { panic("Android SDK") }
func (IO) SetMouseDelta(v Vec2)                                           { panic("Android SDK") }
func (IO) SetCtx(v *Context)                                              { panic("Android SDK") }
func (IO) SetMousePos(v Vec2)                                             { panic("Android SDK") }
func (IO) SetMouseDown(v *[5]bool)                                        { panic("Android SDK") }
func (IO) SetMouseWheel(v float32)                                        { panic("Android SDK") }
func (IO) SetMouseWheelH(v float32)                                       { panic("Android SDK") }
func (IO) SetMouseSource(v MouseSource)                                   { panic("Android SDK") }
func (IO) SetMouseHoveredViewport(v ID)                                   { panic("Android SDK") }
func (IO) SetKeyCtrl(v bool)                                              { panic("Android SDK") }
func (IO) SetKeyShift(v bool)                                             { panic("Android SDK") }
func (IO) SetKeyAlt(v bool)                                               { panic("Android SDK") }
func (IO) SetKeySuper(v bool)                                             { panic("Android SDK") }
func (IO) SetKeyMods(v KeyChord)                                          { panic("Android SDK") }
func (IO) SetKeysData(v *[155]KeyData)                                    { panic("Android SDK") }
func (IO) SetWantCaptureMouseUnlessPopupClose(v bool)                     { panic("Android SDK") }
func (IO) SetMousePosPrev(v Vec2)                                         { panic("Android SDK") }
func (IO) SetMouseClickedPos(v *[5]Vec2)                                  { panic("Android SDK") }
func (IO) SetMouseClickedTime(v *[5]float64)                              { panic("Android SDK") }
func (IO) SetMouseClicked(v *[5]bool)                                     { panic("Android SDK") }
func (IO) SetMouseDoubleClicked(v *[5]bool)                               { panic("Android SDK") }
func (IO) SetMouseClickedCount(v *[5]uint16)                              { panic("Android SDK") }
func (IO) SetMouseClickedLastCount(v *[5]uint16)                          { panic("Android SDK") }
func (IO) SetMouseReleased(v *[5]bool)                                    { panic("Android SDK") }
func (IO) SetMouseReleasedTime(v *[5]float64)                             { panic("Android SDK") }
func (IO) SetMouseDownOwned(v *[5]bool)                                   { panic("Android SDK") }
func (IO) SetMouseDownOwnedUnlessPopupClose(v *[5]bool)                   { panic("Android SDK") }
func (IO) SetMouseWheelRequestAxisSwap(v bool)                            { panic("Android SDK") }
func (IO) SetMouseCtrlLeftAsRightClick(v bool)                            { panic("Android SDK") }
func (IO) SetMouseDownDuration(v *[5]float32)                             { panic("Android SDK") }
func (IO) SetMouseDownDurationPrev(v *[5]float32)                         { panic("Android SDK") }
func (IO) SetMouseDragMaxDistanceAbs(v *[5]Vec2)                          { panic("Android SDK") }
func (IO) SetMouseDragMaxDistanceSqr(v *[5]float32)                       { panic("Android SDK") }
func (IO) SetPenPressure(v float32)                                       { panic("Android SDK") }
func (IO) SetAppFocusLost(v bool)                                         { panic("Android SDK") }
func (IO) SetInputQueueSurrogate(v uint16)                                { panic("Android SDK") }
func (IO) SetInputQueueCharacters(v pkg0.Vector[Wchar])                   { panic("Android SDK") }
func (*IO) ConfigFlags() ConfigFlags                                      { panic("Android SDK") }
func (*IO) BackendFlags() BackendFlags                                    { panic("Android SDK") }
func (*IO) DisplaySize() Vec2                                             { panic("Android SDK") }
func (*IO) DisplayFramebufferScale() Vec2                                 { panic("Android SDK") }
func (*IO) DeltaTime() float32                                            { panic("Android SDK") }
func (*IO) IniSavingRate() float32                                        { panic("Android SDK") }
func (*IO) IniFilename() string                                           { panic("Android SDK") }
func (*IO) LogFilename() string                                           { panic("Android SDK") }
func (*IO) UserData() uintptr                                             { panic("Android SDK") }
func (*IO) Fonts() *FontAtlas                                             { panic("Android SDK") }
func (*IO) FontDefault() *Font                                            { panic("Android SDK") }
func (*IO) FontAllowUserScaling() bool                                    { panic("Android SDK") }
func (*IO) ConfigNavSwapGamepadButtons() bool                             { panic("Android SDK") }
func (*IO) ConfigNavMoveSetMousePos() bool                                { panic("Android SDK") }
func (*IO) ConfigNavCaptureKeyboard() bool                                { panic("Android SDK") }
func (*IO) ConfigNavEscapeClearFocusItem() bool                           { panic("Android SDK") }
func (*IO) ConfigNavEscapeClearFocusWindow() bool                         { panic("Android SDK") }
func (*IO) ConfigNavCursorVisibleAuto() bool                              { panic("Android SDK") }
func (*IO) ConfigNavCursorVisibleAlways() bool                            { panic("Android SDK") }
func (*IO) ConfigDockingNoSplit() bool                                    { panic("Android SDK") }
func (*IO) ConfigDockingWithShift() bool                                  { panic("Android SDK") }
func (*IO) ConfigDockingAlwaysTabBar() bool                               { panic("Android SDK") }
func (*IO) ConfigDockingTransparentPayload() bool                         { panic("Android SDK") }
func (*IO) ConfigViewportsNoAutoMerge() bool                              { panic("Android SDK") }
func (*IO) ConfigViewportsNoTaskBarIcon() bool                            { panic("Android SDK") }
func (*IO) ConfigViewportsNoDecoration() bool                             { panic("Android SDK") }
func (*IO) ConfigViewportsNoDefaultParent() bool                          { panic("Android SDK") }
func (*IO) ConfigViewportsPlatformFocusSetsImGuiFocus() bool              { panic("Android SDK") }
func (*IO) ConfigDpiScaleFonts() bool                                     { panic("Android SDK") }
func (*IO) ConfigDpiScaleViewports() bool                                 { panic("Android SDK") }
func (*IO) MouseDrawCursor() bool                                         { panic("Android SDK") }
func (*IO) ConfigMacOSXBehaviors() bool                                   { panic("Android SDK") }
func (*IO) ConfigInputTrickleEventQueue() bool                            { panic("Android SDK") }
func (*IO) ConfigInputTextCursorBlink() bool                              { panic("Android SDK") }
func (*IO) ConfigInputTextEnterKeepActive() bool                          { panic("Android SDK") }
func (*IO) ConfigDragClickToInputText() bool                              { panic("Android SDK") }
func (*IO) ConfigWindowsResizeFromEdges() bool                            { panic("Android SDK") }
func (*IO) ConfigWindowsMoveFromTitleBarOnly() bool                       { panic("Android SDK") }
func (*IO) ConfigWindowsCopyContentsWithCtrlC() bool                      { panic("Android SDK") }
func (*IO) ConfigScrollbarScrollByPage() bool                             { panic("Android SDK") }
func (*IO) ConfigMemoryCompactTimer() float32                             { panic("Android SDK") }
func (*IO) MouseDoubleClickTime() float32                                 { panic("Android SDK") }
func (*IO) MouseDoubleClickMaxDist() float32                              { panic("Android SDK") }
func (*IO) MouseDragThreshold() float32                                   { panic("Android SDK") }
func (*IO) KeyRepeatDelay() float32                                       { panic("Android SDK") }
func (*IO) KeyRepeatRate() float32                                        { panic("Android SDK") }
func (*IO) ConfigErrorRecovery() bool                                     { panic("Android SDK") }
func (*IO) ConfigErrorRecoveryEnableAssert() bool                         { panic("Android SDK") }
func (*IO) ConfigErrorRecoveryEnableDebugLog() bool                       { panic("Android SDK") }
func (*IO) ConfigErrorRecoveryEnableTooltip() bool                        { panic("Android SDK") }
func (*IO) ConfigDebugIsDebuggerPresent() bool                            { panic("Android SDK") }
func (*IO) ConfigDebugHighlightIdConflicts() bool                         { panic("Android SDK") }
func (*IO) ConfigDebugHighlightIdConflictsShowItemPicker() bool           { panic("Android SDK") }
func (*IO) ConfigDebugBeginReturnValueOnce() bool                         { panic("Android SDK") }
func (*IO) ConfigDebugBeginReturnValueLoop() bool                         { panic("Android SDK") }
func (*IO) ConfigDebugIgnoreFocusLoss() bool                              { panic("Android SDK") }
func (*IO) ConfigDebugIniSettings() bool                                  { panic("Android SDK") }
func (*IO) BackendPlatformName() string                                   { panic("Android SDK") }
func (*IO) BackendRendererName() string                                   { panic("Android SDK") }
func (*IO) BackendPlatformUserData() uintptr                              { panic("Android SDK") }
func (*IO) BackendRendererUserData() uintptr                              { panic("Android SDK") }
func (*IO) BackendLanguageUserData() uintptr                              { panic("Android SDK") }
func (*IO) WantCaptureMouse() bool                                        { panic("Android SDK") }
func (*IO) WantCaptureKeyboard() bool                                     { panic("Android SDK") }
func (*IO) WantTextInput() bool                                           { panic("Android SDK") }
func (*IO) WantSetMousePos() bool                                         { panic("Android SDK") }
func (*IO) WantSaveIniSettings() bool                                     { panic("Android SDK") }
func (*IO) NavActive() bool                                               { panic("Android SDK") }
func (*IO) NavVisible() bool                                              { panic("Android SDK") }
func (*IO) Framerate() float32                                            { panic("Android SDK") }
func (*IO) MetricsRenderVertices() int32                                  { panic("Android SDK") }
func (*IO) MetricsRenderIndices() int32                                   { panic("Android SDK") }
func (*IO) MetricsRenderWindows() int32                                   { panic("Android SDK") }
func (*IO) MetricsActiveWindows() int32                                   { panic("Android SDK") }
func (*IO) MouseDelta() Vec2                                              { panic("Android SDK") }
func (*IO) Ctx() *Context                                                 { panic("Android SDK") }
func (*IO) MousePos() Vec2                                                { panic("Android SDK") }
func (*IO) MouseDown() [5]bool                                            { panic("Android SDK") }
func (*IO) MouseWheel() float32                                           { panic("Android SDK") }
func (*IO) MouseWheelH() float32                                          { panic("Android SDK") }
func (*IO) MouseSource() MouseSource                                      { panic("Android SDK") }
func (*IO) MouseHoveredViewport() ID                                      { panic("Android SDK") }
func (*IO) KeyCtrl() bool                                                 { panic("Android SDK") }
func (*IO) KeyShift() bool                                                { panic("Android SDK") }
func (*IO) KeyAlt() bool                                                  { panic("Android SDK") }
func (*IO) KeySuper() bool                                                { panic("Android SDK") }
func (*IO) KeyMods() KeyChord                                             { panic("Android SDK") }
func (*IO) KeysData() [155]KeyData                                        { panic("Android SDK") }
func (*IO) WantCaptureMouseUnlessPopupClose() bool                        { panic("Android SDK") }
func (*IO) MousePosPrev() Vec2                                            { panic("Android SDK") }
func (*IO) MouseClickedPos() [5]Vec2                                      { panic("Android SDK") }
func (*IO) MouseClickedTime() [5]float64                                  { panic("Android SDK") }
func (*IO) MouseClicked() [5]bool                                         { panic("Android SDK") }
func (*IO) MouseDoubleClicked() [5]bool                                   { panic("Android SDK") }
func (*IO) MouseClickedCount() [5]uint16                                  { panic("Android SDK") }
func (*IO) MouseClickedLastCount() [5]uint16                              { panic("Android SDK") }
func (*IO) MouseReleased() [5]bool                                        { panic("Android SDK") }
func (*IO) MouseReleasedTime() [5]float64                                 { panic("Android SDK") }
func (*IO) MouseDownOwned() [5]bool                                       { panic("Android SDK") }
func (*IO) MouseDownOwnedUnlessPopupClose() [5]bool                       { panic("Android SDK") }
func (*IO) MouseWheelRequestAxisSwap() bool                               { panic("Android SDK") }
func (*IO) MouseCtrlLeftAsRightClick() bool                               { panic("Android SDK") }
func (*IO) MouseDownDuration() [5]float32                                 { panic("Android SDK") }
func (*IO) MouseDownDurationPrev() [5]float32                             { panic("Android SDK") }
func (*IO) MouseDragMaxDistanceAbs() [5]Vec2                              { panic("Android SDK") }
func (*IO) MouseDragMaxDistanceSqr() [5]float32                           { panic("Android SDK") }
func (*IO) PenPressure() float32                                          { panic("Android SDK") }
func (*IO) AppFocusLost() bool                                            { panic("Android SDK") }
func (*IO) AppAcceptingEvents() bool                                      { panic("Android SDK") }
func (*IO) InputQueueSurrogate() uint16                                   { panic("Android SDK") }
func (*IO) InputQueueCharacters() pkg0.Vector[Wchar]                      { panic("Android SDK") }
func Image(tex_ref TextureRef, image_size Vec2)                           { panic("Android SDK") }
func ImageButton(str_id string, tex_ref TextureRef, image_size Vec2) bool { panic("Android SDK") }
func ImageButtonV(str_id string, tex_ref TextureRef, image_size Vec2, uv0 Vec2, uv1 Vec2, bg_col Vec4, tint_col Vec4) bool {
	panic("Android SDK")
}
func ImageV(tex_ref TextureRef, image_size Vec2, uv0 Vec2, uv1 Vec2) { panic("Android SDK") }
func ImageWithBg(tex_ref TextureRef, image_size Vec2)                { panic("Android SDK") }
func ImageWithBgV(tex_ref TextureRef, image_size Vec2, uv0 Vec2, uv1 Vec2, bg_col Vec4, tint_col Vec4) {
	panic("Android SDK")
}
func Indent()                                   { panic("Android SDK") }
func IndentV(indent_w float32)                  { panic("Android SDK") }
func InputDouble(label string, v *float64) bool { panic("Android SDK") }
func InputDoubleV(label string, v *float64, step float64, step_fast float64, format string, flags InputTextFlags) bool {
	panic("Android SDK")
}
func (*InputEvent) InternalDestroy()                       { panic("Android SDK") }
func (InputEvent) SetType(v InputEventType)                { panic("Android SDK") }
func (InputEvent) SetSource(v InputSource)                 { panic("Android SDK") }
func (InputEvent) SetEventId(v uint32)                     { panic("Android SDK") }
func (InputEvent) SetAddedByTestEngine(v bool)             { panic("Android SDK") }
func (*InputEvent) Type() InputEventType                   { panic("Android SDK") }
func (*InputEvent) Source() InputSource                    { panic("Android SDK") }
func (*InputEvent) EventId() uint32                        { panic("Android SDK") }
func (*InputEvent) AddedByTestEngine() bool                { panic("Android SDK") }
func (InputEventAppFocused) SetFocused(v bool)             { panic("Android SDK") }
func (*InputEventAppFocused) Focused() bool                { panic("Android SDK") }
func (InputEventKey) SetKey(v Key)                         { panic("Android SDK") }
func (InputEventKey) SetDown(v bool)                       { panic("Android SDK") }
func (InputEventKey) SetAnalogValue(v float32)             { panic("Android SDK") }
func (*InputEventKey) Key() Key                            { panic("Android SDK") }
func (*InputEventKey) Down() bool                          { panic("Android SDK") }
func (*InputEventKey) AnalogValue() float32                { panic("Android SDK") }
func (InputEventMouseButton) SetButton(v int32)            { panic("Android SDK") }
func (InputEventMouseButton) SetDown(v bool)               { panic("Android SDK") }
func (InputEventMouseButton) SetMouseSource(v MouseSource) { panic("Android SDK") }
func (*InputEventMouseButton) Button() int32               { panic("Android SDK") }
func (*InputEventMouseButton) Down() bool                  { panic("Android SDK") }
func (*InputEventMouseButton) MouseSource() MouseSource    { panic("Android SDK") }
func (InputEventMousePos) SetPosX(v float32)               { panic("Android SDK") }
func (InputEventMousePos) SetPosY(v float32)               { panic("Android SDK") }
func (InputEventMousePos) SetMouseSource(v MouseSource)    { panic("Android SDK") }
func (*InputEventMousePos) PosX() float32                  { panic("Android SDK") }
func (*InputEventMousePos) PosY() float32                  { panic("Android SDK") }
func (*InputEventMousePos) MouseSource() MouseSource       { panic("Android SDK") }
func (InputEventMouseViewport) SetHoveredViewportID(v ID)  { panic("Android SDK") }
func (*InputEventMouseViewport) HoveredViewportID() ID     { panic("Android SDK") }
func (InputEventMouseWheel) SetWheelX(v float32)           { panic("Android SDK") }
func (InputEventMouseWheel) SetWheelY(v float32)           { panic("Android SDK") }
func (InputEventMouseWheel) SetMouseSource(v MouseSource)  { panic("Android SDK") }
func (*InputEventMouseWheel) WheelX() float32              { panic("Android SDK") }
func (*InputEventMouseWheel) WheelY() float32              { panic("Android SDK") }
func (*InputEventMouseWheel) MouseSource() MouseSource     { panic("Android SDK") }
func (InputEventText) SetChar(v uint32)                    { panic("Android SDK") }
func (*InputEventText) Char() uint32                       { panic("Android SDK") }
func InputFloat(label string, v *float32) bool             { panic("Android SDK") }
func InputFloat2(label string, v *[2]float32) bool         { panic("Android SDK") }
func InputFloat2V(label string, v *[2]float32, format string, flags InputTextFlags) bool {
	panic("Android SDK")
}
func InputFloat3(label string, v *[3]float32) bool { panic("Android SDK") }
func InputFloat3V(label string, v *[3]float32, format string, flags InputTextFlags) bool {
	panic("Android SDK")
}
func InputFloat4(label string, v *[4]float32) bool { panic("Android SDK") }
func InputFloat4V(label string, v *[4]float32, format string, flags InputTextFlags) bool {
	panic("Android SDK")
}
func InputFloatV(label string, v *float32, step float32, step_fast float32, format string, flags InputTextFlags) bool {
	panic("Android SDK")
}
func InputInt(label string, v *int32) bool                            { panic("Android SDK") }
func InputInt2(label string, v *[2]int32) bool                        { panic("Android SDK") }
func InputInt2V(label string, v *[2]int32, flags InputTextFlags) bool { panic("Android SDK") }
func InputInt3(label string, v *[3]int32) bool                        { panic("Android SDK") }
func InputInt3V(label string, v *[3]int32, flags InputTextFlags) bool { panic("Android SDK") }
func InputInt4(label string, v *[4]int32) bool                        { panic("Android SDK") }
func InputInt4V(label string, v *[4]int32, flags InputTextFlags) bool { panic("Android SDK") }
func InputIntV(label string, v *int32, step int32, step_fast int32, flags InputTextFlags) bool {
	panic("Android SDK")
}
func InputScalar(label string, data_type DataType, p_data uintptr) bool { panic("Android SDK") }
func InputScalarN(label string, data_type DataType, p_data uintptr, components int32) bool {
	panic("Android SDK")
}
func InputScalarNV(label string, data_type DataType, p_data uintptr, components int32, p_step uintptr, p_step_fast uintptr, format string, flags InputTextFlags) bool {
	panic("Android SDK")
}
func InputScalarV(label string, data_type DataType, p_data uintptr, p_step uintptr, p_step_fast uintptr, format string, flags InputTextFlags) bool {
	panic("Android SDK")
}
func (*InputTextCallbackData) ClearSelection()                          { panic("Android SDK") }
func (*InputTextCallbackData) DeleteChars(pos int32, bytes_count int32) { panic("Android SDK") }
func (*InputTextCallbackData) HasSelection() bool                       { panic("Android SDK") }
func (*InputTextCallbackData) InsertCharsV(pos int32, text string)      { panic("Android SDK") }
func (*InputTextCallbackData) SelectAll()                               { panic("Android SDK") }
func (*InputTextCallbackData) Destroy()                                 { panic("Android SDK") }
func (*InputTextCallbackData) InsertChars(pos int32, text string)       { panic("Android SDK") }
func (InputTextCallbackData) SetCtx(v *Context)                         { panic("Android SDK") }
func (InputTextCallbackData) SetEventFlag(v InputTextFlags)             { panic("Android SDK") }
func (InputTextCallbackData) SetFlags(v InputTextFlags)                 { panic("Android SDK") }
func (InputTextCallbackData) SetUserData(v uintptr)                     { panic("Android SDK") }
func (InputTextCallbackData) SetEventChar(v Wchar)                      { panic("Android SDK") }
func (InputTextCallbackData) SetEventKey(v Key)                         { panic("Android SDK") }
func (InputTextCallbackData) SetBuf(v string)                           { panic("Android SDK") }
func (InputTextCallbackData) SetBufTextLen(v int32)                     { panic("Android SDK") }
func (InputTextCallbackData) SetBufSize(v int32)                        { panic("Android SDK") }
func (InputTextCallbackData) SetBufDirty(v bool)                        { panic("Android SDK") }
func (InputTextCallbackData) SetCursorPos(v int32)                      { panic("Android SDK") }
func (InputTextCallbackData) SetSelectionStart(v int32)                 { panic("Android SDK") }
func (InputTextCallbackData) SetSelectionEnd(v int32)                   { panic("Android SDK") }
func (*InputTextCallbackData) Ctx() *Context                            { panic("Android SDK") }
func (*InputTextCallbackData) EventFlag() InputTextFlags                { panic("Android SDK") }
func (*InputTextCallbackData) Flags() InputTextFlags                    { panic("Android SDK") }
func (*InputTextCallbackData) UserData() uintptr                        { panic("Android SDK") }
func (*InputTextCallbackData) EventChar() Wchar                         { panic("Android SDK") }
func (*InputTextCallbackData) EventKey() Key                            { panic("Android SDK") }
func (*InputTextCallbackData) Buf() string                              { panic("Android SDK") }
func (*InputTextCallbackData) BufTextLen() int32                        { panic("Android SDK") }
func (*InputTextCallbackData) BufSize() int32                           { panic("Android SDK") }
func (*InputTextCallbackData) BufDirty() bool                           { panic("Android SDK") }
func (*InputTextCallbackData) CursorPos() int32                         { panic("Android SDK") }
func (*InputTextCallbackData) SelectionStart() int32                    { panic("Android SDK") }
func (*InputTextCallbackData) SelectionEnd() int32                      { panic("Android SDK") }
func (*InputTextDeactivatedState) InternalClearFreeMemory()             { panic("Android SDK") }
func (*InputTextDeactivatedState) InternalDestroy()                     { panic("Android SDK") }
func (InputTextDeactivatedState) SetID(v ID)                            { panic("Android SDK") }
func (InputTextDeactivatedState) SetTextA(v pkg0.Vector[int8])          { panic("Android SDK") }
func (*InputTextDeactivatedState) ID() ID                               { panic("Android SDK") }
func (*InputTextDeactivatedState) TextA() pkg0.Vector[int8]             { panic("Android SDK") }
func (*InputTextState) InternalClearFreeMemory()                        { panic("Android SDK") }
func (*InputTextState) InternalClearSelection()                         { panic("Android SDK") }
func (*InputTextState) InternalClearText()                              { panic("Android SDK") }
func (*InputTextState) InternalCursorAnimReset()                        { panic("Android SDK") }
func (*InputTextState) InternalCursorClamp()                            { panic("Android SDK") }
func (*InputTextState) InternalCursorPos() int32                        { panic("Android SDK") }
func (*InputTextState) InternalPreferredOffsetX() float32               { panic("Android SDK") }
func (*InputTextState) InternalSelectionEnd() int32                     { panic("Android SDK") }
func (*InputTextState) InternalSelectionStart() int32                   { panic("Android SDK") }
func (*InputTextState) InternalHasSelection() bool                      { panic("Android SDK") }
func (*InputTextState) InternalOnCharPressed(c uint32)                  { panic("Android SDK") }
func (*InputTextState) InternalOnKeyPressed(key int32)                  { panic("Android SDK") }
func (*InputTextState) InternalReloadUserBufAndKeepSelection()          { panic("Android SDK") }
func (*InputTextState) InternalReloadUserBufAndMoveToEnd()              { panic("Android SDK") }
func (*InputTextState) InternalReloadUserBufAndSelectAll()              { panic("Android SDK") }
func (*InputTextState) InternalSelectAll()                              { panic("Android SDK") }
func (*InputTextState) InternalDestroy()                                { panic("Android SDK") }
func (InputTextState) SetCtx(v *Context)                                { panic("Android SDK") }
func (InputTextState) SetFlags(v InputTextFlags)                        { panic("Android SDK") }
func (InputTextState) SetID(v ID)                                       { panic("Android SDK") }
func (InputTextState) SetTextLen(v int32)                               { panic("Android SDK") }
func (InputTextState) SetTextSrc(v string)                              { panic("Android SDK") }
func (InputTextState) SetTextA(v pkg0.Vector[int8])                     { panic("Android SDK") }
func (InputTextState) SetTextToRevertTo(v pkg0.Vector[int8])            { panic("Android SDK") }
func (InputTextState) SetCallbackTextBackup(v pkg0.Vector[int8])        { panic("Android SDK") }
func (InputTextState) SetBufCapacity(v int32)                           { panic("Android SDK") }
func (InputTextState) SetScroll(v Vec2)                                 { panic("Android SDK") }
func (InputTextState) SetLineCount(v int32)                             { panic("Android SDK") }
func (InputTextState) SetWrapWidth(v float32)                           { panic("Android SDK") }
func (InputTextState) SetCursorAnim(v float32)                          { panic("Android SDK") }
func (InputTextState) SetCursorFollow(v bool)                           { panic("Android SDK") }
func (InputTextState) SetCursorCenterY(v bool)                          { panic("Android SDK") }
func (InputTextState) SetSelectedAllMouseLock(v bool)                   { panic("Android SDK") }
func (InputTextState) SetEdited(v bool)                                 { panic("Android SDK") }
func (InputTextState) SetWantReloadUserBuf(v bool)                      { panic("Android SDK") }
func (InputTextState) SetLastMoveDirectionLR(v int)                     { panic("Android SDK") }
func (InputTextState) SetReloadSelectionStart(v int32)                  { panic("Android SDK") }
func (InputTextState) SetReloadSelectionEnd(v int32)                    { panic("Android SDK") }
func (*InputTextState) Ctx() *Context                                   { panic("Android SDK") }
func (*InputTextState) Flags() InputTextFlags                           { panic("Android SDK") }
func (*InputTextState) ID() ID                                          { panic("Android SDK") }
func (*InputTextState) TextLen() int32                                  { panic("Android SDK") }
func (*InputTextState) TextSrc() string                                 { panic("Android SDK") }
func (*InputTextState) TextA() pkg0.Vector[int8]                        { panic("Android SDK") }
func (*InputTextState) TextToRevertTo() pkg0.Vector[int8]               { panic("Android SDK") }
func (*InputTextState) CallbackTextBackup() pkg0.Vector[int8]           { panic("Android SDK") }
func (*InputTextState) BufCapacity() int32                              { panic("Android SDK") }
func (*InputTextState) Scroll() Vec2                                    { panic("Android SDK") }
func (*InputTextState) LineCount() int32                                { panic("Android SDK") }
func (*InputTextState) WrapWidth() float32                              { panic("Android SDK") }
func (*InputTextState) CursorAnim() float32                             { panic("Android SDK") }
func (*InputTextState) CursorFollow() bool                              { panic("Android SDK") }
func (*InputTextState) CursorCenterY() bool                             { panic("Android SDK") }
func (*InputTextState) SelectedAllMouseLock() bool                      { panic("Android SDK") }
func (*InputTextState) Edited() bool                                    { panic("Android SDK") }
func (*InputTextState) WantReloadUserBuf() bool                         { panic("Android SDK") }
func (*InputTextState) LastMoveDirectionLR() int                        { panic("Android SDK") }
func (*InputTextState) ReloadSelectionStart() int32                     { panic("Android SDK") }
func (*InputTextState) ReloadSelectionEnd() int32                       { panic("Android SDK") }
func InternalActivateItemByID(id ID)                                    { panic("Android SDK") }
func InternalActiveID() ID                                              { panic("Android SDK") }
func InternalAddContextHook(context *Context, hook *ContextHook) ID     { panic("Android SDK") }
func InternalAddSettingsHandler(handler *SettingsHandler)               { panic("Android SDK") }
func InternalArrowButtonEx(str_id string, dir Dir, size_arg Vec2) bool  { panic("Android SDK") }
func InternalArrowButtonExV(str_id string, dir Dir, size_arg Vec2, flags ButtonFlags) bool {
	panic("Android SDK")
}
func InternalBeginBoxSelect(scope_rect Rect, window *Window, box_select_id ID, ms_flags MultiSelectFlags) bool {
	panic("Android SDK")
}
func InternalBeginChildEx(name string, id ID, size_arg Vec2, child_flags ChildFlags, window_flags WindowFlags) bool {
	panic("Android SDK")
}
func InternalBeginColumns(str_id string, count int32)                          { panic("Android SDK") }
func InternalBeginColumnsV(str_id string, count int32, flags OldColumnFlags)   { panic("Android SDK") }
func InternalBeginComboPopup(popup_id ID, bb Rect, flags ComboFlags) bool      { panic("Android SDK") }
func InternalBeginComboPreview() bool                                          { panic("Android SDK") }
func InternalBeginDisabledOverrideReenable()                                   { panic("Android SDK") }
func InternalBeginDockableDragDropSource(window *Window)                       { panic("Android SDK") }
func InternalBeginDockableDragDropTarget(window *Window)                       { panic("Android SDK") }
func InternalBeginDocked(window *Window, p_open *bool)                         { panic("Android SDK") }
func InternalBeginDragDropTargetCustom(bb Rect, id ID) bool                    { panic("Android SDK") }
func InternalBeginDragDropTargetViewport(viewport *Viewport) bool              { panic("Android SDK") }
func InternalBeginDragDropTargetViewportV(viewport *Viewport, p_bb *Rect) bool { panic("Android SDK") }
func InternalBeginErrorTooltip() bool                                          { panic("Android SDK") }
func InternalBeginMenuEx(label string, icon string) bool                       { panic("Android SDK") }
func InternalBeginMenuExV(label string, icon string, enabled bool) bool        { panic("Android SDK") }
func InternalBeginPopupEx(id ID, extra_window_flags WindowFlags) bool          { panic("Android SDK") }
func InternalBeginPopupMenuEx(id ID, label string, extra_window_flags WindowFlags) bool {
	panic("Android SDK")
}
func InternalBeginTabBarEx(tab_bar *TabBar, bb Rect, flags TabBarFlags) bool { panic("Android SDK") }
func InternalBeginTableEx(name string, id ID, columns_count int32) bool      { panic("Android SDK") }
func InternalBeginTableExV(name string, id ID, columns_count int32, flags TableFlags, outer_size Vec2, inner_width float32) bool {
	panic("Android SDK")
}
func InternalBeginTooltipEx(tooltip_flags TooltipFlags, extra_window_flags WindowFlags) bool {
	panic("Android SDK")
}
func InternalBeginTooltipHidden() bool { panic("Android SDK") }
func InternalBeginViewportSideBar(name string, viewport *Viewport, dir Dir, size float32, window_flags WindowFlags) bool {
	panic("Android SDK")
}
func InternalBoxSelectState(id ID) *BoxSelectState                            { panic("Android SDK") }
func InternalBringWindowToDisplayBack(window *Window)                         { panic("Android SDK") }
func InternalBringWindowToDisplayBehind(window *Window, above_window *Window) { panic("Android SDK") }
func InternalBringWindowToDisplayFront(window *Window)                        { panic("Android SDK") }
func InternalBringWindowToFocusFront(window *Window)                          { panic("Android SDK") }
func InternalButtonBehavior(bb Rect, id ID, out_hovered *bool, out_held *bool) bool {
	panic("Android SDK")
}
func InternalButtonBehaviorV(bb Rect, id ID, out_hovered *bool, out_held *bool, flags ButtonFlags) bool {
	panic("Android SDK")
}
func InternalButtonEx(label string) bool                                    { panic("Android SDK") }
func InternalButtonExV(label string, size_arg Vec2, flags ButtonFlags) bool { panic("Android SDK") }
func InternalCalcClipRectVisibleItemsY(clip_rect Rect, pos Vec2, items_height float32, out_visible_start *int32, out_visible_end *int32) {
	panic("Android SDK")
}
func InternalCalcItemSize(size Vec2, default_w float32, default_h float32) Vec2 { panic("Android SDK") }
func InternalCalcRoundingFlagsForRectInRect(r_in Rect, r_outer Rect, threshold float32) DrawFlags {
	panic("Android SDK")
}
func InternalCalcTypematicRepeatAmount(t0 float32, t1 float32, repeat_delay float32, repeat_rate float32) int32 {
	panic("Android SDK")
}
func InternalCalcWindowNextAutoFitSize(window *Window) Vec2              { panic("Android SDK") }
func InternalCalcWrapWidthForPos(pos Vec2, wrap_pos_x float32) float32   { panic("Android SDK") }
func InternalCallContextHooks(context *Context, typeArg ContextHookType) { panic("Android SDK") }
func InternalCheckboxFlagsS64Ptr(label string, flags *int64, flags_value int64) bool {
	panic("Android SDK")
}
func InternalCheckboxFlagsU64Ptr(label string, flags *uint64, flags_value uint64) bool {
	panic("Android SDK")
}
func InternalClearActiveID()                   { panic("Android SDK") }
func InternalClearDragDrop()                   { panic("Android SDK") }
func InternalClearIniSettings()                { panic("Android SDK") }
func InternalClearWindowSettings(name string)  { panic("Android SDK") }
func InternalCloseButton(id ID, pos Vec2) bool { panic("Android SDK") }
func InternalClosePopupToLevel(remaining int32, restore_focus_to_window_under_popup bool) {
	panic("Android SDK")
}
func InternalClosePopupsExceptModals() { panic("Android SDK") }
func InternalClosePopupsOverWindow(ref_window *Window, restore_focus_to_window_under_popup bool) {
	panic("Android SDK")
}
func InternalCollapseButton(id ID, pos Vec2, dock_node *DockNode) bool         { panic("Android SDK") }
func InternalColorEditOptionsPopup(col *float32, flags ColorEditFlags)         { panic("Android SDK") }
func InternalColorPickerOptionsPopup(ref_col *float32, flags ColorEditFlags)   { panic("Android SDK") }
func InternalColorTooltip(text string, col *float32, flags ColorEditFlags)     { panic("Android SDK") }
func InternalColumnNormFromOffset(columns *OldColumns, offset float32) float32 { panic("Android SDK") }
func InternalColumnOffsetFromNorm(columns *OldColumns, offset_norm float32) float32 {
	panic("Android SDK")
}
func InternalColumnsID(str_id string, count int32) ID             { panic("Android SDK") }
func InternalConvertSingleModFlagToKey(key Key) Key               { panic("Android SDK") }
func InternalCreateNewWindowSettings(name string) *WindowSettings { panic("Android SDK") }
func InternalCurrentFocusScope() ID                               { panic("Android SDK") }
func InternalCurrentTabBar() *TabBar                              { panic("Android SDK") }
func InternalCurrentTable() *Table                                { panic("Android SDK") }
func InternalCurrentWindow() *Window                              { panic("Android SDK") }
func InternalCurrentWindowRead() *Window                          { panic("Android SDK") }
func InternalDataTypeApplyFromText(buf string, data_type DataType, p_data uintptr, format string) bool {
	panic("Android SDK")
}
func InternalDataTypeApplyFromTextV(buf string, data_type DataType, p_data uintptr, format string, p_data_when_empty uintptr) bool {
	panic("Android SDK")
}
func InternalDataTypeApplyOp(data_type DataType, op int32, output uintptr, arg_1 uintptr, arg_2 uintptr) {
	panic("Android SDK")
}
func InternalDataTypeClamp(data_type DataType, p_data uintptr, p_min uintptr, p_max uintptr) bool {
	panic("Android SDK")
}
func InternalDataTypeCompare(data_type DataType, arg_1 uintptr, arg_2 uintptr) int32 {
	panic("Android SDK")
}
func InternalDataTypeFormatString(buf string, buf_size int32, data_type DataType, p_data uintptr, format string) int32 {
	panic("Android SDK")
}
func InternalDataTypeGetInfo(data_type DataType) *DataTypeInfo       { panic("Android SDK") }
func InternalDataTypeIsZero(data_type DataType, p_data uintptr) bool { panic("Android SDK") }
func InternalDebugAllocHook(info *DebugAllocInfo, frame_count int32, ptr uintptr, size uint64) {
	panic("Android SDK")
}
func InternalDebugBreakButton(label string, description_of_location string) bool {
	panic("Android SDK")
}
func InternalDebugBreakButtonTooltip(keyboard_only bool, description_of_location string) {
	panic("Android SDK")
}
func InternalDebugBreakClearData()             { panic("Android SDK") }
func InternalDebugDrawCursorPos()              { panic("Android SDK") }
func InternalDebugDrawCursorPosV(col uint32)   { panic("Android SDK") }
func InternalDebugDrawItemRect()               { panic("Android SDK") }
func InternalDebugDrawItemRectV(col uint32)    { panic("Android SDK") }
func InternalDebugDrawLineExtents()            { panic("Android SDK") }
func InternalDebugDrawLineExtentsV(col uint32) { panic("Android SDK") }
func InternalDebugHookIdInfo(id ID, data_type DataType, data_id uintptr, data_id_end uintptr) {
	panic("Android SDK")
}
func InternalDebugLocateItem(target_id ID)                   { panic("Android SDK") }
func InternalDebugLocateItemOnHover(target_id ID)            { panic("Android SDK") }
func InternalDebugLocateItemResolveWithLastItem()            { panic("Android SDK") }
func InternalDebugNodeColumns(columns *OldColumns)           { panic("Android SDK") }
func InternalDebugNodeDockNode(node *DockNode, label string) { panic("Android SDK") }
func InternalDebugNodeDrawCmdShowMeshAndBoundingBox(out_draw_list *DrawList, draw_list *DrawList, draw_cmd *DrawCmd, show_mesh bool, show_aabb bool) {
	panic("Android SDK")
}
func InternalDebugNodeDrawList(window *Window, viewport *ViewportP, draw_list *DrawList, label string) {
	panic("Android SDK")
}
func InternalDebugNodeFont(font *Font)                        { panic("Android SDK") }
func InternalDebugNodeFontGlyph(font *Font, glyph *FontGlyph) { panic("Android SDK") }
func InternalDebugNodeFontGlyphesForSrcMask(font *Font, baked *FontBaked, src_mask int32) {
	panic("Android SDK")
}
func InternalDebugNodeInputTextState(state *InputTextState)     { panic("Android SDK") }
func InternalDebugNodeMultiSelectState(state *MultiSelectState) { panic("Android SDK") }
func InternalDebugNodePlatformMonitor(monitor *PlatformMonitor, label string, idx int32) {
	panic("Android SDK")
}
func InternalDebugNodeStorage(storage *Storage, label string) { panic("Android SDK") }
func InternalDebugNodeTabBar(tab_bar *TabBar, label string)   { panic("Android SDK") }
func InternalDebugNodeTable(table *Table)                     { panic("Android SDK") }
func InternalDebugNodeTableSettings(settings *TableSettings)  { panic("Android SDK") }
func InternalDebugNodeTexture(tex *TextureData, int_id int32) { panic("Android SDK") }
func InternalDebugNodeTextureV(tex *TextureData, int_id int32, highlight_rect *FontAtlasRect) {
	panic("Android SDK")
}
func InternalDebugNodeTypingSelectState(state *TypingSelectState) { panic("Android SDK") }
func InternalDebugNodeViewport(viewport *ViewportP)               { panic("Android SDK") }
func InternalDebugNodeWindow(window *Window, label string)        { panic("Android SDK") }
func InternalDebugNodeWindowSettings(settings *WindowSettings)    { panic("Android SDK") }
func InternalDebugRenderKeyboardPreview(draw_list *DrawList)      { panic("Android SDK") }
func InternalDebugRenderViewportThumbnail(draw_list *DrawList, viewport *ViewportP, bb Rect) {
	panic("Android SDK")
}
func InternalDebugTextUnformattedWithLocateItem(line_begin string, line_end string) {
	panic("Android SDK")
}
func InternalDefaultFont() *Font                                             { panic("Android SDK") }
func InternalDestroyPlatformWindow(viewport *ViewportP)                      { panic("Android SDK") }
func InternalDockBuilderAddNode() ID                                         { panic("Android SDK") }
func InternalDockBuilderAddNodeV(node_id ID, flags DockNodeFlags) ID         { panic("Android SDK") }
func InternalDockBuilderCopyWindowSettings(src_name string, dst_name string) { panic("Android SDK") }
func InternalDockBuilderDockWindow(window_name string, node_id ID)           { panic("Android SDK") }
func InternalDockBuilderFinish(node_id ID)                                   { panic("Android SDK") }
func InternalDockBuilderGetCentralNode(node_id ID) *DockNode                 { panic("Android SDK") }
func InternalDockBuilderGetNode(node_id ID) *DockNode                        { panic("Android SDK") }
func InternalDockBuilderRemoveNode(node_id ID)                               { panic("Android SDK") }
func InternalDockBuilderRemoveNodeChildNodes(node_id ID)                     { panic("Android SDK") }
func InternalDockBuilderRemoveNodeDockedWindows(node_id ID)                  { panic("Android SDK") }
func InternalDockBuilderRemoveNodeDockedWindowsV(node_id ID, clear_settings_refs bool) {
	panic("Android SDK")
}
func InternalDockBuilderSetNodePos(node_id ID, pos Vec2)   { panic("Android SDK") }
func InternalDockBuilderSetNodeSize(node_id ID, size Vec2) { panic("Android SDK") }
func InternalDockBuilderSplitNode(node_id ID, split_dir Dir, size_ratio_for_node_at_dir float32, out_id_at_dir *ID, out_id_at_opposite_dir *ID) ID {
	panic("Android SDK")
}
func InternalDockContextCalcDropPosForDocking(target *Window, target_node *DockNode, payload_window *Window, payload_node *DockNode, split_dir Dir, split_outer bool, out_pos *Vec2) bool {
	panic("Android SDK")
}
func InternalDockContextClearNodes(ctx *Context, root_id ID, clear_settings_refs bool) {
	panic("Android SDK")
}
func InternalDockContextEndFrame(ctx *Context)                            { panic("Android SDK") }
func InternalDockContextFindNodeByID(ctx *Context, id ID) *DockNode       { panic("Android SDK") }
func InternalDockContextGenNodeID(ctx *Context) ID                        { panic("Android SDK") }
func InternalDockContextInitialize(ctx *Context)                          { panic("Android SDK") }
func InternalDockContextNewFrameUpdateDocking(ctx *Context)               { panic("Android SDK") }
func InternalDockContextNewFrameUpdateUndocking(ctx *Context)             { panic("Android SDK") }
func InternalDockContextProcessUndockNode(ctx *Context, node *DockNode)   { panic("Android SDK") }
func InternalDockContextProcessUndockWindow(ctx *Context, window *Window) { panic("Android SDK") }
func InternalDockContextProcessUndockWindowV(ctx *Context, window *Window, clear_persistent_docking_ref bool) {
	panic("Android SDK")
}
func InternalDockContextQueueDock(ctx *Context, target *Window, target_node *DockNode, payload *Window, split_dir Dir, split_ratio float32, split_outer bool) {
	panic("Android SDK")
}
func InternalDockContextQueueUndockNode(ctx *Context, node *DockNode)       { panic("Android SDK") }
func InternalDockContextQueueUndockWindow(ctx *Context, window *Window)     { panic("Android SDK") }
func InternalDockContextRebuildNodes(ctx *Context)                          { panic("Android SDK") }
func InternalDockContextShutdown(ctx *Context)                              { panic("Android SDK") }
func InternalDockNodeBeginAmendTabBar(node *DockNode) bool                  { panic("Android SDK") }
func InternalDockNodeEndAmendTabBar()                                       { panic("Android SDK") }
func InternalDockNodeGetDepth(node *DockNode) int32                         { panic("Android SDK") }
func InternalDockNodeGetRootNode(node *DockNode) *DockNode                  { panic("Android SDK") }
func InternalDockNodeGetWindowMenuButtonId(node *DockNode) ID               { panic("Android SDK") }
func InternalDockNodeIsInHierarchyOf(node *DockNode, parent *DockNode) bool { panic("Android SDK") }
func InternalDockNodeWindowMenuHandlerDefault(ctx *Context, node *DockNode, tab_bar *TabBar) {
	panic("Android SDK")
}
func InternalDragBehavior(id ID, data_type DataType, p_v uintptr, v_speed float32, p_min uintptr, p_max uintptr, format string, flags SliderFlags) bool {
	panic("Android SDK")
}
func InternalEndBoxSelect(scope_rect Rect, ms_flags MultiSelectFlags)           { panic("Android SDK") }
func InternalEndColumns()                                                       { panic("Android SDK") }
func InternalEndComboPreview()                                                  { panic("Android SDK") }
func InternalEndDisabledOverrideReenable()                                      { panic("Android SDK") }
func InternalEndErrorTooltip()                                                  { panic("Android SDK") }
func InternalErrorCheckEndFrameFinalizeErrorTooltip()                           { panic("Android SDK") }
func InternalErrorCheckUsingSetCursorPosToExtendParentBoundaries()              { panic("Android SDK") }
func InternalErrorLog(msg string) bool                                          { panic("Android SDK") }
func InternalErrorRecoveryStoreState(state_out *ErrorRecoveryState)             { panic("Android SDK") }
func InternalErrorRecoveryTryToRecoverState(state_in *ErrorRecoveryState)       { panic("Android SDK") }
func InternalErrorRecoveryTryToRecoverWindowState(state_in *ErrorRecoveryState) { panic("Android SDK") }
func InternalFindBestWindowPosForPopup(window *Window) Vec2                     { panic("Android SDK") }
func InternalFindBestWindowPosForPopupEx(ref_pos Vec2, size Vec2, last_dir *Dir, r_outer Rect, r_avoid Rect, policy PopupPositionPolicy) Vec2 {
	panic("Android SDK")
}
func InternalFindBlockingModal(window *Window) *Window { panic("Android SDK") }
func InternalFindBottomMostVisibleWindowWithinBeginStack(window *Window) *Window {
	panic("Android SDK")
}
func InternalFindHoveredViewportFromPlatformWindowStack(mouse_platform_pos Vec2) *ViewportP {
	panic("Android SDK")
}
func InternalFindOrCreateColumns(window *Window, id ID) *OldColumns     { panic("Android SDK") }
func InternalFindRenderedTextEnd(text string) string                    { panic("Android SDK") }
func InternalFindRenderedTextEndV(text string) string                   { panic("Android SDK") }
func InternalFindSettingsHandler(type_name string) *SettingsHandler     { panic("Android SDK") }
func InternalFindWindowByID(id ID) *Window                              { panic("Android SDK") }
func InternalFindWindowByName(name string) *Window                      { panic("Android SDK") }
func InternalFindWindowDisplayIndex(window *Window) int32               { panic("Android SDK") }
func InternalFindWindowSettingsByID(id ID) *WindowSettings              { panic("Android SDK") }
func InternalFindWindowSettingsByWindow(window *Window) *WindowSettings { panic("Android SDK") }
func InternalFixupKeyChord(key_chord KeyChord) KeyChord                 { panic("Android SDK") }
func InternalFocusID() ID                                               { panic("Android SDK") }
func InternalFocusItem()                                                { panic("Android SDK") }
func InternalFocusTopMostWindowUnderOne(under_this_window *Window, ignore_window *Window, filter_viewport *Viewport, flags FocusRequestFlags) {
	panic("Android SDK")
}
func InternalFocusWindow(window *Window)                                       { panic("Android SDK") }
func InternalFocusWindowV(window *Window, flags FocusRequestFlags)             { panic("Android SDK") }
func InternalFontRasterizerDensity() float32                                   { panic("Android SDK") }
func InternalForegroundDrawListWindowPtr(window *Window) *DrawList             { panic("Android SDK") }
func InternalGcAwakeTransientWindowBuffers(window *Window)                     { panic("Android SDK") }
func InternalGcCompactTransientMiscBuffers()                                   { panic("Android SDK") }
func InternalGcCompactTransientWindowBuffers(window *Window)                   { panic("Android SDK") }
func InternalHoveredID() ID                                                    { panic("Android SDK") }
func InternalIDWithSeedInt(n int32, seed ID) ID                                { panic("Android SDK") }
func InternalIDWithSeedStr(str_id_begin string, str_id_end string, seed ID) ID { panic("Android SDK") }
func InternalIOContextPtr(ctx *Context) *IO                                    { panic("Android SDK") }
func InternalImAbsDouble(x float64) float64                                    { panic("Android SDK") }
func InternalImAbsFloat(x float32) float32                                     { panic("Android SDK") }
func InternalImAbsInt(x int32) int32                                           { panic("Android SDK") }
func InternalImAlphaBlendColors(col_a uint32, col_b uint32) uint32             { panic("Android SDK") }
func InternalImBezierCubicCalc(p1 Vec2, p2 Vec2, p3 Vec2, p4 Vec2, t float32) Vec2 {
	panic("Android SDK")
}
func InternalImBezierCubicClosestPoint(p1 Vec2, p2 Vec2, p3 Vec2, p4 Vec2, p Vec2, num_segments int32) Vec2 {
	panic("Android SDK")
}
func InternalImBezierCubicClosestPointCasteljau(p1 Vec2, p2 Vec2, p3 Vec2, p4 Vec2, p Vec2, tess_tol float32) Vec2 {
	panic("Android SDK")
}
func InternalImBezierQuadraticCalc(p1 Vec2, p2 Vec2, p3 Vec2, t float32) Vec2 { panic("Android SDK") }
func InternalImBitArrayClearAllBits(arr *uint32, bitcount int32)              { panic("Android SDK") }
func InternalImBitArrayClearBit(arr *uint32, n int32)                         { panic("Android SDK") }
func InternalImBitArrayGetStorageSizeInBytes(bitcount int32) uint64           { panic("Android SDK") }
func InternalImBitArraySetBit(arr *uint32, n int32)                           { panic("Android SDK") }
func InternalImBitArraySetBitRange(arr *uint32, n int32, n2 int32)            { panic("Android SDK") }
func InternalImBitArrayTestBit(arr *uint32, n int32) bool                     { panic("Android SDK") }
func InternalImCharIsBlankA(c rune) bool                                      { panic("Android SDK") }
func InternalImCharIsBlankW(c uint32) bool                                    { panic("Android SDK") }
func InternalImCharIsXdigitA(c rune) bool                                     { panic("Android SDK") }
func InternalImClamp(v Vec2, mn Vec2, mx Vec2) Vec2                           { panic("Android SDK") }
func InternalImCountSetBits(v uint32) uint32                                  { panic("Android SDK") }
func InternalImDot(a Vec2, b Vec2) float32                                    { panic("Android SDK") }
func InternalImExponentialMovingAverage(avg float32, sample float32, n int32) float32 {
	panic("Android SDK")
}
func InternalImFileLoadToMemory(filename string, mode string) uintptr { panic("Android SDK") }
func InternalImFileLoadToMemoryV(filename string, mode string, out_file_size *uint64, padding_bytes int32) uintptr {
	panic("Android SDK")
}
func InternalImFloorFloat(f float32) float32 { panic("Android SDK") }
func InternalImFloorVec2(v Vec2) Vec2        { panic("Android SDK") }
func InternalImFontAtlasAddDrawListSharedData(atlas *FontAtlas, data *DrawListSharedData) {
	panic("Android SDK")
}
func InternalImFontAtlasBakedAdd(atlas *FontAtlas, font *Font, font_size float32, font_rasterizer_density float32, baked_id ID) *FontBaked {
	panic("Android SDK")
}
func InternalImFontAtlasBakedAddFontGlyph(atlas *FontAtlas, baked *FontBaked, src *FontConfig, in_glyph *FontGlyph) *FontGlyph {
	panic("Android SDK")
}
func InternalImFontAtlasBakedAddFontGlyphAdvancedX(atlas *FontAtlas, baked *FontBaked, src *FontConfig, codepoint Wchar, advance_x float32) {
	panic("Android SDK")
}
func InternalImFontAtlasBakedDiscard(atlas *FontAtlas, font *Font, baked *FontBaked) {
	panic("Android SDK")
}
func InternalImFontAtlasBakedDiscardFontGlyph(atlas *FontAtlas, font *Font, baked *FontBaked, glyph *FontGlyph) {
	panic("Android SDK")
}
func InternalImFontAtlasBakedGetClosestMatch(atlas *FontAtlas, font *Font, font_size float32, font_rasterizer_density float32) *FontBaked {
	panic("Android SDK")
}
func InternalImFontAtlasBakedGetId(font_id ID, baked_size float32, rasterizer_density float32) ID {
	panic("Android SDK")
}
func InternalImFontAtlasBakedGetOrAdd(atlas *FontAtlas, font *Font, font_size float32, font_rasterizer_density float32) *FontBaked {
	panic("Android SDK")
}
func InternalImFontAtlasBakedSetFontGlyphBitmap(atlas *FontAtlas, baked *FontBaked, src *FontConfig, glyph *FontGlyph, r *TextureRect, src_pixels *uint, src_fmt TextureFormat, src_pitch int32) {
	panic("Android SDK")
}
func InternalImFontAtlasBuildClear(atlas *FontAtlas)   { panic("Android SDK") }
func InternalImFontAtlasBuildDestroy(atlas *FontAtlas) { panic("Android SDK") }
func InternalImFontAtlasBuildDiscardBakes(atlas *FontAtlas, unused_frames int32) {
	panic("Android SDK")
}
func InternalImFontAtlasBuildGetOversampleFactors(src *FontConfig, baked *FontBaked, out_oversample_h *int32, out_oversample_v *int32) {
	panic("Android SDK")
}
func InternalImFontAtlasBuildInit(atlas *FontAtlas)                        { panic("Android SDK") }
func InternalImFontAtlasBuildLegacyPreloadAllGlyphRanges(atlas *FontAtlas) { panic("Android SDK") }
func InternalImFontAtlasBuildMain(atlas *FontAtlas)                        { panic("Android SDK") }
func InternalImFontAtlasBuildRenderBitmapFromString(atlas *FontAtlas, x int32, y int32, w int32, h int32, in_str string, in_marker_char rune) {
	panic("Android SDK")
}
func InternalImFontAtlasBuildSetupFontLoader(atlas *FontAtlas, font_loader *FontLoader) {
	panic("Android SDK")
}
func InternalImFontAtlasBuildSetupFontSpecialGlyphs(atlas *FontAtlas, font *Font, src *FontConfig) {
	panic("Android SDK")
}
func InternalImFontAtlasBuildUpdatePointers(atlas *FontAtlas)           { panic("Android SDK") }
func InternalImFontAtlasDebugLogTextureRequests(atlas *FontAtlas)       { panic("Android SDK") }
func InternalImFontAtlasFontDestroyOutput(atlas *FontAtlas, font *Font) { panic("Android SDK") }
func InternalImFontAtlasFontDestroySourceData(atlas *FontAtlas, src *FontConfig) {
	panic("Android SDK")
}
func InternalImFontAtlasFontDiscardBakes(atlas *FontAtlas, font *Font, unused_frames int32) {
	panic("Android SDK")
}
func InternalImFontAtlasFontInitOutput(atlas *FontAtlas, font *Font) bool { panic("Android SDK") }
func InternalImFontAtlasFontSourceAddToFont(atlas *FontAtlas, font *Font, src *FontConfig) {
	panic("Android SDK")
}
func InternalImFontAtlasFontSourceInit(atlas *FontAtlas, src *FontConfig) bool { panic("Android SDK") }
func InternalImFontAtlasGetFontLoaderForStbTruetype() *FontLoader              { panic("Android SDK") }
func InternalImFontAtlasGetMouseCursorTexData(atlas *FontAtlas, cursor_type MouseCursor, out_offset *Vec2, out_size *Vec2, out_uv_border [2]*Vec2, out_uv_fill [2]*Vec2) bool {
	panic("Android SDK")
}
func InternalImFontAtlasPackAddRect(atlas *FontAtlas, w int32, h int32) FontAtlasRectId {
	panic("Android SDK")
}
func InternalImFontAtlasPackAddRectV(atlas *FontAtlas, w int32, h int32, overwrite_entry *FontAtlasRectEntry) FontAtlasRectId {
	panic("Android SDK")
}
func InternalImFontAtlasPackDiscardRect(atlas *FontAtlas, id FontAtlasRectId) { panic("Android SDK") }
func InternalImFontAtlasPackGetRect(atlas *FontAtlas, id FontAtlasRectId) *TextureRect {
	panic("Android SDK")
}
func InternalImFontAtlasPackGetRectSafe(atlas *FontAtlas, id FontAtlasRectId) *TextureRect {
	panic("Android SDK")
}
func InternalImFontAtlasPackInit(atlas *FontAtlas)                     { panic("Android SDK") }
func InternalImFontAtlasRectIdGetGeneration(id FontAtlasRectId) uint32 { panic("Android SDK") }
func InternalImFontAtlasRectIdGetIndex(id FontAtlasRectId) int32       { panic("Android SDK") }
func InternalImFontAtlasRectIdMake(index_idx int32, gen_idx int32) FontAtlasRectId {
	panic("Android SDK")
}
func InternalImFontAtlasRemoveDrawListSharedData(atlas *FontAtlas, data *DrawListSharedData) {
	panic("Android SDK")
}
func InternalImFontAtlasTextureAdd(atlas *FontAtlas, w int32, h int32) *TextureData {
	panic("Android SDK")
}
func InternalImFontAtlasTextureBlockConvert(src_pixels *uint, src_fmt TextureFormat, src_pitch int32, dst_pixels *uint, dst_fmt TextureFormat, dst_pitch int32, w int32, h int32) {
	panic("Android SDK")
}
func InternalImFontAtlasTextureBlockCopy(src_tex *TextureData, src_x int32, src_y int32, dst_tex *TextureData, dst_x int32, dst_y int32, w int32, h int32) {
	panic("Android SDK")
}
func InternalImFontAtlasTextureBlockFill(dst_tex *TextureData, dst_x int32, dst_y int32, w int32, h int32, col uint32) {
	panic("Android SDK")
}
func InternalImFontAtlasTextureBlockPostProcess(data *FontAtlasPostProcessData) { panic("Android SDK") }
func InternalImFontAtlasTextureBlockPostProcessMultiply(data *FontAtlasPostProcessData, multiply_factor float32) {
	panic("Android SDK")
}
func InternalImFontAtlasTextureBlockQueueUpload(atlas *FontAtlas, tex *TextureData, x int32, y int32, w int32, h int32) {
	panic("Android SDK")
}
func InternalImFontAtlasTextureCompact(atlas *FontAtlas)               { panic("Android SDK") }
func InternalImFontAtlasTextureGetSizeEstimate(atlas *FontAtlas) Vec2i { panic("Android SDK") }
func InternalImFontAtlasTextureGrow(atlas *FontAtlas)                  { panic("Android SDK") }
func InternalImFontAtlasTextureGrowV(atlas *FontAtlas, old_w int32, old_h int32) {
	panic("Android SDK")
}
func InternalImFontAtlasTextureMakeSpace(atlas *FontAtlas)                { panic("Android SDK") }
func InternalImFontAtlasTextureRepack(atlas *FontAtlas, w int32, h int32) { panic("Android SDK") }
func InternalImFontAtlasUpdateDrawListsSharedData(atlas *FontAtlas)       { panic("Android SDK") }
func InternalImFontAtlasUpdateDrawListsTextures(atlas *FontAtlas, old_tex TextureRef, new_tex TextureRef) {
	panic("Android SDK")
}
func InternalImFontAtlasUpdateNewFrame(atlas *FontAtlas, frame_count int32, renderer_has_textures bool) {
	panic("Android SDK")
}
func InternalImFontCalcTextSizeEx(font *Font, size float32, max_width float32, wrap_width float32, text_begin string, text_end_display string, out_remaining []string, out_offset *Vec2, flags DrawTextFlags) Vec2 {
	panic("Android SDK")
}
func InternalImFontCalcWordWrapPositionEx(font *Font, size float32, text string, wrap_width float32) string {
	panic("Android SDK")
}
func InternalImFontCalcWordWrapPositionExV(font *Font, size float32, text string, wrap_width float32, flags DrawTextFlags) string {
	panic("Android SDK")
}
func InternalImFormatString(buf string, buf_size uint64, fmt string) int32 { panic("Android SDK") }
func InternalImFormatStringToTempBuffer(out_buf []string, out_buf_end []string, fmt string) {
	panic("Android SDK")
}
func InternalImHashData(data uintptr, data_size uint64) ID            { panic("Android SDK") }
func InternalImHashDataV(data uintptr, data_size uint64, seed ID) ID  { panic("Android SDK") }
func InternalImHashSkipUncontributingPrefix(label string) string      { panic("Android SDK") }
func InternalImHashStr(data string) ID                                { panic("Android SDK") }
func InternalImHashStrV(data string, data_size uint64, seed ID) ID    { panic("Android SDK") }
func InternalImInvLength(lhs Vec2, fail_value float32) float32        { panic("Android SDK") }
func InternalImIsFloatAboveGuaranteedIntegerPrecision(f float32) bool { panic("Android SDK") }
func InternalImIsPowerOfTwoInt(v int32) bool                          { panic("Android SDK") }
func InternalImIsPowerOfTwoU64(v uint64) bool                         { panic("Android SDK") }
func InternalImLengthSqrVec2(lhs Vec2) float32                        { panic("Android SDK") }
func InternalImLengthSqrVec4(lhs Vec4) float32                        { panic("Android SDK") }
func InternalImLerpVec2Float(a Vec2, b Vec2, t float32) Vec2          { panic("Android SDK") }
func InternalImLerpVec2Vec2(a Vec2, b Vec2, t Vec2) Vec2              { panic("Android SDK") }
func InternalImLerpVec4(a Vec4, b Vec4, t float32) Vec4               { panic("Android SDK") }
func InternalImLineClosestPoint(a Vec2, b Vec2, p Vec2) Vec2          { panic("Android SDK") }
func InternalImLinearRemapClamp(s0 float32, s1 float32, d0 float32, d1 float32, x float32) float32 {
	panic("Android SDK")
}
func InternalImLinearSweep(current float32, target float32, speed float32) float32 {
	panic("Android SDK")
}
func InternalImLogDouble(x float64) float64 { panic("Android SDK") }
func InternalImLogFloat(x float32) float32  { panic("Android SDK") }
func InternalImLowerBound(in_begin *StoragePair, in_end *StoragePair, key ID) *StoragePair {
	panic("Android SDK")
}
func InternalImMax(lhs Vec2, rhs Vec2) Vec2                                   { panic("Android SDK") }
func InternalImMemdup(src uintptr, size uint64) uintptr                       { panic("Android SDK") }
func InternalImMin(lhs Vec2, rhs Vec2) Vec2                                   { panic("Android SDK") }
func InternalImModPositive(a int32, b int32) int32                            { panic("Android SDK") }
func InternalImMul(lhs Vec2, rhs Vec2) Vec2                                   { panic("Android SDK") }
func InternalImParseFormatFindEnd(format string) string                       { panic("Android SDK") }
func InternalImParseFormatFindStart(format string) string                     { panic("Android SDK") }
func InternalImParseFormatPrecision(format string, default_value int32) int32 { panic("Android SDK") }
func InternalImParseFormatSanitizeForPrinting(fmt_in string, fmt_out string, fmt_out_size uint64) {
	panic("Android SDK")
}
func InternalImParseFormatSanitizeForScanning(fmt_in string, fmt_out string, fmt_out_size uint64) string {
	panic("Android SDK")
}
func InternalImParseFormatTrimDecorations(format string, buf string, buf_size uint64) string {
	panic("Android SDK")
}
func InternalImPowDouble(x float64, y float64) float64                      { panic("Android SDK") }
func InternalImPowFloat(x float32, y float32) float32                       { panic("Android SDK") }
func InternalImRotate(v Vec2, cos_a float32, sin_a float32) Vec2            { panic("Android SDK") }
func InternalImRound64(f float32) float32                                   { panic("Android SDK") }
func InternalImRsqrtDouble(x float64) float64                               { panic("Android SDK") }
func InternalImRsqrtFloat(x float32) float32                                { panic("Android SDK") }
func InternalImSaturate(f float32) float32                                  { panic("Android SDK") }
func InternalImSignDouble(x float64) float64                                { panic("Android SDK") }
func InternalImSignFloat(x float32) float32                                 { panic("Android SDK") }
func InternalImStrSkipBlank(str string) string                              { panic("Android SDK") }
func InternalImStrTrimBlanks(str string)                                    { panic("Android SDK") }
func InternalImStrbol(buf_mid_line string, buf_begin string) string         { panic("Android SDK") }
func InternalImStrchrRange(str_begin string, str_end string, c rune) string { panic("Android SDK") }
func InternalImStrdup(str string) string                                    { panic("Android SDK") }
func InternalImStrdupcpy(dst string, p_dst_size *uint64, str string) string { panic("Android SDK") }
func InternalImStreolRange(str string, str_end string) string               { panic("Android SDK") }
func InternalImStricmp(str1 string, str2 string) int32                      { panic("Android SDK") }
func InternalImStristr(haystack string, haystack_end string, needle string, needle_end string) string {
	panic("Android SDK")
}
func InternalImStrlenW(str *Wchar) int32                              { panic("Android SDK") }
func InternalImStrncpy(dst string, src string, count uint64)          { panic("Android SDK") }
func InternalImStrnicmp(str1 string, str2 string, count uint64) int32 { panic("Android SDK") }
func InternalImTextCalcWordWrapNextLineStart(text string) string      { panic("Android SDK") }
func InternalImTextCalcWordWrapNextLineStartV(text string, flags DrawTextFlags) string {
	panic("Android SDK")
}
func InternalImTextCharFromUtf8(out_char *uint32, in_text string, in_text_end string) int32 {
	panic("Android SDK")
}
func InternalImTextCharToUtf8(out_buf *[5]rune, c uint32) int32                 { panic("Android SDK") }
func InternalImTextCountCharsFromUtf8(in_text string, in_text_end string) int32 { panic("Android SDK") }
func InternalImTextCountLines(in_text string, in_text_end string) int32         { panic("Android SDK") }
func InternalImTextCountUtf8BytesFromChar(in_text string, in_text_end string) int32 {
	panic("Android SDK")
}
func InternalImTextCountUtf8BytesFromStr(in_text *Wchar, in_text_end *Wchar) int32 {
	panic("Android SDK")
}
func InternalImTextFindPreviousUtf8Codepoint(in_text_start string, in_text_curr string) string {
	panic("Android SDK")
}
func InternalImTextStrFromUtf8(out_buf *Wchar, out_buf_size int32, in_text string, in_text_end string) int32 {
	panic("Android SDK")
}
func InternalImTextStrFromUtf8V(out_buf *Wchar, out_buf_size int32, in_text string, in_text_end string, in_remaining []string) int32 {
	panic("Android SDK")
}
func InternalImTextStrToUtf8(out_buf string, out_buf_size int32, in_text *Wchar, in_text_end *Wchar) int32 {
	panic("Android SDK")
}
func InternalImTextureDataGetFormatBytesPerPixel(format TextureFormat) int32 { panic("Android SDK") }
func InternalImTextureDataGetFormatName(format TextureFormat) string         { panic("Android SDK") }
func InternalImTextureDataGetStatusName(status TextureStatus) string         { panic("Android SDK") }
func InternalImToUpper(c rune) rune                                          { panic("Android SDK") }
func InternalImTriangleArea(a Vec2, b Vec2, c Vec2) float32                  { panic("Android SDK") }
func InternalImTriangleBarycentricCoords(a Vec2, b Vec2, c Vec2, p Vec2, out_u *float32, out_v *float32, out_w *float32) {
	panic("Android SDK")
}
func InternalImTriangleClosestPoint(a Vec2, b Vec2, c Vec2, p Vec2) Vec2  { panic("Android SDK") }
func InternalImTriangleContainsPoint(a Vec2, b Vec2, c Vec2, p Vec2) bool { panic("Android SDK") }
func InternalImTriangleIsClockwise(a Vec2, b Vec2, c Vec2) bool           { panic("Android SDK") }
func InternalImTrunc64(f float32) float32                                 { panic("Android SDK") }
func InternalImTruncFloat(f float32) float32                              { panic("Android SDK") }
func InternalImTruncVec2(v Vec2) Vec2                                     { panic("Android SDK") }
func InternalImUpperPowerOfTwo(v int32) int32                             { panic("Android SDK") }
func InternalImageButtonEx(id ID, tex_ref TextureRef, image_size Vec2, uv0 Vec2, uv1 Vec2, bg_col Vec4, tint_col Vec4) bool {
	panic("Android SDK")
}
func InternalImageButtonExV(id ID, tex_ref TextureRef, image_size Vec2, uv0 Vec2, uv1 Vec2, bg_col Vec4, tint_col Vec4, flags ButtonFlags) bool {
	panic("Android SDK")
}
func InternalInitialize()                   { panic("Android SDK") }
func InternalInputTextDeactivateHook(id ID) { panic("Android SDK") }
func InternalInputTextEx(label string, hint string, buf string, buf_size int32, size_arg Vec2, flags InputTextFlags) bool {
	panic("Android SDK")
}
func InternalInputTextState(id ID) *InputTextState { panic("Android SDK") }
func InternalIsActiveIdUsingNavDir(dir Dir) bool   { panic("Android SDK") }
func InternalIsAliasKey(key Key) bool              { panic("Android SDK") }
func InternalIsClippedEx(bb Rect, id ID) bool      { panic("Android SDK") }
func InternalIsDragDropActive() bool               { panic("Android SDK") }
func InternalIsDragDropPayloadBeingAccepted() bool { panic("Android SDK") }
func InternalIsGamepadKey(key Key) bool            { panic("Android SDK") }
func InternalIsItemActiveAsInputText() bool        { panic("Android SDK") }
func InternalIsKeyChordPressedInputFlags(key_chord KeyChord, flags InputFlags) bool {
	panic("Android SDK")
}
func InternalIsKeyChordPressedInputFlagsV(key_chord KeyChord, flags InputFlags, owner_id ID) bool {
	panic("Android SDK")
}
func InternalIsKeyDownID(key Key, owner_id ID) bool                 { panic("Android SDK") }
func InternalIsKeyPressedInputFlags(key Key, flags InputFlags) bool { panic("Android SDK") }
func InternalIsKeyPressedInputFlagsV(key Key, flags InputFlags, owner_id ID) bool {
	panic("Android SDK")
}
func InternalIsKeyReleasedID(key Key, owner_id ID) bool { panic("Android SDK") }
func InternalIsKeyboardKey(key Key) bool                { panic("Android SDK") }
func InternalIsLRModKey(key Key) bool                   { panic("Android SDK") }
func InternalIsLegacyKey(key Key) bool                  { panic("Android SDK") }
func InternalIsMouseClickedInputFlags(button MouseButton, flags InputFlags) bool {
	panic("Android SDK")
}
func InternalIsMouseClickedInputFlagsV(button MouseButton, flags InputFlags, owner_id ID) bool {
	panic("Android SDK")
}
func InternalIsMouseDoubleClickedID(button MouseButton, owner_id ID) bool { panic("Android SDK") }
func InternalIsMouseDownID(button MouseButton, owner_id ID) bool          { panic("Android SDK") }
func InternalIsMouseDragPastThreshold(button MouseButton) bool            { panic("Android SDK") }
func InternalIsMouseDragPastThresholdV(button MouseButton, lock_threshold float32) bool {
	panic("Android SDK")
}
func InternalIsMouseKey(key Key) bool                                { panic("Android SDK") }
func InternalIsMouseReleasedID(button MouseButton, owner_id ID) bool { panic("Android SDK") }
func InternalIsNamedKey(key Key) bool                                { panic("Android SDK") }
func InternalIsNamedKeyOrMod(key Key) bool                           { panic("Android SDK") }
func InternalIsPopupOpenID(id ID, popup_flags PopupFlags) bool       { panic("Android SDK") }
func InternalIsWindowAbove(potential_above *Window, potential_below *Window) bool {
	panic("Android SDK")
}
func InternalIsWindowChildOf(window *Window, potential_parent *Window, popup_hierarchy bool, dock_hierarchy bool) bool {
	panic("Android SDK")
}
func InternalIsWindowContentHoverable(window *Window) bool                      { panic("Android SDK") }
func InternalIsWindowContentHoverableV(window *Window, flags HoveredFlags) bool { panic("Android SDK") }
func InternalIsWindowNavFocusable(window *Window) bool                          { panic("Android SDK") }
func InternalIsWindowWithinBeginStackOf(window *Window, potential_parent *Window) bool {
	panic("Android SDK")
}
func InternalItemAdd(bb Rect, id ID) bool                                       { panic("Android SDK") }
func InternalItemAddV(bb Rect, id ID, nav_bb *Rect, extra_flags ItemFlags) bool { panic("Android SDK") }
func InternalItemFlags() ItemFlags                                              { panic("Android SDK") }
func InternalItemHoverable(bb Rect, id ID, item_flags ItemFlags) bool           { panic("Android SDK") }
func InternalItemSizeRect(bb Rect)                                              { panic("Android SDK") }
func InternalItemSizeRectV(bb Rect, text_baseline_y float32)                    { panic("Android SDK") }
func InternalItemSizeVec2(size Vec2)                                            { panic("Android SDK") }
func InternalItemSizeVec2V(size Vec2, text_baseline_y float32)                  { panic("Android SDK") }
func InternalItemStatusFlags() ItemStatusFlags                                  { panic("Android SDK") }
func InternalKeepAliveID(id ID)                                                 { panic("Android SDK") }
func InternalKeyChordName(key_chord KeyChord) string                            { panic("Android SDK") }
func InternalKeyDataContextPtr(ctx *Context, key Key) *KeyData                  { panic("Android SDK") }
func InternalKeyDataKey(key Key) *KeyData                                       { panic("Android SDK") }
func InternalKeyMagnitude2d(key_left Key, key_right Key, key_up Key, key_down Key) Vec2 {
	panic("Android SDK")
}
func InternalKeyOwner(key Key) ID                                               { panic("Android SDK") }
func InternalKeyOwnerData(ctx *Context, key Key) *KeyOwnerData                  { panic("Android SDK") }
func InternalListClipperRangeFromIndices(min int32, max int32) ListClipperRange { panic("Android SDK") }
func InternalListClipperRangeFromPositions(y1 float32, y2 float32, off_min int32, off_max int32) ListClipperRange {
	panic("Android SDK")
}
func InternalLocalizeGetMsg(key LocKey) string                       { panic("Android SDK") }
func InternalLocalizeRegisterEntries(entries *LocEntry, count int32) { panic("Android SDK") }
func InternalLogBegin(flags LogFlags, auto_open_depth int32)         { panic("Android SDK") }
func InternalLogRenderedText(ref_pos *Vec2, text string)             { panic("Android SDK") }
func InternalLogRenderedTextV(ref_pos *Vec2, text string)            { panic("Android SDK") }
func InternalLogSetNextTextDecoration(prefix string, suffix string)  { panic("Android SDK") }
func InternalLogToBuffer()                                           { panic("Android SDK") }
func InternalLogToBufferV(auto_open_depth int32)                     { panic("Android SDK") }
func InternalMarkIniSettingsDirty()                                  { panic("Android SDK") }
func InternalMarkIniSettingsDirtyWindowPtr(window *Window)           { panic("Android SDK") }
func InternalMarkItemEdited(id ID)                                   { panic("Android SDK") }
func InternalMenuItemEx(label string, icon string) bool              { panic("Android SDK") }
func InternalMenuItemExV(label string, icon string, shortcut string, selected bool, enabled bool) bool {
	panic("Android SDK")
}
func InternalMouseButtonToKey(button MouseButton) Key                     { panic("Android SDK") }
func InternalMultiSelectAddSetAll(ms *MultiSelectTempData, selected bool) { panic("Android SDK") }
func InternalMultiSelectAddSetRange(ms *MultiSelectTempData, selected bool, range_dir int32, first_item SelectionUserData, last_item SelectionUserData) {
	panic("Android SDK")
}
func InternalMultiSelectItemFooter(id ID, p_selected *bool, p_pressed *bool) { panic("Android SDK") }
func InternalMultiSelectItemHeader(id ID, p_selected *bool, p_button_flags *ButtonFlags) {
	panic("Android SDK")
}
func InternalMultiSelectState(id ID) *MultiSelectState        { panic("Android SDK") }
func InternalNavClearPreferredPosForAxis(axis Axis)           { panic("Android SDK") }
func InternalNavHighlightActivated(id ID)                     { panic("Android SDK") }
func InternalNavInitRequestApplyResult()                      { panic("Android SDK") }
func InternalNavInitWindow(window *Window, force_reinit bool) { panic("Android SDK") }
func InternalNavMoveRequestApplyResult()                      { panic("Android SDK") }
func InternalNavMoveRequestButNoResultYet() bool              { panic("Android SDK") }
func InternalNavMoveRequestCancel()                           { panic("Android SDK") }
func InternalNavMoveRequestForward(move_dir Dir, clip_dir Dir, move_flags NavMoveFlags, scroll_flags ScrollFlags) {
	panic("Android SDK")
}
func InternalNavMoveRequestResolveWithLastItem(result *NavItemData) { panic("Android SDK") }
func InternalNavMoveRequestResolveWithPastTreeNode(result *NavItemData, tree_node_data *TreeNodeStackData) {
	panic("Android SDK")
}
func InternalNavMoveRequestSubmit(move_dir Dir, clip_dir Dir, move_flags NavMoveFlags, scroll_flags ScrollFlags) {
	panic("Android SDK")
}
func InternalNavMoveRequestTryWrapping(window *Window, move_flags NavMoveFlags) { panic("Android SDK") }
func InternalNavTweakPressedAmount(axis Axis) float32                           { panic("Android SDK") }
func InternalNavUpdateCurrentWindowIsScrollPushableX()                          { panic("Android SDK") }
func InternalNewBoxSelectState() *BoxSelectState                                { panic("Android SDK") }
func InternalNewComboPreviewData() *ComboPreviewData                            { panic("Android SDK") }
func InternalNewContext(shared_font_atlas *FontAtlas) *Context                  { panic("Android SDK") }
func InternalNewContextHook() *ContextHook                                      { panic("Android SDK") }
func InternalNewDebugAllocInfo() *DebugAllocInfo                                { panic("Android SDK") }
func InternalNewDockContext() *DockContext                                      { panic("Android SDK") }
func InternalNewDockNode(id ID) *DockNode                                       { panic("Android SDK") }
func InternalNewDrawDataBuilder() *DrawDataBuilder                              { panic("Android SDK") }
func InternalNewDrawListSharedData() *DrawListSharedData                        { panic("Android SDK") }
func InternalNewErrorRecoveryState() *ErrorRecoveryState                        { panic("Android SDK") }
func InternalNewFontAtlasBuilder() *FontAtlasBuilder                            { panic("Android SDK") }
func InternalNewFontLoader() *FontLoader                                        { panic("Android SDK") }
func InternalNewIDStackTool() *IDStackTool                                      { panic("Android SDK") }
func InternalNewInputEvent() *InputEvent                                        { panic("Android SDK") }
func InternalNewInputTextDeactivatedState() *InputTextDeactivatedState          { panic("Android SDK") }
func InternalNewInputTextState() *InputTextState                                { panic("Android SDK") }
func InternalNewKeyOwnerData() *KeyOwnerData                                    { panic("Android SDK") }
func InternalNewKeyRoutingData() *KeyRoutingData                                { panic("Android SDK") }
func InternalNewKeyRoutingTable() *KeyRoutingTable                              { panic("Android SDK") }
func InternalNewLastItemData() *LastItemData                                    { panic("Android SDK") }
func InternalNewListClipperData() *ListClipperData                              { panic("Android SDK") }
func InternalNewMenuColumns() *MenuColumns                                      { panic("Android SDK") }
func InternalNewMultiSelectState() *MultiSelectState                            { panic("Android SDK") }
func InternalNewMultiSelectTempData() *MultiSelectTempData                      { panic("Android SDK") }
func InternalNewNavItemData() *NavItemData                                      { panic("Android SDK") }
func InternalNewNextItemData() *NextItemData                                    { panic("Android SDK") }
func InternalNewNextWindowData() *NextWindowData                                { panic("Android SDK") }
func InternalNewOldColumnData() *OldColumnData                                  { panic("Android SDK") }
func InternalNewOldColumns() *OldColumns                                        { panic("Android SDK") }
func InternalNewPopupData() *PopupData                                          { panic("Android SDK") }
func InternalNewPtrOrIndexInt(index int32) *PtrOrIndex                          { panic("Android SDK") }
func InternalNewPtrOrIndexPtr(ptr uintptr) *PtrOrIndex                          { panic("Android SDK") }
func InternalNewSettingsHandler() *SettingsHandler                              { panic("Android SDK") }
func InternalNewStackLevelInfo() *StackLevelInfo                                { panic("Android SDK") }
func InternalNewStyleModFloat(idx StyleVar, v float32) *StyleMod                { panic("Android SDK") }
func InternalNewStyleModInt(idx StyleVar, v int32) *StyleMod                    { panic("Android SDK") }
func InternalNewStyleModVec2(idx StyleVar, v Vec2) *StyleMod                    { panic("Android SDK") }
func InternalNewTabBar() *TabBar                                                { panic("Android SDK") }
func InternalNewTabItem() *TabItem                                              { panic("Android SDK") }
func InternalNewTable() *Table                                                  { panic("Android SDK") }
func InternalNewTableColumn() *TableColumn                                      { panic("Android SDK") }
func InternalNewTableColumnSettings() *TableColumnSettings                      { panic("Android SDK") }
func InternalNewTableInstanceData() *TableInstanceData                          { panic("Android SDK") }
func InternalNewTableSettings() *TableSettings                                  { panic("Android SDK") }
func InternalNewTableTempData() *TableTempData                                  { panic("Android SDK") }
func InternalNewTypingSelectState() *TypingSelectState                          { panic("Android SDK") }
func InternalNewVec1Float(_x float32) *Vec1                                     { panic("Android SDK") }
func InternalNewVec1Nil() *Vec1                                                 { panic("Android SDK") }
func InternalNewVec2iInt(_x int32, _y int32) *Vec2i                             { panic("Android SDK") }
func InternalNewVec2iNil() *Vec2i                                               { panic("Android SDK") }
func InternalNewViewportP() *ViewportP                                          { panic("Android SDK") }
func InternalNewWindow(context *Context, name string) *Window                   { panic("Android SDK") }
func InternalNewWindowSettings() *WindowSettings                                { panic("Android SDK") }
func InternalOpenPopupEx(id ID)                                                 { panic("Android SDK") }
func InternalOpenPopupExV(id ID, popup_flags PopupFlags)                        { panic("Android SDK") }
func InternalPlatformIOContextPtr(ctx *Context) *PlatformIO                     { panic("Android SDK") }
func InternalPopColumnsBackground()                                             { panic("Android SDK") }
func InternalPopFocusScope()                                                    { panic("Android SDK") }
func InternalPopPasswordFont()                                                  { panic("Android SDK") }
func InternalPopupAllowedExtentRect(window *Window) Rect                        { panic("Android SDK") }
func InternalPushColumnClipRect(column_index int32)                             { panic("Android SDK") }
func InternalPushColumnsBackground()                                            { panic("Android SDK") }
func InternalPushFocusScope(id ID)                                              { panic("Android SDK") }
func InternalPushMultiItemsWidths(components int32, width_full float32)         { panic("Android SDK") }
func InternalPushOverrideID(id ID)                                              { panic("Android SDK") }
func InternalPushPasswordFont()                                                 { panic("Android SDK") }
func InternalRegisterFontAtlas(atlas *FontAtlas)                                { panic("Android SDK") }
func InternalRegisterUserTexture(tex *TextureData)                              { panic("Android SDK") }
func InternalRemoveContextHook(context *Context, hook_to_remove ID)             { panic("Android SDK") }
func InternalRemoveSettingsHandler(type_name string)                            { panic("Android SDK") }
func InternalRenderArrow(draw_list *DrawList, pos Vec2, col uint32, dir Dir)    { panic("Android SDK") }
func InternalRenderArrowDockMenu(draw_list *DrawList, p_min Vec2, sz float32, col uint32) {
	panic("Android SDK")
}
func InternalRenderArrowPointingAt(draw_list *DrawList, pos Vec2, half_sz Vec2, direction Dir, col uint32) {
	panic("Android SDK")
}
func InternalRenderArrowV(draw_list *DrawList, pos Vec2, col uint32, dir Dir, scale float32) {
	panic("Android SDK")
}
func InternalRenderBullet(draw_list *DrawList, pos Vec2, col uint32) { panic("Android SDK") }
func InternalRenderCheckMark(draw_list *DrawList, pos Vec2, col uint32, sz float32) {
	panic("Android SDK")
}
func InternalRenderColorRectWithAlphaCheckerboard(draw_list *DrawList, p_min Vec2, p_max Vec2, fill_col uint32, grid_step float32, grid_off Vec2) {
	panic("Android SDK")
}
func InternalRenderColorRectWithAlphaCheckerboardV(draw_list *DrawList, p_min Vec2, p_max Vec2, fill_col uint32, grid_step float32, grid_off Vec2, rounding float32, flags DrawFlags) {
	panic("Android SDK")
}
func InternalRenderDragDropTargetRectEx(draw_list *DrawList, bb Rect)     { panic("Android SDK") }
func InternalRenderDragDropTargetRectForItem(bb Rect)                     { panic("Android SDK") }
func InternalRenderFrame(p_min Vec2, p_max Vec2, fill_col uint32)         { panic("Android SDK") }
func InternalRenderFrameBorder(p_min Vec2, p_max Vec2)                    { panic("Android SDK") }
func InternalRenderFrameBorderV(p_min Vec2, p_max Vec2, rounding float32) { panic("Android SDK") }
func InternalRenderFrameV(p_min Vec2, p_max Vec2, fill_col uint32, borders bool, rounding float32) {
	panic("Android SDK")
}
func InternalRenderMouseCursor(pos Vec2, scale float32, mouse_cursor MouseCursor, col_fill uint32, col_border uint32, col_shadow uint32) {
	panic("Android SDK")
}
func InternalRenderNavCursor(bb Rect, id ID)                              { panic("Android SDK") }
func InternalRenderNavCursorV(bb Rect, id ID, flags NavRenderCursorFlags) { panic("Android SDK") }
func InternalRenderRectFilledRangeH(draw_list *DrawList, rect Rect, col uint32, x_start_norm float32, x_end_norm float32, rounding float32) {
	panic("Android SDK")
}
func InternalRenderRectFilledWithHole(draw_list *DrawList, outer Rect, inner Rect, col uint32, rounding float32) {
	panic("Android SDK")
}
func InternalRenderText(pos Vec2, text string) { panic("Android SDK") }
func InternalRenderTextClipped(pos_min Vec2, pos_max Vec2, text string, text_size_if_known *Vec2) {
	panic("Android SDK")
}
func InternalRenderTextClippedEx(draw_list *DrawList, pos_min Vec2, pos_max Vec2, text string, text_size_if_known *Vec2) {
	panic("Android SDK")
}
func InternalRenderTextClippedExV(draw_list *DrawList, pos_min Vec2, pos_max Vec2, text string, text_size_if_known *Vec2, align Vec2, clip_rect *Rect) {
	panic("Android SDK")
}
func InternalRenderTextClippedV(pos_min Vec2, pos_max Vec2, text string, text_size_if_known *Vec2, align Vec2, clip_rect *Rect) {
	panic("Android SDK")
}
func InternalRenderTextEllipsis(draw_list *DrawList, pos_min Vec2, pos_max Vec2, ellipsis_max_x float32, text string, text_size_if_known *Vec2) {
	panic("Android SDK")
}
func InternalRenderTextV(pos Vec2, text string, hide_text_after_hash bool)      { panic("Android SDK") }
func InternalRenderTextWrapped(pos Vec2, text string, wrap_width float32)       { panic("Android SDK") }
func InternalRoundedFontSize(size float32) float32                              { panic("Android SDK") }
func InternalScaleWindowsInViewport(viewport *ViewportP, scale float32)         { panic("Android SDK") }
func InternalScrollToBringRectIntoView(window *Window, rect Rect)               { panic("Android SDK") }
func InternalScrollToItem()                                                     { panic("Android SDK") }
func InternalScrollToItemV(flags ScrollFlags)                                   { panic("Android SDK") }
func InternalScrollToRect(window *Window, rect Rect)                            { panic("Android SDK") }
func InternalScrollToRectEx(window *Window, rect Rect) Vec2                     { panic("Android SDK") }
func InternalScrollToRectExV(window *Window, rect Rect, flags ScrollFlags) Vec2 { panic("Android SDK") }
func InternalScrollToRectV(window *Window, rect Rect, flags ScrollFlags)        { panic("Android SDK") }
func InternalScrollbar(axis Axis)                                               { panic("Android SDK") }
func InternalScrollbarEx(bb Rect, id ID, axis Axis, p_scroll_v *int64, avail_v int64, contents_v int64) bool {
	panic("Android SDK")
}
func InternalScrollbarExV(bb Rect, id ID, axis Axis, p_scroll_v *int64, avail_v int64, contents_v int64, draw_rounding_flags DrawFlags) bool {
	panic("Android SDK")
}
func InternalSeparatorEx(flags SeparatorFlags)                     { panic("Android SDK") }
func InternalSeparatorExV(flags SeparatorFlags, thickness float32) { panic("Android SDK") }
func InternalSeparatorTextEx(id ID, label string, label_end string, extra_width float32) {
	panic("Android SDK")
}
func InternalSetActiveID(id ID, window *Window) { panic("Android SDK") }
func InternalSetActiveIdUsingAllKeyboardKeys()  { panic("Android SDK") }
func InternalSetCurrentFont(font *Font, font_size_before_scaling float32, font_size_after_scaling float32) {
	panic("Android SDK")
}
func InternalSetCurrentViewport(window *Window, viewport *ViewportP) { panic("Android SDK") }
func InternalSetFocusID(id ID, window *Window)                       { panic("Android SDK") }
func InternalSetFontRasterizerDensity(rasterizer_density float32)    { panic("Android SDK") }
func InternalSetHoveredID(id ID)                                     { panic("Android SDK") }
func InternalSetItemKeyOwnerInputFlags(key Key, flags InputFlags)    { panic("Android SDK") }
func InternalSetKeyOwner(key Key, owner_id ID)                       { panic("Android SDK") }
func InternalSetKeyOwnerV(key Key, owner_id ID, flags InputFlags)    { panic("Android SDK") }
func InternalSetKeyOwnersForKeyChord(key KeyChord, owner_id ID)      { panic("Android SDK") }
func InternalSetKeyOwnersForKeyChordV(key KeyChord, owner_id ID, flags InputFlags) {
	panic("Android SDK")
}
func InternalSetLastItemData(item_id ID, item_flags ItemFlags, status_flags ItemStatusFlags, item_rect Rect) {
	panic("Android SDK")
}
func InternalSetNavCursorVisibleAfterMove()      { panic("Android SDK") }
func InternalSetNavFocusScope(focus_scope_id ID) { panic("Android SDK") }
func InternalSetNavID(id ID, nav_layer NavLayer, focus_scope_id ID, rect_rel Rect) {
	panic("Android SDK")
}
func InternalSetNavWindow(window *Window)                          { panic("Android SDK") }
func InternalSetNextItemRefVal(data_type DataType, p_data uintptr) { panic("Android SDK") }
func InternalSetNextWindowRefreshPolicy(flags WindowRefreshFlags)  { panic("Android SDK") }
func InternalSetScrollFromPosXWindowPtr(window *Window, local_x float32, center_x_ratio float32) {
	panic("Android SDK")
}
func InternalSetScrollFromPosYWindowPtr(window *Window, local_y float32, center_y_ratio float32) {
	panic("Android SDK")
}
func InternalSetScrollXWindowPtr(window *Window, scroll_x float32) { panic("Android SDK") }
func InternalSetScrollYWindowPtr(window *Window, scroll_y float32) { panic("Android SDK") }
func InternalSetShortcutRouting(key_chord KeyChord, flags InputFlags, owner_id ID) bool {
	panic("Android SDK")
}
func InternalSetWindowClipRectBeforeSetChannel(window *Window, clip_rect Rect) { panic("Android SDK") }
func InternalSetWindowCollapsedWindowPtr(window *Window, collapsed bool)       { panic("Android SDK") }
func InternalSetWindowCollapsedWindowPtrV(window *Window, collapsed bool, cond Cond) {
	panic("Android SDK")
}
func InternalSetWindowDock(window *Window, dock_id ID, cond Cond)       { panic("Android SDK") }
func InternalSetWindowHiddenAndSkipItemsForCurrentFrame(window *Window) { panic("Android SDK") }
func InternalSetWindowHitTestHole(window *Window, pos Vec2, size Vec2)  { panic("Android SDK") }
func InternalSetWindowParentWindowForFocusRoute(window *Window, parent_window *Window) {
	panic("Android SDK")
}
func InternalSetWindowPosWindowPtr(window *Window, pos Vec2)               { panic("Android SDK") }
func InternalSetWindowPosWindowPtrV(window *Window, pos Vec2, cond Cond)   { panic("Android SDK") }
func InternalSetWindowSizeWindowPtr(window *Window, size Vec2)             { panic("Android SDK") }
func InternalSetWindowSizeWindowPtrV(window *Window, size Vec2, cond Cond) { panic("Android SDK") }
func InternalSetWindowViewport(window *Window, viewport *ViewportP)        { panic("Android SDK") }
func InternalShadeVertsLinearColorGradientKeepAlpha(draw_list *DrawList, vert_start_idx int32, vert_end_idx int32, gradient_p0 Vec2, gradient_p1 Vec2, col0 uint32, col1 uint32) {
	panic("Android SDK")
}
func InternalShadeVertsLinearUV(draw_list *DrawList, vert_start_idx int32, vert_end_idx int32, a Vec2, b Vec2, uv_a Vec2, uv_b Vec2, clamp bool) {
	panic("Android SDK")
}
func InternalShadeVertsTransformPos(draw_list *DrawList, vert_start_idx int32, vert_end_idx int32, pivot_in Vec2, cos_a float32, sin_a float32, pivot_out Vec2) {
	panic("Android SDK")
}
func InternalShortcutID(key_chord KeyChord, flags InputFlags, owner_id ID) bool { panic("Android SDK") }
func InternalShortcutRoutingData(key_chord KeyChord) *KeyRoutingData            { panic("Android SDK") }
func InternalShowFontAtlas(atlas *FontAtlas)                                    { panic("Android SDK") }
func InternalShrinkWidths(items *ShrinkWidthItem, count int32, width_excess float32, width_min float32) {
	panic("Android SDK")
}
func InternalShutdown() { panic("Android SDK") }
func InternalSliderBehavior(bb Rect, id ID, data_type DataType, p_v uintptr, p_min uintptr, p_max uintptr, format string, flags SliderFlags, out_grab_bb *Rect) bool {
	panic("Android SDK")
}
func InternalSplitterBehavior(bb Rect, id ID, axis Axis, size1 *float32, size2 *float32, min_size1 float32, min_size2 float32) bool {
	panic("Android SDK")
}
func InternalSplitterBehaviorV(bb Rect, id ID, axis Axis, size1 *float32, size2 *float32, min_size1 float32, min_size2 float32, hover_extend float32, hover_visibility_delay float32, bg_col uint32) bool {
	panic("Android SDK")
}
func InternalStartMouseMovingWindow(window *Window) { panic("Android SDK") }
func InternalStartMouseMovingWindowOrNode(window *Window, node *DockNode, undock bool) {
	panic("Android SDK")
}
func InternalStopMouseMovingWindow()                  { panic("Android SDK") }
func InternalStyleVarInfo(idx StyleVar) *StyleVarInfo { panic("Android SDK") }
func InternalTabBarAddTab(tab_bar *TabBar, tab_flags TabItemFlags, window *Window) {
	panic("Android SDK")
}
func InternalTabBarCloseTab(tab_bar *TabBar, tab *TabItem) { panic("Android SDK") }
func InternalTabBarFindByID(id ID) *TabBar                 { panic("Android SDK") }
func InternalTabBarFindMostRecentlySelectedTabForActiveWindow(tab_bar *TabBar) *TabItem {
	panic("Android SDK")
}
func InternalTabBarFindTabByID(tab_bar *TabBar, tab_id ID) *TabItem          { panic("Android SDK") }
func InternalTabBarFindTabByOrder(tab_bar *TabBar, order int32) *TabItem     { panic("Android SDK") }
func InternalTabBarGetCurrentTab(tab_bar *TabBar) *TabItem                   { panic("Android SDK") }
func InternalTabBarGetTabName(tab_bar *TabBar, tab *TabItem) string          { panic("Android SDK") }
func InternalTabBarGetTabOrder(tab_bar *TabBar, tab *TabItem) int32          { panic("Android SDK") }
func InternalTabBarProcessReorder(tab_bar *TabBar) bool                      { panic("Android SDK") }
func InternalTabBarQueueFocusStr(tab_bar *TabBar, tab_name string)           { panic("Android SDK") }
func InternalTabBarQueueFocusTabItemPtr(tab_bar *TabBar, tab *TabItem)       { panic("Android SDK") }
func InternalTabBarQueueReorder(tab_bar *TabBar, tab *TabItem, offset int32) { panic("Android SDK") }
func InternalTabBarQueueReorderFromMousePos(tab_bar *TabBar, tab *TabItem, mouse_pos Vec2) {
	panic("Android SDK")
}
func InternalTabBarRemove(tab_bar *TabBar)               { panic("Android SDK") }
func InternalTabBarRemoveTab(tab_bar *TabBar, tab_id ID) { panic("Android SDK") }
func InternalTabItemBackground(draw_list *DrawList, bb Rect, flags TabItemFlags, col uint32) {
	panic("Android SDK")
}
func InternalTabItemCalcSizeStr(label string, has_close_button_or_unsaved_marker bool) Vec2 {
	panic("Android SDK")
}
func InternalTabItemCalcSizeWindowPtr(window *Window) Vec2 { panic("Android SDK") }
func InternalTabItemEx(tab_bar *TabBar, label string, p_open *bool, flags TabItemFlags, docked_window *Window) bool {
	panic("Android SDK")
}
func InternalTabItemLabelAndCloseButton(draw_list *DrawList, bb Rect, flags TabItemFlags, frame_padding Vec2, label string, tab_id ID, close_button_id ID, is_contents_visible bool, out_just_closed *bool, out_text_clipped *bool) {
	panic("Android SDK")
}
func InternalTabItemSpacing(str_id string, flags TabItemFlags, width float32) { panic("Android SDK") }
func InternalTableAngledHeadersRowEx(row_id ID, angle float32, max_label_width float32, data *TableHeaderData, data_count int32) {
	panic("Android SDK")
}
func InternalTableBeginApplyRequests(table *Table)                         { panic("Android SDK") }
func InternalTableBeginCell(table *Table, column_n int32)                  { panic("Android SDK") }
func InternalTableBeginContextMenuPopup(table *Table) bool                 { panic("Android SDK") }
func InternalTableBeginInitMemory(table *Table, columns_count int32)       { panic("Android SDK") }
func InternalTableBeginRow(table *Table)                                   { panic("Android SDK") }
func InternalTableCalcMaxColumnWidth(table *Table, column_n int32) float32 { panic("Android SDK") }
func InternalTableDrawBorders(table *Table)                                { panic("Android SDK") }
func InternalTableDrawDefaultContextMenu(table *Table, flags_for_section_to_display TableFlags) {
	panic("Android SDK")
}
func InternalTableEndCell(table *Table)                                     { panic("Android SDK") }
func InternalTableEndRow(table *Table)                                      { panic("Android SDK") }
func InternalTableFindByID(id ID) *Table                                    { panic("Android SDK") }
func InternalTableFixColumnSortDirection(table *Table, column *TableColumn) { panic("Android SDK") }
func InternalTableGcCompactSettings()                                       { panic("Android SDK") }
func InternalTableGcCompactTransientBuffersTablePtr(table *Table)           { panic("Android SDK") }
func InternalTableGcCompactTransientBuffersTableTempDataPtr(table *TableTempData) {
	panic("Android SDK")
}
func InternalTableGetBoundSettings(table *Table) *TableSettings                 { panic("Android SDK") }
func InternalTableGetCellBgRect(table *Table, column_n int32) Rect              { panic("Android SDK") }
func InternalTableGetColumnNameTablePtr(table *Table, column_n int32) string    { panic("Android SDK") }
func InternalTableGetColumnNextSortDirection(column *TableColumn) SortDirection { panic("Android SDK") }
func InternalTableGetColumnResizeID(table *Table, column_n int32) ID            { panic("Android SDK") }
func InternalTableGetColumnResizeIDV(table *Table, column_n int32, instance_no int32) ID {
	panic("Android SDK")
}
func InternalTableGetColumnWidthAuto(table *Table, column *TableColumn) float32 { panic("Android SDK") }
func InternalTableGetHeaderAngledMaxLabelWidth() float32                        { panic("Android SDK") }
func InternalTableGetHeaderRowHeight() float32                                  { panic("Android SDK") }
func InternalTableGetHoveredRow() int32                                         { panic("Android SDK") }
func InternalTableGetInstanceData(table *Table, instance_no int32) *TableInstanceData {
	panic("Android SDK")
}
func InternalTableGetInstanceID(table *Table, instance_no int32) ID { panic("Android SDK") }
func InternalTableLoadSettings(table *Table)                        { panic("Android SDK") }
func InternalTableMergeDrawChannels(table *Table)                   { panic("Android SDK") }
func InternalTableOpenContextMenu()                                 { panic("Android SDK") }
func InternalTableOpenContextMenuV(column_n int32)                  { panic("Android SDK") }
func InternalTablePopBackgroundChannel()                            { panic("Android SDK") }
func InternalTablePopColumnChannel()                                { panic("Android SDK") }
func InternalTablePushBackgroundChannel()                           { panic("Android SDK") }
func InternalTablePushColumnChannel(column_n int32)                 { panic("Android SDK") }
func InternalTableRemove(table *Table)                              { panic("Android SDK") }
func InternalTableResetSettings(table *Table)                       { panic("Android SDK") }
func InternalTableSaveSettings(table *Table)                        { panic("Android SDK") }
func InternalTableSetColumnSortDirection(column_n int32, sort_direction SortDirection, append_to_sort_specs bool) {
	panic("Android SDK")
}
func InternalTableSetColumnWidth(column_n int32, width float32)             { panic("Android SDK") }
func InternalTableSetColumnWidthAutoAll(table *Table)                       { panic("Android SDK") }
func InternalTableSetColumnWidthAutoSingle(table *Table, column_n int32)    { panic("Android SDK") }
func InternalTableSettingsAddSettingsHandler()                              { panic("Android SDK") }
func InternalTableSettingsCreate(id ID, columns_count int32) *TableSettings { panic("Android SDK") }
func InternalTableSettingsFindByID(id ID) *TableSettings                    { panic("Android SDK") }
func InternalTableSetupDrawChannels(table *Table)                           { panic("Android SDK") }
func InternalTableSortSpecsBuild(table *Table)                              { panic("Android SDK") }
func InternalTableSortSpecsSanitize(table *Table)                           { panic("Android SDK") }
func InternalTableUpdateBorders(table *Table)                               { panic("Android SDK") }
func InternalTableUpdateColumnsWeightFromWidth(table *Table)                { panic("Android SDK") }
func InternalTableUpdateLayout(table *Table)                                { panic("Android SDK") }
func InternalTeleportMousePos(pos Vec2)                                     { panic("Android SDK") }
func InternalTempInputIsActive(id ID) bool                                  { panic("Android SDK") }
func InternalTempInputScalar(bb Rect, id ID, label string, data_type DataType, p_data uintptr, format string) bool {
	panic("Android SDK")
}
func InternalTempInputScalarV(bb Rect, id ID, label string, data_type DataType, p_data uintptr, format string, p_clamp_min uintptr, p_clamp_max uintptr) bool {
	panic("Android SDK")
}
func InternalTempInputText(bb Rect, id ID, label string, buf string, buf_size int32, flags InputTextFlags) bool {
	panic("Android SDK")
}
func InternalTestKeyOwner(key Key, owner_id ID) bool                   { panic("Android SDK") }
func InternalTestShortcutRouting(key_chord KeyChord, owner_id ID) bool { panic("Android SDK") }
func InternalTextAligned(align_x float32, size_x float32, fmt string)  { panic("Android SDK") }
func InternalTextEx(text string)                                       { panic("Android SDK") }
func InternalTextExV(text string, flags TextFlags)                     { panic("Android SDK") }
func InternalTopMostAndVisiblePopupModal() *Window                     { panic("Android SDK") }
func InternalTopMostPopupModal() *Window                               { panic("Android SDK") }
func InternalTranslateWindowsInViewport(viewport *ViewportP, old_pos Vec2, new_pos Vec2, old_size Vec2, new_size Vec2) {
	panic("Android SDK")
}
func InternalTreeNodeBehavior(id ID, flags TreeNodeFlags, label string) bool { panic("Android SDK") }
func InternalTreeNodeBehaviorV(id ID, flags TreeNodeFlags, label string, label_end string) bool {
	panic("Android SDK")
}
func InternalTreeNodeDrawLineToChildNode(target_pos Vec2)                    { panic("Android SDK") }
func InternalTreeNodeDrawLineToTreePop(data *TreeNodeStackData)              { panic("Android SDK") }
func InternalTreeNodeGetOpen(storage_id ID) bool                             { panic("Android SDK") }
func InternalTreeNodeSetOpen(storage_id ID, open bool)                       { panic("Android SDK") }
func InternalTreeNodeUpdateNextOpen(storage_id ID, flags TreeNodeFlags) bool { panic("Android SDK") }
func InternalTreePushOverrideID(id ID)                                       { panic("Android SDK") }
func InternalTypematicRepeatRate(flags InputFlags, repeat_delay *float32, repeat_rate *float32) {
	panic("Android SDK")
}
func InternalTypingSelectRequest() *TypingSelectRequest                         { panic("Android SDK") }
func InternalTypingSelectRequestV(flags TypingSelectFlags) *TypingSelectRequest { panic("Android SDK") }
func InternalUnregisterFontAtlas(atlas *FontAtlas)                              { panic("Android SDK") }
func InternalUnregisterUserTexture(tex *TextureData)                            { panic("Android SDK") }
func InternalUpdateCurrentFontSize(restore_font_size_after_scaling float32)     { panic("Android SDK") }
func InternalUpdateHoveredWindowAndCaptureFlags(mouse_pos Vec2)                 { panic("Android SDK") }
func InternalUpdateInputEvents(trickle_fast_inputs bool)                        { panic("Android SDK") }
func InternalUpdateMouseMovingWindowEndFrame()                                  { panic("Android SDK") }
func InternalUpdateMouseMovingWindowNewFrame()                                  { panic("Android SDK") }
func InternalUpdateWindowParentAndRootLinks(window *Window, flags WindowFlags, parent_window *Window) {
	panic("Android SDK")
}
func InternalUpdateWindowSkipRefresh(window *Window)                      { panic("Android SDK") }
func InternalViewportPlatformMonitor(viewport *Viewport) *PlatformMonitor { panic("Android SDK") }
func InternalWindowAlwaysWantOwnTabBar(window *Window) bool               { panic("Android SDK") }
func InternalWindowDockNode() *DockNode                                   { panic("Android SDK") }
func InternalWindowPosAbsToRel(window *Window, p Vec2) Vec2               { panic("Android SDK") }
func InternalWindowPosRelToAbs(window *Window, p Vec2) Vec2               { panic("Android SDK") }
func InternalWindowRectAbsToRel(window *Window, r Rect) Rect              { panic("Android SDK") }
func InternalWindowRectRelToAbs(window *Window, r Rect) Rect              { panic("Android SDK") }
func InternalWindowResizeBorderID(window *Window, dir Dir) ID             { panic("Android SDK") }
func InternalWindowResizeCornerID(window *Window, n int32) ID             { panic("Android SDK") }
func InternalWindowScrollbarID(window *Window, axis Axis) ID              { panic("Android SDK") }
func InternalWindowScrollbarRect(window *Window, axis Axis) Rect          { panic("Android SDK") }
func InvisibleButton(str_id string, size Vec2) bool                       { panic("Android SDK") }
func InvisibleButtonV(str_id string, size Vec2, flags ButtonFlags) bool   { panic("Android SDK") }
func IsAnyItemActive() bool                                               { panic("Android SDK") }
func IsAnyItemFocused() bool                                              { panic("Android SDK") }
func IsAnyItemHovered() bool                                              { panic("Android SDK") }
func IsAnyMouseDown() bool                                                { panic("Android SDK") }
func IsItemActivated() bool                                               { panic("Android SDK") }
func IsItemActive() bool                                                  { panic("Android SDK") }
func IsItemClicked() bool                                                 { panic("Android SDK") }
func IsItemClickedV(mouse_button MouseButton) bool                        { panic("Android SDK") }
func IsItemDeactivated() bool                                             { panic("Android SDK") }
func IsItemDeactivatedAfterEdit() bool                                    { panic("Android SDK") }
func IsItemEdited() bool                                                  { panic("Android SDK") }
func IsItemFocused() bool                                                 { panic("Android SDK") }
func IsItemHovered() bool                                                 { panic("Android SDK") }
func IsItemHoveredV(flags HoveredFlags) bool                              { panic("Android SDK") }
func IsItemToggledOpen() bool                                             { panic("Android SDK") }
func IsItemToggledSelection() bool                                        { panic("Android SDK") }
func IsItemVisible() bool                                                 { panic("Android SDK") }
func IsKeyChordPressed(key_chord KeyChord) bool                           { panic("Android SDK") }
func IsKeyDown(key Key) bool                                              { panic("Android SDK") }
func IsKeyPressedBool(key Key) bool                                       { panic("Android SDK") }
func IsKeyPressedBoolV(key Key, repeat bool) bool                         { panic("Android SDK") }
func IsKeyReleased(key Key) bool                                          { panic("Android SDK") }
func IsMouseClickedBool(button MouseButton) bool                          { panic("Android SDK") }
func IsMouseClickedBoolV(button MouseButton, repeat bool) bool            { panic("Android SDK") }
func IsMouseDoubleClicked(button MouseButton) bool                        { panic("Android SDK") }
func IsMouseDown(button MouseButton) bool                                 { panic("Android SDK") }
func IsMouseDragging(button MouseButton) bool                             { panic("Android SDK") }
func IsMouseDraggingV(button MouseButton, lock_threshold float32) bool    { panic("Android SDK") }
func IsMouseHoveringRect(r_min Vec2, r_max Vec2) bool                     { panic("Android SDK") }
func IsMouseHoveringRectV(r_min Vec2, r_max Vec2, clip bool) bool         { panic("Android SDK") }
func IsMousePosValid() bool                                               { panic("Android SDK") }
func IsMousePosValidV(mouse_pos *Vec2) bool                               { panic("Android SDK") }
func IsMouseReleased(button MouseButton) bool                             { panic("Android SDK") }
func IsMouseReleasedWithDelay(button MouseButton, delay float32) bool     { panic("Android SDK") }
func IsPopupOpenStr(str_id string) bool                                   { panic("Android SDK") }
func IsPopupOpenStrV(str_id string, flags PopupFlags) bool                { panic("Android SDK") }
func IsRectVisible(size Vec2) bool                                        { panic("Android SDK") }
func IsRectVisibleVec2(rect_min Vec2, rect_max Vec2) bool                 { panic("Android SDK") }
func IsWindowAppearing() bool                                             { panic("Android SDK") }
func IsWindowCollapsed() bool                                             { panic("Android SDK") }
func IsWindowDocked() bool                                                { panic("Android SDK") }
func IsWindowFocused() bool                                               { panic("Android SDK") }
func IsWindowFocusedV(flags FocusedFlags) bool                            { panic("Android SDK") }
func IsWindowHovered() bool                                               { panic("Android SDK") }
func IsWindowHoveredV(flags HoveredFlags) bool                            { panic("Android SDK") }
func ItemID() ID                                                          { panic("Android SDK") }
func ItemRectMax() Vec2                                                   { panic("Android SDK") }
func ItemRectMin() Vec2                                                   { panic("Android SDK") }
func ItemRectSize() Vec2                                                  { panic("Android SDK") }
func (KeyData) SetDown(v bool)                                            { panic("Android SDK") }
func (KeyData) SetDownDuration(v float32)                                 { panic("Android SDK") }
func (KeyData) SetDownDurationPrev(v float32)                             { panic("Android SDK") }
func (KeyData) SetAnalogValue(v float32)                                  { panic("Android SDK") }
func (*KeyData) Down() bool                                               { panic("Android SDK") }
func (*KeyData) DownDuration() float32                                    { panic("Android SDK") }
func (*KeyData) DownDurationPrev() float32                                { panic("Android SDK") }
func (*KeyData) AnalogValue() float32                                     { panic("Android SDK") }
func KeyName(key Key) string                                              { panic("Android SDK") }
func (*KeyOwnerData) InternalDestroy()                                    { panic("Android SDK") }
func (KeyOwnerData) SetOwnerCurr(v ID)                                    { panic("Android SDK") }
func (KeyOwnerData) SetOwnerNext(v ID)                                    { panic("Android SDK") }
func (KeyOwnerData) SetLockThisFrame(v bool)                              { panic("Android SDK") }
func (KeyOwnerData) SetLockUntilRelease(v bool)                           { panic("Android SDK") }
func (*KeyOwnerData) OwnerCurr() ID                                       { panic("Android SDK") }
func (*KeyOwnerData) OwnerNext() ID                                       { panic("Android SDK") }
func (*KeyOwnerData) LockThisFrame() bool                                 { panic("Android SDK") }
func (*KeyOwnerData) LockUntilRelease() bool                              { panic("Android SDK") }
func KeyPressedAmount(key Key, repeat_delay float32, rate float32) int32  { panic("Android SDK") }
func (*KeyRoutingData) InternalDestroy()                                  { panic("Android SDK") }
func (KeyRoutingData) SetNextEntryIndex(v KeyRoutingIndex)                { panic("Android SDK") }
func (KeyRoutingData) SetMods(v uint16)                                   { panic("Android SDK") }
func (KeyRoutingData) SetRoutingCurrScore(v uint16)                       { panic("Android SDK") }
func (KeyRoutingData) SetRoutingNextScore(v uint16)                       { panic("Android SDK") }
func (KeyRoutingData) SetRoutingCurr(v ID)                                { panic("Android SDK") }
func (KeyRoutingData) SetRoutingNext(v ID)                                { panic("Android SDK") }
func (*KeyRoutingData) NextEntryIndex() KeyRoutingIndex                   { panic("Android SDK") }
func (*KeyRoutingData) Mods() uint16                                      { panic("Android SDK") }
func (*KeyRoutingData) RoutingCurrScore() uint16                          { panic("Android SDK") }
func (*KeyRoutingData) RoutingNextScore() uint16                          { panic("Android SDK") }
func (*KeyRoutingData) RoutingCurr() ID                                   { panic("Android SDK") }
func (*KeyRoutingData) RoutingNext() ID                                   { panic("Android SDK") }
func (*KeyRoutingTable) InternalClear()                                   { panic("Android SDK") }
func (*KeyRoutingTable) InternalDestroy()                                 { panic("Android SDK") }
func (KeyRoutingTable) SetIndex(v *[155]KeyRoutingIndex)                  { panic("Android SDK") }
func (KeyRoutingTable) SetEntries(v pkg0.Vector[KeyRoutingData])          { panic("Android SDK") }
func (KeyRoutingTable) SetEntriesNext(v pkg0.Vector[KeyRoutingData])      { panic("Android SDK") }
func (*KeyRoutingTable) Index() [155]KeyRoutingIndex                      { panic("Android SDK") }
func (*KeyRoutingTable) Entries() pkg0.Vector[KeyRoutingData]             { panic("Android SDK") }
func (*KeyRoutingTable) EntriesNext() pkg0.Vector[KeyRoutingData]         { panic("Android SDK") }
func LabelText(label string, fmt string)                                  { panic("Android SDK") }
func (*LastItemData) InternalDestroy()                                    { panic("Android SDK") }
func (LastItemData) SetID(v ID)                                           { panic("Android SDK") }
func (LastItemData) SetItemFlags(v ItemFlags)                             { panic("Android SDK") }
func (LastItemData) SetStatusFlags(v ItemStatusFlags)                     { panic("Android SDK") }
func (LastItemData) SetRect(v Rect)                                       { panic("Android SDK") }
func (LastItemData) SetNavRect(v Rect)                                    { panic("Android SDK") }
func (LastItemData) SetDisplayRect(v Rect)                                { panic("Android SDK") }
func (LastItemData) SetClipRect(v Rect)                                   { panic("Android SDK") }
func (LastItemData) SetShortcut(v KeyChord)                               { panic("Android SDK") }
func (*LastItemData) ID() ID                                              { panic("Android SDK") }
func (*LastItemData) ItemFlags() ItemFlags                                { panic("Android SDK") }
func (*LastItemData) StatusFlags() ItemStatusFlags                        { panic("Android SDK") }
func (*LastItemData) Rect() Rect                                          { panic("Android SDK") }
func (*LastItemData) NavRect() Rect                                       { panic("Android SDK") }
func (*LastItemData) DisplayRect() Rect                                   { panic("Android SDK") }
func (*LastItemData) ClipRect() Rect                                      { panic("Android SDK") }
func (*LastItemData) Shortcut() KeyChord                                  { panic("Android SDK") }
func ListBoxStrarr(label string, current_item *int32, items []string, items_count int32) bool {
	panic("Android SDK")
}
func ListBoxStrarrV(label string, current_item *int32, items []string, items_count int32, height_in_items int32) bool {
	panic("Android SDK")
}
func (*ListClipper) BeginV(items_count int32, items_height float32)       { panic("Android SDK") }
func (*ListClipper) End()                                                 { panic("Android SDK") }
func (*ListClipper) IncludeItemByIndex(item_index int32)                  { panic("Android SDK") }
func (*ListClipper) IncludeItemsByIndex(item_begin int32, item_end int32) { panic("Android SDK") }
func (*ListClipper) SeekCursorForItem(item_index int32)                   { panic("Android SDK") }
func (*ListClipper) Step() bool                                           { panic("Android SDK") }
func (*ListClipper) Destroy()                                             { panic("Android SDK") }
func (*ListClipper) Begin(items_count int32)                              { panic("Android SDK") }
func (ListClipper) SetCtx(v *Context)                                     { panic("Android SDK") }
func (ListClipper) SetDisplayStart(v int32)                               { panic("Android SDK") }
func (ListClipper) SetDisplayEnd(v int32)                                 { panic("Android SDK") }
func (ListClipper) SetItemsCount(v int32)                                 { panic("Android SDK") }
func (ListClipper) SetItemsHeight(v float32)                              { panic("Android SDK") }
func (ListClipper) SetStartPosY(v float64)                                { panic("Android SDK") }
func (ListClipper) SetStartSeekOffsetY(v float64)                         { panic("Android SDK") }
func (ListClipper) SetTempData(v uintptr)                                 { panic("Android SDK") }
func (ListClipper) SetFlags(v ListClipperFlags)                           { panic("Android SDK") }
func (*ListClipper) Ctx() *Context                                        { panic("Android SDK") }
func (*ListClipper) DisplayStart() int32                                  { panic("Android SDK") }
func (*ListClipper) DisplayEnd() int32                                    { panic("Android SDK") }
func (*ListClipper) ItemsCount() int32                                    { panic("Android SDK") }
func (*ListClipper) ItemsHeight() float32                                 { panic("Android SDK") }
func (*ListClipper) StartPosY() float64                                   { panic("Android SDK") }
func (*ListClipper) StartSeekOffsetY() float64                            { panic("Android SDK") }
func (*ListClipper) TempData() uintptr                                    { panic("Android SDK") }
func (*ListClipper) Flags() ListClipperFlags                              { panic("Android SDK") }
func (*ListClipperData) InternalReset(clipper *ListClipper)               { panic("Android SDK") }
func (*ListClipperData) InternalDestroy()                                 { panic("Android SDK") }
func (ListClipperData) SetListClipper(v *ListClipper)                     { panic("Android SDK") }
func (ListClipperData) SetLossynessOffset(v float32)                      { panic("Android SDK") }
func (ListClipperData) SetStepNo(v int32)                                 { panic("Android SDK") }
func (ListClipperData) SetItemsFrozen(v int32)                            { panic("Android SDK") }
func (ListClipperData) SetRanges(v pkg0.Vector[ListClipperRange])         { panic("Android SDK") }
func (*ListClipperData) ListClipper() *ListClipper                        { panic("Android SDK") }
func (*ListClipperData) LossynessOffset() float32                         { panic("Android SDK") }
func (*ListClipperData) StepNo() int32                                    { panic("Android SDK") }
func (*ListClipperData) ItemsFrozen() int32                               { panic("Android SDK") }
func (*ListClipperData) Ranges() pkg0.Vector[ListClipperRange]            { panic("Android SDK") }
func (ListClipperRange) SetMin(v int32)                                   { panic("Android SDK") }
func (ListClipperRange) SetMax(v int32)                                   { panic("Android SDK") }
func (ListClipperRange) SetPosToIndexConvert(v bool)                      { panic("Android SDK") }
func (ListClipperRange) SetPosToIndexOffsetMin(v int)                     { panic("Android SDK") }
func (ListClipperRange) SetPosToIndexOffsetMax(v int)                     { panic("Android SDK") }
func (*ListClipperRange) Min() int32                                      { panic("Android SDK") }
func (*ListClipperRange) Max() int32                                      { panic("Android SDK") }
func (*ListClipperRange) PosToIndexConvert() bool                         { panic("Android SDK") }
func (*ListClipperRange) PosToIndexOffsetMin() int                        { panic("Android SDK") }
func (*ListClipperRange) PosToIndexOffsetMax() int                        { panic("Android SDK") }
func LoadIniSettingsFromDisk(ini_filename string)                         { panic("Android SDK") }
func LoadIniSettingsFromMemory(ini_data string)                           { panic("Android SDK") }
func LoadIniSettingsFromMemoryV(ini_data string, ini_size uint64)         { panic("Android SDK") }
func (LocEntry) SetKey(v LocKey)                                          { panic("Android SDK") }
func (LocEntry) SetText(v string)                                         { panic("Android SDK") }
func (*LocEntry) Key() LocKey                                             { panic("Android SDK") }
func (*LocEntry) Text() string                                            { panic("Android SDK") }
func LogButtons()                                                         { panic("Android SDK") }
func LogFinish()                                                          { panic("Android SDK") }
func LogText(fmt string)                                                  { panic("Android SDK") }
func LogToClipboard()                                                     { panic("Android SDK") }
func LogToClipboardV(auto_open_depth int32)                               { panic("Android SDK") }
func LogToFile()                                                          { panic("Android SDK") }
func LogToFileV(auto_open_depth int32, filename string)                   { panic("Android SDK") }
func LogToTTY()                                                           { panic("Android SDK") }
func LogToTTYV(auto_open_depth int32)                                     { panic("Android SDK") }
func MainViewport() *Viewport                                             { panic("Android SDK") }
func MemAlloc(size uint64) uintptr                                        { panic("Android SDK") }
func MemFree(ptr uintptr)                                                 { panic("Android SDK") }
func (*MenuColumns) InternalCalcNextTotalWidth(update_offsets bool)       { panic("Android SDK") }
func (*MenuColumns) InternalDeclColumns(w_icon float32, w_label float32, w_shortcut float32, w_mark float32) float32 {
	panic("Android SDK")
}
func (*MenuColumns) InternalUpdate(spacing float32, window_reappearing bool) { panic("Android SDK") }
func (*MenuColumns) InternalDestroy()                                        { panic("Android SDK") }
func (MenuColumns) SetTotalWidth(v uint32)                                   { panic("Android SDK") }
func (MenuColumns) SetNextTotalWidth(v uint32)                               { panic("Android SDK") }
func (MenuColumns) SetSpacing(v uint16)                                      { panic("Android SDK") }
func (MenuColumns) SetOffsetIcon(v uint16)                                   { panic("Android SDK") }
func (MenuColumns) SetOffsetLabel(v uint16)                                  { panic("Android SDK") }
func (MenuColumns) SetOffsetShortcut(v uint16)                               { panic("Android SDK") }
func (MenuColumns) SetOffsetMark(v uint16)                                   { panic("Android SDK") }
func (MenuColumns) SetWidths(v *[4]uint16)                                   { panic("Android SDK") }
func (*MenuColumns) TotalWidth() uint32                                      { panic("Android SDK") }
func (*MenuColumns) NextTotalWidth() uint32                                  { panic("Android SDK") }
func (*MenuColumns) Spacing() uint16                                         { panic("Android SDK") }
func (*MenuColumns) OffsetIcon() uint16                                      { panic("Android SDK") }
func (*MenuColumns) OffsetLabel() uint16                                     { panic("Android SDK") }
func (*MenuColumns) OffsetShortcut() uint16                                  { panic("Android SDK") }
func (*MenuColumns) OffsetMark() uint16                                      { panic("Android SDK") }
func (*MenuColumns) Widths() [4]uint16                                       { panic("Android SDK") }
func MenuItemBool(label string) bool                                         { panic("Android SDK") }
func MenuItemBoolPtr(label string, shortcut string, p_selected *bool) bool   { panic("Android SDK") }
func MenuItemBoolPtrV(label string, shortcut string, p_selected *bool, enabled bool) bool {
	panic("Android SDK")
}
func MenuItemBoolV(label string, shortcut string, selected bool, enabled bool) bool {
	panic("Android SDK")
}
func (MetricsConfig) SetShowDebugLog(v bool)                                  { panic("Android SDK") }
func (MetricsConfig) SetShowIDStackTool(v bool)                               { panic("Android SDK") }
func (MetricsConfig) SetShowWindowsRects(v bool)                              { panic("Android SDK") }
func (MetricsConfig) SetShowWindowsBeginOrder(v bool)                         { panic("Android SDK") }
func (MetricsConfig) SetShowTablesRects(v bool)                               { panic("Android SDK") }
func (MetricsConfig) SetShowDrawCmdMesh(v bool)                               { panic("Android SDK") }
func (MetricsConfig) SetShowDrawCmdBoundingBoxes(v bool)                      { panic("Android SDK") }
func (MetricsConfig) SetShowTextEncodingViewer(v bool)                        { panic("Android SDK") }
func (MetricsConfig) SetShowTextureUsedRect(v bool)                           { panic("Android SDK") }
func (MetricsConfig) SetShowDockingNodes(v bool)                              { panic("Android SDK") }
func (MetricsConfig) SetShowWindowsRectsType(v int32)                         { panic("Android SDK") }
func (MetricsConfig) SetShowTablesRectsType(v int32)                          { panic("Android SDK") }
func (MetricsConfig) SetHighlightMonitorIdx(v int32)                          { panic("Android SDK") }
func (MetricsConfig) SetHighlightViewportID(v ID)                             { panic("Android SDK") }
func (MetricsConfig) SetShowFontPreview(v bool)                               { panic("Android SDK") }
func (*MetricsConfig) ShowDebugLog() bool                                     { panic("Android SDK") }
func (*MetricsConfig) ShowIDStackTool() bool                                  { panic("Android SDK") }
func (*MetricsConfig) ShowWindowsRects() bool                                 { panic("Android SDK") }
func (*MetricsConfig) ShowWindowsBeginOrder() bool                            { panic("Android SDK") }
func (*MetricsConfig) ShowTablesRects() bool                                  { panic("Android SDK") }
func (*MetricsConfig) ShowDrawCmdMesh() bool                                  { panic("Android SDK") }
func (*MetricsConfig) ShowDrawCmdBoundingBoxes() bool                         { panic("Android SDK") }
func (*MetricsConfig) ShowTextEncodingViewer() bool                           { panic("Android SDK") }
func (*MetricsConfig) ShowTextureUsedRect() bool                              { panic("Android SDK") }
func (*MetricsConfig) ShowDockingNodes() bool                                 { panic("Android SDK") }
func (*MetricsConfig) ShowWindowsRectsType() int32                            { panic("Android SDK") }
func (*MetricsConfig) ShowTablesRectsType() int32                             { panic("Android SDK") }
func (*MetricsConfig) HighlightMonitorIdx() int32                             { panic("Android SDK") }
func (*MetricsConfig) HighlightViewportID() ID                                { panic("Android SDK") }
func (*MetricsConfig) ShowFontPreview() bool                                  { panic("Android SDK") }
func MouseClickedCount(button MouseButton) int32                              { panic("Android SDK") }
func MouseDragDelta() Vec2                                                    { panic("Android SDK") }
func MouseDragDeltaV(button MouseButton, lock_threshold float32) Vec2         { panic("Android SDK") }
func MousePos() Vec2                                                          { panic("Android SDK") }
func MousePosOnOpeningCurrentPopup() Vec2                                     { panic("Android SDK") }
func (MultiSelectIO) SetRequests(v pkg0.Vector[SelectionRequest])             { panic("Android SDK") }
func (MultiSelectIO) SetRangeSrcItem(v SelectionUserData)                     { panic("Android SDK") }
func (MultiSelectIO) SetNavIdItem(v SelectionUserData)                        { panic("Android SDK") }
func (MultiSelectIO) SetNavIdSelected(v bool)                                 { panic("Android SDK") }
func (MultiSelectIO) SetRangeSrcReset(v bool)                                 { panic("Android SDK") }
func (MultiSelectIO) SetItemsCount(v int32)                                   { panic("Android SDK") }
func (*MultiSelectIO) Requests() pkg0.Vector[SelectionRequest]                { panic("Android SDK") }
func (*MultiSelectIO) RangeSrcItem() SelectionUserData                        { panic("Android SDK") }
func (*MultiSelectIO) NavIdItem() SelectionUserData                           { panic("Android SDK") }
func (*MultiSelectIO) NavIdSelected() bool                                    { panic("Android SDK") }
func (*MultiSelectIO) RangeSrcReset() bool                                    { panic("Android SDK") }
func (*MultiSelectIO) ItemsCount() int32                                      { panic("Android SDK") }
func (*MultiSelectState) InternalDestroy()                                    { panic("Android SDK") }
func (MultiSelectState) SetWindow(v *Window)                                  { panic("Android SDK") }
func (MultiSelectState) SetID(v ID)                                           { panic("Android SDK") }
func (MultiSelectState) SetLastFrameActive(v int32)                           { panic("Android SDK") }
func (MultiSelectState) SetLastSelectionSize(v int32)                         { panic("Android SDK") }
func (MultiSelectState) SetRangeSelected(v int)                               { panic("Android SDK") }
func (MultiSelectState) SetNavIdSelected(v int)                               { panic("Android SDK") }
func (MultiSelectState) SetRangeSrcItem(v SelectionUserData)                  { panic("Android SDK") }
func (MultiSelectState) SetNavIdItem(v SelectionUserData)                     { panic("Android SDK") }
func (*MultiSelectState) Window() *Window                                     { panic("Android SDK") }
func (*MultiSelectState) ID() ID                                              { panic("Android SDK") }
func (*MultiSelectState) LastFrameActive() int32                              { panic("Android SDK") }
func (*MultiSelectState) LastSelectionSize() int32                            { panic("Android SDK") }
func (*MultiSelectState) RangeSelected() int                                  { panic("Android SDK") }
func (*MultiSelectState) NavIdSelected() int                                  { panic("Android SDK") }
func (*MultiSelectState) RangeSrcItem() SelectionUserData                     { panic("Android SDK") }
func (*MultiSelectState) NavIdItem() SelectionUserData                        { panic("Android SDK") }
func (*MultiSelectTempData) InternalClear()                                   { panic("Android SDK") }
func (*MultiSelectTempData) InternalClearIO()                                 { panic("Android SDK") }
func (*MultiSelectTempData) InternalDestroy()                                 { panic("Android SDK") }
func (MultiSelectTempData) SetIO(v MultiSelectIO)                             { panic("Android SDK") }
func (MultiSelectTempData) SetStorage(v *MultiSelectState)                    { panic("Android SDK") }
func (MultiSelectTempData) SetFocusScopeId(v ID)                              { panic("Android SDK") }
func (MultiSelectTempData) SetFlags(v MultiSelectFlags)                       { panic("Android SDK") }
func (MultiSelectTempData) SetScopeRectMin(v Vec2)                            { panic("Android SDK") }
func (MultiSelectTempData) SetBackupCursorMaxPos(v Vec2)                      { panic("Android SDK") }
func (MultiSelectTempData) SetLastSubmittedItem(v SelectionUserData)          { panic("Android SDK") }
func (MultiSelectTempData) SetBoxSelectId(v ID)                               { panic("Android SDK") }
func (MultiSelectTempData) SetKeyMods(v KeyChord)                             { panic("Android SDK") }
func (MultiSelectTempData) SetLoopRequestSetAll(v int)                        { panic("Android SDK") }
func (MultiSelectTempData) SetIsEndIO(v bool)                                 { panic("Android SDK") }
func (MultiSelectTempData) SetIsFocused(v bool)                               { panic("Android SDK") }
func (MultiSelectTempData) SetIsKeyboardSetRange(v bool)                      { panic("Android SDK") }
func (MultiSelectTempData) SetNavIdPassedBy(v bool)                           { panic("Android SDK") }
func (MultiSelectTempData) SetRangeSrcPassedBy(v bool)                        { panic("Android SDK") }
func (MultiSelectTempData) SetRangeDstPassedBy(v bool)                        { panic("Android SDK") }
func (*MultiSelectTempData) IO() MultiSelectIO                                { panic("Android SDK") }
func (*MultiSelectTempData) Storage() *MultiSelectState                       { panic("Android SDK") }
func (*MultiSelectTempData) FocusScopeId() ID                                 { panic("Android SDK") }
func (*MultiSelectTempData) Flags() MultiSelectFlags                          { panic("Android SDK") }
func (*MultiSelectTempData) ScopeRectMin() Vec2                               { panic("Android SDK") }
func (*MultiSelectTempData) BackupCursorMaxPos() Vec2                         { panic("Android SDK") }
func (*MultiSelectTempData) LastSubmittedItem() SelectionUserData             { panic("Android SDK") }
func (*MultiSelectTempData) BoxSelectId() ID                                  { panic("Android SDK") }
func (*MultiSelectTempData) KeyMods() KeyChord                                { panic("Android SDK") }
func (*MultiSelectTempData) LoopRequestSetAll() int                           { panic("Android SDK") }
func (*MultiSelectTempData) IsEndIO() bool                                    { panic("Android SDK") }
func (*MultiSelectTempData) IsFocused() bool                                  { panic("Android SDK") }
func (*MultiSelectTempData) IsKeyboardSetRange() bool                         { panic("Android SDK") }
func (*MultiSelectTempData) NavIdPassedBy() bool                              { panic("Android SDK") }
func (*MultiSelectTempData) RangeSrcPassedBy() bool                           { panic("Android SDK") }
func (*MultiSelectTempData) RangeDstPassedBy() bool                           { panic("Android SDK") }
func (*NavItemData) InternalClear()                                           { panic("Android SDK") }
func (*NavItemData) InternalDestroy()                                         { panic("Android SDK") }
func (NavItemData) SetWindow(v *Window)                                       { panic("Android SDK") }
func (NavItemData) SetID(v ID)                                                { panic("Android SDK") }
func (NavItemData) SetFocusScopeId(v ID)                                      { panic("Android SDK") }
func (NavItemData) SetRectRel(v Rect)                                         { panic("Android SDK") }
func (NavItemData) SetItemFlags(v ItemFlags)                                  { panic("Android SDK") }
func (NavItemData) SetDistBox(v float32)                                      { panic("Android SDK") }
func (NavItemData) SetDistCenter(v float32)                                   { panic("Android SDK") }
func (NavItemData) SetDistAxial(v float32)                                    { panic("Android SDK") }
func (NavItemData) SetSelectionUserData(v SelectionUserData)                  { panic("Android SDK") }
func (*NavItemData) Window() *Window                                          { panic("Android SDK") }
func (*NavItemData) ID() ID                                                   { panic("Android SDK") }
func (*NavItemData) FocusScopeId() ID                                         { panic("Android SDK") }
func (*NavItemData) RectRel() Rect                                            { panic("Android SDK") }
func (*NavItemData) ItemFlags() ItemFlags                                     { panic("Android SDK") }
func (*NavItemData) DistBox() float32                                         { panic("Android SDK") }
func (*NavItemData) DistCenter() float32                                      { panic("Android SDK") }
func (*NavItemData) DistAxial() float32                                       { panic("Android SDK") }
func (*NavItemData) SelectionUserData() SelectionUserData                     { panic("Android SDK") }
func NewDrawCmd() *DrawCmd                                                    { panic("Android SDK") }
func NewDrawData() *DrawData                                                  { panic("Android SDK") }
func NewDrawList(shared_data *DrawListSharedData) *DrawList                   { panic("Android SDK") }
func NewDrawListSplitter() *DrawListSplitter                                  { panic("Android SDK") }
func NewFont() *Font                                                          { panic("Android SDK") }
func NewFontAtlas() *FontAtlas                                                { panic("Android SDK") }
func NewFontAtlasRect() *FontAtlasRect                                        { panic("Android SDK") }
func NewFontBaked() *FontBaked                                                { panic("Android SDK") }
func NewFontConfig() *FontConfig                                              { panic("Android SDK") }
func NewFontGlyph() *FontGlyph                                                { panic("Android SDK") }
func NewFontGlyphRangesBuilder() *FontGlyphRangesBuilder                      { panic("Android SDK") }
func NewFrame()                                                               { panic("Android SDK") }
func NewIO() *IO                                                              { panic("Android SDK") }
func NewInputTextCallbackData() *InputTextCallbackData                        { panic("Android SDK") }
func NewLine()                                                                { panic("Android SDK") }
func NewListClipper() *ListClipper                                            { panic("Android SDK") }
func NewOnceUponAFrame() *OnceUponAFrame                                      { panic("Android SDK") }
func NewPayload() *Payload                                                    { panic("Android SDK") }
func NewPlatformIO() *PlatformIO                                              { panic("Android SDK") }
func NewPlatformImeData() *PlatformImeData                                    { panic("Android SDK") }
func NewPlatformMonitor() *PlatformMonitor                                    { panic("Android SDK") }
func NewSelectionBasicStorage() *SelectionBasicStorage                        { panic("Android SDK") }
func NewSelectionExternalStorage() *SelectionExternalStorage                  { panic("Android SDK") }
func NewStoragePairFloat(_key ID, _val float32) *StoragePair                  { panic("Android SDK") }
func NewStoragePairInt(_key ID, _val int32) *StoragePair                      { panic("Android SDK") }
func NewStoragePairPtr(_key ID, _val uintptr) *StoragePair                    { panic("Android SDK") }
func NewStyle() *Style                                                        { panic("Android SDK") }
func NewTableColumnSortSpecs() *TableColumnSortSpecs                          { panic("Android SDK") }
func NewTableSortSpecs() *TableSortSpecs                                      { panic("Android SDK") }
func NewTextBuffer() *TextBuffer                                              { panic("Android SDK") }
func NewTextFilter(default_filter string) *TextFilter                         { panic("Android SDK") }
func NewTextRangeNil() *TextRange                                             { panic("Android SDK") }
func NewTextRangeStr(_b string, _e string) *TextRange                         { panic("Android SDK") }
func NewTextureData() *TextureData                                            { panic("Android SDK") }
func NewTextureRefNil() *TextureRef                                           { panic("Android SDK") }
func NewTextureRefTextureID(tex_id TextureID) *TextureRef                     { panic("Android SDK") }
func NewVec4Float(_x float32, _y float32, _z float32, _w float32) *Vec4       { panic("Android SDK") }
func NewVec4Nil() *Vec4                                                       { panic("Android SDK") }
func NewViewport() *Viewport                                                  { panic("Android SDK") }
func NewWindowClass() *WindowClass                                            { panic("Android SDK") }
func NextColumn()                                                             { panic("Android SDK") }
func (*NextItemData) InternalClearFlags()                                     { panic("Android SDK") }
func (*NextItemData) InternalDestroy()                                        { panic("Android SDK") }
func (NextItemData) SetHasFlags(v NextItemDataFlags)                          { panic("Android SDK") }
func (NextItemData) SetItemFlags(v ItemFlags)                                 { panic("Android SDK") }
func (NextItemData) SetFocusScopeId(v ID)                                     { panic("Android SDK") }
func (NextItemData) SetSelectionUserData(v SelectionUserData)                 { panic("Android SDK") }
func (NextItemData) SetWidth(v float32)                                       { panic("Android SDK") }
func (NextItemData) SetShortcut(v KeyChord)                                   { panic("Android SDK") }
func (NextItemData) SetShortcutFlags(v InputFlags)                            { panic("Android SDK") }
func (NextItemData) SetOpenVal(v bool)                                        { panic("Android SDK") }
func (NextItemData) SetOpenCond(v byte)                                       { panic("Android SDK") }
func (NextItemData) SetRefVal(v DataTypeStorage)                              { panic("Android SDK") }
func (NextItemData) SetStorageId(v ID)                                        { panic("Android SDK") }
func (*NextItemData) HasFlags() NextItemDataFlags                             { panic("Android SDK") }
func (*NextItemData) ItemFlags() ItemFlags                                    { panic("Android SDK") }
func (*NextItemData) FocusScopeId() ID                                        { panic("Android SDK") }
func (*NextItemData) SelectionUserData() SelectionUserData                    { panic("Android SDK") }
func (*NextItemData) Width() float32                                          { panic("Android SDK") }
func (*NextItemData) Shortcut() KeyChord                                      { panic("Android SDK") }
func (*NextItemData) ShortcutFlags() InputFlags                               { panic("Android SDK") }
func (*NextItemData) OpenVal() bool                                           { panic("Android SDK") }
func (*NextItemData) OpenCond() byte                                          { panic("Android SDK") }
func (*NextItemData) RefVal() DataTypeStorage                                 { panic("Android SDK") }
func (*NextItemData) StorageId() ID                                           { panic("Android SDK") }
func (*NextWindowData) InternalClearFlags()                                   { panic("Android SDK") }
func (*NextWindowData) InternalDestroy()                                      { panic("Android SDK") }
func (NextWindowData) SetHasFlags(v NextWindowDataFlags)                      { panic("Android SDK") }
func (NextWindowData) SetPosCond(v Cond)                                      { panic("Android SDK") }
func (NextWindowData) SetSizeCond(v Cond)                                     { panic("Android SDK") }
func (NextWindowData) SetCollapsedCond(v Cond)                                { panic("Android SDK") }
func (NextWindowData) SetDockCond(v Cond)                                     { panic("Android SDK") }
func (NextWindowData) SetPosVal(v Vec2)                                       { panic("Android SDK") }
func (NextWindowData) SetPosPivotVal(v Vec2)                                  { panic("Android SDK") }
func (NextWindowData) SetSizeVal(v Vec2)                                      { panic("Android SDK") }
func (NextWindowData) SetContentSizeVal(v Vec2)                               { panic("Android SDK") }
func (NextWindowData) SetScrollVal(v Vec2)                                    { panic("Android SDK") }
func (NextWindowData) SetWindowFlags(v WindowFlags)                           { panic("Android SDK") }
func (NextWindowData) SetChildFlags(v ChildFlags)                             { panic("Android SDK") }
func (NextWindowData) SetPosUndock(v bool)                                    { panic("Android SDK") }
func (NextWindowData) SetCollapsedVal(v bool)                                 { panic("Android SDK") }
func (NextWindowData) SetSizeConstraintRect(v Rect)                           { panic("Android SDK") }
func (NextWindowData) SetSizeCallback(v SizeCallback)                         { panic("Android SDK") }
func (NextWindowData) SetSizeCallbackUserData(v uintptr)                      { panic("Android SDK") }
func (NextWindowData) SetBgAlphaVal(v float32)                                { panic("Android SDK") }
func (NextWindowData) SetViewportId(v ID)                                     { panic("Android SDK") }
func (NextWindowData) SetDockId(v ID)                                         { panic("Android SDK") }
func (NextWindowData) SetWindowClass(v WindowClass)                           { panic("Android SDK") }
func (NextWindowData) SetMenuBarOffsetMinVal(v Vec2)                          { panic("Android SDK") }
func (NextWindowData) SetRefreshFlagsVal(v WindowRefreshFlags)                { panic("Android SDK") }
func (*NextWindowData) HasFlags() NextWindowDataFlags                         { panic("Android SDK") }
func (*NextWindowData) PosCond() Cond                                         { panic("Android SDK") }
func (*NextWindowData) SizeCond() Cond                                        { panic("Android SDK") }
func (*NextWindowData) CollapsedCond() Cond                                   { panic("Android SDK") }
func (*NextWindowData) DockCond() Cond                                        { panic("Android SDK") }
func (*NextWindowData) PosVal() Vec2                                          { panic("Android SDK") }
func (*NextWindowData) PosPivotVal() Vec2                                     { panic("Android SDK") }
func (*NextWindowData) SizeVal() Vec2                                         { panic("Android SDK") }
func (*NextWindowData) ContentSizeVal() Vec2                                  { panic("Android SDK") }
func (*NextWindowData) ScrollVal() Vec2                                       { panic("Android SDK") }
func (*NextWindowData) WindowFlags() WindowFlags                              { panic("Android SDK") }
func (*NextWindowData) ChildFlags() ChildFlags                                { panic("Android SDK") }
func (*NextWindowData) PosUndock() bool                                       { panic("Android SDK") }
func (*NextWindowData) CollapsedVal() bool                                    { panic("Android SDK") }
func (*NextWindowData) SizeConstraintRect() Rect                              { panic("Android SDK") }
func (*NextWindowData) SizeCallback() SizeCallback                            { panic("Android SDK") }
func (*NextWindowData) SizeCallbackUserData() uintptr                         { panic("Android SDK") }
func (*NextWindowData) BgAlphaVal() float32                                   { panic("Android SDK") }
func (*NextWindowData) ViewportId() ID                                        { panic("Android SDK") }
func (*NextWindowData) DockId() ID                                            { panic("Android SDK") }
func (*NextWindowData) WindowClass() WindowClass                              { panic("Android SDK") }
func (*NextWindowData) MenuBarOffsetMinVal() Vec2                             { panic("Android SDK") }
func (*NextWindowData) RefreshFlagsVal() WindowRefreshFlags                   { panic("Android SDK") }
func (*OldColumnData) InternalDestroy()                                       { panic("Android SDK") }
func (OldColumnData) SetOffsetNorm(v float32)                                 { panic("Android SDK") }
func (OldColumnData) SetOffsetNormBeforeResize(v float32)                     { panic("Android SDK") }
func (OldColumnData) SetFlags(v OldColumnFlags)                               { panic("Android SDK") }
func (OldColumnData) SetClipRect(v Rect)                                      { panic("Android SDK") }
func (*OldColumnData) OffsetNorm() float32                                    { panic("Android SDK") }
func (*OldColumnData) OffsetNormBeforeResize() float32                        { panic("Android SDK") }
func (*OldColumnData) Flags() OldColumnFlags                                  { panic("Android SDK") }
func (*OldColumnData) ClipRect() Rect                                         { panic("Android SDK") }
func (*OldColumns) InternalDestroy()                                          { panic("Android SDK") }
func (OldColumns) SetID(v ID)                                                 { panic("Android SDK") }
func (OldColumns) SetFlags(v OldColumnFlags)                                  { panic("Android SDK") }
func (OldColumns) SetIsFirstFrame(v bool)                                     { panic("Android SDK") }
func (OldColumns) SetIsBeingResized(v bool)                                   { panic("Android SDK") }
func (OldColumns) SetCurrent(v int32)                                         { panic("Android SDK") }
func (OldColumns) SetCount(v int32)                                           { panic("Android SDK") }
func (OldColumns) SetOffMinX(v float32)                                       { panic("Android SDK") }
func (OldColumns) SetOffMaxX(v float32)                                       { panic("Android SDK") }
func (OldColumns) SetLineMinY(v float32)                                      { panic("Android SDK") }
func (OldColumns) SetLineMaxY(v float32)                                      { panic("Android SDK") }
func (OldColumns) SetHostCursorPosY(v float32)                                { panic("Android SDK") }
func (OldColumns) SetHostCursorMaxPosX(v float32)                             { panic("Android SDK") }
func (OldColumns) SetHostInitialClipRect(v Rect)                              { panic("Android SDK") }
func (OldColumns) SetHostBackupClipRect(v Rect)                               { panic("Android SDK") }
func (OldColumns) SetHostBackupParentWorkRect(v Rect)                         { panic("Android SDK") }
func (OldColumns) SetColumns(v pkg0.Vector[OldColumnData])                    { panic("Android SDK") }
func (OldColumns) SetSplitter(v DrawListSplitter)                             { panic("Android SDK") }
func (*OldColumns) ID() ID                                                    { panic("Android SDK") }
func (*OldColumns) Flags() OldColumnFlags                                     { panic("Android SDK") }
func (*OldColumns) IsFirstFrame() bool                                        { panic("Android SDK") }
func (*OldColumns) IsBeingResized() bool                                      { panic("Android SDK") }
func (*OldColumns) Current() int32                                            { panic("Android SDK") }
func (*OldColumns) Count() int32                                              { panic("Android SDK") }
func (*OldColumns) OffMinX() float32                                          { panic("Android SDK") }
func (*OldColumns) OffMaxX() float32                                          { panic("Android SDK") }
func (*OldColumns) LineMinY() float32                                         { panic("Android SDK") }
func (*OldColumns) LineMaxY() float32                                         { panic("Android SDK") }
func (*OldColumns) HostCursorPosY() float32                                   { panic("Android SDK") }
func (*OldColumns) HostCursorMaxPosX() float32                                { panic("Android SDK") }
func (*OldColumns) HostInitialClipRect() Rect                                 { panic("Android SDK") }
func (*OldColumns) HostBackupClipRect() Rect                                  { panic("Android SDK") }
func (*OldColumns) HostBackupParentWorkRect() Rect                            { panic("Android SDK") }
func (*OldColumns) Columns() pkg0.Vector[OldColumnData]                       { panic("Android SDK") }
func (*OldColumns) Splitter() DrawListSplitter                                { panic("Android SDK") }
func (*OnceUponAFrame) Destroy()                                              { panic("Android SDK") }
func (OnceUponAFrame) SetRefFrame(v int32)                                    { panic("Android SDK") }
func (*OnceUponAFrame) RefFrame() int32                                       { panic("Android SDK") }
func OpenPopupID(id ID)                                                       { panic("Android SDK") }
func OpenPopupIDV(id ID, popup_flags PopupFlags)                              { panic("Android SDK") }
func OpenPopupOnItemClick()                                                   { panic("Android SDK") }
func OpenPopupOnItemClickV(str_id string, popup_flags PopupFlags)             { panic("Android SDK") }
func OpenPopupStr(str_id string)                                              { panic("Android SDK") }
func OpenPopupStrV(str_id string, popup_flags PopupFlags)                     { panic("Android SDK") }
func (*Payload) Clear()                                                       { panic("Android SDK") }
func (*Payload) IsDataType(typeArg string) bool                               { panic("Android SDK") }
func (*Payload) IsDelivery() bool                                             { panic("Android SDK") }
func (*Payload) IsPreview() bool                                              { panic("Android SDK") }
func (*Payload) Destroy()                                                     { panic("Android SDK") }
func (Payload) SetData(v uintptr)                                             { panic("Android SDK") }
func (Payload) SetDataSize(v int32)                                           { panic("Android SDK") }
func (Payload) SetSourceId(v ID)                                              { panic("Android SDK") }
func (Payload) SetSourceParentId(v ID)                                        { panic("Android SDK") }
func (Payload) SetDataFrameCount(v int32)                                     { panic("Android SDK") }
func (Payload) SetDataType(v *[33]rune)                                       { panic("Android SDK") }
func (Payload) SetPreview(v bool)                                             { panic("Android SDK") }
func (Payload) SetDelivery(v bool)                                            { panic("Android SDK") }
func (*Payload) Data() uintptr                                                { panic("Android SDK") }
func (*Payload) DataSize() int32                                              { panic("Android SDK") }
func (*Payload) SourceId() ID                                                 { panic("Android SDK") }
func (*Payload) SourceParentId() ID                                           { panic("Android SDK") }
func (*Payload) DataFrameCount() int32                                        { panic("Android SDK") }
func (*Payload) DataType() [33]rune                                           { panic("Android SDK") }
func (*Payload) Preview() bool                                                { panic("Android SDK") }
func (*Payload) Delivery() bool                                               { panic("Android SDK") }
func (*PlatformIO) ClearPlatformHandlers()                                    { panic("Android SDK") }
func (*PlatformIO) ClearRendererHandlers()                                    { panic("Android SDK") }
func (*PlatformIO) Destroy()                                                  { panic("Android SDK") }
func (PlatformIO) SetPlatformClipboardUserData(v uintptr)                     { panic("Android SDK") }
func (PlatformIO) SetPlatformOpenInShellUserData(v uintptr)                   { panic("Android SDK") }
func (PlatformIO) SetPlatformImeUserData(v uintptr)                           { panic("Android SDK") }
func (PlatformIO) SetPlatformLocaleDecimalPoint(v Wchar)                      { panic("Android SDK") }
func (PlatformIO) SetRendererTextureMaxWidth(v int32)                         { panic("Android SDK") }
func (PlatformIO) SetRendererTextureMaxHeight(v int32)                        { panic("Android SDK") }
func (PlatformIO) SetRendererRenderState(v uintptr)                           { panic("Android SDK") }
func (PlatformIO) SetMonitors(v pkg0.Vector[PlatformMonitor])                 { panic("Android SDK") }
func (*PlatformIO) PlatformClipboardUserData() uintptr                        { panic("Android SDK") }
func (*PlatformIO) PlatformOpenInShellUserData() uintptr                      { panic("Android SDK") }
func (*PlatformIO) PlatformImeUserData() uintptr                              { panic("Android SDK") }
func (*PlatformIO) PlatformLocaleDecimalPoint() Wchar                         { panic("Android SDK") }
func (*PlatformIO) RendererTextureMaxWidth() int32                            { panic("Android SDK") }
func (*PlatformIO) RendererTextureMaxHeight() int32                           { panic("Android SDK") }
func (*PlatformIO) RendererRenderState() uintptr                              { panic("Android SDK") }
func (*PlatformIO) Monitors() pkg0.Vector[PlatformMonitor]                    { panic("Android SDK") }
func (*PlatformIO) Textures() pkg0.Vector[TextureData]                        { panic("Android SDK") }
func (*PlatformIO) Viewports() pkg0.Vector[Viewport]                          { panic("Android SDK") }
func (*PlatformImeData) Destroy()                                             { panic("Android SDK") }
func (PlatformImeData) SetWantVisible(v bool)                                 { panic("Android SDK") }
func (PlatformImeData) SetWantTextInput(v bool)                               { panic("Android SDK") }
func (PlatformImeData) SetInputPos(v Vec2)                                    { panic("Android SDK") }
func (PlatformImeData) SetInputLineHeight(v float32)                          { panic("Android SDK") }
func (PlatformImeData) SetViewportId(v ID)                                    { panic("Android SDK") }
func (*PlatformImeData) WantVisible() bool                                    { panic("Android SDK") }
func (*PlatformImeData) WantTextInput() bool                                  { panic("Android SDK") }
func (*PlatformImeData) InputPos() Vec2                                       { panic("Android SDK") }
func (*PlatformImeData) InputLineHeight() float32                             { panic("Android SDK") }
func (*PlatformImeData) ViewportId() ID                                       { panic("Android SDK") }
func (*PlatformMonitor) Destroy()                                             { panic("Android SDK") }
func (PlatformMonitor) SetMainPos(v Vec2)                                     { panic("Android SDK") }
func (PlatformMonitor) SetMainSize(v Vec2)                                    { panic("Android SDK") }
func (PlatformMonitor) SetWorkPos(v Vec2)                                     { panic("Android SDK") }
func (PlatformMonitor) SetWorkSize(v Vec2)                                    { panic("Android SDK") }
func (PlatformMonitor) SetDpiScale(v float32)                                 { panic("Android SDK") }
func (PlatformMonitor) SetPlatformHandle(v uintptr)                           { panic("Android SDK") }
func (*PlatformMonitor) MainPos() Vec2                                        { panic("Android SDK") }
func (*PlatformMonitor) MainSize() Vec2                                       { panic("Android SDK") }
func (*PlatformMonitor) WorkPos() Vec2                                        { panic("Android SDK") }
func (*PlatformMonitor) WorkSize() Vec2                                       { panic("Android SDK") }
func (*PlatformMonitor) DpiScale() float32                                    { panic("Android SDK") }
func (*PlatformMonitor) PlatformHandle() uintptr                              { panic("Android SDK") }
func PlotHistogramFloatPtr(label string, values *float32, values_count int32) { panic("Android SDK") }
func PlotHistogramFloatPtrV(label string, values *float32, values_count int32, values_offset int32, overlay_text string, scale_min float32, scale_max float32, graph_size Vec2, stride int32) {
	panic("Android SDK")
}
func PlotLinesFloatPtr(label string, values *float32, values_count int32) { panic("Android SDK") }
func PlotLinesFloatPtrV(label string, values *float32, values_count int32, values_offset int32, overlay_text string, scale_min float32, scale_max float32, graph_size Vec2, stride int32) {
	panic("Android SDK")
}
func PopClipRect()                                                 { panic("Android SDK") }
func PopFont()                                                     { panic("Android SDK") }
func PopID()                                                       { panic("Android SDK") }
func PopItemFlag()                                                 { panic("Android SDK") }
func PopItemWidth()                                                { panic("Android SDK") }
func PopStyleColor()                                               { panic("Android SDK") }
func PopStyleColorV(count int32)                                   { panic("Android SDK") }
func PopStyleVar()                                                 { panic("Android SDK") }
func PopStyleVarV(count int32)                                     { panic("Android SDK") }
func PopTextWrapPos()                                              { panic("Android SDK") }
func (*PopupData) InternalDestroy()                                { panic("Android SDK") }
func (PopupData) SetPopupId(v ID)                                  { panic("Android SDK") }
func (PopupData) SetWindow(v *Window)                              { panic("Android SDK") }
func (PopupData) SetRestoreNavWindow(v *Window)                    { panic("Android SDK") }
func (PopupData) SetParentNavLayer(v int32)                        { panic("Android SDK") }
func (PopupData) SetOpenFrameCount(v int32)                        { panic("Android SDK") }
func (PopupData) SetOpenParentId(v ID)                             { panic("Android SDK") }
func (PopupData) SetOpenPopupPos(v Vec2)                           { panic("Android SDK") }
func (PopupData) SetOpenMousePos(v Vec2)                           { panic("Android SDK") }
func (*PopupData) PopupId() ID                                     { panic("Android SDK") }
func (*PopupData) Window() *Window                                 { panic("Android SDK") }
func (*PopupData) RestoreNavWindow() *Window                       { panic("Android SDK") }
func (*PopupData) ParentNavLayer() int32                           { panic("Android SDK") }
func (*PopupData) OpenFrameCount() int32                           { panic("Android SDK") }
func (*PopupData) OpenParentId() ID                                { panic("Android SDK") }
func (*PopupData) OpenPopupPos() Vec2                              { panic("Android SDK") }
func (*PopupData) OpenMousePos() Vec2                              { panic("Android SDK") }
func ProgressBar(fraction float32)                                 { panic("Android SDK") }
func ProgressBarV(fraction float32, size_arg Vec2, overlay string) { panic("Android SDK") }
func (*PtrOrIndex) InternalDestroy()                               { panic("Android SDK") }
func (PtrOrIndex) SetPtr(v uintptr)                                { panic("Android SDK") }
func (PtrOrIndex) SetIndex(v int32)                                { panic("Android SDK") }
func (*PtrOrIndex) Ptr() uintptr                                   { panic("Android SDK") }
func (*PtrOrIndex) Index() int32                                   { panic("Android SDK") }
func PushClipRect(clip_rect_min Vec2, clip_rect_max Vec2, intersect_with_current_clip_rect bool) {
	panic("Android SDK")
}
func PushFont(font *Font, font_size_base_unscaled float32)          { panic("Android SDK") }
func PushIDInt(int_id int32)                                        { panic("Android SDK") }
func PushIDPtr(ptr_id uintptr)                                      { panic("Android SDK") }
func PushIDStr(str_id string)                                       { panic("Android SDK") }
func PushIDStrStr(str_id_begin string, str_id_end string)           { panic("Android SDK") }
func PushItemFlag(option ItemFlags, enabled bool)                   { panic("Android SDK") }
func PushItemWidth(item_width float32)                              { panic("Android SDK") }
func PushStyleColorU32(idx Col, col uint32)                         { panic("Android SDK") }
func PushStyleColorVec4(idx Col, col Vec4)                          { panic("Android SDK") }
func PushStyleVarFloat(idx StyleVar, val float32)                   { panic("Android SDK") }
func PushStyleVarVec2(idx StyleVar, val Vec2)                       { panic("Android SDK") }
func PushStyleVarX(idx StyleVar, val_x float32)                     { panic("Android SDK") }
func PushStyleVarY(idx StyleVar, val_y float32)                     { panic("Android SDK") }
func PushTextWrapPos()                                              { panic("Android SDK") }
func PushTextWrapPosV(wrap_local_pos_x float32)                     { panic("Android SDK") }
func RadioButtonBool(label string, active bool) bool                { panic("Android SDK") }
func RadioButtonIntPtr(label string, v *int32, v_button int32) bool { panic("Android SDK") }
func (*Rect) InternalAddRect(r Rect)                                { panic("Android SDK") }
func (*Rect) InternalAddVec2(p Vec2)                                { panic("Android SDK") }
func (*Rect) InternalAsVec4() *Vec4                                 { panic("Android SDK") }
func (*Rect) InternalClipWith(r Rect)                               { panic("Android SDK") }
func (*Rect) InternalClipWithFull(r Rect)                           { panic("Android SDK") }
func (*Rect) InternalContainsWithPad(p Vec2, pad Vec2) bool         { panic("Android SDK") }
func (*Rect) InternalContainsRect(r Rect) bool                      { panic("Android SDK") }
func (*Rect) InternalContainsVec2(p Vec2) bool                      { panic("Android SDK") }
func (*Rect) InternalExpandFloat(amount float32)                    { panic("Android SDK") }
func (*Rect) InternalExpandVec2(amount Vec2)                        { panic("Android SDK") }
func (*Rect) InternalFloor()                                        { panic("Android SDK") }
func (*Rect) InternalArea() float32                                 { panic("Android SDK") }
func (*Rect) InternalBL() Vec2                                      { panic("Android SDK") }
func (*Rect) InternalBR() Vec2                                      { panic("Android SDK") }
func (*Rect) InternalCenter() Vec2                                  { panic("Android SDK") }
func (*Rect) InternalHeight() float32                               { panic("Android SDK") }
func (*Rect) InternalSize() Vec2                                    { panic("Android SDK") }
func (*Rect) InternalTL() Vec2                                      { panic("Android SDK") }
func (*Rect) InternalTR() Vec2                                      { panic("Android SDK") }
func (*Rect) InternalWidth() float32                                { panic("Android SDK") }
func (*Rect) InternalIsInverted() bool                              { panic("Android SDK") }
func (*Rect) InternalOverlaps(r Rect) bool                          { panic("Android SDK") }
func (*Rect) InternalToVec4() Vec4                                  { panic("Android SDK") }
func (*Rect) InternalTranslate(d Vec2)                              { panic("Android SDK") }
func (*Rect) InternalTranslateX(dx float32)                         { panic("Android SDK") }
func (*Rect) InternalTranslateY(dy float32)                         { panic("Android SDK") }
func (*Rect) InternalDestroy()                                      { panic("Android SDK") }
func Render()                                                       { panic("Android SDK") }
func RenderPlatformWindowsDefault()                                 { panic("Android SDK") }
func RenderPlatformWindowsDefaultV(platform_render_arg uintptr, renderer_render_arg uintptr) {
	panic("Android SDK")
}
func ResetMouseDragDelta()                                   { panic("Android SDK") }
func ResetMouseDragDeltaV(button MouseButton)                { panic("Android SDK") }
func SameLine()                                              { panic("Android SDK") }
func SameLineV(offset_from_start_x float32, spacing float32) { panic("Android SDK") }
func SaveIniSettingsToDisk(ini_filename string)              { panic("Android SDK") }
func SaveIniSettingsToMemory() string                        { panic("Android SDK") }
func SaveIniSettingsToMemoryV(out_ini_size *uint64) string   { panic("Android SDK") }
func ScrollMaxX() float32                                    { panic("Android SDK") }
func ScrollMaxY() float32                                    { panic("Android SDK") }
func ScrollX() float32                                       { panic("Android SDK") }
func ScrollY() float32                                       { panic("Android SDK") }
func SelectableBool(label string) bool                       { panic("Android SDK") }
func SelectableBoolPtr(label string, p_selected *bool) bool  { panic("Android SDK") }
func SelectableBoolPtrV(label string, p_selected *bool, flags SelectableFlags, size Vec2) bool {
	panic("Android SDK")
}
func SelectableBoolV(label string, selected bool, flags SelectableFlags, size Vec2) bool {
	panic("Android SDK")
}
func (*SelectionBasicStorage) ApplyRequests(ms_io *MultiSelectIO)          { panic("Android SDK") }
func (*SelectionBasicStorage) Clear()                                      { panic("Android SDK") }
func (*SelectionBasicStorage) Contains(id ID) bool                         { panic("Android SDK") }
func (*SelectionBasicStorage) StorageIdFromIndex(idx int32) ID             { panic("Android SDK") }
func (*SelectionBasicStorage) SetItemSelected(id ID, selected bool)        { panic("Android SDK") }
func (*SelectionBasicStorage) Swap(r *SelectionBasicStorage)               { panic("Android SDK") }
func (*SelectionBasicStorage) Destroy()                                    { panic("Android SDK") }
func (SelectionBasicStorage) SetSize(v int32)                              { panic("Android SDK") }
func (SelectionBasicStorage) SetPreserveOrder(v bool)                      { panic("Android SDK") }
func (SelectionBasicStorage) SetUserData(v uintptr)                        { panic("Android SDK") }
func (SelectionBasicStorage) SetSelectionOrder(v int32)                    { panic("Android SDK") }
func (SelectionBasicStorage) SetStorage(v Storage)                         { panic("Android SDK") }
func (*SelectionBasicStorage) Size() int32                                 { panic("Android SDK") }
func (*SelectionBasicStorage) PreserveOrder() bool                         { panic("Android SDK") }
func (*SelectionBasicStorage) UserData() uintptr                           { panic("Android SDK") }
func (*SelectionBasicStorage) SelectionOrder() int32                       { panic("Android SDK") }
func (*SelectionBasicStorage) Storage() Storage                            { panic("Android SDK") }
func (*SelectionExternalStorage) ApplyRequests(ms_io *MultiSelectIO)       { panic("Android SDK") }
func (*SelectionExternalStorage) Destroy()                                 { panic("Android SDK") }
func (SelectionExternalStorage) SetUserData(v uintptr)                     { panic("Android SDK") }
func (*SelectionExternalStorage) UserData() uintptr                        { panic("Android SDK") }
func (SelectionRequest) SetType(v SelectionRequestType)                    { panic("Android SDK") }
func (SelectionRequest) SetSelected(v bool)                                { panic("Android SDK") }
func (SelectionRequest) SetRangeDirection(v int)                           { panic("Android SDK") }
func (SelectionRequest) SetRangeFirstItem(v SelectionUserData)             { panic("Android SDK") }
func (SelectionRequest) SetRangeLastItem(v SelectionUserData)              { panic("Android SDK") }
func (*SelectionRequest) Type() SelectionRequestType                       { panic("Android SDK") }
func (*SelectionRequest) Selected() bool                                   { panic("Android SDK") }
func (*SelectionRequest) RangeDirection() int                              { panic("Android SDK") }
func (*SelectionRequest) RangeFirstItem() SelectionUserData                { panic("Android SDK") }
func (*SelectionRequest) RangeLastItem() SelectionUserData                 { panic("Android SDK") }
func Separator()                                                           { panic("Android SDK") }
func SeparatorText(label string)                                           { panic("Android SDK") }
func SetAllocatorFunctions(alloc_func MemAllocFunc, free_func MemFreeFunc) { panic("Android SDK") }
func SetAllocatorFunctionsV(alloc_func MemAllocFunc, free_func MemFreeFunc, user_data uintptr) {
	panic("Android SDK")
}
func SetClipboardText(text string)                                    { panic("Android SDK") }
func SetColorEditOptions(flags ColorEditFlags)                        { panic("Android SDK") }
func SetColumnOffset(column_index int32, offset_x float32)            { panic("Android SDK") }
func SetColumnWidth(column_index int32, width float32)                { panic("Android SDK") }
func SetCurrentContext(ctx *Context)                                  { panic("Android SDK") }
func SetCursorPos(local_pos Vec2)                                     { panic("Android SDK") }
func SetCursorPosX(local_x float32)                                   { panic("Android SDK") }
func SetCursorPosY(local_y float32)                                   { panic("Android SDK") }
func SetCursorScreenPos(pos Vec2)                                     { panic("Android SDK") }
func SetDragDropPayload(typeArg string, data uintptr, sz uint64) bool { panic("Android SDK") }
func SetDragDropPayloadV(typeArg string, data uintptr, sz uint64, cond Cond) bool {
	panic("Android SDK")
}
func SetItemDefaultFocus()                                               { panic("Android SDK") }
func SetItemKeyOwner(key Key)                                            { panic("Android SDK") }
func SetItemTooltip(fmt string)                                          { panic("Android SDK") }
func SetKeyboardFocusHere()                                              { panic("Android SDK") }
func SetKeyboardFocusHereV(offset int32)                                 { panic("Android SDK") }
func SetMouseCursor(cursor_type MouseCursor)                             { panic("Android SDK") }
func SetNavCursorVisible(visible bool)                                   { panic("Android SDK") }
func SetNextFrameWantCaptureKeyboard(want_capture_keyboard bool)         { panic("Android SDK") }
func SetNextFrameWantCaptureMouse(want_capture_mouse bool)               { panic("Android SDK") }
func SetNextItemAllowOverlap()                                           { panic("Android SDK") }
func SetNextItemOpen(is_open bool)                                       { panic("Android SDK") }
func SetNextItemOpenV(is_open bool, cond Cond)                           { panic("Android SDK") }
func SetNextItemSelectionUserData(selection_user_data SelectionUserData) { panic("Android SDK") }
func SetNextItemShortcut(key_chord KeyChord)                             { panic("Android SDK") }
func SetNextItemShortcutV(key_chord KeyChord, flags InputFlags)          { panic("Android SDK") }
func SetNextItemStorageID(storage_id ID)                                 { panic("Android SDK") }
func SetNextItemWidth(item_width float32)                                { panic("Android SDK") }
func SetNextWindowBgAlpha(alpha float32)                                 { panic("Android SDK") }
func SetNextWindowClass(window_class *WindowClass)                       { panic("Android SDK") }
func SetNextWindowCollapsed(collapsed bool)                              { panic("Android SDK") }
func SetNextWindowCollapsedV(collapsed bool, cond Cond)                  { panic("Android SDK") }
func SetNextWindowContentSize(size Vec2)                                 { panic("Android SDK") }
func SetNextWindowDockID(dock_id ID)                                     { panic("Android SDK") }
func SetNextWindowDockIDV(dock_id ID, cond Cond)                         { panic("Android SDK") }
func SetNextWindowFocus()                                                { panic("Android SDK") }
func SetNextWindowPos(pos Vec2)                                          { panic("Android SDK") }
func SetNextWindowPosV(pos Vec2, cond Cond, pivot Vec2)                  { panic("Android SDK") }
func SetNextWindowScroll(scroll Vec2)                                    { panic("Android SDK") }
func SetNextWindowSize(size Vec2)                                        { panic("Android SDK") }
func SetNextWindowSizeConstraints(size_min Vec2, size_max Vec2)          { panic("Android SDK") }
func SetNextWindowSizeConstraintsV(size_min Vec2, size_max Vec2, custom_callback SizeCallback, custom_callback_data uintptr) {
	panic("Android SDK")
}
func SetNextWindowSizeV(size Vec2, cond Cond)                         { panic("Android SDK") }
func SetNextWindowViewport(viewport_id ID)                            { panic("Android SDK") }
func SetScrollFromPosXFloat(local_x float32)                          { panic("Android SDK") }
func SetScrollFromPosXFloatV(local_x float32, center_x_ratio float32) { panic("Android SDK") }
func SetScrollFromPosYFloat(local_y float32)                          { panic("Android SDK") }
func SetScrollFromPosYFloatV(local_y float32, center_y_ratio float32) { panic("Android SDK") }
func SetScrollHereX()                                                 { panic("Android SDK") }
func SetScrollHereXV(center_x_ratio float32)                          { panic("Android SDK") }
func SetScrollHereY()                                                 { panic("Android SDK") }
func SetScrollHereYV(center_y_ratio float32)                          { panic("Android SDK") }
func SetScrollXFloat(scroll_x float32)                                { panic("Android SDK") }
func SetScrollYFloat(scroll_y float32)                                { panic("Android SDK") }
func SetStateStorage(storage *Storage)                                { panic("Android SDK") }
func SetTabItemClosed(tab_or_docked_window_label string)              { panic("Android SDK") }
func SetTooltip(fmt string)                                           { panic("Android SDK") }
func SetWindowCollapsedBool(collapsed bool)                           { panic("Android SDK") }
func SetWindowCollapsedBoolV(collapsed bool, cond Cond)               { panic("Android SDK") }
func SetWindowCollapsedStr(name string, collapsed bool)               { panic("Android SDK") }
func SetWindowCollapsedStrV(name string, collapsed bool, cond Cond)   { panic("Android SDK") }
func SetWindowFocus()                                                 { panic("Android SDK") }
func SetWindowFocusStr(name string)                                   { panic("Android SDK") }
func SetWindowFontScale(scale float32)                                { panic("Android SDK") }
func SetWindowPosStr(name string, pos Vec2)                           { panic("Android SDK") }
func SetWindowPosStrV(name string, pos Vec2, cond Cond)               { panic("Android SDK") }
func SetWindowPosVec2(pos Vec2)                                       { panic("Android SDK") }
func SetWindowPosVec2V(pos Vec2, cond Cond)                           { panic("Android SDK") }
func SetWindowSizeStr(name string, size Vec2)                         { panic("Android SDK") }
func SetWindowSizeStrV(name string, size Vec2, cond Cond)             { panic("Android SDK") }
func SetWindowSizeVec2(size Vec2)                                     { panic("Android SDK") }
func SetWindowSizeVec2V(size Vec2, cond Cond)                         { panic("Android SDK") }
func (*SettingsHandler) InternalDestroy()                             { panic("Android SDK") }
func (SettingsHandler) SetTypeName(v string)                          { panic("Android SDK") }
func (SettingsHandler) SetTypeHash(v ID)                              { panic("Android SDK") }
func (SettingsHandler) SetUserData(v uintptr)                         { panic("Android SDK") }
func (*SettingsHandler) TypeName() string                             { panic("Android SDK") }
func (*SettingsHandler) TypeHash() ID                                 { panic("Android SDK") }
func (*SettingsHandler) UserData() uintptr                            { panic("Android SDK") }
func Shortcut(key_chord KeyChord) bool                                { panic("Android SDK") }
func ShortcutNilV(key_chord KeyChord, flags InputFlags) bool          { panic("Android SDK") }
func ShowAboutWindow()                                                { panic("Android SDK") }
func ShowAboutWindowV(p_open *bool)                                   { panic("Android SDK") }
func ShowDebugLogWindow()                                             { panic("Android SDK") }
func ShowDebugLogWindowV(p_open *bool)                                { panic("Android SDK") }
func ShowDemoWindow()                                                 { panic("Android SDK") }
func ShowDemoWindowV(p_open *bool)                                    { panic("Android SDK") }
func ShowFontSelector(label string)                                   { panic("Android SDK") }
func ShowIDStackToolWindow()                                          { panic("Android SDK") }
func ShowIDStackToolWindowV(p_open *bool)                             { panic("Android SDK") }
func ShowMetricsWindow()                                              { panic("Android SDK") }
func ShowMetricsWindowV(p_open *bool)                                 { panic("Android SDK") }
func ShowStyleEditor()                                                { panic("Android SDK") }
func ShowStyleEditorV(ref *Style)                                     { panic("Android SDK") }
func ShowStyleSelector(label string) bool                             { panic("Android SDK") }
func ShowUserGuide()                                                  { panic("Android SDK") }
func (ShrinkWidthItem) SetIndex(v int32)                              { panic("Android SDK") }
func (ShrinkWidthItem) SetWidth(v float32)                            { panic("Android SDK") }
func (ShrinkWidthItem) SetInitialWidth(v float32)                     { panic("Android SDK") }
func (*ShrinkWidthItem) Index() int32                                 { panic("Android SDK") }
func (*ShrinkWidthItem) Width() float32                               { panic("Android SDK") }
func (*ShrinkWidthItem) InitialWidth() float32                        { panic("Android SDK") }
func (SizeCallbackData) SetUserData(v uintptr)                        { panic("Android SDK") }
func (SizeCallbackData) SetPos(v Vec2)                                { panic("Android SDK") }
func (SizeCallbackData) SetCurrentSize(v Vec2)                        { panic("Android SDK") }
func (SizeCallbackData) SetDesiredSize(v Vec2)                        { panic("Android SDK") }
func (*SizeCallbackData) UserData() uintptr                           { panic("Android SDK") }
func (*SizeCallbackData) Pos() Vec2                                   { panic("Android SDK") }
func (*SizeCallbackData) CurrentSize() Vec2                           { panic("Android SDK") }
func (*SizeCallbackData) DesiredSize() Vec2                           { panic("Android SDK") }
func SliderAngle(label string, v_rad *float32) bool                   { panic("Android SDK") }
func SliderAngleV(label string, v_rad *float32, v_degrees_min float32, v_degrees_max float32, format string, flags SliderFlags) bool {
	panic("Android SDK")
}
func SliderFloat(label string, v *float32, v_min float32, v_max float32) bool { panic("Android SDK") }
func SliderFloat2(label string, v *[2]float32, v_min float32, v_max float32) bool {
	panic("Android SDK")
}
func SliderFloat2V(label string, v *[2]float32, v_min float32, v_max float32, format string, flags SliderFlags) bool {
	panic("Android SDK")
}
func SliderFloat3(label string, v *[3]float32, v_min float32, v_max float32) bool {
	panic("Android SDK")
}
func SliderFloat3V(label string, v *[3]float32, v_min float32, v_max float32, format string, flags SliderFlags) bool {
	panic("Android SDK")
}
func SliderFloat4(label string, v *[4]float32, v_min float32, v_max float32) bool {
	panic("Android SDK")
}
func SliderFloat4V(label string, v *[4]float32, v_min float32, v_max float32, format string, flags SliderFlags) bool {
	panic("Android SDK")
}
func SliderFloatV(label string, v *float32, v_min float32, v_max float32, format string, flags SliderFlags) bool {
	panic("Android SDK")
}
func SliderInt(label string, v *int32, v_min int32, v_max int32) bool     { panic("Android SDK") }
func SliderInt2(label string, v *[2]int32, v_min int32, v_max int32) bool { panic("Android SDK") }
func SliderInt2V(label string, v *[2]int32, v_min int32, v_max int32, format string, flags SliderFlags) bool {
	panic("Android SDK")
}
func SliderInt3(label string, v *[3]int32, v_min int32, v_max int32) bool { panic("Android SDK") }
func SliderInt3V(label string, v *[3]int32, v_min int32, v_max int32, format string, flags SliderFlags) bool {
	panic("Android SDK")
}
func SliderInt4(label string, v *[4]int32, v_min int32, v_max int32) bool { panic("Android SDK") }
func SliderInt4V(label string, v *[4]int32, v_min int32, v_max int32, format string, flags SliderFlags) bool {
	panic("Android SDK")
}
func SliderIntV(label string, v *int32, v_min int32, v_max int32, format string, flags SliderFlags) bool {
	panic("Android SDK")
}
func SliderScalar(label string, data_type DataType, p_data uintptr, p_min uintptr, p_max uintptr) bool {
	panic("Android SDK")
}
func SliderScalarN(label string, data_type DataType, p_data uintptr, components int32, p_min uintptr, p_max uintptr) bool {
	panic("Android SDK")
}
func SliderScalarNV(label string, data_type DataType, p_data uintptr, components int32, p_min uintptr, p_max uintptr, format string, flags SliderFlags) bool {
	panic("Android SDK")
}
func SliderScalarV(label string, data_type DataType, p_data uintptr, p_min uintptr, p_max uintptr, format string, flags SliderFlags) bool {
	panic("Android SDK")
}
func SmallButton(label string) bool                                       { panic("Android SDK") }
func Spacing()                                                            { panic("Android SDK") }
func (*StackLevelInfo) InternalDestroy()                                  { panic("Android SDK") }
func (StackLevelInfo) SetID(v ID)                                         { panic("Android SDK") }
func (StackLevelInfo) SetQueryFrameCount(v int)                           { panic("Android SDK") }
func (StackLevelInfo) SetQuerySuccess(v bool)                             { panic("Android SDK") }
func (StackLevelInfo) SetDataType(v int)                                  { panic("Android SDK") }
func (StackLevelInfo) SetDescOffset(v int32)                              { panic("Android SDK") }
func (*StackLevelInfo) ID() ID                                            { panic("Android SDK") }
func (*StackLevelInfo) QueryFrameCount() int                              { panic("Android SDK") }
func (*StackLevelInfo) QuerySuccess() bool                                { panic("Android SDK") }
func (*StackLevelInfo) DataType() int                                     { panic("Android SDK") }
func (*StackLevelInfo) DescOffset() int32                                 { panic("Android SDK") }
func StateStorage() *Storage                                              { panic("Android SDK") }
func (*Storage) BuildSortByKey()                                          { panic("Android SDK") }
func (*Storage) Clear()                                                   { panic("Android SDK") }
func (*Storage) BoolV(key ID, default_val bool) bool                      { panic("Android SDK") }
func (*Storage) BoolRefV(key ID, default_val bool) *bool                  { panic("Android SDK") }
func (*Storage) FloatV(key ID, default_val float32) float32               { panic("Android SDK") }
func (*Storage) FloatRefV(key ID, default_val float32) *float32           { panic("Android SDK") }
func (*Storage) IntV(key ID, default_val int32) int32                     { panic("Android SDK") }
func (*Storage) IntRefV(key ID, default_val int32) *int32                 { panic("Android SDK") }
func (*Storage) VoidPtr(key ID) uintptr                                   { panic("Android SDK") }
func (*Storage) SetAllInt(val int32)                                      { panic("Android SDK") }
func (*Storage) SetBool(key ID, val bool)                                 { panic("Android SDK") }
func (*Storage) SetFloat(key ID, val float32)                             { panic("Android SDK") }
func (*Storage) SetInt(key ID, val int32)                                 { panic("Android SDK") }
func (*Storage) SetVoidPtr(key ID, val uintptr)                           { panic("Android SDK") }
func (*Storage) Bool(key ID) bool                                         { panic("Android SDK") }
func (*Storage) BoolRef(key ID) *bool                                     { panic("Android SDK") }
func (*Storage) Float(key ID) float32                                     { panic("Android SDK") }
func (*Storage) FloatRef(key ID) *float32                                 { panic("Android SDK") }
func (*Storage) Int(key ID) int32                                         { panic("Android SDK") }
func (*Storage) IntRef(key ID) *int32                                     { panic("Android SDK") }
func (Storage) SetData(v pkg0.Vector[StoragePair])                        { panic("Android SDK") }
func (*Storage) Data() pkg0.Vector[StoragePair]                           { panic("Android SDK") }
func (*StoragePair) Destroy()                                             { panic("Android SDK") }
func (StoragePair) SetKey(v ID)                                           { panic("Android SDK") }
func (*StoragePair) Key() ID                                              { panic("Android SDK") }
func (*Style) ScaleAllSizes(scale_factor float32)                         { panic("Android SDK") }
func (*Style) Destroy()                                                   { panic("Android SDK") }
func (Style) SetFontSizeBase(v float32)                                   { panic("Android SDK") }
func (Style) SetFontScaleMain(v float32)                                  { panic("Android SDK") }
func (Style) SetFontScaleDpi(v float32)                                   { panic("Android SDK") }
func (Style) SetAlpha(v float32)                                          { panic("Android SDK") }
func (Style) SetDisabledAlpha(v float32)                                  { panic("Android SDK") }
func (Style) SetWindowPadding(v Vec2)                                     { panic("Android SDK") }
func (Style) SetWindowRounding(v float32)                                 { panic("Android SDK") }
func (Style) SetWindowBorderSize(v float32)                               { panic("Android SDK") }
func (Style) SetWindowBorderHoverPadding(v float32)                       { panic("Android SDK") }
func (Style) SetWindowMinSize(v Vec2)                                     { panic("Android SDK") }
func (Style) SetWindowTitleAlign(v Vec2)                                  { panic("Android SDK") }
func (Style) SetWindowMenuButtonPosition(v Dir)                           { panic("Android SDK") }
func (Style) SetChildRounding(v float32)                                  { panic("Android SDK") }
func (Style) SetChildBorderSize(v float32)                                { panic("Android SDK") }
func (Style) SetPopupRounding(v float32)                                  { panic("Android SDK") }
func (Style) SetPopupBorderSize(v float32)                                { panic("Android SDK") }
func (Style) SetFramePadding(v Vec2)                                      { panic("Android SDK") }
func (Style) SetFrameRounding(v float32)                                  { panic("Android SDK") }
func (Style) SetFrameBorderSize(v float32)                                { panic("Android SDK") }
func (Style) SetItemSpacing(v Vec2)                                       { panic("Android SDK") }
func (Style) SetItemInnerSpacing(v Vec2)                                  { panic("Android SDK") }
func (Style) SetCellPadding(v Vec2)                                       { panic("Android SDK") }
func (Style) SetTouchExtraPadding(v Vec2)                                 { panic("Android SDK") }
func (Style) SetIndentSpacing(v float32)                                  { panic("Android SDK") }
func (Style) SetColumnsMinSpacing(v float32)                              { panic("Android SDK") }
func (Style) SetScrollbarSize(v float32)                                  { panic("Android SDK") }
func (Style) SetScrollbarRounding(v float32)                              { panic("Android SDK") }
func (Style) SetScrollbarPadding(v float32)                               { panic("Android SDK") }
func (Style) SetGrabMinSize(v float32)                                    { panic("Android SDK") }
func (Style) SetGrabRounding(v float32)                                   { panic("Android SDK") }
func (Style) SetLogSliderDeadzone(v float32)                              { panic("Android SDK") }
func (Style) SetImageBorderSize(v float32)                                { panic("Android SDK") }
func (Style) SetTabRounding(v float32)                                    { panic("Android SDK") }
func (Style) SetTabBorderSize(v float32)                                  { panic("Android SDK") }
func (Style) SetTabMinWidthBase(v float32)                                { panic("Android SDK") }
func (Style) SetTabMinWidthShrink(v float32)                              { panic("Android SDK") }
func (Style) SetTabCloseButtonMinWidthSelected(v float32)                 { panic("Android SDK") }
func (Style) SetTabCloseButtonMinWidthUnselected(v float32)               { panic("Android SDK") }
func (Style) SetTabBarBorderSize(v float32)                               { panic("Android SDK") }
func (Style) SetTabBarOverlineSize(v float32)                             { panic("Android SDK") }
func (Style) SetTableAngledHeadersAngle(v float32)                        { panic("Android SDK") }
func (Style) SetTableAngledHeadersTextAlign(v Vec2)                       { panic("Android SDK") }
func (Style) SetTreeLinesFlags(v TreeNodeFlags)                           { panic("Android SDK") }
func (Style) SetTreeLinesSize(v float32)                                  { panic("Android SDK") }
func (Style) SetTreeLinesRounding(v float32)                              { panic("Android SDK") }
func (Style) SetColorButtonPosition(v Dir)                                { panic("Android SDK") }
func (Style) SetButtonTextAlign(v Vec2)                                   { panic("Android SDK") }
func (Style) SetSelectableTextAlign(v Vec2)                               { panic("Android SDK") }
func (Style) SetSeparatorTextBorderSize(v float32)                        { panic("Android SDK") }
func (Style) SetSeparatorTextAlign(v Vec2)                                { panic("Android SDK") }
func (Style) SetSeparatorTextPadding(v Vec2)                              { panic("Android SDK") }
func (Style) SetDisplayWindowPadding(v Vec2)                              { panic("Android SDK") }
func (Style) SetDisplaySafeAreaPadding(v Vec2)                            { panic("Android SDK") }
func (Style) SetDockingNodeHasCloseButton(v bool)                         { panic("Android SDK") }
func (Style) SetDockingSeparatorSize(v float32)                           { panic("Android SDK") }
func (Style) SetMouseCursorScale(v float32)                               { panic("Android SDK") }
func (Style) SetAntiAliasedLines(v bool)                                  { panic("Android SDK") }
func (Style) SetAntiAliasedLinesUseTex(v bool)                            { panic("Android SDK") }
func (Style) SetAntiAliasedFill(v bool)                                   { panic("Android SDK") }
func (Style) SetCurveTessellationTol(v float32)                           { panic("Android SDK") }
func (Style) SetCircleTessellationMaxError(v float32)                     { panic("Android SDK") }
func (Style) SetColors(v *[61]Vec4)                                       { panic("Android SDK") }
func (Style) SetHoverStationaryDelay(v float32)                           { panic("Android SDK") }
func (Style) SetHoverDelayShort(v float32)                                { panic("Android SDK") }
func (Style) SetHoverDelayNormal(v float32)                               { panic("Android SDK") }
func (Style) SetHoverFlagsForTooltipMouse(v HoveredFlags)                 { panic("Android SDK") }
func (Style) SetHoverFlagsForTooltipNav(v HoveredFlags)                   { panic("Android SDK") }
func (Style) SetMainScale(v float32)                                      { panic("Android SDK") }
func (Style) SetNextFrameFontSizeBase(v float32)                          { panic("Android SDK") }
func (*Style) FontSizeBase() float32                                      { panic("Android SDK") }
func (*Style) FontScaleMain() float32                                     { panic("Android SDK") }
func (*Style) FontScaleDpi() float32                                      { panic("Android SDK") }
func (*Style) Alpha() float32                                             { panic("Android SDK") }
func (*Style) DisabledAlpha() float32                                     { panic("Android SDK") }
func (*Style) WindowPadding() Vec2                                        { panic("Android SDK") }
func (*Style) WindowRounding() float32                                    { panic("Android SDK") }
func (*Style) WindowBorderSize() float32                                  { panic("Android SDK") }
func (*Style) WindowBorderHoverPadding() float32                          { panic("Android SDK") }
func (*Style) WindowMinSize() Vec2                                        { panic("Android SDK") }
func (*Style) WindowTitleAlign() Vec2                                     { panic("Android SDK") }
func (*Style) WindowMenuButtonPosition() Dir                              { panic("Android SDK") }
func (*Style) ChildRounding() float32                                     { panic("Android SDK") }
func (*Style) ChildBorderSize() float32                                   { panic("Android SDK") }
func (*Style) PopupRounding() float32                                     { panic("Android SDK") }
func (*Style) PopupBorderSize() float32                                   { panic("Android SDK") }
func (*Style) FramePadding() Vec2                                         { panic("Android SDK") }
func (*Style) FrameRounding() float32                                     { panic("Android SDK") }
func (*Style) FrameBorderSize() float32                                   { panic("Android SDK") }
func (*Style) ItemSpacing() Vec2                                          { panic("Android SDK") }
func (*Style) ItemInnerSpacing() Vec2                                     { panic("Android SDK") }
func (*Style) CellPadding() Vec2                                          { panic("Android SDK") }
func (*Style) TouchExtraPadding() Vec2                                    { panic("Android SDK") }
func (*Style) IndentSpacing() float32                                     { panic("Android SDK") }
func (*Style) ColumnsMinSpacing() float32                                 { panic("Android SDK") }
func (*Style) ScrollbarSize() float32                                     { panic("Android SDK") }
func (*Style) ScrollbarRounding() float32                                 { panic("Android SDK") }
func (*Style) ScrollbarPadding() float32                                  { panic("Android SDK") }
func (*Style) GrabMinSize() float32                                       { panic("Android SDK") }
func (*Style) GrabRounding() float32                                      { panic("Android SDK") }
func (*Style) LogSliderDeadzone() float32                                 { panic("Android SDK") }
func (*Style) ImageBorderSize() float32                                   { panic("Android SDK") }
func (*Style) TabRounding() float32                                       { panic("Android SDK") }
func (*Style) TabBorderSize() float32                                     { panic("Android SDK") }
func (*Style) TabMinWidthBase() float32                                   { panic("Android SDK") }
func (*Style) TabMinWidthShrink() float32                                 { panic("Android SDK") }
func (*Style) TabCloseButtonMinWidthSelected() float32                    { panic("Android SDK") }
func (*Style) TabCloseButtonMinWidthUnselected() float32                  { panic("Android SDK") }
func (*Style) TabBarBorderSize() float32                                  { panic("Android SDK") }
func (*Style) TabBarOverlineSize() float32                                { panic("Android SDK") }
func (*Style) TableAngledHeadersAngle() float32                           { panic("Android SDK") }
func (*Style) TableAngledHeadersTextAlign() Vec2                          { panic("Android SDK") }
func (*Style) TreeLinesFlags() TreeNodeFlags                              { panic("Android SDK") }
func (*Style) TreeLinesSize() float32                                     { panic("Android SDK") }
func (*Style) TreeLinesRounding() float32                                 { panic("Android SDK") }
func (*Style) ColorButtonPosition() Dir                                   { panic("Android SDK") }
func (*Style) ButtonTextAlign() Vec2                                      { panic("Android SDK") }
func (*Style) SelectableTextAlign() Vec2                                  { panic("Android SDK") }
func (*Style) SeparatorTextBorderSize() float32                           { panic("Android SDK") }
func (*Style) SeparatorTextAlign() Vec2                                   { panic("Android SDK") }
func (*Style) SeparatorTextPadding() Vec2                                 { panic("Android SDK") }
func (*Style) DisplayWindowPadding() Vec2                                 { panic("Android SDK") }
func (*Style) DisplaySafeAreaPadding() Vec2                               { panic("Android SDK") }
func (*Style) DockingNodeHasCloseButton() bool                            { panic("Android SDK") }
func (*Style) DockingSeparatorSize() float32                              { panic("Android SDK") }
func (*Style) MouseCursorScale() float32                                  { panic("Android SDK") }
func (*Style) AntiAliasedLines() bool                                     { panic("Android SDK") }
func (*Style) AntiAliasedLinesUseTex() bool                               { panic("Android SDK") }
func (*Style) AntiAliasedFill() bool                                      { panic("Android SDK") }
func (*Style) CurveTessellationTol() float32                              { panic("Android SDK") }
func (*Style) CircleTessellationMaxError() float32                        { panic("Android SDK") }
func (*Style) Colors() [61]Vec4                                           { panic("Android SDK") }
func (*Style) HoverStationaryDelay() float32                              { panic("Android SDK") }
func (*Style) HoverDelayShort() float32                                   { panic("Android SDK") }
func (*Style) HoverDelayNormal() float32                                  { panic("Android SDK") }
func (*Style) HoverFlagsForTooltipMouse() HoveredFlags                    { panic("Android SDK") }
func (*Style) HoverFlagsForTooltipNav() HoveredFlags                      { panic("Android SDK") }
func (*Style) MainScale() float32                                         { panic("Android SDK") }
func (*Style) NextFrameFontSizeBase() float32                             { panic("Android SDK") }
func StyleColorName(idx Col) string                                       { panic("Android SDK") }
func StyleColorVec4(idx Col) *Vec4                                        { panic("Android SDK") }
func StyleColorsClassic()                                                 { panic("Android SDK") }
func StyleColorsClassicV(dst *Style)                                      { panic("Android SDK") }
func StyleColorsDark()                                                    { panic("Android SDK") }
func StyleColorsDarkV(dst *Style)                                         { panic("Android SDK") }
func StyleColorsLight()                                                   { panic("Android SDK") }
func StyleColorsLightV(dst *Style)                                        { panic("Android SDK") }
func (*StyleMod) InternalDestroy()                                        { panic("Android SDK") }
func (StyleMod) SetVarIdx(v StyleVar)                                     { panic("Android SDK") }
func (*StyleMod) VarIdx() StyleVar                                        { panic("Android SDK") }
func (*StyleVarInfo) InternalVarPtr(parent uintptr) uintptr               { panic("Android SDK") }
func (StyleVarInfo) SetCount(v uint32)                                    { panic("Android SDK") }
func (StyleVarInfo) SetDataType(v DataType)                               { panic("Android SDK") }
func (StyleVarInfo) SetOffset(v uint32)                                   { panic("Android SDK") }
func (*StyleVarInfo) Count() uint32                                       { panic("Android SDK") }
func (*StyleVarInfo) DataType() DataType                                  { panic("Android SDK") }
func (*StyleVarInfo) Offset() uint32                                      { panic("Android SDK") }
func (*TabBar) InternalDestroy()                                          { panic("Android SDK") }
func (TabBar) SetWindow(v *Window)                                        { panic("Android SDK") }
func (TabBar) SetTabs(v pkg0.Vector[TabItem])                             { panic("Android SDK") }
func (TabBar) SetFlags(v TabBarFlags)                                     { panic("Android SDK") }
func (TabBar) SetID(v ID)                                                 { panic("Android SDK") }
func (TabBar) SetSelectedTabId(v ID)                                      { panic("Android SDK") }
func (TabBar) SetNextSelectedTabId(v ID)                                  { panic("Android SDK") }
func (TabBar) SetVisibleTabId(v ID)                                       { panic("Android SDK") }
func (TabBar) SetCurrFrameVisible(v int32)                                { panic("Android SDK") }
func (TabBar) SetPrevFrameVisible(v int32)                                { panic("Android SDK") }
func (TabBar) SetBarRect(v Rect)                                          { panic("Android SDK") }
func (TabBar) SetBarRectPrevWidth(v float32)                              { panic("Android SDK") }
func (TabBar) SetCurrTabsContentsHeight(v float32)                        { panic("Android SDK") }
func (TabBar) SetPrevTabsContentsHeight(v float32)                        { panic("Android SDK") }
func (TabBar) SetWidthAllTabs(v float32)                                  { panic("Android SDK") }
func (TabBar) SetWidthAllTabsIdeal(v float32)                             { panic("Android SDK") }
func (TabBar) SetScrollingAnim(v float32)                                 { panic("Android SDK") }
func (TabBar) SetScrollingTarget(v float32)                               { panic("Android SDK") }
func (TabBar) SetScrollingTargetDistToVisibility(v float32)               { panic("Android SDK") }
func (TabBar) SetScrollingSpeed(v float32)                                { panic("Android SDK") }
func (TabBar) SetScrollingRectMinX(v float32)                             { panic("Android SDK") }
func (TabBar) SetScrollingRectMaxX(v float32)                             { panic("Android SDK") }
func (TabBar) SetSeparatorMinX(v float32)                                 { panic("Android SDK") }
func (TabBar) SetSeparatorMaxX(v float32)                                 { panic("Android SDK") }
func (TabBar) SetReorderRequestTabId(v ID)                                { panic("Android SDK") }
func (TabBar) SetReorderRequestOffset(v int16)                            { panic("Android SDK") }
func (TabBar) SetBeginCount(v int)                                        { panic("Android SDK") }
func (TabBar) SetWantLayout(v bool)                                       { panic("Android SDK") }
func (TabBar) SetVisibleTabWasSubmitted(v bool)                           { panic("Android SDK") }
func (TabBar) SetTabsAddedNew(v bool)                                     { panic("Android SDK") }
func (TabBar) SetScrollButtonEnabled(v bool)                              { panic("Android SDK") }
func (TabBar) SetTabsActiveCount(v int16)                                 { panic("Android SDK") }
func (TabBar) SetLastTabItemIdx(v int16)                                  { panic("Android SDK") }
func (TabBar) SetItemSpacingY(v float32)                                  { panic("Android SDK") }
func (TabBar) SetFramePadding(v Vec2)                                     { panic("Android SDK") }
func (TabBar) SetBackupCursorPos(v Vec2)                                  { panic("Android SDK") }
func (TabBar) SetTabsNames(v TextBuffer)                                  { panic("Android SDK") }
func (*TabBar) Window() *Window                                           { panic("Android SDK") }
func (*TabBar) Tabs() pkg0.Vector[TabItem]                                { panic("Android SDK") }
func (*TabBar) Flags() TabBarFlags                                        { panic("Android SDK") }
func (*TabBar) ID() ID                                                    { panic("Android SDK") }
func (*TabBar) SelectedTabId() ID                                         { panic("Android SDK") }
func (*TabBar) NextSelectedTabId() ID                                     { panic("Android SDK") }
func (*TabBar) VisibleTabId() ID                                          { panic("Android SDK") }
func (*TabBar) CurrFrameVisible() int32                                   { panic("Android SDK") }
func (*TabBar) PrevFrameVisible() int32                                   { panic("Android SDK") }
func (*TabBar) BarRect() Rect                                             { panic("Android SDK") }
func (*TabBar) BarRectPrevWidth() float32                                 { panic("Android SDK") }
func (*TabBar) CurrTabsContentsHeight() float32                           { panic("Android SDK") }
func (*TabBar) PrevTabsContentsHeight() float32                           { panic("Android SDK") }
func (*TabBar) WidthAllTabs() float32                                     { panic("Android SDK") }
func (*TabBar) WidthAllTabsIdeal() float32                                { panic("Android SDK") }
func (*TabBar) ScrollingAnim() float32                                    { panic("Android SDK") }
func (*TabBar) ScrollingTarget() float32                                  { panic("Android SDK") }
func (*TabBar) ScrollingTargetDistToVisibility() float32                  { panic("Android SDK") }
func (*TabBar) ScrollingSpeed() float32                                   { panic("Android SDK") }
func (*TabBar) ScrollingRectMinX() float32                                { panic("Android SDK") }
func (*TabBar) ScrollingRectMaxX() float32                                { panic("Android SDK") }
func (*TabBar) SeparatorMinX() float32                                    { panic("Android SDK") }
func (*TabBar) SeparatorMaxX() float32                                    { panic("Android SDK") }
func (*TabBar) ReorderRequestTabId() ID                                   { panic("Android SDK") }
func (*TabBar) ReorderRequestOffset() int16                               { panic("Android SDK") }
func (*TabBar) BeginCount() int                                           { panic("Android SDK") }
func (*TabBar) WantLayout() bool                                          { panic("Android SDK") }
func (*TabBar) VisibleTabWasSubmitted() bool                              { panic("Android SDK") }
func (*TabBar) TabsAddedNew() bool                                        { panic("Android SDK") }
func (*TabBar) ScrollButtonEnabled() bool                                 { panic("Android SDK") }
func (*TabBar) TabsActiveCount() int16                                    { panic("Android SDK") }
func (*TabBar) LastTabItemIdx() int16                                     { panic("Android SDK") }
func (*TabBar) ItemSpacingY() float32                                     { panic("Android SDK") }
func (*TabBar) FramePadding() Vec2                                        { panic("Android SDK") }
func (*TabBar) BackupCursorPos() Vec2                                     { panic("Android SDK") }
func (*TabBar) TabsNames() TextBuffer                                     { panic("Android SDK") }
func (*TabItem) InternalDestroy()                                         { panic("Android SDK") }
func (TabItem) SetID(v ID)                                                { panic("Android SDK") }
func (TabItem) SetFlags(v TabItemFlags)                                   { panic("Android SDK") }
func (TabItem) SetWindow(v *Window)                                       { panic("Android SDK") }
func (TabItem) SetLastFrameVisible(v int32)                               { panic("Android SDK") }
func (TabItem) SetLastFrameSelected(v int32)                              { panic("Android SDK") }
func (TabItem) SetOffset(v float32)                                       { panic("Android SDK") }
func (TabItem) SetWidth(v float32)                                        { panic("Android SDK") }
func (TabItem) SetContentWidth(v float32)                                 { panic("Android SDK") }
func (TabItem) SetRequestedWidth(v float32)                               { panic("Android SDK") }
func (TabItem) SetNameOffset(v int)                                       { panic("Android SDK") }
func (TabItem) SetBeginOrder(v int16)                                     { panic("Android SDK") }
func (TabItem) SetIndexDuringLayout(v int16)                              { panic("Android SDK") }
func (TabItem) SetWantClose(v bool)                                       { panic("Android SDK") }
func (*TabItem) ID() ID                                                   { panic("Android SDK") }
func (*TabItem) Flags() TabItemFlags                                      { panic("Android SDK") }
func (*TabItem) Window() *Window                                          { panic("Android SDK") }
func (*TabItem) LastFrameVisible() int32                                  { panic("Android SDK") }
func (*TabItem) LastFrameSelected() int32                                 { panic("Android SDK") }
func (*TabItem) Offset() float32                                          { panic("Android SDK") }
func (*TabItem) Width() float32                                           { panic("Android SDK") }
func (*TabItem) ContentWidth() float32                                    { panic("Android SDK") }
func (*TabItem) RequestedWidth() float32                                  { panic("Android SDK") }
func (*TabItem) NameOffset() int                                          { panic("Android SDK") }
func (*TabItem) BeginOrder() int16                                        { panic("Android SDK") }
func (*TabItem) IndexDuringLayout() int16                                 { panic("Android SDK") }
func (*TabItem) WantClose() bool                                          { panic("Android SDK") }
func TabItemButton(label string) bool                                     { panic("Android SDK") }
func TabItemButtonV(label string, flags TabItemFlags) bool                { panic("Android SDK") }
func (*Table) InternalDestroy()                                           { panic("Android SDK") }
func (Table) SetID(v ID)                                                  { panic("Android SDK") }
func (Table) SetFlags(v TableFlags)                                       { panic("Android SDK") }
func (Table) SetRawData(v uintptr)                                        { panic("Android SDK") }
func (Table) SetTempData(v *TableTempData)                                { panic("Android SDK") }
func (Table) SetEnabledMaskByDisplayOrder(v BitArrayPtr)                  { panic("Android SDK") }
func (Table) SetEnabledMaskByIndex(v BitArrayPtr)                         { panic("Android SDK") }
func (Table) SetVisibleMaskByIndex(v BitArrayPtr)                         { panic("Android SDK") }
func (Table) SetSettingsLoadedFlags(v TableFlags)                         { panic("Android SDK") }
func (Table) SetSettingsOffset(v int32)                                   { panic("Android SDK") }
func (Table) SetLastFrameActive(v int32)                                  { panic("Android SDK") }
func (Table) SetColumnsCount(v int32)                                     { panic("Android SDK") }
func (Table) SetCurrentRow(v int32)                                       { panic("Android SDK") }
func (Table) SetCurrentColumn(v int32)                                    { panic("Android SDK") }
func (Table) SetInstanceCurrent(v int16)                                  { panic("Android SDK") }
func (Table) SetInstanceInteracted(v int16)                               { panic("Android SDK") }
func (Table) SetRowPosY1(v float32)                                       { panic("Android SDK") }
func (Table) SetRowPosY2(v float32)                                       { panic("Android SDK") }
func (Table) SetRowMinHeight(v float32)                                   { panic("Android SDK") }
func (Table) SetRowCellPaddingY(v float32)                                { panic("Android SDK") }
func (Table) SetRowTextBaseline(v float32)                                { panic("Android SDK") }
func (Table) SetRowIndentOffsetX(v float32)                               { panic("Android SDK") }
func (Table) SetRowFlags(v TableRowFlags)                                 { panic("Android SDK") }
func (Table) SetLastRowFlags(v TableRowFlags)                             { panic("Android SDK") }
func (Table) SetRowBgColorCounter(v int32)                                { panic("Android SDK") }
func (Table) SetRowBgColor(v *[2]uint32)                                  { panic("Android SDK") }
func (Table) SetBorderColorStrong(v uint32)                               { panic("Android SDK") }
func (Table) SetBorderColorLight(v uint32)                                { panic("Android SDK") }
func (Table) SetBorderX1(v float32)                                       { panic("Android SDK") }
func (Table) SetBorderX2(v float32)                                       { panic("Android SDK") }
func (Table) SetHostIndentX(v float32)                                    { panic("Android SDK") }
func (Table) SetMinColumnWidth(v float32)                                 { panic("Android SDK") }
func (Table) SetOuterPaddingX(v float32)                                  { panic("Android SDK") }
func (Table) SetCellPaddingX(v float32)                                   { panic("Android SDK") }
func (Table) SetCellSpacingX1(v float32)                                  { panic("Android SDK") }
func (Table) SetCellSpacingX2(v float32)                                  { panic("Android SDK") }
func (Table) SetInnerWidth(v float32)                                     { panic("Android SDK") }
func (Table) SetColumnsGivenWidth(v float32)                              { panic("Android SDK") }
func (Table) SetColumnsAutoFitWidth(v float32)                            { panic("Android SDK") }
func (Table) SetColumnsStretchSumWeights(v float32)                       { panic("Android SDK") }
func (Table) SetResizedColumnNextWidth(v float32)                         { panic("Android SDK") }
func (Table) SetResizeLockMinContentsX2(v float32)                        { panic("Android SDK") }
func (Table) SetRefScale(v float32)                                       { panic("Android SDK") }
func (Table) SetAngledHeadersHeight(v float32)                            { panic("Android SDK") }
func (Table) SetAngledHeadersSlope(v float32)                             { panic("Android SDK") }
func (Table) SetOuterRect(v Rect)                                         { panic("Android SDK") }
func (Table) SetInnerRect(v Rect)                                         { panic("Android SDK") }
func (Table) SetWorkRect(v Rect)                                          { panic("Android SDK") }
func (Table) SetInnerClipRect(v Rect)                                     { panic("Android SDK") }
func (Table) SetBgClipRect(v Rect)                                        { panic("Android SDK") }
func (Table) SetBg0ClipRectForDrawCmd(v Rect)                             { panic("Android SDK") }
func (Table) SetBg2ClipRectForDrawCmd(v Rect)                             { panic("Android SDK") }
func (Table) SetHostClipRect(v Rect)                                      { panic("Android SDK") }
func (Table) SetHostBackupInnerClipRect(v Rect)                           { panic("Android SDK") }
func (Table) SetOuterWindow(v *Window)                                    { panic("Android SDK") }
func (Table) SetInnerWindow(v *Window)                                    { panic("Android SDK") }
func (Table) SetColumnsNames(v TextBuffer)                                { panic("Android SDK") }
func (Table) SetDrawSplitter(v *DrawListSplitter)                         { panic("Android SDK") }
func (Table) SetInstanceDataFirst(v TableInstanceData)                    { panic("Android SDK") }
func (Table) SetInstanceDataExtra(v pkg0.Vector[TableInstanceData])       { panic("Android SDK") }
func (Table) SetSortSpecsSingle(v TableColumnSortSpecs)                   { panic("Android SDK") }
func (Table) SetSortSpecsMulti(v pkg0.Vector[TableColumnSortSpecs])       { panic("Android SDK") }
func (Table) SetSortSpecs(v TableSortSpecs)                               { panic("Android SDK") }
func (Table) SetSortSpecsCount(v TableColumnIdx)                          { panic("Android SDK") }
func (Table) SetColumnsEnabledCount(v TableColumnIdx)                     { panic("Android SDK") }
func (Table) SetColumnsEnabledFixedCount(v TableColumnIdx)                { panic("Android SDK") }
func (Table) SetDeclColumnsCount(v TableColumnIdx)                        { panic("Android SDK") }
func (Table) SetAngledHeadersCount(v TableColumnIdx)                      { panic("Android SDK") }
func (Table) SetHoveredColumnBody(v TableColumnIdx)                       { panic("Android SDK") }
func (Table) SetHoveredColumnBorder(v TableColumnIdx)                     { panic("Android SDK") }
func (Table) SetHighlightColumnHeader(v TableColumnIdx)                   { panic("Android SDK") }
func (Table) SetAutoFitSingleColumn(v TableColumnIdx)                     { panic("Android SDK") }
func (Table) SetResizedColumn(v TableColumnIdx)                           { panic("Android SDK") }
func (Table) SetLastResizedColumn(v TableColumnIdx)                       { panic("Android SDK") }
func (Table) SetHeldHeaderColumn(v TableColumnIdx)                        { panic("Android SDK") }
func (Table) SetReorderColumn(v TableColumnIdx)                           { panic("Android SDK") }
func (Table) SetReorderColumnDir(v TableColumnIdx)                        { panic("Android SDK") }
func (Table) SetLeftMostEnabledColumn(v TableColumnIdx)                   { panic("Android SDK") }
func (Table) SetRightMostEnabledColumn(v TableColumnIdx)                  { panic("Android SDK") }
func (Table) SetLeftMostStretchedColumn(v TableColumnIdx)                 { panic("Android SDK") }
func (Table) SetRightMostStretchedColumn(v TableColumnIdx)                { panic("Android SDK") }
func (Table) SetContextPopupColumn(v TableColumnIdx)                      { panic("Android SDK") }
func (Table) SetFreezeRowsRequest(v TableColumnIdx)                       { panic("Android SDK") }
func (Table) SetFreezeRowsCount(v TableColumnIdx)                         { panic("Android SDK") }
func (Table) SetFreezeColumnsRequest(v TableColumnIdx)                    { panic("Android SDK") }
func (Table) SetFreezeColumnsCount(v TableColumnIdx)                      { panic("Android SDK") }
func (Table) SetRowCellDataCurrent(v TableColumnIdx)                      { panic("Android SDK") }
func (Table) SetDummyDrawChannel(v TableDrawChannelIdx)                   { panic("Android SDK") }
func (Table) SetBg2DrawChannelCurrent(v TableDrawChannelIdx)              { panic("Android SDK") }
func (Table) SetBg2DrawChannelUnfrozen(v TableDrawChannelIdx)             { panic("Android SDK") }
func (Table) SetNavLayer(v int)                                           { panic("Android SDK") }
func (Table) SetIsLayoutLocked(v bool)                                    { panic("Android SDK") }
func (Table) SetIsInsideRow(v bool)                                       { panic("Android SDK") }
func (Table) SetIsInitializing(v bool)                                    { panic("Android SDK") }
func (Table) SetIsSortSpecsDirty(v bool)                                  { panic("Android SDK") }
func (Table) SetIsUsingHeaders(v bool)                                    { panic("Android SDK") }
func (Table) SetIsContextPopupOpen(v bool)                                { panic("Android SDK") }
func (Table) SetDisableDefaultContextMenu(v bool)                         { panic("Android SDK") }
func (Table) SetIsSettingsRequestLoad(v bool)                             { panic("Android SDK") }
func (Table) SetIsSettingsDirty(v bool)                                   { panic("Android SDK") }
func (Table) SetIsDefaultDisplayOrder(v bool)                             { panic("Android SDK") }
func (Table) SetIsResetAllRequest(v bool)                                 { panic("Android SDK") }
func (Table) SetIsResetDisplayOrderRequest(v bool)                        { panic("Android SDK") }
func (Table) SetIsUnfrozenRows(v bool)                                    { panic("Android SDK") }
func (Table) SetIsDefaultSizingPolicy(v bool)                             { panic("Android SDK") }
func (Table) SetIsActiveIdAliveBeforeTable(v bool)                        { panic("Android SDK") }
func (Table) SetIsActiveIdInTable(v bool)                                 { panic("Android SDK") }
func (Table) SetHasScrollbarYCurr(v bool)                                 { panic("Android SDK") }
func (Table) SetHasScrollbarYPrev(v bool)                                 { panic("Android SDK") }
func (Table) SetMemoryCompacted(v bool)                                   { panic("Android SDK") }
func (Table) SetHostSkipItems(v bool)                                     { panic("Android SDK") }
func (*Table) ID() ID                                                     { panic("Android SDK") }
func (*Table) Flags() TableFlags                                          { panic("Android SDK") }
func (*Table) RawData() uintptr                                           { panic("Android SDK") }
func (*Table) TempData() *TableTempData                                   { panic("Android SDK") }
func (*Table) EnabledMaskByDisplayOrder() BitArrayPtr                     { panic("Android SDK") }
func (*Table) EnabledMaskByIndex() BitArrayPtr                            { panic("Android SDK") }
func (*Table) VisibleMaskByIndex() BitArrayPtr                            { panic("Android SDK") }
func (*Table) SettingsLoadedFlags() TableFlags                            { panic("Android SDK") }
func (*Table) SettingsOffset() int32                                      { panic("Android SDK") }
func (*Table) LastFrameActive() int32                                     { panic("Android SDK") }
func (*Table) ColumnsCount() int32                                        { panic("Android SDK") }
func (*Table) CurrentRow() int32                                          { panic("Android SDK") }
func (*Table) CurrentColumn() int32                                       { panic("Android SDK") }
func (*Table) InstanceCurrent() int16                                     { panic("Android SDK") }
func (*Table) InstanceInteracted() int16                                  { panic("Android SDK") }
func (*Table) RowPosY1() float32                                          { panic("Android SDK") }
func (*Table) RowPosY2() float32                                          { panic("Android SDK") }
func (*Table) RowMinHeight() float32                                      { panic("Android SDK") }
func (*Table) RowCellPaddingY() float32                                   { panic("Android SDK") }
func (*Table) RowTextBaseline() float32                                   { panic("Android SDK") }
func (*Table) RowIndentOffsetX() float32                                  { panic("Android SDK") }
func (*Table) RowFlags() TableRowFlags                                    { panic("Android SDK") }
func (*Table) LastRowFlags() TableRowFlags                                { panic("Android SDK") }
func (*Table) RowBgColorCounter() int32                                   { panic("Android SDK") }
func (*Table) RowBgColor() [2]uint32                                      { panic("Android SDK") }
func (*Table) BorderColorStrong() uint32                                  { panic("Android SDK") }
func (*Table) BorderColorLight() uint32                                   { panic("Android SDK") }
func (*Table) BorderX1() float32                                          { panic("Android SDK") }
func (*Table) BorderX2() float32                                          { panic("Android SDK") }
func (*Table) HostIndentX() float32                                       { panic("Android SDK") }
func (*Table) MinColumnWidth() float32                                    { panic("Android SDK") }
func (*Table) OuterPaddingX() float32                                     { panic("Android SDK") }
func (*Table) CellPaddingX() float32                                      { panic("Android SDK") }
func (*Table) CellSpacingX1() float32                                     { panic("Android SDK") }
func (*Table) CellSpacingX2() float32                                     { panic("Android SDK") }
func (*Table) InnerWidth() float32                                        { panic("Android SDK") }
func (*Table) ColumnsGivenWidth() float32                                 { panic("Android SDK") }
func (*Table) ColumnsAutoFitWidth() float32                               { panic("Android SDK") }
func (*Table) ColumnsStretchSumWeights() float32                          { panic("Android SDK") }
func (*Table) ResizedColumnNextWidth() float32                            { panic("Android SDK") }
func (*Table) ResizeLockMinContentsX2() float32                           { panic("Android SDK") }
func (*Table) RefScale() float32                                          { panic("Android SDK") }
func (*Table) AngledHeadersHeight() float32                               { panic("Android SDK") }
func (*Table) AngledHeadersSlope() float32                                { panic("Android SDK") }
func (*Table) OuterRect() Rect                                            { panic("Android SDK") }
func (*Table) InnerRect() Rect                                            { panic("Android SDK") }
func (*Table) WorkRect() Rect                                             { panic("Android SDK") }
func (*Table) InnerClipRect() Rect                                        { panic("Android SDK") }
func (*Table) BgClipRect() Rect                                           { panic("Android SDK") }
func (*Table) Bg0ClipRectForDrawCmd() Rect                                { panic("Android SDK") }
func (*Table) Bg2ClipRectForDrawCmd() Rect                                { panic("Android SDK") }
func (*Table) HostClipRect() Rect                                         { panic("Android SDK") }
func (*Table) HostBackupInnerClipRect() Rect                              { panic("Android SDK") }
func (*Table) OuterWindow() *Window                                       { panic("Android SDK") }
func (*Table) InnerWindow() *Window                                       { panic("Android SDK") }
func (*Table) ColumnsNames() TextBuffer                                   { panic("Android SDK") }
func (*Table) DrawSplitter() *DrawListSplitter                            { panic("Android SDK") }
func (*Table) InstanceDataFirst() TableInstanceData                       { panic("Android SDK") }
func (*Table) InstanceDataExtra() pkg0.Vector[TableInstanceData]          { panic("Android SDK") }
func (*Table) SortSpecsSingle() TableColumnSortSpecs                      { panic("Android SDK") }
func (*Table) SortSpecsMulti() pkg0.Vector[TableColumnSortSpecs]          { panic("Android SDK") }
func (*Table) SortSpecs() TableSortSpecs                                  { panic("Android SDK") }
func (*Table) SortSpecsCount() TableColumnIdx                             { panic("Android SDK") }
func (*Table) ColumnsEnabledCount() TableColumnIdx                        { panic("Android SDK") }
func (*Table) ColumnsEnabledFixedCount() TableColumnIdx                   { panic("Android SDK") }
func (*Table) DeclColumnsCount() TableColumnIdx                           { panic("Android SDK") }
func (*Table) AngledHeadersCount() TableColumnIdx                         { panic("Android SDK") }
func (*Table) HoveredColumnBody() TableColumnIdx                          { panic("Android SDK") }
func (*Table) HoveredColumnBorder() TableColumnIdx                        { panic("Android SDK") }
func (*Table) HighlightColumnHeader() TableColumnIdx                      { panic("Android SDK") }
func (*Table) AutoFitSingleColumn() TableColumnIdx                        { panic("Android SDK") }
func (*Table) ResizedColumn() TableColumnIdx                              { panic("Android SDK") }
func (*Table) LastResizedColumn() TableColumnIdx                          { panic("Android SDK") }
func (*Table) HeldHeaderColumn() TableColumnIdx                           { panic("Android SDK") }
func (*Table) ReorderColumn() TableColumnIdx                              { panic("Android SDK") }
func (*Table) ReorderColumnDir() TableColumnIdx                           { panic("Android SDK") }
func (*Table) LeftMostEnabledColumn() TableColumnIdx                      { panic("Android SDK") }
func (*Table) RightMostEnabledColumn() TableColumnIdx                     { panic("Android SDK") }
func (*Table) LeftMostStretchedColumn() TableColumnIdx                    { panic("Android SDK") }
func (*Table) RightMostStretchedColumn() TableColumnIdx                   { panic("Android SDK") }
func (*Table) ContextPopupColumn() TableColumnIdx                         { panic("Android SDK") }
func (*Table) FreezeRowsRequest() TableColumnIdx                          { panic("Android SDK") }
func (*Table) FreezeRowsCount() TableColumnIdx                            { panic("Android SDK") }
func (*Table) FreezeColumnsRequest() TableColumnIdx                       { panic("Android SDK") }
func (*Table) FreezeColumnsCount() TableColumnIdx                         { panic("Android SDK") }
func (*Table) RowCellDataCurrent() TableColumnIdx                         { panic("Android SDK") }
func (*Table) DummyDrawChannel() TableDrawChannelIdx                      { panic("Android SDK") }
func (*Table) Bg2DrawChannelCurrent() TableDrawChannelIdx                 { panic("Android SDK") }
func (*Table) Bg2DrawChannelUnfrozen() TableDrawChannelIdx                { panic("Android SDK") }
func (*Table) NavLayer() int                                              { panic("Android SDK") }
func (*Table) IsLayoutLocked() bool                                       { panic("Android SDK") }
func (*Table) IsInsideRow() bool                                          { panic("Android SDK") }
func (*Table) IsInitializing() bool                                       { panic("Android SDK") }
func (*Table) IsSortSpecsDirty() bool                                     { panic("Android SDK") }
func (*Table) IsUsingHeaders() bool                                       { panic("Android SDK") }
func (*Table) IsContextPopupOpen() bool                                   { panic("Android SDK") }
func (*Table) DisableDefaultContextMenu() bool                            { panic("Android SDK") }
func (*Table) IsSettingsRequestLoad() bool                                { panic("Android SDK") }
func (*Table) IsSettingsDirty() bool                                      { panic("Android SDK") }
func (*Table) IsDefaultDisplayOrder() bool                                { panic("Android SDK") }
func (*Table) IsResetAllRequest() bool                                    { panic("Android SDK") }
func (*Table) IsResetDisplayOrderRequest() bool                           { panic("Android SDK") }
func (*Table) IsUnfrozenRows() bool                                       { panic("Android SDK") }
func (*Table) IsDefaultSizingPolicy() bool                                { panic("Android SDK") }
func (*Table) IsActiveIdAliveBeforeTable() bool                           { panic("Android SDK") }
func (*Table) IsActiveIdInTable() bool                                    { panic("Android SDK") }
func (*Table) HasScrollbarYCurr() bool                                    { panic("Android SDK") }
func (*Table) HasScrollbarYPrev() bool                                    { panic("Android SDK") }
func (*Table) MemoryCompacted() bool                                      { panic("Android SDK") }
func (*Table) HostSkipItems() bool                                        { panic("Android SDK") }
func TableAngledHeadersRow()                                              { panic("Android SDK") }
func (TableCellData) SetBgColor(v uint32)                                 { panic("Android SDK") }
func (TableCellData) SetColumn(v TableColumnIdx)                          { panic("Android SDK") }
func (*TableCellData) BgColor() uint32                                    { panic("Android SDK") }
func (*TableCellData) Column() TableColumnIdx                             { panic("Android SDK") }
func (*TableColumn) InternalDestroy()                                     { panic("Android SDK") }
func (TableColumn) SetFlags(v TableColumnFlags)                           { panic("Android SDK") }
func (TableColumn) SetWidthGiven(v float32)                               { panic("Android SDK") }
func (TableColumn) SetMinX(v float32)                                     { panic("Android SDK") }
func (TableColumn) SetMaxX(v float32)                                     { panic("Android SDK") }
func (TableColumn) SetWidthRequest(v float32)                             { panic("Android SDK") }
func (TableColumn) SetWidthAuto(v float32)                                { panic("Android SDK") }
func (TableColumn) SetWidthMax(v float32)                                 { panic("Android SDK") }
func (TableColumn) SetStretchWeight(v float32)                            { panic("Android SDK") }
func (TableColumn) SetInitStretchWeightOrWidth(v float32)                 { panic("Android SDK") }
func (TableColumn) SetClipRect(v Rect)                                    { panic("Android SDK") }
func (TableColumn) SetUserID(v ID)                                        { panic("Android SDK") }
func (TableColumn) SetWorkMinX(v float32)                                 { panic("Android SDK") }
func (TableColumn) SetWorkMaxX(v float32)                                 { panic("Android SDK") }
func (TableColumn) SetItemWidth(v float32)                                { panic("Android SDK") }
func (TableColumn) SetContentMaxXFrozen(v float32)                        { panic("Android SDK") }
func (TableColumn) SetContentMaxXUnfrozen(v float32)                      { panic("Android SDK") }
func (TableColumn) SetContentMaxXHeadersUsed(v float32)                   { panic("Android SDK") }
func (TableColumn) SetContentMaxXHeadersIdeal(v float32)                  { panic("Android SDK") }
func (TableColumn) SetNameOffset(v int16)                                 { panic("Android SDK") }
func (TableColumn) SetDisplayOrder(v TableColumnIdx)                      { panic("Android SDK") }
func (TableColumn) SetIndexWithinEnabledSet(v TableColumnIdx)             { panic("Android SDK") }
func (TableColumn) SetPrevEnabledColumn(v TableColumnIdx)                 { panic("Android SDK") }
func (TableColumn) SetNextEnabledColumn(v TableColumnIdx)                 { panic("Android SDK") }
func (TableColumn) SetSortOrder(v TableColumnIdx)                         { panic("Android SDK") }
func (TableColumn) SetDrawChannelCurrent(v TableDrawChannelIdx)           { panic("Android SDK") }
func (TableColumn) SetDrawChannelFrozen(v TableDrawChannelIdx)            { panic("Android SDK") }
func (TableColumn) SetDrawChannelUnfrozen(v TableDrawChannelIdx)          { panic("Android SDK") }
func (TableColumn) SetIsEnabled(v bool)                                   { panic("Android SDK") }
func (TableColumn) SetIsUserEnabled(v bool)                               { panic("Android SDK") }
func (TableColumn) SetIsUserEnabledNextFrame(v bool)                      { panic("Android SDK") }
func (TableColumn) SetIsVisibleX(v bool)                                  { panic("Android SDK") }
func (TableColumn) SetIsVisibleY(v bool)                                  { panic("Android SDK") }
func (TableColumn) SetIsRequestOutput(v bool)                             { panic("Android SDK") }
func (TableColumn) SetIsSkipItems(v bool)                                 { panic("Android SDK") }
func (TableColumn) SetIsPreserveWidthAuto(v bool)                         { panic("Android SDK") }
func (TableColumn) SetNavLayerCurrent(v int)                              { panic("Android SDK") }
func (TableColumn) SetAutoFitQueue(v byte)                                { panic("Android SDK") }
func (TableColumn) SetCannotSkipItemsQueue(v byte)                        { panic("Android SDK") }
func (TableColumn) SetSortDirection(v byte)                               { panic("Android SDK") }
func (TableColumn) SetSortDirectionsAvailCount(v byte)                    { panic("Android SDK") }
func (TableColumn) SetSortDirectionsAvailMask(v byte)                     { panic("Android SDK") }
func (TableColumn) SetSortDirectionsAvailList(v byte)                     { panic("Android SDK") }
func (*TableColumn) Flags() TableColumnFlags                              { panic("Android SDK") }
func (*TableColumn) WidthGiven() float32                                  { panic("Android SDK") }
func (*TableColumn) MinX() float32                                        { panic("Android SDK") }
func (*TableColumn) MaxX() float32                                        { panic("Android SDK") }
func (*TableColumn) WidthRequest() float32                                { panic("Android SDK") }
func (*TableColumn) WidthAuto() float32                                   { panic("Android SDK") }
func (*TableColumn) WidthMax() float32                                    { panic("Android SDK") }
func (*TableColumn) StretchWeight() float32                               { panic("Android SDK") }
func (*TableColumn) InitStretchWeightOrWidth() float32                    { panic("Android SDK") }
func (*TableColumn) ClipRect() Rect                                       { panic("Android SDK") }
func (*TableColumn) UserID() ID                                           { panic("Android SDK") }
func (*TableColumn) WorkMinX() float32                                    { panic("Android SDK") }
func (*TableColumn) WorkMaxX() float32                                    { panic("Android SDK") }
func (*TableColumn) ItemWidth() float32                                   { panic("Android SDK") }
func (*TableColumn) ContentMaxXFrozen() float32                           { panic("Android SDK") }
func (*TableColumn) ContentMaxXUnfrozen() float32                         { panic("Android SDK") }
func (*TableColumn) ContentMaxXHeadersUsed() float32                      { panic("Android SDK") }
func (*TableColumn) ContentMaxXHeadersIdeal() float32                     { panic("Android SDK") }
func (*TableColumn) NameOffset() int16                                    { panic("Android SDK") }
func (*TableColumn) DisplayOrder() TableColumnIdx                         { panic("Android SDK") }
func (*TableColumn) IndexWithinEnabledSet() TableColumnIdx                { panic("Android SDK") }
func (*TableColumn) PrevEnabledColumn() TableColumnIdx                    { panic("Android SDK") }
func (*TableColumn) NextEnabledColumn() TableColumnIdx                    { panic("Android SDK") }
func (*TableColumn) SortOrder() TableColumnIdx                            { panic("Android SDK") }
func (*TableColumn) DrawChannelCurrent() TableDrawChannelIdx              { panic("Android SDK") }
func (*TableColumn) DrawChannelFrozen() TableDrawChannelIdx               { panic("Android SDK") }
func (*TableColumn) DrawChannelUnfrozen() TableDrawChannelIdx             { panic("Android SDK") }
func (*TableColumn) IsEnabled() bool                                      { panic("Android SDK") }
func (*TableColumn) IsUserEnabled() bool                                  { panic("Android SDK") }
func (*TableColumn) IsUserEnabledNextFrame() bool                         { panic("Android SDK") }
func (*TableColumn) IsVisibleX() bool                                     { panic("Android SDK") }
func (*TableColumn) IsVisibleY() bool                                     { panic("Android SDK") }
func (*TableColumn) IsRequestOutput() bool                                { panic("Android SDK") }
func (*TableColumn) IsSkipItems() bool                                    { panic("Android SDK") }
func (*TableColumn) IsPreserveWidthAuto() bool                            { panic("Android SDK") }
func (*TableColumn) NavLayerCurrent() int                                 { panic("Android SDK") }
func (*TableColumn) AutoFitQueue() byte                                   { panic("Android SDK") }
func (*TableColumn) CannotSkipItemsQueue() byte                           { panic("Android SDK") }
func (*TableColumn) SortDirection() byte                                  { panic("Android SDK") }
func (*TableColumn) SortDirectionsAvailCount() byte                       { panic("Android SDK") }
func (*TableColumn) SortDirectionsAvailMask() byte                        { panic("Android SDK") }
func (*TableColumn) SortDirectionsAvailList() byte                        { panic("Android SDK") }
func (*TableColumnSettings) InternalDestroy()                             { panic("Android SDK") }
func (TableColumnSettings) SetWidthOrWeight(v float32)                    { panic("Android SDK") }
func (TableColumnSettings) SetUserID(v ID)                                { panic("Android SDK") }
func (TableColumnSettings) SetIndex(v TableColumnIdx)                     { panic("Android SDK") }
func (TableColumnSettings) SetDisplayOrder(v TableColumnIdx)              { panic("Android SDK") }
func (TableColumnSettings) SetSortOrder(v TableColumnIdx)                 { panic("Android SDK") }
func (TableColumnSettings) SetSortDirection(v byte)                       { panic("Android SDK") }
func (TableColumnSettings) SetIsEnabled(v int)                            { panic("Android SDK") }
func (TableColumnSettings) SetIsStretch(v byte)                           { panic("Android SDK") }
func (*TableColumnSettings) WidthOrWeight() float32                       { panic("Android SDK") }
func (*TableColumnSettings) UserID() ID                                   { panic("Android SDK") }
func (*TableColumnSettings) Index() TableColumnIdx                        { panic("Android SDK") }
func (*TableColumnSettings) DisplayOrder() TableColumnIdx                 { panic("Android SDK") }
func (*TableColumnSettings) SortOrder() TableColumnIdx                    { panic("Android SDK") }
func (*TableColumnSettings) SortDirection() byte                          { panic("Android SDK") }
func (*TableColumnSettings) IsEnabled() int                               { panic("Android SDK") }
func (*TableColumnSettings) IsStretch() byte                              { panic("Android SDK") }
func (*TableColumnSortSpecs) Destroy()                                    { panic("Android SDK") }
func (TableColumnSortSpecs) SetColumnUserID(v ID)                         { panic("Android SDK") }
func (TableColumnSortSpecs) SetColumnIndex(v int16)                       { panic("Android SDK") }
func (TableColumnSortSpecs) SetSortOrder(v int16)                         { panic("Android SDK") }
func (TableColumnSortSpecs) SetSortDirection(v SortDirection)             { panic("Android SDK") }
func (*TableColumnSortSpecs) ColumnUserID() ID                            { panic("Android SDK") }
func (*TableColumnSortSpecs) ColumnIndex() int16                          { panic("Android SDK") }
func (*TableColumnSortSpecs) SortOrder() int16                            { panic("Android SDK") }
func (*TableColumnSortSpecs) SortDirection() SortDirection                { panic("Android SDK") }
func TableGetColumnCount() int32                                          { panic("Android SDK") }
func TableGetColumnFlags() TableColumnFlags                               { panic("Android SDK") }
func TableGetColumnFlagsV(column_n int32) TableColumnFlags                { panic("Android SDK") }
func TableGetColumnIndex() int32                                          { panic("Android SDK") }
func TableGetColumnNameInt() string                                       { panic("Android SDK") }
func TableGetColumnNameIntV(column_n int32) string                        { panic("Android SDK") }
func TableGetHoveredColumn() int32                                        { panic("Android SDK") }
func TableGetRowIndex() int32                                             { panic("Android SDK") }
func TableGetSortSpecs() *TableSortSpecs                                  { panic("Android SDK") }
func TableHeader(label string)                                            { panic("Android SDK") }
func (TableHeaderData) SetIndex(v TableColumnIdx)                         { panic("Android SDK") }
func (TableHeaderData) SetTextColor(v uint32)                             { panic("Android SDK") }
func (TableHeaderData) SetBgColor0(v uint32)                              { panic("Android SDK") }
func (TableHeaderData) SetBgColor1(v uint32)                              { panic("Android SDK") }
func (*TableHeaderData) Index() TableColumnIdx                            { panic("Android SDK") }
func (*TableHeaderData) TextColor() uint32                                { panic("Android SDK") }
func (*TableHeaderData) BgColor0() uint32                                 { panic("Android SDK") }
func (*TableHeaderData) BgColor1() uint32                                 { panic("Android SDK") }
func TableHeadersRow()                                                    { panic("Android SDK") }
func (*TableInstanceData) InternalDestroy()                               { panic("Android SDK") }
func (TableInstanceData) SetTableInstanceID(v ID)                         { panic("Android SDK") }
func (TableInstanceData) SetLastOuterHeight(v float32)                    { panic("Android SDK") }
func (TableInstanceData) SetLastTopHeadersRowHeight(v float32)            { panic("Android SDK") }
func (TableInstanceData) SetLastFrozenHeight(v float32)                   { panic("Android SDK") }
func (TableInstanceData) SetHoveredRowLast(v int32)                       { panic("Android SDK") }
func (TableInstanceData) SetHoveredRowNext(v int32)                       { panic("Android SDK") }
func (*TableInstanceData) TableInstanceID() ID                            { panic("Android SDK") }
func (*TableInstanceData) LastOuterHeight() float32                       { panic("Android SDK") }
func (*TableInstanceData) LastTopHeadersRowHeight() float32               { panic("Android SDK") }
func (*TableInstanceData) LastFrozenHeight() float32                      { panic("Android SDK") }
func (*TableInstanceData) HoveredRowLast() int32                          { panic("Android SDK") }
func (*TableInstanceData) HoveredRowNext() int32                          { panic("Android SDK") }
func TableNextColumn() bool                                               { panic("Android SDK") }
func TableNextRow()                                                       { panic("Android SDK") }
func TableNextRowV(row_flags TableRowFlags, min_row_height float32)       { panic("Android SDK") }
func TableSetBgColor(target TableBgTarget, color uint32)                  { panic("Android SDK") }
func TableSetBgColorV(target TableBgTarget, color uint32, column_n int32) { panic("Android SDK") }
func TableSetColumnEnabled(column_n int32, v bool)                        { panic("Android SDK") }
func TableSetColumnIndex(column_n int32) bool                             { panic("Android SDK") }
func (*TableSettings) InternalColumnSettings() *TableColumnSettings       { panic("Android SDK") }
func (*TableSettings) InternalDestroy()                                   { panic("Android SDK") }
func (TableSettings) SetID(v ID)                                          { panic("Android SDK") }
func (TableSettings) SetSaveFlags(v TableFlags)                           { panic("Android SDK") }
func (TableSettings) SetRefScale(v float32)                               { panic("Android SDK") }
func (TableSettings) SetColumnsCount(v TableColumnIdx)                    { panic("Android SDK") }
func (TableSettings) SetColumnsCountMax(v TableColumnIdx)                 { panic("Android SDK") }
func (TableSettings) SetWantApply(v bool)                                 { panic("Android SDK") }
func (*TableSettings) ID() ID                                             { panic("Android SDK") }
func (*TableSettings) SaveFlags() TableFlags                              { panic("Android SDK") }
func (*TableSettings) RefScale() float32                                  { panic("Android SDK") }
func (*TableSettings) ColumnsCount() TableColumnIdx                       { panic("Android SDK") }
func (*TableSettings) ColumnsCountMax() TableColumnIdx                    { panic("Android SDK") }
func (*TableSettings) WantApply() bool                                    { panic("Android SDK") }
func TableSetupColumn(label string)                                       { panic("Android SDK") }
func TableSetupColumnV(label string, flags TableColumnFlags, init_width_or_weight float32, user_id ID) {
	panic("Android SDK")
}
func TableSetupScrollFreeze(cols int32, rows int32)                           { panic("Android SDK") }
func (*TableSortSpecs) Destroy()                                              { panic("Android SDK") }
func (TableSortSpecs) SetSpecs(v *TableColumnSortSpecs)                       { panic("Android SDK") }
func (TableSortSpecs) SetSpecsCount(v int32)                                  { panic("Android SDK") }
func (TableSortSpecs) SetSpecsDirty(v bool)                                   { panic("Android SDK") }
func (*TableSortSpecs) Specs() *TableColumnSortSpecs                          { panic("Android SDK") }
func (*TableSortSpecs) SpecsCount() int32                                     { panic("Android SDK") }
func (*TableSortSpecs) SpecsDirty() bool                                      { panic("Android SDK") }
func (*TableTempData) InternalDestroy()                                       { panic("Android SDK") }
func (TableTempData) SetTableIndex(v int32)                                   { panic("Android SDK") }
func (TableTempData) SetLastTimeActive(v float32)                             { panic("Android SDK") }
func (TableTempData) SetAngledHeadersExtraWidth(v float32)                    { panic("Android SDK") }
func (TableTempData) SetAngledHeadersRequests(v pkg0.Vector[TableHeaderData]) { panic("Android SDK") }
func (TableTempData) SetUserOuterSize(v Vec2)                                 { panic("Android SDK") }
func (TableTempData) SetDrawSplitter(v DrawListSplitter)                      { panic("Android SDK") }
func (TableTempData) SetHostBackupWorkRect(v Rect)                            { panic("Android SDK") }
func (TableTempData) SetHostBackupParentWorkRect(v Rect)                      { panic("Android SDK") }
func (TableTempData) SetHostBackupPrevLineSize(v Vec2)                        { panic("Android SDK") }
func (TableTempData) SetHostBackupCurrLineSize(v Vec2)                        { panic("Android SDK") }
func (TableTempData) SetHostBackupCursorMaxPos(v Vec2)                        { panic("Android SDK") }
func (TableTempData) SetHostBackupColumnsOffset(v Vec1)                       { panic("Android SDK") }
func (TableTempData) SetHostBackupItemWidth(v float32)                        { panic("Android SDK") }
func (TableTempData) SetHostBackupItemWidthStackSize(v int32)                 { panic("Android SDK") }
func (*TableTempData) TableIndex() int32                                      { panic("Android SDK") }
func (*TableTempData) LastTimeActive() float32                                { panic("Android SDK") }
func (*TableTempData) AngledHeadersExtraWidth() float32                       { panic("Android SDK") }
func (*TableTempData) AngledHeadersRequests() pkg0.Vector[TableHeaderData]    { panic("Android SDK") }
func (*TableTempData) UserOuterSize() Vec2                                    { panic("Android SDK") }
func (*TableTempData) DrawSplitter() DrawListSplitter                         { panic("Android SDK") }
func (*TableTempData) HostBackupWorkRect() Rect                               { panic("Android SDK") }
func (*TableTempData) HostBackupParentWorkRect() Rect                         { panic("Android SDK") }
func (*TableTempData) HostBackupPrevLineSize() Vec2                           { panic("Android SDK") }
func (*TableTempData) HostBackupCurrLineSize() Vec2                           { panic("Android SDK") }
func (*TableTempData) HostBackupCursorMaxPos() Vec2                           { panic("Android SDK") }
func (*TableTempData) HostBackupColumnsOffset() Vec1                          { panic("Android SDK") }
func (*TableTempData) HostBackupItemWidth() float32                           { panic("Android SDK") }
func (*TableTempData) HostBackupItemWidthStackSize() int32                    { panic("Android SDK") }
func Text(fmt string)                                                         { panic("Android SDK") }
func (*TextBuffer) AppendV(str string, str_end string)                        { panic("Android SDK") }
func (*TextBuffer) Begin() string                                             { panic("Android SDK") }
func (*TextBuffer) Cstr() string                                              { panic("Android SDK") }
func (*TextBuffer) Clear()                                                    { panic("Android SDK") }
func (*TextBuffer) Destroy()                                                  { panic("Android SDK") }
func (*TextBuffer) Empty() bool                                               { panic("Android SDK") }
func (*TextBuffer) End() string                                               { panic("Android SDK") }
func (*TextBuffer) Reserve(capacity int32)                                    { panic("Android SDK") }
func (*TextBuffer) Resize(size int32)                                         { panic("Android SDK") }
func (*TextBuffer) Size() int32                                               { panic("Android SDK") }
func (*TextBuffer) Append(str string)                                         { panic("Android SDK") }
func (TextBuffer) SetBuf(v pkg0.Vector[int8])                                 { panic("Android SDK") }
func (*TextBuffer) Buf() pkg0.Vector[int8]                                    { panic("Android SDK") }
func TextColored(col Vec4, fmt string)                                        { panic("Android SDK") }
func TextDisabled(fmt string)                                                 { panic("Android SDK") }
func (*TextFilter) Build()                                                    { panic("Android SDK") }
func (*TextFilter) Clear()                                                    { panic("Android SDK") }
func (*TextFilter) DrawV(label string, width float32) bool                    { panic("Android SDK") }
func (*TextFilter) IsActive() bool                                            { panic("Android SDK") }
func (*TextFilter) PassFilterV(text string) bool                              { panic("Android SDK") }
func (*TextFilter) Destroy()                                                  { panic("Android SDK") }
func (*TextFilter) Draw() bool                                                { panic("Android SDK") }
func (*TextFilter) PassFilter(text string) bool                               { panic("Android SDK") }
func (TextFilter) SetInputBuf(v *[256]rune)                                   { panic("Android SDK") }
func (TextFilter) SetFilters(v pkg0.Vector[TextRange])                        { panic("Android SDK") }
func (TextFilter) SetCountGrep(v int32)                                       { panic("Android SDK") }
func (*TextFilter) InputBuf() [256]rune                                       { panic("Android SDK") }
func (*TextFilter) Filters() pkg0.Vector[TextRange]                           { panic("Android SDK") }
func (*TextFilter) CountGrep() int32                                          { panic("Android SDK") }
func (*TextIndex) InternalAppend(base string, old_size int32, new_size int32) { panic("Android SDK") }
func (*TextIndex) InternalClear()                                             { panic("Android SDK") }
func (*TextIndex) InternalGetlinebegin(base string, n int32) string           { panic("Android SDK") }
func (*TextIndex) InternalGetlineend(base string, n int32) string             { panic("Android SDK") }
func (*TextIndex) InternalSize() int32                                        { panic("Android SDK") }
func (TextIndex) SetOffsets(v pkg0.Vector[int32])                             { panic("Android SDK") }
func (TextIndex) SetEndOffset(v int32)                                        { panic("Android SDK") }
func (*TextIndex) Offsets() pkg0.Vector[int32]                                { panic("Android SDK") }
func (*TextIndex) EndOffset() int32                                           { panic("Android SDK") }
func TextLineHeight() float32                                                 { panic("Android SDK") }
func TextLineHeightWithSpacing() float32                                      { panic("Android SDK") }
func TextLink(label string) bool                                              { panic("Android SDK") }
func TextLinkOpenURL(label string) bool                                       { panic("Android SDK") }
func TextLinkOpenURLV(label string, url string) bool                          { panic("Android SDK") }
func (*TextRange) Destroy()                                                   { panic("Android SDK") }
func (*TextRange) Empty() bool                                                { panic("Android SDK") }
func (TextRange) SetB(v string)                                               { panic("Android SDK") }
func (TextRange) SetE(v string)                                               { panic("Android SDK") }
func (*TextRange) B() string                                                  { panic("Android SDK") }
func (*TextRange) E() string                                                  { panic("Android SDK") }
func TextUnformatted(text string)                                             { panic("Android SDK") }
func TextUnformattedV(text string)                                            { panic("Android SDK") }
func TextWrapped(fmt string)                                                  { panic("Android SDK") }
func (*TextureData) Create(format TextureFormat, w int32, h int32)            { panic("Android SDK") }
func (*TextureData) DestroyPixels()                                           { panic("Android SDK") }
func (*TextureData) Pitch() int32                                             { panic("Android SDK") }
func (*TextureData) Pixels() uintptr                                          { panic("Android SDK") }
func (*TextureData) PixelsAt(x int32, y int32) uintptr                        { panic("Android SDK") }
func (*TextureData) SizeInBytes() int32                                       { panic("Android SDK") }
func (*TextureData) TexID() TextureID                                         { panic("Android SDK") }
func (*TextureData) TexRef() TextureRef                                       { panic("Android SDK") }
func (*TextureData) SetStatus(status TextureStatus)                           { panic("Android SDK") }
func (*TextureData) SetTexID(tex_id TextureID)                                { panic("Android SDK") }
func (*TextureData) Destroy()                                                 { panic("Android SDK") }
func (TextureData) SetUniqueID(v int32)                                       { panic("Android SDK") }
func (TextureData) SetBackendUserData(v uintptr)                              { panic("Android SDK") }
func (TextureData) SetFormat(v TextureFormat)                                 { panic("Android SDK") }
func (TextureData) SetWidth(v int32)                                          { panic("Android SDK") }
func (TextureData) SetHeight(v int32)                                         { panic("Android SDK") }
func (TextureData) SetBytesPerPixel(v int32)                                  { panic("Android SDK") }
func (TextureData) SetPixels(v *uint)                                         { panic("Android SDK") }
func (TextureData) SetUsedRect(v TextureRect)                                 { panic("Android SDK") }
func (TextureData) SetUpdateRect(v TextureRect)                               { panic("Android SDK") }
func (TextureData) SetUpdates(v pkg0.Vector[TextureRect])                     { panic("Android SDK") }
func (TextureData) SetUnusedFrames(v int32)                                   { panic("Android SDK") }
func (TextureData) SetRefCount(v uint16)                                      { panic("Android SDK") }
func (TextureData) SetUseColors(v bool)                                       { panic("Android SDK") }
func (TextureData) SetWantDestroyNextFrame(v bool)                            { panic("Android SDK") }
func (*TextureData) UniqueID() int32                                          { panic("Android SDK") }
func (*TextureData) Status() TextureStatus                                    { panic("Android SDK") }
func (*TextureData) BackendUserData() uintptr                                 { panic("Android SDK") }
func (*TextureData) Format() TextureFormat                                    { panic("Android SDK") }
func (*TextureData) Width() int32                                             { panic("Android SDK") }
func (*TextureData) Height() int32                                            { panic("Android SDK") }
func (*TextureData) BytesPerPixel() int32                                     { panic("Android SDK") }
func (*TextureData) UsedRect() TextureRect                                    { panic("Android SDK") }
func (*TextureData) UpdateRect() TextureRect                                  { panic("Android SDK") }
func (*TextureData) Updates() pkg0.Vector[TextureRect]                        { panic("Android SDK") }
func (*TextureData) UnusedFrames() int32                                      { panic("Android SDK") }
func (*TextureData) RefCount() uint16                                         { panic("Android SDK") }
func (*TextureData) UseColors() bool                                          { panic("Android SDK") }
func (*TextureData) WantDestroyNextFrame() bool                               { panic("Android SDK") }
func (TextureRect) SetX(v uint16)                                             { panic("Android SDK") }
func (TextureRect) SetY(v uint16)                                             { panic("Android SDK") }
func (TextureRect) SetW(v uint16)                                             { panic("Android SDK") }
func (TextureRect) SetH(v uint16)                                             { panic("Android SDK") }
func (*TextureRect) X() uint16                                                { panic("Android SDK") }
func (*TextureRect) Y() uint16                                                { panic("Android SDK") }
func (*TextureRect) W() uint16                                                { panic("Android SDK") }
func (*TextureRect) H() uint16                                                { panic("Android SDK") }
func (*TextureRef) TexID() TextureID                                          { panic("Android SDK") }
func (*TextureRef) Destroy()                                                  { panic("Android SDK") }
func (TextureRef) SetTexData(v *TextureData)                                  { panic("Android SDK") }
func (TextureRef) SetTexID(v TextureID)                                       { panic("Android SDK") }
func (*TextureRef) TexData() *TextureData                                     { panic("Android SDK") }
func (*TextureRef) GetTexID() TextureID                                       { panic("Android SDK") }
func Time() float64                                                           { panic("Android SDK") }
func TreeNodeExPtr(ptr_id uintptr, flags TreeNodeFlags, fmt string) bool      { panic("Android SDK") }
func TreeNodeExStr(label string) bool                                         { panic("Android SDK") }
func TreeNodeExStrStr(str_id string, flags TreeNodeFlags, fmt string) bool    { panic("Android SDK") }
func TreeNodeExStrV(label string, flags TreeNodeFlags) bool                   { panic("Android SDK") }
func TreeNodePtr(ptr_id uintptr, fmt string) bool                             { panic("Android SDK") }
func (TreeNodeStackData) SetID(v ID)                                          { panic("Android SDK") }
func (TreeNodeStackData) SetTreeFlags(v TreeNodeFlags)                        { panic("Android SDK") }
func (TreeNodeStackData) SetItemFlags(v ItemFlags)                            { panic("Android SDK") }
func (TreeNodeStackData) SetNavRect(v Rect)                                   { panic("Android SDK") }
func (TreeNodeStackData) SetDrawLinesX1(v float32)                            { panic("Android SDK") }
func (TreeNodeStackData) SetDrawLinesToNodesY2(v float32)                     { panic("Android SDK") }
func (TreeNodeStackData) SetDrawLinesTableColumn(v TableColumnIdx)            { panic("Android SDK") }
func (*TreeNodeStackData) ID() ID                                             { panic("Android SDK") }
func (*TreeNodeStackData) TreeFlags() TreeNodeFlags                           { panic("Android SDK") }
func (*TreeNodeStackData) ItemFlags() ItemFlags                               { panic("Android SDK") }
func (*TreeNodeStackData) NavRect() Rect                                      { panic("Android SDK") }
func (*TreeNodeStackData) DrawLinesX1() float32                               { panic("Android SDK") }
func (*TreeNodeStackData) DrawLinesToNodesY2() float32                        { panic("Android SDK") }
func (*TreeNodeStackData) DrawLinesTableColumn() TableColumnIdx               { panic("Android SDK") }
func TreeNodeStr(label string) bool                                           { panic("Android SDK") }
func TreeNodeStrStr(str_id string, fmt string) bool                           { panic("Android SDK") }
func TreeNodeToLabelSpacing() float32                                         { panic("Android SDK") }
func TreePop()                                                                { panic("Android SDK") }
func TreePushPtr(ptr_id uintptr)                                              { panic("Android SDK") }
func TreePushStr(str_id string)                                               { panic("Android SDK") }
func (TypingSelectRequest) SetFlags(v TypingSelectFlags)                      { panic("Android SDK") }
func (TypingSelectRequest) SetSearchBufferLen(v int32)                        { panic("Android SDK") }
func (TypingSelectRequest) SetSearchBuffer(v string)                          { panic("Android SDK") }
func (TypingSelectRequest) SetSelectRequest(v bool)                           { panic("Android SDK") }
func (TypingSelectRequest) SetSingleCharMode(v bool)                          { panic("Android SDK") }
func (TypingSelectRequest) SetSingleCharSize(v int)                           { panic("Android SDK") }
func (*TypingSelectRequest) Flags() TypingSelectFlags                         { panic("Android SDK") }
func (*TypingSelectRequest) SearchBufferLen() int32                           { panic("Android SDK") }
func (*TypingSelectRequest) SearchBuffer() string                             { panic("Android SDK") }
func (*TypingSelectRequest) SelectRequest() bool                              { panic("Android SDK") }
func (*TypingSelectRequest) SingleCharMode() bool                             { panic("Android SDK") }
func (*TypingSelectRequest) SingleCharSize() int                              { panic("Android SDK") }
func (*TypingSelectState) InternalClear()                                     { panic("Android SDK") }
func (*TypingSelectState) InternalDestroy()                                   { panic("Android SDK") }
func (TypingSelectState) SetRequest(v TypingSelectRequest)                    { panic("Android SDK") }
func (TypingSelectState) SetSearchBuffer(v *[64]rune)                         { panic("Android SDK") }
func (TypingSelectState) SetFocusScope(v ID)                                  { panic("Android SDK") }
func (TypingSelectState) SetLastRequestFrame(v int32)                         { panic("Android SDK") }
func (TypingSelectState) SetLastRequestTime(v float32)                        { panic("Android SDK") }
func (TypingSelectState) SetSingleCharModeLock(v bool)                        { panic("Android SDK") }
func (*TypingSelectState) Request() TypingSelectRequest                       { panic("Android SDK") }
func (*TypingSelectState) SearchBuffer() [64]rune                             { panic("Android SDK") }
func (*TypingSelectState) FocusScope() ID                                     { panic("Android SDK") }
func (*TypingSelectState) LastRequestFrame() int32                            { panic("Android SDK") }
func (*TypingSelectState) LastRequestTime() float32                           { panic("Android SDK") }
func (*TypingSelectState) SingleCharModeLock() bool                           { panic("Android SDK") }
func Unindent()                                                               { panic("Android SDK") }
func UnindentV(indent_w float32)                                              { panic("Android SDK") }
func UpdatePlatformWindows()                                                  { panic("Android SDK") }
func VSliderFloat(label string, size Vec2, v *float32, v_min float32, v_max float32) bool {
	panic("Android SDK")
}
func VSliderFloatV(label string, size Vec2, v *float32, v_min float32, v_max float32, format string, flags SliderFlags) bool {
	panic("Android SDK")
}
func VSliderInt(label string, size Vec2, v *int32, v_min int32, v_max int32) bool {
	panic("Android SDK")
}
func VSliderIntV(label string, size Vec2, v *int32, v_min int32, v_max int32, format string, flags SliderFlags) bool {
	panic("Android SDK")
}
func VSliderScalar(label string, size Vec2, data_type DataType, p_data uintptr, p_min uintptr, p_max uintptr) bool {
	panic("Android SDK")
}
func VSliderScalarV(label string, size Vec2, data_type DataType, p_data uintptr, p_min uintptr, p_max uintptr, format string, flags SliderFlags) bool {
	panic("Android SDK")
}
func ValueBool(prefix string, b bool)                                           { panic("Android SDK") }
func ValueFloat(prefix string, v float32)                                       { panic("Android SDK") }
func ValueFloatV(prefix string, v float32, float_format string)                 { panic("Android SDK") }
func ValueInt(prefix string, v int32)                                           { panic("Android SDK") }
func ValueUint(prefix string, v uint32)                                         { panic("Android SDK") }
func (*Vec1) InternalDestroy()                                                  { panic("Android SDK") }
func (*Vec2) Destroy()                                                          { panic("Android SDK") }
func (*Vec2i) InternalDestroy()                                                 { panic("Android SDK") }
func (Vec2i) SetX(v int32)                                                      { panic("Android SDK") }
func (Vec2i) SetY(v int32)                                                      { panic("Android SDK") }
func (*Vec2i) X() int32                                                         { panic("Android SDK") }
func (*Vec2i) Y() int32                                                         { panic("Android SDK") }
func (*Vec4) Destroy()                                                          { panic("Android SDK") }
func Version() string                                                           { panic("Android SDK") }
func (*Viewport) Center() Vec2                                                  { panic("Android SDK") }
func (*Viewport) WorkCenter() Vec2                                              { panic("Android SDK") }
func (*Viewport) Destroy()                                                      { panic("Android SDK") }
func (Viewport) SetID(v ID)                                                     { panic("Android SDK") }
func (Viewport) SetFlags(v ViewportFlags)                                       { panic("Android SDK") }
func (Viewport) SetPos(v Vec2)                                                  { panic("Android SDK") }
func (Viewport) SetSize(v Vec2)                                                 { panic("Android SDK") }
func (Viewport) SetFramebufferScale(v Vec2)                                     { panic("Android SDK") }
func (Viewport) SetWorkPos(v Vec2)                                              { panic("Android SDK") }
func (Viewport) SetWorkSize(v Vec2)                                             { panic("Android SDK") }
func (Viewport) SetDpiScale(v float32)                                          { panic("Android SDK") }
func (Viewport) SetParentViewportId(v ID)                                       { panic("Android SDK") }
func (Viewport) SetParentViewport(v *Viewport)                                  { panic("Android SDK") }
func (Viewport) SetDrawData(v *DrawData)                                        { panic("Android SDK") }
func (Viewport) SetRendererUserData(v uintptr)                                  { panic("Android SDK") }
func (Viewport) SetPlatformUserData(v uintptr)                                  { panic("Android SDK") }
func (Viewport) SetPlatformHandle(v uintptr)                                    { panic("Android SDK") }
func (Viewport) SetPlatformHandleRaw(v uintptr)                                 { panic("Android SDK") }
func (Viewport) SetPlatformWindowCreated(v bool)                                { panic("Android SDK") }
func (Viewport) SetPlatformRequestMove(v bool)                                  { panic("Android SDK") }
func (Viewport) SetPlatformRequestResize(v bool)                                { panic("Android SDK") }
func (Viewport) SetPlatformRequestClose(v bool)                                 { panic("Android SDK") }
func (*Viewport) ID() ID                                                        { panic("Android SDK") }
func (*Viewport) Flags() ViewportFlags                                          { panic("Android SDK") }
func (*Viewport) Pos() Vec2                                                     { panic("Android SDK") }
func (*Viewport) Size() Vec2                                                    { panic("Android SDK") }
func (*Viewport) FramebufferScale() Vec2                                        { panic("Android SDK") }
func (*Viewport) WorkPos() Vec2                                                 { panic("Android SDK") }
func (*Viewport) WorkSize() Vec2                                                { panic("Android SDK") }
func (*Viewport) DpiScale() float32                                             { panic("Android SDK") }
func (*Viewport) ParentViewportId() ID                                          { panic("Android SDK") }
func (*Viewport) ParentViewport() *Viewport                                     { panic("Android SDK") }
func (*Viewport) DrawData() *DrawData                                           { panic("Android SDK") }
func (*Viewport) RendererUserData() uintptr                                     { panic("Android SDK") }
func (*Viewport) PlatformUserData() uintptr                                     { panic("Android SDK") }
func (*Viewport) PlatformHandle() uintptr                                       { panic("Android SDK") }
func (*Viewport) PlatformHandleRaw() uintptr                                    { panic("Android SDK") }
func (*Viewport) PlatformWindowCreated() bool                                   { panic("Android SDK") }
func (*Viewport) PlatformRequestMove() bool                                     { panic("Android SDK") }
func (*Viewport) PlatformRequestResize() bool                                   { panic("Android SDK") }
func (*Viewport) PlatformRequestClose() bool                                    { panic("Android SDK") }
func (*ViewportP) InternalCalcWorkRectPos(inset_min Vec2) Vec2                  { panic("Android SDK") }
func (*ViewportP) InternalCalcWorkRectSize(inset_min Vec2, inset_max Vec2) Vec2 { panic("Android SDK") }
func (*ViewportP) InternalClearRequestFlags()                                   { panic("Android SDK") }
func (*ViewportP) InternalBuildWorkRect() Rect                                  { panic("Android SDK") }
func (*ViewportP) InternalMainRect() Rect                                       { panic("Android SDK") }
func (*ViewportP) InternalWorkRect() Rect                                       { panic("Android SDK") }
func (*ViewportP) InternalUpdateWorkRect()                                      { panic("Android SDK") }
func (*ViewportP) InternalDestroy()                                             { panic("Android SDK") }
func (ViewportP) SetImGuiViewport(v Viewport)                                   { panic("Android SDK") }
func (ViewportP) SetWindow(v *Window)                                           { panic("Android SDK") }
func (ViewportP) SetIdx(v int32)                                                { panic("Android SDK") }
func (ViewportP) SetLastFrameActive(v int32)                                    { panic("Android SDK") }
func (ViewportP) SetLastFocusedStampCount(v int32)                              { panic("Android SDK") }
func (ViewportP) SetLastNameHash(v ID)                                          { panic("Android SDK") }
func (ViewportP) SetLastPos(v Vec2)                                             { panic("Android SDK") }
func (ViewportP) SetLastSize(v Vec2)                                            { panic("Android SDK") }
func (ViewportP) SetAlpha(v float32)                                            { panic("Android SDK") }
func (ViewportP) SetLastAlpha(v float32)                                        { panic("Android SDK") }
func (ViewportP) SetLastFocusedHadNavWindow(v bool)                             { panic("Android SDK") }
func (ViewportP) SetPlatformMonitor(v int16)                                    { panic("Android SDK") }
func (ViewportP) SetBgFgDrawListsLastFrame(v *[2]int32)                         { panic("Android SDK") }
func (ViewportP) SetBgFgDrawLists(v *[2]*DrawList)                              { panic("Android SDK") }
func (ViewportP) SetDrawDataP(v DrawData)                                       { panic("Android SDK") }
func (ViewportP) SetDrawDataBuilder(v DrawDataBuilder)                          { panic("Android SDK") }
func (ViewportP) SetLastPlatformPos(v Vec2)                                     { panic("Android SDK") }
func (ViewportP) SetLastPlatformSize(v Vec2)                                    { panic("Android SDK") }
func (ViewportP) SetLastRendererSize(v Vec2)                                    { panic("Android SDK") }
func (ViewportP) SetWorkInsetMin(v Vec2)                                        { panic("Android SDK") }
func (ViewportP) SetWorkInsetMax(v Vec2)                                        { panic("Android SDK") }
func (ViewportP) SetBuildWorkInsetMin(v Vec2)                                   { panic("Android SDK") }
func (ViewportP) SetBuildWorkInsetMax(v Vec2)                                   { panic("Android SDK") }
func (*ViewportP) ImGuiViewport() Viewport                                      { panic("Android SDK") }
func (*ViewportP) Window() *Window                                              { panic("Android SDK") }
func (*ViewportP) Idx() int32                                                   { panic("Android SDK") }
func (*ViewportP) LastFrameActive() int32                                       { panic("Android SDK") }
func (*ViewportP) LastFocusedStampCount() int32                                 { panic("Android SDK") }
func (*ViewportP) LastNameHash() ID                                             { panic("Android SDK") }
func (*ViewportP) LastPos() Vec2                                                { panic("Android SDK") }
func (*ViewportP) LastSize() Vec2                                               { panic("Android SDK") }
func (*ViewportP) Alpha() float32                                               { panic("Android SDK") }
func (*ViewportP) LastAlpha() float32                                           { panic("Android SDK") }
func (*ViewportP) LastFocusedHadNavWindow() bool                                { panic("Android SDK") }
func (*ViewportP) PlatformMonitor() int16                                       { panic("Android SDK") }
func (*ViewportP) BgFgDrawListsLastFrame() [2]int32                             { panic("Android SDK") }
func (*ViewportP) BgFgDrawLists() [2]*DrawList                                  { panic("Android SDK") }
func (*ViewportP) DrawDataP() DrawData                                          { panic("Android SDK") }
func (*ViewportP) DrawDataBuilder() DrawDataBuilder                             { panic("Android SDK") }
func (*ViewportP) LastPlatformPos() Vec2                                        { panic("Android SDK") }
func (*ViewportP) LastPlatformSize() Vec2                                       { panic("Android SDK") }
func (*ViewportP) LastRendererSize() Vec2                                       { panic("Android SDK") }
func (*ViewportP) WorkInsetMin() Vec2                                           { panic("Android SDK") }
func (*ViewportP) WorkInsetMax() Vec2                                           { panic("Android SDK") }
func (*ViewportP) BuildWorkInsetMin() Vec2                                      { panic("Android SDK") }
func (*ViewportP) BuildWorkInsetMax() Vec2                                      { panic("Android SDK") }
func (*Window) InternalIDFromPos(p_abs Vec2) ID                                 { panic("Android SDK") }
func (*Window) InternalIDFromRectangle(r_abs Rect) ID                           { panic("Android SDK") }
func (*Window) InternalIDInt(n int32) ID                                        { panic("Android SDK") }
func (*Window) InternalIDPtr(ptr uintptr) ID                                    { panic("Android SDK") }
func (*Window) InternalIDStrV(str string, str_end string) ID                    { panic("Android SDK") }
func (*Window) InternalMenuBarRect() Rect                                       { panic("Android SDK") }
func (*Window) InternalRect() Rect                                              { panic("Android SDK") }
func (*Window) InternalTitleBarRect() Rect                                      { panic("Android SDK") }
func (*Window) InternalDestroy()                                                { panic("Android SDK") }
func (*Window) InternalIDStr(str string) ID                                     { panic("Android SDK") }
func (Window) SetCtx(v *Context)                                                { panic("Android SDK") }
func (Window) SetName(v string)                                                 { panic("Android SDK") }
func (Window) SetID(v ID)                                                       { panic("Android SDK") }
func (Window) SetFlags(v WindowFlags)                                           { panic("Android SDK") }
func (Window) SetFlagsPreviousFrame(v WindowFlags)                              { panic("Android SDK") }
func (Window) SetChildFlags(v ChildFlags)                                       { panic("Android SDK") }
func (Window) SetWindowClass(v WindowClass)                                     { panic("Android SDK") }
func (Window) SetViewport(v *ViewportP)                                         { panic("Android SDK") }
func (Window) SetViewportId(v ID)                                               { panic("Android SDK") }
func (Window) SetViewportPos(v Vec2)                                            { panic("Android SDK") }
func (Window) SetViewportAllowPlatformMonitorExtend(v int32)                    { panic("Android SDK") }
func (Window) SetPos(v Vec2)                                                    { panic("Android SDK") }
func (Window) SetSize(v Vec2)                                                   { panic("Android SDK") }
func (Window) SetSizeFull(v Vec2)                                               { panic("Android SDK") }
func (Window) SetContentSize(v Vec2)                                            { panic("Android SDK") }
func (Window) SetContentSizeIdeal(v Vec2)                                       { panic("Android SDK") }
func (Window) SetContentSizeExplicit(v Vec2)                                    { panic("Android SDK") }
func (Window) SetWindowPadding(v Vec2)                                          { panic("Android SDK") }
func (Window) SetWindowRounding(v float32)                                      { panic("Android SDK") }
func (Window) SetWindowBorderSize(v float32)                                    { panic("Android SDK") }
func (Window) SetTitleBarHeight(v float32)                                      { panic("Android SDK") }
func (Window) SetMenuBarHeight(v float32)                                       { panic("Android SDK") }
func (Window) SetDecoOuterSizeX1(v float32)                                     { panic("Android SDK") }
func (Window) SetDecoOuterSizeY1(v float32)                                     { panic("Android SDK") }
func (Window) SetDecoOuterSizeX2(v float32)                                     { panic("Android SDK") }
func (Window) SetDecoOuterSizeY2(v float32)                                     { panic("Android SDK") }
func (Window) SetDecoInnerSizeX1(v float32)                                     { panic("Android SDK") }
func (Window) SetDecoInnerSizeY1(v float32)                                     { panic("Android SDK") }
func (Window) SetNameBufLen(v int32)                                            { panic("Android SDK") }
func (Window) SetMoveId(v ID)                                                   { panic("Android SDK") }
func (Window) SetTabId(v ID)                                                    { panic("Android SDK") }
func (Window) SetChildId(v ID)                                                  { panic("Android SDK") }
func (Window) SetPopupId(v ID)                                                  { panic("Android SDK") }
func (Window) SetScroll(v Vec2)                                                 { panic("Android SDK") }
func (Window) SetScrollMax(v Vec2)                                              { panic("Android SDK") }
func (Window) SetScrollTarget(v Vec2)                                           { panic("Android SDK") }
func (Window) SetScrollTargetCenterRatio(v Vec2)                                { panic("Android SDK") }
func (Window) SetScrollTargetEdgeSnapDist(v Vec2)                               { panic("Android SDK") }
func (Window) SetScrollbarSizes(v Vec2)                                         { panic("Android SDK") }
func (Window) SetScrollbarX(v bool)                                             { panic("Android SDK") }
func (Window) SetScrollbarY(v bool)                                             { panic("Android SDK") }
func (Window) SetScrollbarXStabilizeEnabled(v bool)                             { panic("Android SDK") }
func (Window) SetScrollbarXStabilizeToggledHistory(v byte)                      { panic("Android SDK") }
func (Window) SetViewportOwned(v bool)                                          { panic("Android SDK") }
func (Window) SetActive(v bool)                                                 { panic("Android SDK") }
func (Window) SetWasActive(v bool)                                              { panic("Android SDK") }
func (Window) SetWriteAccessed(v bool)                                          { panic("Android SDK") }
func (Window) SetCollapsed(v bool)                                              { panic("Android SDK") }
func (Window) SetWantCollapseToggle(v bool)                                     { panic("Android SDK") }
func (Window) SetSkipItems(v bool)                                              { panic("Android SDK") }
func (Window) SetSkipRefresh(v bool)                                            { panic("Android SDK") }
func (Window) SetAppearing(v bool)                                              { panic("Android SDK") }
func (Window) SetHidden(v bool)                                                 { panic("Android SDK") }
func (Window) SetIsFallbackWindow(v bool)                                       { panic("Android SDK") }
func (Window) SetIsExplicitChild(v bool)                                        { panic("Android SDK") }
func (Window) SetHasCloseButton(v bool)                                         { panic("Android SDK") }
func (Window) SetBeginCount(v int16)                                            { panic("Android SDK") }
func (Window) SetBeginCountPreviousFrame(v int16)                               { panic("Android SDK") }
func (Window) SetBeginOrderWithinParent(v int16)                                { panic("Android SDK") }
func (Window) SetBeginOrderWithinContext(v int16)                               { panic("Android SDK") }
func (Window) SetFocusOrder(v int16)                                            { panic("Android SDK") }
func (Window) SetAutoFitFramesX(v int)                                          { panic("Android SDK") }
func (Window) SetAutoFitFramesY(v int)                                          { panic("Android SDK") }
func (Window) SetAutoFitOnlyGrows(v bool)                                       { panic("Android SDK") }
func (Window) SetAutoPosLastDirection(v Dir)                                    { panic("Android SDK") }
func (Window) SetHiddenFramesCanSkipItems(v int)                                { panic("Android SDK") }
func (Window) SetHiddenFramesCannotSkipItems(v int)                             { panic("Android SDK") }
func (Window) SetHiddenFramesForRenderOnly(v int)                               { panic("Android SDK") }
func (Window) SetDisableInputsFrames(v int)                                     { panic("Android SDK") }
func (Window) SetSetWindowPosAllowFlags(v Cond)                                 { panic("Android SDK") }
func (Window) SetSetWindowSizeAllowFlags(v Cond)                                { panic("Android SDK") }
func (Window) SetSetWindowCollapsedAllowFlags(v Cond)                           { panic("Android SDK") }
func (Window) SetSetWindowDockAllowFlags(v Cond)                                { panic("Android SDK") }
func (Window) SetSetWindowPosVal(v Vec2)                                        { panic("Android SDK") }
func (Window) SetSetWindowPosPivot(v Vec2)                                      { panic("Android SDK") }
func (Window) SetIDStack(v pkg0.Vector[ID])                                     { panic("Android SDK") }
func (Window) SetDC(v WindowTempData)                                           { panic("Android SDK") }
func (Window) SetOuterRectClipped(v Rect)                                       { panic("Android SDK") }
func (Window) SetInnerRect(v Rect)                                              { panic("Android SDK") }
func (Window) SetInnerClipRect(v Rect)                                          { panic("Android SDK") }
func (Window) SetWorkRect(v Rect)                                               { panic("Android SDK") }
func (Window) SetParentWorkRect(v Rect)                                         { panic("Android SDK") }
func (Window) SetClipRect(v Rect)                                               { panic("Android SDK") }
func (Window) SetContentRegionRect(v Rect)                                      { panic("Android SDK") }
func (Window) SetLastFrameActive(v int32)                                       { panic("Android SDK") }
func (Window) SetLastFrameJustFocused(v int32)                                  { panic("Android SDK") }
func (Window) SetLastTimeActive(v float32)                                      { panic("Android SDK") }
func (Window) SetItemWidthDefault(v float32)                                    { panic("Android SDK") }
func (Window) SetStateStorage(v Storage)                                        { panic("Android SDK") }
func (Window) SetColumnsStorage(v pkg0.Vector[OldColumns])                      { panic("Android SDK") }
func (Window) SetFontWindowScale(v float32)                                     { panic("Android SDK") }
func (Window) SetFontWindowScaleParents(v float32)                              { panic("Android SDK") }
func (Window) SetFontRefSize(v float32)                                         { panic("Android SDK") }
func (Window) SetSettingsOffset(v int32)                                        { panic("Android SDK") }
func (Window) SetDrawList(v *DrawList)                                          { panic("Android SDK") }
func (Window) SetDrawListInst(v DrawList)                                       { panic("Android SDK") }
func (Window) SetParentWindow(v *Window)                                        { panic("Android SDK") }
func (Window) SetParentWindowInBeginStack(v *Window)                            { panic("Android SDK") }
func (Window) SetRootWindow(v *Window)                                          { panic("Android SDK") }
func (Window) SetRootWindowPopupTree(v *Window)                                 { panic("Android SDK") }
func (Window) SetRootWindowDockTree(v *Window)                                  { panic("Android SDK") }
func (Window) SetRootWindowForTitleBarHighlight(v *Window)                      { panic("Android SDK") }
func (Window) SetRootWindowForNav(v *Window)                                    { panic("Android SDK") }
func (Window) SetParentWindowForFocusRoute(v *Window)                           { panic("Android SDK") }
func (Window) SetNavLastChildNavWindow(v *Window)                               { panic("Android SDK") }
func (Window) SetNavLastIds(v *[2]ID)                                           { panic("Android SDK") }
func (Window) SetNavRectRel(v *[2]Rect)                                         { panic("Android SDK") }
func (Window) SetNavPreferredScoringPosRel(v [2]*Vec2)                          { panic("Android SDK") }
func (Window) SetNavRootFocusScopeId(v ID)                                      { panic("Android SDK") }
func (Window) SetMemoryDrawListIdxCapacity(v int32)                             { panic("Android SDK") }
func (Window) SetMemoryDrawListVtxCapacity(v int32)                             { panic("Android SDK") }
func (Window) SetMemoryCompacted(v bool)                                        { panic("Android SDK") }
func (Window) SetDockIsActive(v bool)                                           { panic("Android SDK") }
func (Window) SetDockNodeIsVisible(v bool)                                      { panic("Android SDK") }
func (Window) SetDockTabIsVisible(v bool)                                       { panic("Android SDK") }
func (Window) SetDockTabWantClose(v bool)                                       { panic("Android SDK") }
func (Window) SetDockOrder(v int16)                                             { panic("Android SDK") }
func (Window) SetDockStyle(v WindowDockStyle)                                   { panic("Android SDK") }
func (Window) SetDockNode(v *DockNode)                                          { panic("Android SDK") }
func (Window) SetDockNodeAsHost(v *DockNode)                                    { panic("Android SDK") }
func (Window) SetDockId(v ID)                                                   { panic("Android SDK") }
func (*Window) Ctx() *Context                                                   { panic("Android SDK") }
func (*Window) Name() string                                                    { panic("Android SDK") }
func (*Window) ID() ID                                                          { panic("Android SDK") }
func (*Window) Flags() WindowFlags                                              { panic("Android SDK") }
func (*Window) FlagsPreviousFrame() WindowFlags                                 { panic("Android SDK") }
func (*Window) ChildFlags() ChildFlags                                          { panic("Android SDK") }
func (*Window) WindowClass() WindowClass                                        { panic("Android SDK") }
func (*Window) Viewport() *ViewportP                                            { panic("Android SDK") }
func (*Window) ViewportId() ID                                                  { panic("Android SDK") }
func (*Window) ViewportPos() Vec2                                               { panic("Android SDK") }
func (*Window) ViewportAllowPlatformMonitorExtend() int32                       { panic("Android SDK") }
func (*Window) Pos() Vec2                                                       { panic("Android SDK") }
func (*Window) Size() Vec2                                                      { panic("Android SDK") }
func (*Window) SizeFull() Vec2                                                  { panic("Android SDK") }
func (*Window) ContentSize() Vec2                                               { panic("Android SDK") }
func (*Window) ContentSizeIdeal() Vec2                                          { panic("Android SDK") }
func (*Window) ContentSizeExplicit() Vec2                                       { panic("Android SDK") }
func (*Window) WindowPadding() Vec2                                             { panic("Android SDK") }
func (*Window) WindowRounding() float32                                         { panic("Android SDK") }
func (*Window) WindowBorderSize() float32                                       { panic("Android SDK") }
func (*Window) TitleBarHeight() float32                                         { panic("Android SDK") }
func (*Window) MenuBarHeight() float32                                          { panic("Android SDK") }
func (*Window) DecoOuterSizeX1() float32                                        { panic("Android SDK") }
func (*Window) DecoOuterSizeY1() float32                                        { panic("Android SDK") }
func (*Window) DecoOuterSizeX2() float32                                        { panic("Android SDK") }
func (*Window) DecoOuterSizeY2() float32                                        { panic("Android SDK") }
func (*Window) DecoInnerSizeX1() float32                                        { panic("Android SDK") }
func (*Window) DecoInnerSizeY1() float32                                        { panic("Android SDK") }
func (*Window) NameBufLen() int32                                               { panic("Android SDK") }
func (*Window) MoveId() ID                                                      { panic("Android SDK") }
func (*Window) TabId() ID                                                       { panic("Android SDK") }
func (*Window) ChildId() ID                                                     { panic("Android SDK") }
func (*Window) PopupId() ID                                                     { panic("Android SDK") }
func (*Window) Scroll() Vec2                                                    { panic("Android SDK") }
func (*Window) ScrollMax() Vec2                                                 { panic("Android SDK") }
func (*Window) ScrollTarget() Vec2                                              { panic("Android SDK") }
func (*Window) ScrollTargetCenterRatio() Vec2                                   { panic("Android SDK") }
func (*Window) ScrollTargetEdgeSnapDist() Vec2                                  { panic("Android SDK") }
func (*Window) ScrollbarSizes() Vec2                                            { panic("Android SDK") }
func (*Window) ScrollbarX() bool                                                { panic("Android SDK") }
func (*Window) ScrollbarY() bool                                                { panic("Android SDK") }
func (*Window) ScrollbarXStabilizeEnabled() bool                                { panic("Android SDK") }
func (*Window) ScrollbarXStabilizeToggledHistory() byte                         { panic("Android SDK") }
func (*Window) ViewportOwned() bool                                             { panic("Android SDK") }
func (*Window) Active() bool                                                    { panic("Android SDK") }
func (*Window) WasActive() bool                                                 { panic("Android SDK") }
func (*Window) WriteAccessed() bool                                             { panic("Android SDK") }
func (*Window) Collapsed() bool                                                 { panic("Android SDK") }
func (*Window) WantCollapseToggle() bool                                        { panic("Android SDK") }
func (*Window) SkipItems() bool                                                 { panic("Android SDK") }
func (*Window) SkipRefresh() bool                                               { panic("Android SDK") }
func (*Window) Appearing() bool                                                 { panic("Android SDK") }
func (*Window) Hidden() bool                                                    { panic("Android SDK") }
func (*Window) IsFallbackWindow() bool                                          { panic("Android SDK") }
func (*Window) IsExplicitChild() bool                                           { panic("Android SDK") }
func (*Window) HasCloseButton() bool                                            { panic("Android SDK") }
func (*Window) BeginCount() int16                                               { panic("Android SDK") }
func (*Window) BeginCountPreviousFrame() int16                                  { panic("Android SDK") }
func (*Window) BeginOrderWithinParent() int16                                   { panic("Android SDK") }
func (*Window) BeginOrderWithinContext() int16                                  { panic("Android SDK") }
func (*Window) FocusOrder() int16                                               { panic("Android SDK") }
func (*Window) AutoFitFramesX() int                                             { panic("Android SDK") }
func (*Window) AutoFitFramesY() int                                             { panic("Android SDK") }
func (*Window) AutoFitOnlyGrows() bool                                          { panic("Android SDK") }
func (*Window) AutoPosLastDirection() Dir                                       { panic("Android SDK") }
func (*Window) HiddenFramesCanSkipItems() int                                   { panic("Android SDK") }
func (*Window) HiddenFramesCannotSkipItems() int                                { panic("Android SDK") }
func (*Window) HiddenFramesForRenderOnly() int                                  { panic("Android SDK") }
func (*Window) DisableInputsFrames() int                                        { panic("Android SDK") }
func (*Window) SetWindowPosAllowFlags() Cond                                    { panic("Android SDK") }
func (*Window) SetWindowSizeAllowFlags() Cond                                   { panic("Android SDK") }
func (*Window) SetWindowCollapsedAllowFlags() Cond                              { panic("Android SDK") }
func (*Window) SetWindowDockAllowFlags() Cond                                   { panic("Android SDK") }
func (*Window) SetWindowPosVal() Vec2                                           { panic("Android SDK") }
func (*Window) SetWindowPosPivot() Vec2                                         { panic("Android SDK") }
func (*Window) IDStack() pkg0.Vector[ID]                                        { panic("Android SDK") }
func (*Window) DC() WindowTempData                                              { panic("Android SDK") }
func (*Window) OuterRectClipped() Rect                                          { panic("Android SDK") }
func (*Window) InnerRect() Rect                                                 { panic("Android SDK") }
func (*Window) InnerClipRect() Rect                                             { panic("Android SDK") }
func (*Window) WorkRect() Rect                                                  { panic("Android SDK") }
func (*Window) ParentWorkRect() Rect                                            { panic("Android SDK") }
func (*Window) ClipRect() Rect                                                  { panic("Android SDK") }
func (*Window) ContentRegionRect() Rect                                         { panic("Android SDK") }
func (*Window) LastFrameActive() int32                                          { panic("Android SDK") }
func (*Window) LastFrameJustFocused() int32                                     { panic("Android SDK") }
func (*Window) LastTimeActive() float32                                         { panic("Android SDK") }
func (*Window) ItemWidthDefault() float32                                       { panic("Android SDK") }
func (*Window) StateStorage() Storage                                           { panic("Android SDK") }
func (*Window) ColumnsStorage() pkg0.Vector[OldColumns]                         { panic("Android SDK") }
func (*Window) FontWindowScale() float32                                        { panic("Android SDK") }
func (*Window) FontWindowScaleParents() float32                                 { panic("Android SDK") }
func (*Window) FontRefSize() float32                                            { panic("Android SDK") }
func (*Window) SettingsOffset() int32                                           { panic("Android SDK") }
func (*Window) DrawList() *DrawList                                             { panic("Android SDK") }
func (*Window) DrawListInst() DrawList                                          { panic("Android SDK") }
func (*Window) ParentWindow() *Window                                           { panic("Android SDK") }
func (*Window) ParentWindowInBeginStack() *Window                               { panic("Android SDK") }
func (*Window) RootWindow() *Window                                             { panic("Android SDK") }
func (*Window) RootWindowPopupTree() *Window                                    { panic("Android SDK") }
func (*Window) RootWindowDockTree() *Window                                     { panic("Android SDK") }
func (*Window) RootWindowForTitleBarHighlight() *Window                         { panic("Android SDK") }
func (*Window) RootWindowForNav() *Window                                       { panic("Android SDK") }
func (*Window) ParentWindowForFocusRoute() *Window                              { panic("Android SDK") }
func (*Window) NavLastChildNavWindow() *Window                                  { panic("Android SDK") }
func (*Window) NavLastIds() [2]ID                                               { panic("Android SDK") }
func (*Window) NavRectRel() [2]Rect                                             { panic("Android SDK") }
func (*Window) NavPreferredScoringPosRel() [2]Vec2                              { panic("Android SDK") }
func (*Window) NavRootFocusScopeId() ID                                         { panic("Android SDK") }
func (*Window) MemoryDrawListIdxCapacity() int32                                { panic("Android SDK") }
func (*Window) MemoryDrawListVtxCapacity() int32                                { panic("Android SDK") }
func (*Window) MemoryCompacted() bool                                           { panic("Android SDK") }
func (*Window) DockIsActive() bool                                              { panic("Android SDK") }
func (*Window) DockNodeIsVisible() bool                                         { panic("Android SDK") }
func (*Window) DockTabIsVisible() bool                                          { panic("Android SDK") }
func (*Window) DockTabWantClose() bool                                          { panic("Android SDK") }
func (*Window) DockOrder() int16                                                { panic("Android SDK") }
func (*Window) DockStyle() WindowDockStyle                                      { panic("Android SDK") }
func (*Window) DockNode() *DockNode                                             { panic("Android SDK") }
func (*Window) DockNodeAsHost() *DockNode                                       { panic("Android SDK") }
func (*Window) DockId() ID                                                      { panic("Android SDK") }
func (*WindowClass) Destroy()                                                   { panic("Android SDK") }
func (WindowClass) SetClassId(v ID)                                             { panic("Android SDK") }
func (WindowClass) SetParentViewportId(v ID)                                    { panic("Android SDK") }
func (WindowClass) SetFocusRouteParentWindowId(v ID)                            { panic("Android SDK") }
func (WindowClass) SetViewportFlagsOverrideSet(v ViewportFlags)                 { panic("Android SDK") }
func (WindowClass) SetViewportFlagsOverrideClear(v ViewportFlags)               { panic("Android SDK") }
func (WindowClass) SetTabItemFlagsOverrideSet(v TabItemFlags)                   { panic("Android SDK") }
func (WindowClass) SetDockNodeFlagsOverrideSet(v DockNodeFlags)                 { panic("Android SDK") }
func (WindowClass) SetDockingAlwaysTabBar(v bool)                               { panic("Android SDK") }
func (WindowClass) SetDockingAllowUnclassed(v bool)                             { panic("Android SDK") }
func (*WindowClass) ClassId() ID                                                { panic("Android SDK") }
func (*WindowClass) ParentViewportId() ID                                       { panic("Android SDK") }
func (*WindowClass) FocusRouteParentWindowId() ID                               { panic("Android SDK") }
func (*WindowClass) ViewportFlagsOverrideSet() ViewportFlags                    { panic("Android SDK") }
func (*WindowClass) ViewportFlagsOverrideClear() ViewportFlags                  { panic("Android SDK") }
func (*WindowClass) TabItemFlagsOverrideSet() TabItemFlags                      { panic("Android SDK") }
func (*WindowClass) DockNodeFlagsOverrideSet() DockNodeFlags                    { panic("Android SDK") }
func (*WindowClass) DockingAlwaysTabBar() bool                                  { panic("Android SDK") }
func (*WindowClass) DockingAllowUnclassed() bool                                { panic("Android SDK") }
func WindowDockID() ID                                                          { panic("Android SDK") }
func (WindowDockStyle) SetColors(v *[8]uint32)                                  { panic("Android SDK") }
func (*WindowDockStyle) Colors() [8]uint32                                      { panic("Android SDK") }
func WindowDpiScale() float32                                                   { panic("Android SDK") }
func WindowDrawList() *DrawList                                                 { panic("Android SDK") }
func WindowHeight() float32                                                     { panic("Android SDK") }
func WindowPos() Vec2                                                           { panic("Android SDK") }
func (*WindowSettings) InternalName() string                                    { panic("Android SDK") }
func (*WindowSettings) InternalDestroy()                                        { panic("Android SDK") }
func (WindowSettings) SetID(v ID)                                               { panic("Android SDK") }
func (WindowSettings) SetViewportId(v ID)                                       { panic("Android SDK") }
func (WindowSettings) SetDockId(v ID)                                           { panic("Android SDK") }
func (WindowSettings) SetClassId(v ID)                                          { panic("Android SDK") }
func (WindowSettings) SetDockOrder(v int16)                                     { panic("Android SDK") }
func (WindowSettings) SetCollapsed(v bool)                                      { panic("Android SDK") }
func (WindowSettings) SetIsChild(v bool)                                        { panic("Android SDK") }
func (WindowSettings) SetWantApply(v bool)                                      { panic("Android SDK") }
func (WindowSettings) SetWantDelete(v bool)                                     { panic("Android SDK") }
func (*WindowSettings) ID() ID                                                  { panic("Android SDK") }
func (*WindowSettings) ViewportId() ID                                          { panic("Android SDK") }
func (*WindowSettings) DockId() ID                                              { panic("Android SDK") }
func (*WindowSettings) ClassId() ID                                             { panic("Android SDK") }
func (*WindowSettings) DockOrder() int16                                        { panic("Android SDK") }
func (*WindowSettings) Collapsed() bool                                         { panic("Android SDK") }
func (*WindowSettings) IsChild() bool                                           { panic("Android SDK") }
func (*WindowSettings) WantApply() bool                                         { panic("Android SDK") }
func (*WindowSettings) WantDelete() bool                                        { panic("Android SDK") }
func WindowSize() Vec2                                                          { panic("Android SDK") }
func (WindowStackData) SetWindow(v *Window)                                     { panic("Android SDK") }
func (WindowStackData) SetParentLastItemDataBackup(v LastItemData)              { panic("Android SDK") }
func (WindowStackData) SetStackSizesInBegin(v ErrorRecoveryState)               { panic("Android SDK") }
func (WindowStackData) SetDisabledOverrideReenable(v bool)                      { panic("Android SDK") }
func (WindowStackData) SetDisabledOverrideReenableAlphaBackup(v float32)        { panic("Android SDK") }
func (*WindowStackData) Window() *Window                                        { panic("Android SDK") }
func (*WindowStackData) ParentLastItemDataBackup() LastItemData                 { panic("Android SDK") }
func (*WindowStackData) StackSizesInBegin() ErrorRecoveryState                  { panic("Android SDK") }
func (*WindowStackData) DisabledOverrideReenable() bool                         { panic("Android SDK") }
func (*WindowStackData) DisabledOverrideReenableAlphaBackup() float32           { panic("Android SDK") }
func (WindowTempData) SetCursorPos(v Vec2)                                      { panic("Android SDK") }
func (WindowTempData) SetCursorPosPrevLine(v Vec2)                              { panic("Android SDK") }
func (WindowTempData) SetCursorStartPos(v Vec2)                                 { panic("Android SDK") }
func (WindowTempData) SetCursorMaxPos(v Vec2)                                   { panic("Android SDK") }
func (WindowTempData) SetIdealMaxPos(v Vec2)                                    { panic("Android SDK") }
func (WindowTempData) SetCurrLineSize(v Vec2)                                   { panic("Android SDK") }
func (WindowTempData) SetPrevLineSize(v Vec2)                                   { panic("Android SDK") }
func (WindowTempData) SetCurrLineTextBaseOffset(v float32)                      { panic("Android SDK") }
func (WindowTempData) SetPrevLineTextBaseOffset(v float32)                      { panic("Android SDK") }
func (WindowTempData) SetIsSameLine(v bool)                                     { panic("Android SDK") }
func (WindowTempData) SetIsSetPos(v bool)                                       { panic("Android SDK") }
func (WindowTempData) SetIndent(v Vec1)                                         { panic("Android SDK") }
func (WindowTempData) SetColumnsOffset(v Vec1)                                  { panic("Android SDK") }
func (WindowTempData) SetGroupOffset(v Vec1)                                    { panic("Android SDK") }
func (WindowTempData) SetCursorStartPosLossyness(v Vec2)                        { panic("Android SDK") }
func (WindowTempData) SetNavLayerCurrent(v NavLayer)                            { panic("Android SDK") }
func (WindowTempData) SetNavLayersActiveMask(v int16)                           { panic("Android SDK") }
func (WindowTempData) SetNavLayersActiveMaskNext(v int16)                       { panic("Android SDK") }
func (WindowTempData) SetNavIsScrollPushableX(v bool)                           { panic("Android SDK") }
func (WindowTempData) SetNavHideHighlightOneFrame(v bool)                       { panic("Android SDK") }
func (WindowTempData) SetNavWindowHasScrollY(v bool)                            { panic("Android SDK") }
func (WindowTempData) SetMenuBarAppending(v bool)                               { panic("Android SDK") }
func (WindowTempData) SetMenuBarOffset(v Vec2)                                  { panic("Android SDK") }
func (WindowTempData) SetMenuColumns(v MenuColumns)                             { panic("Android SDK") }
func (WindowTempData) SetTreeDepth(v int32)                                     { panic("Android SDK") }
func (WindowTempData) SetTreeHasStackDataDepthMask(v uint32)                    { panic("Android SDK") }
func (WindowTempData) SetTreeRecordsClippedNodesY2Mask(v uint32)                { panic("Android SDK") }
func (WindowTempData) SetStateStorage(v *Storage)                               { panic("Android SDK") }
func (WindowTempData) SetCurrentColumns(v *OldColumns)                          { panic("Android SDK") }
func (WindowTempData) SetCurrentTableIdx(v int32)                               { panic("Android SDK") }
func (WindowTempData) SetLayoutType(v LayoutType)                               { panic("Android SDK") }
func (WindowTempData) SetParentLayoutType(v LayoutType)                         { panic("Android SDK") }
func (WindowTempData) SetModalDimBgColor(v uint32)                              { panic("Android SDK") }
func (WindowTempData) SetWindowItemStatusFlags(v ItemStatusFlags)               { panic("Android SDK") }
func (WindowTempData) SetChildItemStatusFlags(v ItemStatusFlags)                { panic("Android SDK") }
func (WindowTempData) SetDockTabItemStatusFlags(v ItemStatusFlags)              { panic("Android SDK") }
func (WindowTempData) SetDockTabItemRect(v Rect)                                { panic("Android SDK") }
func (WindowTempData) SetItemWidth(v float32)                                   { panic("Android SDK") }
func (WindowTempData) SetTextWrapPos(v float32)                                 { panic("Android SDK") }
func (WindowTempData) SetItemWidthStack(v pkg0.Vector[float32])                 { panic("Android SDK") }
func (WindowTempData) SetTextWrapPosStack(v pkg0.Vector[float32])               { panic("Android SDK") }
func (*WindowTempData) CursorPos() Vec2                                         { panic("Android SDK") }
func (*WindowTempData) CursorPosPrevLine() Vec2                                 { panic("Android SDK") }
func (*WindowTempData) CursorStartPos() Vec2                                    { panic("Android SDK") }
func (*WindowTempData) CursorMaxPos() Vec2                                      { panic("Android SDK") }
func (*WindowTempData) IdealMaxPos() Vec2                                       { panic("Android SDK") }
func (*WindowTempData) CurrLineSize() Vec2                                      { panic("Android SDK") }
func (*WindowTempData) PrevLineSize() Vec2                                      { panic("Android SDK") }
func (*WindowTempData) CurrLineTextBaseOffset() float32                         { panic("Android SDK") }
func (*WindowTempData) PrevLineTextBaseOffset() float32                         { panic("Android SDK") }
func (*WindowTempData) IsSameLine() bool                                        { panic("Android SDK") }
func (*WindowTempData) IsSetPos() bool                                          { panic("Android SDK") }
func (*WindowTempData) Indent() Vec1                                            { panic("Android SDK") }
func (*WindowTempData) ColumnsOffset() Vec1                                     { panic("Android SDK") }
func (*WindowTempData) GroupOffset() Vec1                                       { panic("Android SDK") }
func (*WindowTempData) CursorStartPosLossyness() Vec2                           { panic("Android SDK") }
func (*WindowTempData) NavLayerCurrent() NavLayer                               { panic("Android SDK") }
func (*WindowTempData) NavLayersActiveMask() int16                              { panic("Android SDK") }
func (*WindowTempData) NavLayersActiveMaskNext() int16                          { panic("Android SDK") }
func (*WindowTempData) NavIsScrollPushableX() bool                              { panic("Android SDK") }
func (*WindowTempData) NavHideHighlightOneFrame() bool                          { panic("Android SDK") }
func (*WindowTempData) NavWindowHasScrollY() bool                               { panic("Android SDK") }
func (*WindowTempData) MenuBarAppending() bool                                  { panic("Android SDK") }
func (*WindowTempData) MenuBarOffset() Vec2                                     { panic("Android SDK") }
func (*WindowTempData) MenuColumns() MenuColumns                                { panic("Android SDK") }
func (*WindowTempData) TreeDepth() int32                                        { panic("Android SDK") }
func (*WindowTempData) TreeHasStackDataDepthMask() uint32                       { panic("Android SDK") }
func (*WindowTempData) TreeRecordsClippedNodesY2Mask() uint32                   { panic("Android SDK") }
func (*WindowTempData) ChildWindows() pkg0.Vector[Window]                       { panic("Android SDK") }
func (*WindowTempData) StateStorage() *Storage                                  { panic("Android SDK") }
func (*WindowTempData) CurrentColumns() *OldColumns                             { panic("Android SDK") }
func (*WindowTempData) CurrentTableIdx() int32                                  { panic("Android SDK") }
func (*WindowTempData) LayoutType() LayoutType                                  { panic("Android SDK") }
func (*WindowTempData) ParentLayoutType() LayoutType                            { panic("Android SDK") }
func (*WindowTempData) ModalDimBgColor() uint32                                 { panic("Android SDK") }
func (*WindowTempData) WindowItemStatusFlags() ItemStatusFlags                  { panic("Android SDK") }
func (*WindowTempData) ChildItemStatusFlags() ItemStatusFlags                   { panic("Android SDK") }
func (*WindowTempData) DockTabItemStatusFlags() ItemStatusFlags                 { panic("Android SDK") }
func (*WindowTempData) DockTabItemRect() Rect                                   { panic("Android SDK") }
func (*WindowTempData) ItemWidth() float32                                      { panic("Android SDK") }
func (*WindowTempData) TextWrapPos() float32                                    { panic("Android SDK") }
func (*WindowTempData) ItemWidthStack() pkg0.Vector[float32]                    { panic("Android SDK") }
func (*WindowTempData) TextWrapPosStack() pkg0.Vector[float32]                  { panic("Android SDK") }
func WindowViewport() *Viewport                                                 { panic("Android SDK") }
func WindowWidth() float32                                                      { panic("Android SDK") }
func (*stbrpcontextopaque) ContextopaqueGetData() [80]rune                      { panic("Android SDK") }
