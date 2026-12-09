// AutoGo WebUI 控件接口。该文件随运行时提供，设计器不会修改。
package webui

import "strconv"

type TextArea struct{ control }

func (c *TextArea) Label() (value string)  { webUIReadProperty(c.id, "Label", &value); return }
func (c *TextArea) SetLabel(value string)  { webUISetProperty(c.id, "Label", value) }
func (c *TextArea) Help() (value string)   { webUIReadProperty(c.id, "Help", &value); return }
func (c *TextArea) SetHelp(value string)   { webUISetProperty(c.id, "Help", value) }
func (c *TextArea) Required() (value bool) { webUIReadProperty(c.id, "Required", &value); return }
func (c *TextArea) SetRequired(value bool) { webUISetProperty(c.id, "Required", value) }
func (c *TextArea) Text() (value string)   { webUIReadProperty(c.id, "Text", &value); return }
func (c *TextArea) SetText(value string)   { webUISetProperty(c.id, "Text", value) }
func (c *TextArea) ReadOnly() (value bool) { webUIReadProperty(c.id, "ReadOnly", &value); return }
func (c *TextArea) SetReadOnly(value bool) { webUISetProperty(c.id, "ReadOnly", value) }
func (c *TextArea) Placeholder() (value string) {
	webUIReadProperty(c.id, "Placeholder", &value)
	return
}
func (c *TextArea) SetPlaceholder(value string) { webUISetProperty(c.id, "Placeholder", value) }
func (c *TextArea) MaxLength() (value int)      { webUIReadProperty(c.id, "MaxLength", &value); return }
func (c *TextArea) SetMaxLength(value int)      { webUISetProperty(c.id, "MaxLength", value) }
func (c *TextArea) Rows() (value int)           { webUIReadProperty(c.id, "Rows", &value); return }
func (c *TextArea) SetRows(value int)           { webUISetProperty(c.id, "Rows", value) }
func (c *TextArea) AutoSize() (value any)       { webUIReadProperty(c.id, "AutoSize", &value); return }
func (c *TextArea) SetAutoSize(value any)       { webUISetProperty(c.id, "AutoSize", value) }
func (c *TextArea) ShowWordLimit() (value bool) {
	webUIReadProperty(c.id, "ShowWordLimit", &value)
	return
}
func (c *TextArea) SetShowWordLimit(value bool) { webUISetProperty(c.id, "ShowWordLimit", value) }
func (c *TextArea) Clearable() (value bool)     { webUIReadProperty(c.id, "Clearable", &value); return }
func (c *TextArea) SetClearable(value bool)     { webUISetProperty(c.id, "Clearable", value) }

type Password struct{ control }

func (c *Password) Label() (value string)  { webUIReadProperty(c.id, "Label", &value); return }
func (c *Password) SetLabel(value string)  { webUISetProperty(c.id, "Label", value) }
func (c *Password) Help() (value string)   { webUIReadProperty(c.id, "Help", &value); return }
func (c *Password) SetHelp(value string)   { webUISetProperty(c.id, "Help", value) }
func (c *Password) Required() (value bool) { webUIReadProperty(c.id, "Required", &value); return }
func (c *Password) SetRequired(value bool) { webUISetProperty(c.id, "Required", value) }
func (c *Password) Text() (value string)   { webUIReadProperty(c.id, "Text", &value); return }
func (c *Password) SetText(value string)   { webUISetProperty(c.id, "Text", value) }
func (c *Password) ReadOnly() (value bool) { webUIReadProperty(c.id, "ReadOnly", &value); return }
func (c *Password) SetReadOnly(value bool) { webUISetProperty(c.id, "ReadOnly", value) }
func (c *Password) Placeholder() (value string) {
	webUIReadProperty(c.id, "Placeholder", &value)
	return
}
func (c *Password) SetPlaceholder(value string) { webUISetProperty(c.id, "Placeholder", value) }
func (c *Password) MaxLength() (value int)      { webUIReadProperty(c.id, "MaxLength", &value); return }
func (c *Password) SetMaxLength(value int)      { webUISetProperty(c.id, "MaxLength", value) }
func (c *Password) Clearable() (value bool)     { webUIReadProperty(c.id, "Clearable", &value); return }
func (c *Password) SetClearable(value bool)     { webUISetProperty(c.id, "Clearable", value) }

type NumberInput struct{ control }

func (c *NumberInput) Label() (value string)  { webUIReadProperty(c.id, "Label", &value); return }
func (c *NumberInput) SetLabel(value string)  { webUISetProperty(c.id, "Label", value) }
func (c *NumberInput) Help() (value string)   { webUIReadProperty(c.id, "Help", &value); return }
func (c *NumberInput) SetHelp(value string)   { webUISetProperty(c.id, "Help", value) }
func (c *NumberInput) Required() (value bool) { webUIReadProperty(c.id, "Required", &value); return }
func (c *NumberInput) SetRequired(value bool) { webUISetProperty(c.id, "Required", value) }
func (c *NumberInput) Value() (value float64) { webUIReadProperty(c.id, "Value", &value); return }
func (c *NumberInput) SetValue(value float64) { webUISetProperty(c.id, "Value", value) }
func (c *NumberInput) Min() (value float64)   { webUIReadProperty(c.id, "Min", &value); return }
func (c *NumberInput) SetMin(value float64)   { webUISetProperty(c.id, "Min", value) }
func (c *NumberInput) Max() (value float64)   { webUIReadProperty(c.id, "Max", &value); return }
func (c *NumberInput) SetMax(value float64)   { webUISetProperty(c.id, "Max", value) }
func (c *NumberInput) Step() (value float64)  { webUIReadProperty(c.id, "Step", &value); return }
func (c *NumberInput) SetStep(value float64)  { webUISetProperty(c.id, "Step", value) }
func (c *NumberInput) Decimals() (value int)  { webUIReadProperty(c.id, "Decimals", &value); return }
func (c *NumberInput) SetDecimals(value int)  { webUISetProperty(c.id, "Decimals", value) }
func (c *NumberInput) Theme() (value string)  { webUIReadProperty(c.id, "Theme", &value); return }
func (c *NumberInput) SetTheme(value string)  { webUISetProperty(c.id, "Theme", value) }
func (c *NumberInput) Placeholder() (value string) {
	webUIReadProperty(c.id, "Placeholder", &value)
	return
}
func (c *NumberInput) SetPlaceholder(value string) { webUISetProperty(c.id, "Placeholder", value) }
func (c *NumberInput) Integer() (value bool)       { webUIReadProperty(c.id, "Integer", &value); return }
func (c *NumberInput) SetInteger(value bool)       { webUISetProperty(c.id, "Integer", value) }

type RadioGroup struct{ control }

func (c *RadioGroup) Label() (value string)  { webUIReadProperty(c.id, "Label", &value); return }
func (c *RadioGroup) SetLabel(value string)  { webUISetProperty(c.id, "Label", value) }
func (c *RadioGroup) Help() (value string)   { webUIReadProperty(c.id, "Help", &value); return }
func (c *RadioGroup) SetHelp(value string)   { webUISetProperty(c.id, "Help", value) }
func (c *RadioGroup) Required() (value bool) { webUIReadProperty(c.id, "Required", &value); return }
func (c *RadioGroup) SetRequired(value bool) { webUISetProperty(c.id, "Required", value) }
func (c *RadioGroup) Value() (value any)     { webUIReadProperty(c.id, "Value", &value); return }
func (c *RadioGroup) SetValue(value any)     { webUISetProperty(c.id, "Value", value) }
func (c *RadioGroup) Options() (value []any) { webUIReadProperty(c.id, "Options", &value); return }
func (c *RadioGroup) SetOptions(value []any) { webUISetProperty(c.id, "Options", value) }
func (c *RadioGroup) CheckedColor() (value string) {
	webUIReadProperty(c.id, "CheckedColor", &value)
	return
}
func (c *RadioGroup) SetCheckedColor(value string) { webUISetProperty(c.id, "CheckedColor", value) }
func (c *RadioGroup) Direction() (value string)    { webUIReadProperty(c.id, "Direction", &value); return }
func (c *RadioGroup) SetDirection(value string)    { webUISetProperty(c.id, "Direction", value) }

type CheckGroup struct{ control }

func (c *CheckGroup) Label() (value string)  { webUIReadProperty(c.id, "Label", &value); return }
func (c *CheckGroup) SetLabel(value string)  { webUISetProperty(c.id, "Label", value) }
func (c *CheckGroup) Help() (value string)   { webUIReadProperty(c.id, "Help", &value); return }
func (c *CheckGroup) SetHelp(value string)   { webUISetProperty(c.id, "Help", value) }
func (c *CheckGroup) Required() (value bool) { webUIReadProperty(c.id, "Required", &value); return }
func (c *CheckGroup) SetRequired(value bool) { webUISetProperty(c.id, "Required", value) }
func (c *CheckGroup) Values() (value []any)  { webUIReadProperty(c.id, "Values", &value); return }
func (c *CheckGroup) SetValues(value []any)  { webUISetProperty(c.id, "Values", value) }
func (c *CheckGroup) Options() (value []any) { webUIReadProperty(c.id, "Options", &value); return }
func (c *CheckGroup) SetOptions(value []any) { webUISetProperty(c.id, "Options", value) }
func (c *CheckGroup) Max() (value int)       { webUIReadProperty(c.id, "Max", &value); return }
func (c *CheckGroup) SetMax(value int)       { webUISetProperty(c.id, "Max", value) }
func (c *CheckGroup) CheckedColor() (value string) {
	webUIReadProperty(c.id, "CheckedColor", &value)
	return
}
func (c *CheckGroup) SetCheckedColor(value string) { webUISetProperty(c.id, "CheckedColor", value) }
func (c *CheckGroup) Direction() (value string)    { webUIReadProperty(c.id, "Direction", &value); return }
func (c *CheckGroup) SetDirection(value string)    { webUISetProperty(c.id, "Direction", value) }

type Select struct{ control }

func (c *Select) Label() (value string)       { webUIReadProperty(c.id, "Label", &value); return }
func (c *Select) SetLabel(value string)       { webUISetProperty(c.id, "Label", value) }
func (c *Select) Help() (value string)        { webUIReadProperty(c.id, "Help", &value); return }
func (c *Select) SetHelp(value string)        { webUISetProperty(c.id, "Help", value) }
func (c *Select) Required() (value bool)      { webUIReadProperty(c.id, "Required", &value); return }
func (c *Select) SetRequired(value bool)      { webUISetProperty(c.id, "Required", value) }
func (c *Select) Title() (value string)       { webUIReadProperty(c.id, "Title", &value); return }
func (c *Select) SetTitle(value string)       { webUISetProperty(c.id, "Title", value) }
func (c *Select) Placeholder() (value string) { webUIReadProperty(c.id, "Placeholder", &value); return }
func (c *Select) SetPlaceholder(value string) { webUISetProperty(c.id, "Placeholder", value) }
func (c *Select) Clearable() (value bool)     { webUIReadProperty(c.id, "Clearable", &value); return }
func (c *Select) SetClearable(value bool)     { webUISetProperty(c.id, "Clearable", value) }
func (c *Select) VisibleOptionCount() (value int) {
	webUIReadProperty(c.id, "VisibleOptionCount", &value)
	return
}
func (c *Select) SetVisibleOptionCount(value int) {
	webUISetProperty(c.id, "VisibleOptionCount", value)
}
func (c *Select) Options() (value []any) { webUIReadProperty(c.id, "Options", &value); return }
func (c *Select) SetOptions(value []any) { webUISetProperty(c.id, "Options", value) }
func (c *Select) Value() (value any)     { webUIReadProperty(c.id, "Value", &value); return }
func (c *Select) SetValue(value any)     { webUISetProperty(c.id, "Value", value) }
func (c *Select) ReadOnly() (value bool) { webUIReadProperty(c.id, "ReadOnly", &value); return }
func (c *Select) SetReadOnly(value bool) { webUISetProperty(c.id, "ReadOnly", value) }
func (c *Select) Multiple() (value bool) { webUIReadProperty(c.id, "Multiple", &value); return }
func (c *Select) SetMultiple(value bool) { webUISetProperty(c.id, "Multiple", value) }

type Switch struct{ control }

func (c *Switch) Label() (value string)       { webUIReadProperty(c.id, "Label", &value); return }
func (c *Switch) SetLabel(value string)       { webUISetProperty(c.id, "Label", value) }
func (c *Switch) Help() (value string)        { webUIReadProperty(c.id, "Help", &value); return }
func (c *Switch) SetHelp(value string)        { webUISetProperty(c.id, "Help", value) }
func (c *Switch) Required() (value bool)      { webUIReadProperty(c.id, "Required", &value); return }
func (c *Switch) SetRequired(value bool)      { webUISetProperty(c.id, "Required", value) }
func (c *Switch) Value() (value any)          { webUIReadProperty(c.id, "Value", &value); return }
func (c *Switch) SetValue(value any)          { webUISetProperty(c.id, "Value", value) }
func (c *Switch) ActiveColor() (value string) { webUIReadProperty(c.id, "ActiveColor", &value); return }
func (c *Switch) SetActiveColor(value string) { webUISetProperty(c.id, "ActiveColor", value) }
func (c *Switch) InactiveColor() (value string) {
	webUIReadProperty(c.id, "InactiveColor", &value)
	return
}
func (c *Switch) SetInactiveColor(value string) { webUISetProperty(c.id, "InactiveColor", value) }
func (c *Switch) ActiveValue() (value any)      { webUIReadProperty(c.id, "ActiveValue", &value); return }
func (c *Switch) SetActiveValue(value any)      { webUISetProperty(c.id, "ActiveValue", value) }
func (c *Switch) InactiveValue() (value any) {
	webUIReadProperty(c.id, "InactiveValue", &value)
	return
}
func (c *Switch) SetInactiveValue(value any) { webUISetProperty(c.id, "InactiveValue", value) }

type Rating struct{ control }

func (c *Rating) Label() (value string)     { webUIReadProperty(c.id, "Label", &value); return }
func (c *Rating) SetLabel(value string)     { webUISetProperty(c.id, "Label", value) }
func (c *Rating) Help() (value string)      { webUIReadProperty(c.id, "Help", &value); return }
func (c *Rating) SetHelp(value string)      { webUISetProperty(c.id, "Help", value) }
func (c *Rating) Required() (value bool)    { webUIReadProperty(c.id, "Required", &value); return }
func (c *Rating) SetRequired(value bool)    { webUISetProperty(c.id, "Required", value) }
func (c *Rating) Value() (value float64)    { webUIReadProperty(c.id, "Value", &value); return }
func (c *Rating) SetValue(value float64)    { webUISetProperty(c.id, "Value", value) }
func (c *Rating) Count() (value int)        { webUIReadProperty(c.id, "Count", &value); return }
func (c *Rating) SetCount(value int)        { webUISetProperty(c.id, "Count", value) }
func (c *Rating) ReadOnly() (value bool)    { webUIReadProperty(c.id, "ReadOnly", &value); return }
func (c *Rating) SetReadOnly(value bool)    { webUISetProperty(c.id, "ReadOnly", value) }
func (c *Rating) AllowHalf() (value bool)   { webUIReadProperty(c.id, "AllowHalf", &value); return }
func (c *Rating) SetAllowHalf(value bool)   { webUISetProperty(c.id, "AllowHalf", value) }
func (c *Rating) Color() (value string)     { webUIReadProperty(c.id, "Color", &value); return }
func (c *Rating) SetColor(value string)     { webUISetProperty(c.id, "Color", value) }
func (c *Rating) VoidColor() (value string) { webUIReadProperty(c.id, "VoidColor", &value); return }
func (c *Rating) SetVoidColor(value string) { webUISetProperty(c.id, "VoidColor", value) }

type TimePicker struct{ control }

func (c *TimePicker) Label() (value string)  { webUIReadProperty(c.id, "Label", &value); return }
func (c *TimePicker) SetLabel(value string)  { webUISetProperty(c.id, "Label", value) }
func (c *TimePicker) Help() (value string)   { webUIReadProperty(c.id, "Help", &value); return }
func (c *TimePicker) SetHelp(value string)   { webUISetProperty(c.id, "Help", value) }
func (c *TimePicker) Required() (value bool) { webUIReadProperty(c.id, "Required", &value); return }
func (c *TimePicker) SetRequired(value bool) { webUISetProperty(c.id, "Required", value) }
func (c *TimePicker) Title() (value string)  { webUIReadProperty(c.id, "Title", &value); return }
func (c *TimePicker) SetTitle(value string)  { webUISetProperty(c.id, "Title", value) }
func (c *TimePicker) Placeholder() (value string) {
	webUIReadProperty(c.id, "Placeholder", &value)
	return
}
func (c *TimePicker) SetPlaceholder(value string) { webUISetProperty(c.id, "Placeholder", value) }
func (c *TimePicker) Clearable() (value bool)     { webUIReadProperty(c.id, "Clearable", &value); return }
func (c *TimePicker) SetClearable(value bool)     { webUISetProperty(c.id, "Clearable", value) }
func (c *TimePicker) VisibleOptionCount() (value int) {
	webUIReadProperty(c.id, "VisibleOptionCount", &value)
	return
}
func (c *TimePicker) SetVisibleOptionCount(value int) {
	webUISetProperty(c.id, "VisibleOptionCount", value)
}
func (c *TimePicker) Value() (value string)     { webUIReadProperty(c.id, "Value", &value); return }
func (c *TimePicker) SetValue(value string)     { webUISetProperty(c.id, "Value", value) }
func (c *TimePicker) Columns() (value []string) { webUIReadProperty(c.id, "Columns", &value); return }
func (c *TimePicker) SetColumns(value []string) { webUISetProperty(c.id, "Columns", value) }
func (c *TimePicker) MinTime() (value any)      { webUIReadProperty(c.id, "MinTime", &value); return }
func (c *TimePicker) SetMinTime(value any)      { webUISetProperty(c.id, "MinTime", value) }
func (c *TimePicker) MaxTime() (value any)      { webUIReadProperty(c.id, "MaxTime", &value); return }
func (c *TimePicker) SetMaxTime(value any)      { webUISetProperty(c.id, "MaxTime", value) }

type DatePicker struct{ control }

func (c *DatePicker) Label() (value string)  { webUIReadProperty(c.id, "Label", &value); return }
func (c *DatePicker) SetLabel(value string)  { webUISetProperty(c.id, "Label", value) }
func (c *DatePicker) Help() (value string)   { webUIReadProperty(c.id, "Help", &value); return }
func (c *DatePicker) SetHelp(value string)   { webUISetProperty(c.id, "Help", value) }
func (c *DatePicker) Required() (value bool) { webUIReadProperty(c.id, "Required", &value); return }
func (c *DatePicker) SetRequired(value bool) { webUISetProperty(c.id, "Required", value) }
func (c *DatePicker) Title() (value string)  { webUIReadProperty(c.id, "Title", &value); return }
func (c *DatePicker) SetTitle(value string)  { webUISetProperty(c.id, "Title", value) }
func (c *DatePicker) Placeholder() (value string) {
	webUIReadProperty(c.id, "Placeholder", &value)
	return
}
func (c *DatePicker) SetPlaceholder(value string) { webUISetProperty(c.id, "Placeholder", value) }
func (c *DatePicker) Clearable() (value bool)     { webUIReadProperty(c.id, "Clearable", &value); return }
func (c *DatePicker) SetClearable(value bool)     { webUISetProperty(c.id, "Clearable", value) }
func (c *DatePicker) VisibleOptionCount() (value int) {
	webUIReadProperty(c.id, "VisibleOptionCount", &value)
	return
}
func (c *DatePicker) SetVisibleOptionCount(value int) {
	webUISetProperty(c.id, "VisibleOptionCount", value)
}
func (c *DatePicker) Value() (value string)     { webUIReadProperty(c.id, "Value", &value); return }
func (c *DatePicker) SetValue(value string)     { webUISetProperty(c.id, "Value", value) }
func (c *DatePicker) Columns() (value []string) { webUIReadProperty(c.id, "Columns", &value); return }
func (c *DatePicker) SetColumns(value []string) { webUISetProperty(c.id, "Columns", value) }
func (c *DatePicker) MinDate() (value string)   { webUIReadProperty(c.id, "MinDate", &value); return }
func (c *DatePicker) SetMinDate(value string)   { webUISetProperty(c.id, "MinDate", value) }
func (c *DatePicker) MaxDate() (value string)   { webUIReadProperty(c.id, "MaxDate", &value); return }
func (c *DatePicker) SetMaxDate(value string)   { webUISetProperty(c.id, "MaxDate", value) }

type Cascader struct{ control }

func (c *Cascader) Label() (value string)  { webUIReadProperty(c.id, "Label", &value); return }
func (c *Cascader) SetLabel(value string)  { webUISetProperty(c.id, "Label", value) }
func (c *Cascader) Help() (value string)   { webUIReadProperty(c.id, "Help", &value); return }
func (c *Cascader) SetHelp(value string)   { webUISetProperty(c.id, "Help", value) }
func (c *Cascader) Required() (value bool) { webUIReadProperty(c.id, "Required", &value); return }
func (c *Cascader) SetRequired(value bool) { webUISetProperty(c.id, "Required", value) }
func (c *Cascader) Title() (value string)  { webUIReadProperty(c.id, "Title", &value); return }
func (c *Cascader) SetTitle(value string)  { webUISetProperty(c.id, "Title", value) }
func (c *Cascader) Placeholder() (value string) {
	webUIReadProperty(c.id, "Placeholder", &value)
	return
}
func (c *Cascader) SetPlaceholder(value string) { webUISetProperty(c.id, "Placeholder", value) }
func (c *Cascader) Options() (value []any)      { webUIReadProperty(c.id, "Options", &value); return }
func (c *Cascader) SetOptions(value []any)      { webUISetProperty(c.id, "Options", value) }
func (c *Cascader) Value() (value any)          { webUIReadProperty(c.id, "Value", &value); return }
func (c *Cascader) SetValue(value any)          { webUISetProperty(c.id, "Value", value) }
func (c *Cascader) Clearable() (value bool)     { webUIReadProperty(c.id, "Clearable", &value); return }
func (c *Cascader) SetClearable(value bool)     { webUISetProperty(c.id, "Clearable", value) }
func (c *Cascader) ActiveColor() (value string) {
	webUIReadProperty(c.id, "ActiveColor", &value)
	return
}
func (c *Cascader) SetActiveColor(value string) { webUISetProperty(c.id, "ActiveColor", value) }

type Calendar struct{ control }

func (c *Calendar) Label() (value string)  { webUIReadProperty(c.id, "Label", &value); return }
func (c *Calendar) SetLabel(value string)  { webUISetProperty(c.id, "Label", value) }
func (c *Calendar) Help() (value string)   { webUIReadProperty(c.id, "Help", &value); return }
func (c *Calendar) SetHelp(value string)   { webUISetProperty(c.id, "Help", value) }
func (c *Calendar) Required() (value bool) { webUIReadProperty(c.id, "Required", &value); return }
func (c *Calendar) SetRequired(value bool) { webUISetProperty(c.id, "Required", value) }
func (c *Calendar) Title() (value string)  { webUIReadProperty(c.id, "Title", &value); return }
func (c *Calendar) SetTitle(value string)  { webUISetProperty(c.id, "Title", value) }
func (c *Calendar) Placeholder() (value string) {
	webUIReadProperty(c.id, "Placeholder", &value)
	return
}
func (c *Calendar) SetPlaceholder(value string) { webUISetProperty(c.id, "Placeholder", value) }
func (c *Calendar) Value() (value any)          { webUIReadProperty(c.id, "Value", &value); return }
func (c *Calendar) SetValue(value any)          { webUISetProperty(c.id, "Value", value) }
func (c *Calendar) Clearable() (value bool)     { webUIReadProperty(c.id, "Clearable", &value); return }
func (c *Calendar) SetClearable(value bool)     { webUISetProperty(c.id, "Clearable", value) }
func (c *Calendar) MinDate() (value string)     { webUIReadProperty(c.id, "MinDate", &value); return }
func (c *Calendar) SetMinDate(value string)     { webUISetProperty(c.id, "MinDate", value) }
func (c *Calendar) MaxDate() (value string)     { webUIReadProperty(c.id, "MaxDate", &value); return }
func (c *Calendar) SetMaxDate(value string)     { webUISetProperty(c.id, "MaxDate", value) }
func (c *Calendar) SwitchMode() (value string)  { webUIReadProperty(c.id, "SwitchMode", &value); return }
func (c *Calendar) SetSwitchMode(value string)  { webUISetProperty(c.id, "SwitchMode", value) }
func (c *Calendar) MaxRange() (value int)       { webUIReadProperty(c.id, "MaxRange", &value); return }
func (c *Calendar) SetMaxRange(value int)       { webUISetProperty(c.id, "MaxRange", value) }
func (c *Calendar) AllowSameDay() (value bool) {
	webUIReadProperty(c.id, "AllowSameDay", &value)
	return
}
func (c *Calendar) SetAllowSameDay(value bool) { webUISetProperty(c.id, "AllowSameDay", value) }
func (c *Calendar) ShowConfirm() (value bool)  { webUIReadProperty(c.id, "ShowConfirm", &value); return }
func (c *Calendar) SetShowConfirm(value bool)  { webUISetProperty(c.id, "ShowConfirm", value) }
func (c *Calendar) Type() (value string)       { webUIReadProperty(c.id, "Type", &value); return }
func (c *Calendar) SetType(value string)       { webUISetProperty(c.id, "Type", value) }

type CalendarRange struct{ control }

func (c *CalendarRange) Label() (value string)  { webUIReadProperty(c.id, "Label", &value); return }
func (c *CalendarRange) SetLabel(value string)  { webUISetProperty(c.id, "Label", value) }
func (c *CalendarRange) Help() (value string)   { webUIReadProperty(c.id, "Help", &value); return }
func (c *CalendarRange) SetHelp(value string)   { webUISetProperty(c.id, "Help", value) }
func (c *CalendarRange) Required() (value bool) { webUIReadProperty(c.id, "Required", &value); return }
func (c *CalendarRange) SetRequired(value bool) { webUISetProperty(c.id, "Required", value) }
func (c *CalendarRange) Title() (value string)  { webUIReadProperty(c.id, "Title", &value); return }
func (c *CalendarRange) SetTitle(value string)  { webUISetProperty(c.id, "Title", value) }
func (c *CalendarRange) Placeholder() (value string) {
	webUIReadProperty(c.id, "Placeholder", &value)
	return
}
func (c *CalendarRange) SetPlaceholder(value string) { webUISetProperty(c.id, "Placeholder", value) }
func (c *CalendarRange) Value() (value []string)     { webUIReadProperty(c.id, "Value", &value); return }
func (c *CalendarRange) SetValue(value []string)     { webUISetProperty(c.id, "Value", value) }
func (c *CalendarRange) Clearable() (value bool) {
	webUIReadProperty(c.id, "Clearable", &value)
	return
}
func (c *CalendarRange) SetClearable(value bool) { webUISetProperty(c.id, "Clearable", value) }
func (c *CalendarRange) MinDate() (value string) { webUIReadProperty(c.id, "MinDate", &value); return }
func (c *CalendarRange) SetMinDate(value string) { webUISetProperty(c.id, "MinDate", value) }
func (c *CalendarRange) MaxDate() (value string) { webUIReadProperty(c.id, "MaxDate", &value); return }
func (c *CalendarRange) SetMaxDate(value string) { webUISetProperty(c.id, "MaxDate", value) }
func (c *CalendarRange) SwitchMode() (value string) {
	webUIReadProperty(c.id, "SwitchMode", &value)
	return
}
func (c *CalendarRange) SetSwitchMode(value string) { webUISetProperty(c.id, "SwitchMode", value) }
func (c *CalendarRange) MaxRange() (value int)      { webUIReadProperty(c.id, "MaxRange", &value); return }
func (c *CalendarRange) SetMaxRange(value int)      { webUISetProperty(c.id, "MaxRange", value) }
func (c *CalendarRange) AllowSameDay() (value bool) {
	webUIReadProperty(c.id, "AllowSameDay", &value)
	return
}
func (c *CalendarRange) SetAllowSameDay(value bool) { webUISetProperty(c.id, "AllowSameDay", value) }
func (c *CalendarRange) ShowConfirm() (value bool) {
	webUIReadProperty(c.id, "ShowConfirm", &value)
	return
}
func (c *CalendarRange) SetShowConfirm(value bool) { webUISetProperty(c.id, "ShowConfirm", value) }

type Upload struct{ control }

func (c *Upload) Label() (value string)           { webUIReadProperty(c.id, "Label", &value); return }
func (c *Upload) SetLabel(value string)           { webUISetProperty(c.id, "Label", value) }
func (c *Upload) Help() (value string)            { webUIReadProperty(c.id, "Help", &value); return }
func (c *Upload) SetHelp(value string)            { webUISetProperty(c.id, "Help", value) }
func (c *Upload) Required() (value bool)          { webUIReadProperty(c.id, "Required", &value); return }
func (c *Upload) SetRequired(value bool)          { webUISetProperty(c.id, "Required", value) }
func (c *Upload) Value() (value any)              { webUIReadProperty(c.id, "Value", &value); return }
func (c *Upload) SetValue(value any)              { webUISetProperty(c.id, "Value", value) }
func (c *Upload) Accept() (value string)          { webUIReadProperty(c.id, "Accept", &value); return }
func (c *Upload) SetAccept(value string)          { webUISetProperty(c.id, "Accept", value) }
func (c *Upload) MaxSize() (value float64)        { webUIReadProperty(c.id, "MaxSize", &value); return }
func (c *Upload) SetMaxSize(value float64)        { webUISetProperty(c.id, "MaxSize", value) }
func (c *Upload) MaxCount() (value int)           { webUIReadProperty(c.id, "MaxCount", &value); return }
func (c *Upload) SetMaxCount(value int)           { webUISetProperty(c.id, "MaxCount", value) }
func (c *Upload) Multiple() (value bool)          { webUIReadProperty(c.id, "Multiple", &value); return }
func (c *Upload) SetMultiple(value bool)          { webUISetProperty(c.id, "Multiple", value) }
func (c *Upload) UploadName() (value string)      { webUIReadProperty(c.id, "UploadName", &value); return }
func (c *Upload) SetUploadName(value string)      { webUISetProperty(c.id, "UploadName", value) }
func (c *Upload) Action() (value string)          { webUIReadProperty(c.id, "Action", &value); return }
func (c *Upload) SetAction(value string)          { webUISetProperty(c.id, "Action", value) }
func (c *Upload) Headers() (value map[string]any) { webUIReadProperty(c.id, "Headers", &value); return }
func (c *Upload) SetHeaders(value map[string]any) { webUISetProperty(c.id, "Headers", value) }
func (c *Upload) Data() (value map[string]any)    { webUIReadProperty(c.id, "Data", &value); return }
func (c *Upload) SetData(value map[string]any)    { webUISetProperty(c.id, "Data", value) }

type Signature struct{ control }

func (c *Signature) Label() (value string)    { webUIReadProperty(c.id, "Label", &value); return }
func (c *Signature) SetLabel(value string)    { webUISetProperty(c.id, "Label", value) }
func (c *Signature) Help() (value string)     { webUIReadProperty(c.id, "Help", &value); return }
func (c *Signature) SetHelp(value string)     { webUISetProperty(c.id, "Help", value) }
func (c *Signature) Required() (value bool)   { webUIReadProperty(c.id, "Required", &value); return }
func (c *Signature) SetRequired(value bool)   { webUISetProperty(c.id, "Required", value) }
func (c *Signature) Value() (value string)    { webUIReadProperty(c.id, "Value", &value); return }
func (c *Signature) SetValue(value string)    { webUISetProperty(c.id, "Value", value) }
func (c *Signature) Tip() (value string)      { webUIReadProperty(c.id, "Tip", &value); return }
func (c *Signature) SetTip(value string)      { webUISetProperty(c.id, "Tip", value) }
func (c *Signature) PadTitle() (value string) { webUIReadProperty(c.id, "PadTitle", &value); return }
func (c *Signature) SetPadTitle(value string) { webUISetProperty(c.id, "PadTitle", value) }
func (c *Signature) PenColor() (value string) { webUIReadProperty(c.id, "PenColor", &value); return }
func (c *Signature) SetPenColor(value string) { webUISetProperty(c.id, "PenColor", value) }

type Group struct{ control }

func (c *Group) Label() (value string)     { webUIReadProperty(c.id, "Label", &value); return }
func (c *Group) SetLabel(value string)     { webUISetProperty(c.id, "Label", value) }
func (c *Group) Help() (value string)      { webUIReadProperty(c.id, "Help", &value); return }
func (c *Group) SetHelp(value string)      { webUISetProperty(c.id, "Help", value) }
func (c *Group) Required() (value bool)    { webUIReadProperty(c.id, "Required", &value); return }
func (c *Group) SetRequired(value bool)    { webUISetProperty(c.id, "Required", value) }
func (c *Group) Rows() (value []any)       { webUIReadProperty(c.id, "Rows", &value); return }
func (c *Group) SetRows(value []any)       { webUISetProperty(c.id, "Rows", value) }
func (c *Group) Type() (value string)      { webUIReadProperty(c.id, "Type", &value); return }
func (c *Group) SetType(value string)      { webUISetProperty(c.id, "Type", value) }
func (c *Group) Title() (value string)     { webUIReadProperty(c.id, "Title", &value); return }
func (c *Group) SetTitle(value string)     { webUISetProperty(c.id, "Title", value) }
func (c *Group) Buttons() (value bool)     { webUIReadProperty(c.id, "Buttons", &value); return }
func (c *Group) SetButtons(value bool)     { webUISetProperty(c.id, "Buttons", value) }
func (c *Group) SortButtons() (value bool) { webUIReadProperty(c.id, "SortButtons", &value); return }
func (c *Group) SetSortButtons(value bool) { webUISetProperty(c.id, "SortButtons", value) }
func (c *Group) Expand() (value int)       { webUIReadProperty(c.id, "Expand", &value); return }
func (c *Group) SetExpand(value int)       { webUISetProperty(c.id, "Expand", value) }
func (c *Group) Min() (value int)          { webUIReadProperty(c.id, "Min", &value); return }
func (c *Group) SetMin(value int)          { webUISetProperty(c.id, "Min", value) }
func (c *Group) Max() (value int)          { webUIReadProperty(c.id, "Max", &value); return }
func (c *Group) SetMax(value int)          { webUISetProperty(c.id, "Max", value) }

type SubForm struct{ control }

func (c *SubForm) Label() (value string)          { webUIReadProperty(c.id, "Label", &value); return }
func (c *SubForm) SetLabel(value string)          { webUISetProperty(c.id, "Label", value) }
func (c *SubForm) Help() (value string)           { webUIReadProperty(c.id, "Help", &value); return }
func (c *SubForm) SetHelp(value string)           { webUISetProperty(c.id, "Help", value) }
func (c *SubForm) Required() (value bool)         { webUIReadProperty(c.id, "Required", &value); return }
func (c *SubForm) SetRequired(value bool)         { webUISetProperty(c.id, "Required", value) }
func (c *SubForm) Values() (value map[string]any) { webUIReadProperty(c.id, "Values", &value); return }
func (c *SubForm) SetValues(value map[string]any) { webUISetProperty(c.id, "Values", value) }

type TableForm struct{ control }

func (c *TableForm) Label() (value string)   { webUIReadProperty(c.id, "Label", &value); return }
func (c *TableForm) SetLabel(value string)   { webUISetProperty(c.id, "Label", value) }
func (c *TableForm) Help() (value string)    { webUIReadProperty(c.id, "Help", &value); return }
func (c *TableForm) SetHelp(value string)    { webUISetProperty(c.id, "Help", value) }
func (c *TableForm) Required() (value bool)  { webUIReadProperty(c.id, "Required", &value); return }
func (c *TableForm) SetRequired(value bool)  { webUISetProperty(c.id, "Required", value) }
func (c *TableForm) Rows() (value []any)     { webUIReadProperty(c.id, "Rows", &value); return }
func (c *TableForm) SetRows(value []any)     { webUISetProperty(c.id, "Rows", value) }
func (c *TableForm) Addable() (value bool)   { webUIReadProperty(c.id, "Addable", &value); return }
func (c *TableForm) SetAddable(value bool)   { webUISetProperty(c.id, "Addable", value) }
func (c *TableForm) Deletable() (value bool) { webUIReadProperty(c.id, "Deletable", &value); return }
func (c *TableForm) SetDeletable(value bool) { webUISetProperty(c.id, "Deletable", value) }
func (c *TableForm) ShowIndex() (value bool) { webUIReadProperty(c.id, "ShowIndex", &value); return }
func (c *TableForm) SetShowIndex(value bool) { webUISetProperty(c.id, "ShowIndex", value) }
func (c *TableForm) FilterEmptyColumn() (value bool) {
	webUIReadProperty(c.id, "FilterEmptyColumn", &value)
	return
}
func (c *TableForm) SetFilterEmptyColumn(value bool) {
	webUISetProperty(c.id, "FilterEmptyColumn", value)
}
func (c *TableForm) Min() (value int)       { webUIReadProperty(c.id, "Min", &value); return }
func (c *TableForm) SetMin(value int)       { webUISetProperty(c.id, "Min", value) }
func (c *TableForm) Max() (value int)       { webUIReadProperty(c.id, "Max", &value); return }
func (c *TableForm) SetMax(value int)       { webUISetProperty(c.id, "Max", value) }
func (c *TableForm) Columns() (value []any) { webUIReadProperty(c.id, "Columns", &value); return }
func (c *TableForm) SetColumns(value []any) { webUISetProperty(c.id, "Columns", value) }

type TableColumn struct{ control }

func (c *TableColumn) Label() (value string)  { webUIReadProperty(c.id, "Label", &value); return }
func (c *TableColumn) SetLabel(value string)  { webUISetProperty(c.id, "Label", value) }
func (c *TableColumn) Align() (value string)  { webUIReadProperty(c.id, "Align", &value); return }
func (c *TableColumn) SetAlign(value string)  { webUISetProperty(c.id, "Align", value) }
func (c *TableColumn) Required() (value bool) { webUIReadProperty(c.id, "Required", &value); return }
func (c *TableColumn) SetRequired(value bool) { webUISetProperty(c.id, "Required", value) }
func (c *TableColumn) Width() (value any)     { webUIReadProperty(c.id, "Width", &value); return }
func (c *TableColumn) SetWidth(value any)     { webUISetProperty(c.id, "Width", value) }
func (c *TableColumn) Color() (value string)  { webUIReadProperty(c.id, "Color", &value); return }
func (c *TableColumn) SetColor(value string)  { webUISetProperty(c.id, "Color", value) }

type Notice struct{ control }

func (c *Notice) Text() (value string)       { webUIReadProperty(c.id, "Text", &value); return }
func (c *Notice) SetText(value string)       { webUISetProperty(c.id, "Text", value) }
func (c *Notice) Mode() (value string)       { webUIReadProperty(c.id, "Mode", &value); return }
func (c *Notice) SetMode(value string)       { webUISetProperty(c.id, "Mode", value) }
func (c *Notice) Color() (value string)      { webUIReadProperty(c.id, "Color", &value); return }
func (c *Notice) SetColor(value string)      { webUISetProperty(c.id, "Color", value) }
func (c *Notice) Background() (value string) { webUIReadProperty(c.id, "Background", &value); return }
func (c *Notice) SetBackground(value string) { webUISetProperty(c.id, "Background", value) }
func (c *Notice) Speed() (value float64)     { webUIReadProperty(c.id, "Speed", &value); return }
func (c *Notice) SetSpeed(value float64)     { webUISetProperty(c.id, "Speed", value) }
func (c *Notice) Scrollable() (value any)    { webUIReadProperty(c.id, "Scrollable", &value); return }
func (c *Notice) SetScrollable(value any)    { webUISetProperty(c.id, "Scrollable", value) }
func (c *Notice) Wrapable() (value bool)     { webUIReadProperty(c.id, "Wrapable", &value); return }
func (c *Notice) SetWrapable(value bool)     { webUISetProperty(c.id, "Wrapable", value) }

type Heading struct{ control }

func (c *Heading) Title() (value string) { webUIReadProperty(c.id, "Title", &value); return }
func (c *Heading) SetTitle(value string) { webUISetProperty(c.id, "Title", value) }
func (c *Heading) Size() (value any)     { webUIReadProperty(c.id, "Size", &value); return }
func (c *Heading) SetSize(value any)     { webUISetProperty(c.id, "Size", value) }
func (c *Heading) Align() (value string) { webUIReadProperty(c.id, "Align", &value); return }
func (c *Heading) SetAlign(value string) { webUISetProperty(c.id, "Align", value) }

type Text struct{ control }

func (c *Text) Text() (value string) { webUIReadProperty(c.id, "Text", &value); return }
func (c *Text) SetText(value string) { webUISetProperty(c.id, "Text", value) }

type Html struct{ control }

func (c *Html) HTML() (value string) { webUIReadProperty(c.id, "HTML", &value); return }
func (c *Html) SetHTML(value string) { webUISetProperty(c.id, "HTML", value) }

type Divider struct{ control }

func (c *Divider) Text() (value string)     { webUIReadProperty(c.id, "Text", &value); return }
func (c *Divider) SetText(value string)     { webUISetProperty(c.id, "Text", value) }
func (c *Divider) Dashed() (value bool)     { webUIReadProperty(c.id, "Dashed", &value); return }
func (c *Divider) SetDashed(value bool)     { webUISetProperty(c.id, "Dashed", value) }
func (c *Divider) Position() (value string) { webUIReadProperty(c.id, "Position", &value); return }
func (c *Divider) SetPosition(value string) { webUISetProperty(c.id, "Position", value) }
func (c *Divider) Vertical() (value bool)   { webUIReadProperty(c.id, "Vertical", &value); return }
func (c *Divider) SetVertical(value bool)   { webUISetProperty(c.id, "Vertical", value) }

type Tag struct{ control }

func (c *Tag) Text() (value string)      { webUIReadProperty(c.id, "Text", &value); return }
func (c *Tag) SetText(value string)      { webUISetProperty(c.id, "Text", value) }
func (c *Tag) Type() (value string)      { webUIReadProperty(c.id, "Type", &value); return }
func (c *Tag) SetType(value string)      { webUISetProperty(c.id, "Type", value) }
func (c *Tag) Size() (value string)      { webUIReadProperty(c.id, "Size", &value); return }
func (c *Tag) SetSize(value string)      { webUISetProperty(c.id, "Size", value) }
func (c *Tag) Color() (value string)     { webUIReadProperty(c.id, "Color", &value); return }
func (c *Tag) SetColor(value string)     { webUISetProperty(c.id, "Color", value) }
func (c *Tag) Plain() (value bool)       { webUIReadProperty(c.id, "Plain", &value); return }
func (c *Tag) SetPlain(value bool)       { webUISetProperty(c.id, "Plain", value) }
func (c *Tag) Round() (value bool)       { webUIReadProperty(c.id, "Round", &value); return }
func (c *Tag) SetRound(value bool)       { webUISetProperty(c.id, "Round", value) }
func (c *Tag) TextColor() (value string) { webUIReadProperty(c.id, "TextColor", &value); return }
func (c *Tag) SetTextColor(value string) { webUISetProperty(c.id, "TextColor", value) }
func (c *Tag) Closable() (value bool)    { webUIReadProperty(c.id, "Closable", &value); return }
func (c *Tag) SetClosable(value bool)    { webUISetProperty(c.id, "Closable", value) }

type Image struct{ control }

func (c *Image) Source() (value string) { webUIReadProperty(c.id, "Source", &value); return }
func (c *Image) SetSource(value string) { webUISetProperty(c.id, "Source", value) }

type Glyph struct{ control }

func (c *Glyph) Name() (value string)  { webUIReadProperty(c.id, "Name", &value); return }
func (c *Glyph) SetName(value string)  { webUISetProperty(c.id, "Name", value) }
func (c *Glyph) Dot() (value bool)     { webUIReadProperty(c.id, "Dot", &value); return }
func (c *Glyph) SetDot(value bool)     { webUISetProperty(c.id, "Dot", value) }
func (c *Glyph) Badge() (value any)    { webUIReadProperty(c.id, "Badge", &value); return }
func (c *Glyph) SetBadge(value any)    { webUISetProperty(c.id, "Badge", value) }
func (c *Glyph) Color() (value string) { webUIReadProperty(c.id, "Color", &value); return }
func (c *Glyph) SetColor(value string) { webUISetProperty(c.id, "Color", value) }
func (c *Glyph) Size() (value any)     { webUIReadProperty(c.id, "Size", &value); return }
func (c *Glyph) SetSize(value any)     { webUISetProperty(c.id, "Size", value) }

type Grid struct{ control }

func (c *Grid) Gutter() (value any)     { webUIReadProperty(c.id, "Gutter", &value); return }
func (c *Grid) SetGutter(value any)     { webUISetProperty(c.id, "Gutter", value) }
func (c *Grid) Justify() (value string) { webUIReadProperty(c.id, "Justify", &value); return }
func (c *Grid) SetJustify(value string) { webUISetProperty(c.id, "Justify", value) }
func (c *Grid) Align() (value string)   { webUIReadProperty(c.id, "Align", &value); return }
func (c *Grid) SetAlign(value string)   { webUISetProperty(c.id, "Align", value) }

type Column struct{ control }

func (c *Column) Span() (value any)   { webUIReadProperty(c.id, "Span", &value); return }
func (c *Column) SetSpan(value any)   { webUISetProperty(c.id, "Span", value) }
func (c *Column) Offset() (value any) { webUIReadProperty(c.id, "Offset", &value); return }
func (c *Column) SetOffset(value any) { webUISetProperty(c.id, "Offset", value) }

type GridTable struct{ control }

func (c *GridTable) Border() (value bool)    { webUIReadProperty(c.id, "Border", &value); return }
func (c *GridTable) SetBorder(value bool)    { webUISetProperty(c.id, "Border", value) }
func (c *GridTable) Mini() (value bool)      { webUIReadProperty(c.id, "Mini", &value); return }
func (c *GridTable) SetMini(value bool)      { webUISetProperty(c.id, "Mini", value) }
func (c *GridTable) FormStyle() (value bool) { webUIReadProperty(c.id, "FormStyle", &value); return }
func (c *GridTable) SetFormStyle(value bool) { webUISetProperty(c.id, "FormStyle", value) }
func (c *GridTable) BorderColor() (value string) {
	webUIReadProperty(c.id, "BorderColor", &value)
	return
}
func (c *GridTable) SetBorderColor(value string) { webUISetProperty(c.id, "BorderColor", value) }
func (c *GridTable) BorderWidth() (value any)    { webUIReadProperty(c.id, "BorderWidth", &value); return }
func (c *GridTable) SetBorderWidth(value any)    { webUISetProperty(c.id, "BorderWidth", value) }

type Tabs struct{ control }

func (c *Tabs) Active() (value any)        { webUIReadProperty(c.id, "Active", &value); return }
func (c *Tabs) SetActive(value any)        { webUISetProperty(c.id, "Active", value) }
func (c *Tabs) Type() (value string)       { webUIReadProperty(c.id, "Type", &value); return }
func (c *Tabs) SetType(value string)       { webUISetProperty(c.id, "Type", value) }
func (c *Tabs) Color() (value string)      { webUIReadProperty(c.id, "Color", &value); return }
func (c *Tabs) SetColor(value string)      { webUISetProperty(c.id, "Color", value) }
func (c *Tabs) Background() (value string) { webUIReadProperty(c.id, "Background", &value); return }
func (c *Tabs) SetBackground(value string) { webUISetProperty(c.id, "Background", value) }
func (c *Tabs) Sticky() (value bool)       { webUIReadProperty(c.id, "Sticky", &value); return }
func (c *Tabs) SetSticky(value bool)       { webUISetProperty(c.id, "Sticky", value) }
func (c *Tabs) Swipeable() (value bool)    { webUIReadProperty(c.id, "Swipeable", &value); return }
func (c *Tabs) SetSwipeable(value bool)    { webUISetProperty(c.id, "Swipeable", value) }
func (c *Tabs) ScrollSpy() (value bool)    { webUIReadProperty(c.id, "ScrollSpy", &value); return }
func (c *Tabs) SetScrollSpy(value bool)    { webUISetProperty(c.id, "ScrollSpy", value) }
func (c *Tabs) TitleActiveColor() (value string) {
	webUIReadProperty(c.id, "TitleActiveColor", &value)
	return
}
func (c *Tabs) SetTitleActiveColor(value string) { webUISetProperty(c.id, "TitleActiveColor", value) }
func (c *Tabs) TitleInactiveColor() (value string) {
	webUIReadProperty(c.id, "TitleInactiveColor", &value)
	return
}
func (c *Tabs) SetTitleInactiveColor(value string) {
	webUISetProperty(c.id, "TitleInactiveColor", value)
}
func (c *Tabs) Addable() (value bool)  { webUIReadProperty(c.id, "Addable", &value); return }
func (c *Tabs) SetAddable(value bool)  { webUISetProperty(c.id, "Addable", value) }
func (c *Tabs) Closable() (value bool) { webUIReadProperty(c.id, "Closable", &value); return }
func (c *Tabs) SetClosable(value bool) { webUISetProperty(c.id, "Closable", value) }

type Tab struct{ control }

func (c *Tab) Title() (value string) { webUIReadProperty(c.id, "Title", &value); return }
func (c *Tab) SetTitle(value string) { webUISetProperty(c.id, "Title", value) }
func (c *Tab) Name() (value any)     { webUIReadProperty(c.id, "Name", &value); return }
func (c *Tab) SetName(value any)     { webUISetProperty(c.id, "Name", value) }

type Space struct{ control }

func (c *Space) Height() (value any) { webUIReadProperty(c.id, "Height", &value); return }
func (c *Space) SetHeight(value any) { webUISetProperty(c.id, "Height", value) }

type Collapse struct{ control }

func (c *Collapse) Active() (value any)     { webUIReadProperty(c.id, "Active", &value); return }
func (c *Collapse) SetActive(value any)     { webUISetProperty(c.id, "Active", value) }
func (c *Collapse) Accordion() (value bool) { webUIReadProperty(c.id, "Accordion", &value); return }
func (c *Collapse) SetAccordion(value bool) { webUISetProperty(c.id, "Accordion", value) }

type CollapseItem struct{ control }

func (c *CollapseItem) Name() (value any)     { webUIReadProperty(c.id, "Name", &value); return }
func (c *CollapseItem) SetName(value any)     { webUISetProperty(c.id, "Name", value) }
func (c *CollapseItem) Title() (value string) { webUIReadProperty(c.id, "Title", &value); return }
func (c *CollapseItem) SetTitle(value string) { webUISetProperty(c.id, "Title", value) }
func (c *CollapseItem) Value() (value any)    { webUIReadProperty(c.id, "Value", &value); return }
func (c *CollapseItem) SetValue(value any)    { webUISetProperty(c.id, "Value", value) }
func (c *CollapseItem) Label() (value string) { webUIReadProperty(c.id, "Label", &value); return }
func (c *CollapseItem) SetLabel(value string) { webUISetProperty(c.id, "Label", value) }

type CellGroup struct{ control }

func (c *CellGroup) Title() (value string) { webUIReadProperty(c.id, "Title", &value); return }
func (c *CellGroup) SetTitle(value string) { webUISetProperty(c.id, "Title", value) }
func (c *CellGroup) Inset() (value bool)   { webUIReadProperty(c.id, "Inset", &value); return }
func (c *CellGroup) SetInset(value bool)   { webUISetProperty(c.id, "Inset", value) }
func (c *CellGroup) Border() (value bool)  { webUIReadProperty(c.id, "Border", &value); return }
func (c *CellGroup) SetBorder(value bool)  { webUISetProperty(c.id, "Border", value) }

type Cell struct{ control }

func (c *Cell) Title() (value string)           { webUIReadProperty(c.id, "Title", &value); return }
func (c *Cell) SetTitle(value string)           { webUISetProperty(c.id, "Title", value) }
func (c *Cell) Value() (value any)              { webUIReadProperty(c.id, "Value", &value); return }
func (c *Cell) SetValue(value any)              { webUISetProperty(c.id, "Value", value) }
func (c *Cell) Label() (value string)           { webUIReadProperty(c.id, "Label", &value); return }
func (c *Cell) SetLabel(value string)           { webUISetProperty(c.id, "Label", value) }
func (c *Cell) Icon() (value string)            { webUIReadProperty(c.id, "Icon", &value); return }
func (c *Cell) SetIcon(value string)            { webUISetProperty(c.id, "Icon", value) }
func (c *Cell) URL() (value string)             { webUIReadProperty(c.id, "URL", &value); return }
func (c *Cell) SetURL(value string)             { webUISetProperty(c.id, "URL", value) }
func (c *Cell) Link() (value bool)              { webUIReadProperty(c.id, "Link", &value); return }
func (c *Cell) SetLink(value bool)              { webUISetProperty(c.id, "Link", value) }
func (c *Cell) Center() (value bool)            { webUIReadProperty(c.id, "Center", &value); return }
func (c *Cell) SetCenter(value bool)            { webUISetProperty(c.id, "Center", value) }
func (c control) Disabled() (value bool)        { webUIReadProperty(c.id, "Disabled", &value); return }
func (c control) SetDisabled(value bool)        { webUISetProperty(c.id, "Disabled", value) }
func (c control) Visible() (value bool)         { webUIReadProperty(c.id, "Visible", &value); return }
func (c control) Class() (value string)         { webUIReadProperty(c.id, "Class", &value); return }
func (c control) SetClass(value string)         { webUISetProperty(c.id, "Class", value) }
func (c control) Style() (value map[string]any) { webUIReadProperty(c.id, "Style", &value); return }
func (c control) SetStyle(value map[string]any) { webUISetProperty(c.id, "Style", value) }

// EventRow returns the zero-based row of a repeated component, or -1 outside a row.
func (c control) EventRow() int {
	if page := activePage(); page != nil {
		if row, err := strconv.Atoi(page.Value(webUIPropertyPrefix + c.id + ":EventRow")); err == nil {
			return row
		}
	}
	return -1
}

// EventArgs returns the values associated with the latest user event on this control.
func (c control) EventArgs() (value []any) { webUIReadProperty(c.id, "EventArgs", &value); return }
