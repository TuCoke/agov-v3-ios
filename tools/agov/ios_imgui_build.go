package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Build our own renderer and vendored Dear ImGui sources; no external archive
// or scripting-language runtime is used. Publish only after the whole build succeeds.
func buildIOSImGui(root, chain string) error {
	t, err := resolveIOSToolchain(chain)
	if err != nil {
		return err
	}
	native := filepath.Join(root, "ios", "imgui")
	core := filepath.Join(native, "dearimgui")
	out := filepath.Join(root, "out", "ios", "imgui")
	if err = os.MkdirAll(out, 0755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(out, "build-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	flags := []string{"-target", t.triple, "-isysroot", t.sdk, "-I" + filepath.Join(t.sdk, "usr/include/c++/v1"), "-F" + filepath.Join(t.sdk, "System/Library/SubFrameworks"), "-std=c++17", "-O2", "-DIMGUI_USE_WCHAR32", "-I" + core, "-I" + filepath.Join(root, "ios/sdk/imgui/includes")}
	var sources []string
	for _, name := range []string{"imgui.cpp", "imgui_draw.cpp", "imgui_tables.cpp", "imgui_widgets.cpp", "imgui_demo.cpp", "imgui_impl_metal.mm"} {
		sources = append(sources, filepath.Join(core, name))
	}
	for _, name := range []string{"cimgui.cpp", "renderer.mm", "bindings/wrapper.cpp", "bindings/util.cpp", "bindings/structs_accessor.cpp"} {
		sources = append(sources, filepath.Join(native, filepath.FromSlash(name)))
	}
	var objects []string
	for _, source := range sources {
		object := filepath.Join(stage, filepath.Base(source)+".o")
		args := append([]string{}, flags...)
		if strings.HasSuffix(source, ".mm") {
			args = append(args, "-fobjc-arc", "-fblocks")
		}
		if strings.HasPrefix(source, filepath.Join(native, "bindings")+string(os.PathSeparator)) {
			args = append(args, "-DCIMGUI_DEFINE_ENUMS_AND_STRUCTS")
		}
		args = append(args, "-c", source, "-o", object)
		if _, err = buildOutput(root, nil, t.clangxx, args...); err != nil {
			return fmt.Errorf("compile %s: %w", filepath.Base(source), err)
		}
		objects = append(objects, object)
	}
	archive := filepath.Join(stage, "libagov_imgui.a")
	if _, err = buildOutput(root, nil, t.ar, append([]string{"rcs", archive}, objects...)...); err != nil {
		return err
	}
	return copyBuildFile(archive, filepath.Join(out, "libagov_imgui.a"))
}
