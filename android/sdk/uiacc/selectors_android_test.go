//go:build android

package uiacc

import (
	"testing"
	"time"
)

func TestCompoundSelectorsAndSnapshotHierarchy(t *testing.T) {
	n := Node{Self: 1, Parent: 0, Index: 2, Text: "杭州天气", Desc: "天气详情", ID: "app:id/weather", Class: "android.widget.Button", Pkg: "demo.weather", X1: 10, Y1: 20, X2: 90, Y2: 60, Visible: true, Clickable: true, Enabled: true}
	cases := []struct {
		name string
		q    *Uiacc
		want bool
	}{
		{"text", New(8).Text(n.Text).TextStartsWith("杭州").TextContains("州天").TextEndsWith("天气").TextMatches("^杭.*气$"), true},
		{"desc", New(8).DescStartsWith("天气").DescContains("气详").DescEndsWith("详情"), true},
		{"ID and class", New(8).IdStartsWith("app:").IdContains("weather").ClassNameStartsWith("android.").ClassNameContains("Button"), true},
		{"package", New(8).PackageNameStartsWith("demo").PackageNameEndsWith("weather").PackageNameMatches("demo[.]weather"), true},
		{"exact bounds", New(8).Bounds(10, 20, 90, 60).BoundsInside(5, 10, 100, 100).BoundsContains(12, 22, 70, 50), true},
		{"outside", New(8).BoundsInside(11, 20, 100, 100), false}, {"contains", New(8).BoundsContains(0, 20, 60, 50), false},
		{"bad regex", New(8).TextMatches("["), false}, {"index", New(8).Index(1), false},
		{"flags", New(8).Index(2).Visible(true).Enabled(true).Clickable(true).Selected(false), true},
		{"flag rejected", New(8).Visible(false), false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.q.match(n) != c.want {
				t.Fatal(n)
			}
		})
	}
	tree := []Node{{Parent: -1, Self: 0}, n, {Self: 2, Parent: 1, Text: "child"}}
	q := New(8)
	obj := q.object(n, tree, nil)
	b := obj.GetBounds()
	if b.CenterX != 50 || b.CenterY != 40 || b.Width != 80 || b.Height != 40 || obj.GetChildCount() != 1 {
		t.Fatal(b)
	}
	parent := obj.GetParent()
	children := obj.GetChildren()
	if parent == nil || parent.GetParent() != nil || len(children) != 1 || children[0].GetText() != "child" || children[0].GetParent().GetText() != n.Text {
		t.Fatal("wrong tree links")
	}
	q.Release()
	if obj.active() || parent.active() || children[0].active() {
		t.Fatal("derived node outlived selector")
	}
}

func TestReleasedSelectorDoesNotWait(t *testing.T) {
	q := New(2147483646)
	q.Release()
	start := time.Now()
	if q.WaitFor(600) != nil || time.Since(start) > 250*time.Millisecond {
		t.Fatal("released selector waited", time.Since(start))
	}
}
func TestShortWaitOnAbsentDisplay(t *testing.T) {
	start := time.Now()
	if New(2147483646).WaitFor(20) != nil || time.Since(start) > 225*time.Millisecond {
		t.Fatal("short timeout exceeded", time.Since(start))
	}
}

func TestUnlimitedWaitEndsOnRelease(t *testing.T) {
	q := New(2147483646)
	done := make(chan *UiObject, 1)
	go func() { done <- q.WaitFor(0) }()
	select {
	case <-done:
		t.Fatal("zero timeout returned before release")
	case <-time.After(30 * time.Millisecond):
	}
	q.Release()
	select {
	case result := <-done:
		if result != nil {
			t.Fatal(result)
		}
	case <-time.After(time.Second):
		t.Fatal("release did not end wait")
	}
}
