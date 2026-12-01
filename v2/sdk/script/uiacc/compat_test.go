package uiacc

import "testing"

func TestCompoundSelectorAndChild(t *testing.T) {
	nodes := []Node{
		{Self: 0, Parent: -1, Pkg: "com.android.settings", Visible: true},
		{Self: 1, Parent: 0, Index: 2, Class: "android.view.View", Desc: "wifi toggle", Pkg: "com.android.settings", Visible: true, DrawingOrder: 4},
	}
	q := New(0).PackageNameStartsWith("com.android.").ClassNameContains("View").DescStartsWith("wifi").Visible(true).DrawingOrder(4)
	if q.match(nodes[0]) || !q.match(nodes[1]) {
		t.Fatal("bad compound match")
	}
	if _, _, ok := New(0).Text("foo").Visible(true).simpleBridgeSelector(); ok {
		t.Fatal("compound query bypasses local matching")
	}
	root := &UiObject{n: nodes[0], all: nodes, displayID: 19}
	child := root.GetChild(2)
	if child == nil || child.GetParent() == nil || child.displayID != 19 || root.GetChild(0) != nil {
		t.Fatal("failed child traversal")
	}
}
