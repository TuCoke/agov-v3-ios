package webui

import "testing"

func TestBrowserComponentResolution(t *testing.T) {
	for component, want := range map[string]string{
		"com.android.browser/.BrowserActivity":              "com.android.browser",
		"android/com.android.internal.app.ResolverActivity": "",
		"com.android.intentresolver/.ChooserActivity":       "",
		"malformed": "",
	} {
		if got := browserPackage(component); got != want {
			t.Errorf("%q: got %q, want %q", component, got, want)
		}
	}
}
