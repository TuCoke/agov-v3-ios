package main

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"fmt"
	"gomaton.dev/sdk/app"
	"gomaton.dev/sdk/images"
	"gomaton.dev/sdk/resource"
	"gomaton.dev/sdk/uiacc"
	"gomaton.dev/sdk/vdisplay"
	"image"
	"os"
	"strings"
	"time"
)

func main() {
	d, e := vdisplay.CreateWithError(720, 1280, 240)
	if e != nil {
		panic(e)
	}
	defer d.Destroy()
	id := d.GetDisplayId()
	if !app.Launch("com.android.settings/.MiuiSettings", id) {
		panic("launch failed")
	}
	var input *uiacc.UiObject
	var rows []uiacc.Node
	until := time.Now().Add(12 * time.Second)
	for time.Now().Before(until) {
		rows, e = d.Nodes()
		if e != nil {
			panic(e)
		}
		for _, n := range rows {
			if n.Pkg != "com.android.settings" || !n.Visible {
				continue
			}
			if strings.Contains(n.Text, "搜索") {
				input = uiacc.New(id).Text(n.Text).FindOnce()
				if input != nil {
					break
				}
			}
			if strings.Contains(n.Desc, "搜索") {
				input = uiacc.New(id).Desc(n.Desc).FindOnce()
				if input != nil {
					break
				}
			}
			if n.Pkg == "com.android.settings" && strings.Contains(strings.ToLower(n.ID), "search") && n.Width() > 0 && n.Height() > 0 {
				input = uiacc.New(id).Id(n.ID).FindOnce()
				if input != nil {
					break
				}
			}
		}
		if input != nil {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if input == nil {
		for _, n := range rows {
			if n.Pkg == "com.android.settings" && n.Visible {
				fmt.Printf("node id=%q text=%q desc=%q\n", n.ID, n.Text, n.Desc)
			}
		}
		panic(fmt.Sprintf("missing search, nodes=%d", len(rows)))
	}
	fmt.Println("settings search", input.GetId(), "display", id)
	if !input.Click() {
		panic("search click failed")
	}
	// MIUI briefly retains the launcher's search placeholder during the Activity transition.
	wrote := false
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		edit := uiacc.New(id).Editable(true).Focused(true).FindOnce()
		if edit != nil && edit.SetText("Bluetooth") {
			wrote = true
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if !wrote {
		nodes, _ := d.Nodes()
		for _, n := range nodes {
			if n.Editable {
				fmt.Printf("editor %q %q focused=%t visible=%t\n", n.Pkg, n.ID, n.Focused, n.Visible)
			}
		}
		panic("set text failed")
	}
	if uiacc.New(id).Editable(true).Text("Bluetooth").WaitFor(5000) == nil {
		panic("text readback failed")
	}
	frame, e := d.Capture()
	if e != nil {
		panic(e)
	}
	if frame.Bounds().Dx() != 720 || frame.Bounds().Dy() != 1280 {
		panic("wrong frame size")
	}
	query := uiacc.New(id).Editable(true).Text("Bluetooth")
	obj := query.FindOnce()
	if obj == nil || !obj.IsValid() || !obj.SetSelection(0, 4) {
		panic("editable selection or validity failed")
	}
	if obj.SetSelection(4, 2) {
		panic("invalid selection accepted")
	}
	query.Release()
	if obj.IsValid() || obj.Copy() || obj.Cut() || obj.Paste() || obj.Show() || obj.Select() || obj.ClearSelect() || obj.SetVisibleToUser(true) || query.Exists() {
		panic("released selector still active")
	}
	fmt.Println("PASS live node, text selection, released selector and invalidated actions")
	list := vdisplay.GetList()
	found := false
	for _, item := range list {
		if item.DisplayId == id && item.TopPackage == "com.android.settings" {
			found = true
		}
	}
	if !found {
		panic(fmt.Sprintf("active display missing: %v", list))
	}
	fmt.Println("PASS display list", list)
	// Sample the stable centre of the text field to avoid the blinking cursor and status clock.
	b := obj.GetBounds()
	left, top := b.Left, b.Top
	sample := frame.SubImage(image.Rect(left, top, left+32, top+24)).(*image.NRGBA)
	for _, format := range []string{"png", "jpeg", "bmp"} {
		data := images.EncodeToBytes(sample, format, 90)
		decoded := images.ReadFromBytes(data)
		if decoded == nil || decoded.Bounds().Size() != sample.Bounds().Size() || images.ReadFromBase64(base64.StdEncoding.EncodeToString(data)) == nil {
			panic("codec " + format)
		}
	}
	if images.EncodeToBytes(sample, "invalid", 80) != nil {
		panic("invalid codec")
	}
	tpl := images.EncodeToBytes(sample, "png", 90)
	f, e := os.CreateTemp("/data/local/tmp", "agov-template-*.png")
	if e != nil {
		panic(e)
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(tpl); e != nil {
		panic(e)
	}
	f.Close()
	if images.ReadFromPath(f.Name()) == nil || images.ToNrgba(sample) != sample {
		panic("image input")
	}
	var arc bytes.Buffer
	wr := zip.NewWriter(&arc)
	entry, e := wr.Create("images/fixture.png")
	if e != nil {
		panic(e)
	}
	entry.Write(tpl)
	wr.Close()
	if !resource.UseArchive(arc.Bytes()) {
		panic("archive")
	}
	pts := images.FindImageAll(left, top, left+32, top+24, &tpl, false, false, 0.95, id)
	x, y := images.FindImageFromResource(left, top, left+32, top+24, "fixture", true, false, 0.95, id)
	if len(pts) != 1 || pts[0].X != left || pts[0].Y != top || x != left || y != top {
		panic(fmt.Sprintf("template match: %v (%d,%d), expected (%d,%d)", pts, x, y, left, top))
	}
	fmt.Println("PASS PNG/JPEG/BMP codecs and screen/resource matching", pts)
	fmt.Println("PASS launch, node click, edit, text readback, and secondary capture", frame.Bounds())
}
