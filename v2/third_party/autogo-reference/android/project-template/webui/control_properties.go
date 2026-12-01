// WebUI 固定组件属性接口，由 AutoGo 维护，不由设计器生成。
package webui

import "encoding/json"

const webUIPropertyPrefix = "@autogo:"

func webUIReadProperty(id, name string, value any) {
	if page := activePage(); page != nil {
		_ = json.Unmarshal([]byte(page.Value(webUIPropertyPrefix+id+":"+name)), value)
	}
}

func webUISetProperty(id, name string, value any) {
	if page := activePage(); page != nil {
		if encoded, err := json.Marshal(value); err == nil {
			page.SetValue(webUIPropertyPrefix+id+":"+name, string(encoded))
		}
	}
}

func (c *Button) Disabled() (value bool)        { webUIReadProperty(c.id, "Disabled", &value); return }
func (c *Button) SetDisabled(value bool)        { webUISetProperty(c.id, "Disabled", value) }
func (c *Button) Visible() (value bool)         { webUIReadProperty(c.id, "Visible", &value); return }
func (c *Button) Class() (value string)         { webUIReadProperty(c.id, "Class", &value); return }
func (c *Button) SetClass(value string)         { webUISetProperty(c.id, "Class", value) }
func (c *Button) Style() (value map[string]any) { webUIReadProperty(c.id, "Style", &value); return }
func (c *Button) SetStyle(value map[string]any) { webUISetProperty(c.id, "Style", value) }
func (c *Button) Text() (value string)          { webUIReadProperty(c.id, "Text", &value); return }
func (c *Button) Type() (value string)          { webUIReadProperty(c.id, "Type", &value); return }
func (c *Button) SetType(value string)          { webUISetProperty(c.id, "Type", value) }
func (c *Button) Size() (value string)          { webUIReadProperty(c.id, "Size", &value); return }
func (c *Button) SetSize(value string)          { webUISetProperty(c.id, "Size", value) }
func (c *Button) Color() (value string)         { webUIReadProperty(c.id, "Color", &value); return }
func (c *Button) SetColor(value string)         { webUISetProperty(c.id, "Color", value) }
func (c *Button) Block() (value bool)           { webUIReadProperty(c.id, "Block", &value); return }
func (c *Button) SetBlock(value bool)           { webUISetProperty(c.id, "Block", value) }
func (c *Button) Square() (value bool)          { webUIReadProperty(c.id, "Square", &value); return }
func (c *Button) SetSquare(value bool)          { webUISetProperty(c.id, "Square", value) }
func (c *Button) Round() (value bool)           { webUIReadProperty(c.id, "Round", &value); return }
func (c *Button) SetRound(value bool)           { webUISetProperty(c.id, "Round", value) }

type Slider struct{ control }

func (c *Slider) Disabled() (value bool)        { webUIReadProperty(c.id, "Disabled", &value); return }
func (c *Slider) SetDisabled(value bool)        { webUISetProperty(c.id, "Disabled", value) }
func (c *Slider) Visible() (value bool)         { webUIReadProperty(c.id, "Visible", &value); return }
func (c *Slider) Class() (value string)         { webUIReadProperty(c.id, "Class", &value); return }
func (c *Slider) SetClass(value string)         { webUISetProperty(c.id, "Class", value) }
func (c *Slider) Style() (value map[string]any) { webUIReadProperty(c.id, "Style", &value); return }
func (c *Slider) SetStyle(value map[string]any) { webUISetProperty(c.id, "Style", value) }
func (c *Slider) Label() (value string)         { webUIReadProperty(c.id, "Label", &value); return }
func (c *Slider) SetLabel(value string)         { webUISetProperty(c.id, "Label", value) }
func (c *Slider) Help() (value string)          { webUIReadProperty(c.id, "Help", &value); return }
func (c *Slider) SetHelp(value string)          { webUISetProperty(c.id, "Help", value) }
func (c *Slider) Required() (value bool)        { webUIReadProperty(c.id, "Required", &value); return }
func (c *Slider) SetRequired(value bool)        { webUISetProperty(c.id, "Required", value) }
func (c *Slider) Value() (value float64)        { webUIReadProperty(c.id, "Value", &value); return }
func (c *Slider) SetValue(value float64)        { webUISetProperty(c.id, "Value", value) }
func (c *Slider) RangeValues() (value [2]float64) {
	webUIReadProperty(c.id, "RangeValues", &value)
	return
}
func (c *Slider) SetRangeValues(value [2]float64) { webUISetProperty(c.id, "RangeValues", value) }
func (c *Slider) Min() (value float64)            { webUIReadProperty(c.id, "Min", &value); return }
func (c *Slider) SetMin(value float64)            { webUISetProperty(c.id, "Min", value) }
func (c *Slider) Max() (value float64)            { webUIReadProperty(c.id, "Max", &value); return }
func (c *Slider) SetMax(value float64)            { webUISetProperty(c.id, "Max", value) }
func (c *Slider) Step() (value float64)           { webUIReadProperty(c.id, "Step", &value); return }
func (c *Slider) SetStep(value float64)           { webUISetProperty(c.id, "Step", value) }
func (c *Slider) Range() (value bool)             { webUIReadProperty(c.id, "Range", &value); return }
func (c *Slider) SetRange(value bool)             { webUISetProperty(c.id, "Range", value) }
func (c *Slider) ReadOnly() (value bool)          { webUIReadProperty(c.id, "ReadOnly", &value); return }
func (c *Slider) SetReadOnly(value bool)          { webUISetProperty(c.id, "ReadOnly", value) }
func (c *TextBox) Disabled() (value bool)         { webUIReadProperty(c.id, "Disabled", &value); return }
func (c *TextBox) SetDisabled(value bool)         { webUISetProperty(c.id, "Disabled", value) }
func (c *TextBox) Visible() (value bool)          { webUIReadProperty(c.id, "Visible", &value); return }
func (c *TextBox) Class() (value string)          { webUIReadProperty(c.id, "Class", &value); return }
func (c *TextBox) SetClass(value string)          { webUISetProperty(c.id, "Class", value) }
func (c *TextBox) Style() (value map[string]any)  { webUIReadProperty(c.id, "Style", &value); return }
func (c *TextBox) SetStyle(value map[string]any)  { webUISetProperty(c.id, "Style", value) }
func (c *TextBox) Label() (value string)          { webUIReadProperty(c.id, "Label", &value); return }
func (c *TextBox) SetLabel(value string)          { webUISetProperty(c.id, "Label", value) }
func (c *TextBox) Help() (value string)           { webUIReadProperty(c.id, "Help", &value); return }
func (c *TextBox) SetHelp(value string)           { webUISetProperty(c.id, "Help", value) }
func (c *TextBox) Required() (value bool)         { webUIReadProperty(c.id, "Required", &value); return }
func (c *TextBox) SetRequired(value bool)         { webUISetProperty(c.id, "Required", value) }
func (c *TextBox) Type() (value string)           { webUIReadProperty(c.id, "Type", &value); return }
func (c *TextBox) SetType(value string)           { webUISetProperty(c.id, "Type", value) }
func (c *TextBox) ReadOnly() (value bool)         { webUIReadProperty(c.id, "ReadOnly", &value); return }
func (c *TextBox) SetReadOnly(value bool)         { webUISetProperty(c.id, "ReadOnly", value) }
func (c *TextBox) Placeholder() (value string) {
	webUIReadProperty(c.id, "Placeholder", &value)
	return
}
func (c *TextBox) SetPlaceholder(value string) { webUISetProperty(c.id, "Placeholder", value) }
func (c *TextBox) MaxLength() (value int)      { webUIReadProperty(c.id, "MaxLength", &value); return }
func (c *TextBox) SetMaxLength(value int)      { webUISetProperty(c.id, "MaxLength", value) }
func (c *TextBox) Clearable() (value bool)     { webUIReadProperty(c.id, "Clearable", &value); return }
func (c *TextBox) SetClearable(value bool)     { webUISetProperty(c.id, "Clearable", value) }
