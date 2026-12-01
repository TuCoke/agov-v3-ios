package webui

import "sync"

// 控件只依赖运行时接口，项目无需在 AutoGo 目录里添加代码。
type pageRuntime interface {
	Value(string) string
	Checked(string) bool
	SetText(string, string)
	SetEnabled(string, bool)
	SetVisible(string, bool)
	SetValue(string, string)
	SetChecked(string, bool)
	Focus(string)
	Close()
	Done() <-chan struct{}
}

type webUICurrentPage struct{ page pageRuntime }

type webUIPageStore struct {
	mutex sync.RWMutex
	page  *webUICurrentPage
}

var currentPage webUIPageStore

func (s *webUIPageStore) Store(page *webUICurrentPage) {
	s.mutex.Lock()
	s.page = page
	s.mutex.Unlock()
}

func (s *webUIPageStore) Load() *webUICurrentPage {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.page
}

func activePage() pageRuntime {
	mounted := currentPage.Load()
	if mounted == nil {
		return nil
	}
	select {
	case <-mounted.page.Done():
		return nil
	default:
		return mounted.page
	}
}

type control struct{ id string }

func (c control) SetVisible(visible bool) {
	if page := activePage(); page != nil {
		page.SetVisible(c.id, visible)
	}
}

func (c control) SetEnabled(enabled bool) {
	if page := activePage(); page != nil {
		page.SetEnabled(c.id, enabled)
	}
}

func (c control) Focus() {
	if page := activePage(); page != nil {
		page.Focus(c.id)
	}
}

func (c control) setText(text string) {
	if page := activePage(); page != nil {
		page.SetText(c.id, text)
	}
}

func (c control) value() string {
	if page := activePage(); page != nil {
		return page.Value(c.id)
	}
	return ""
}

func (c control) setValue(value string) {
	if page := activePage(); page != nil {
		page.SetValue(c.id, value)
	}
}

// Button represents a button on the page.
type Button struct{ control }

func (b *Button) SetText(text string) { b.setText(text) }

// TextBox represents an editable text field.
type TextBox struct{ control }

func (b *TextBox) Text() string        { return b.value() }
func (b *TextBox) SetText(text string) { b.setValue(text) }

// ComboBox represents a dropdown with a selected value.
type ComboBox struct{ control }

func (b *ComboBox) Value() string         { return b.value() }
func (b *ComboBox) SetValue(value string) { b.setValue(value) }

// CheckBox represents a checkbox on the page.
type CheckBox struct{ control }

func (b *CheckBox) Checked() bool {
	page := activePage()
	return page != nil && page.Checked(b.id)
}

func (b *CheckBox) SetChecked(checked bool) {
	if page := activePage(); page != nil {
		page.SetChecked(b.id, checked)
	}
}

// Label represents a read-only text label.
type Label struct{ control }

func (l *Label) SetText(text string) { l.setText(text) }

// Window provides operations for the current WebUI page.
type Window struct{}

func (Window) Close() {
	if page := activePage(); page != nil {
		page.Close()
	}
}
