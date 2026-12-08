package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"fmt"
	"howett.net/plist"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Rootful Debian application package. No installation or system restart is
// performed by the Windows builder; rootless layouts require another target.
func packageIOSDeb(bundle, target string, options iosBuildOptions) error {
	var info map[string]any
	raw, err := os.ReadFile(filepath.Join(bundle, "Info.plist"))
	if err != nil {
		return err
	}
	if _, err = plist.Unmarshal(raw, &info); err != nil {
		return err
	}
	version, _ := info["CFBundleShortVersionString"].(string)
	if version == "" {
		version = "1.0"
	}
	if strings.ContainsAny(version, "\r\n") || strings.ContainsAny(options.AppName, "\r\n") {
		return fmt.Errorf("invalid Debian metadata")
	}
	location := "Applications/" + options.AppPackage + ".app"
	archive := func(fill func(*tar.Writer) error) ([]byte, error) {
		var b bytes.Buffer
		gzipper := gzip.NewWriter(&b)
		writer := tar.NewWriter(gzipper)
		if e := fill(writer); e != nil {
			writer.Close()
			gzipper.Close()
			return nil, e
		}
		if e := writer.Close(); e != nil {
			return nil, e
		}
		if e := gzipper.Close(); e != nil {
			return nil, e
		}
		return b.Bytes(), nil
	}
	control, err := archive(func(w *tar.Writer) error {
		data := []byte(fmt.Sprintf("Package: %s\nName: %s\nVersion: %s\nArchitecture: iphoneos-arm\nMaintainer: AutoAgent\nSection: Utilities\nDescription: AutoAgent iOS application\n", strings.ToLower(options.AppPackage), options.AppName, version))
		if e := w.WriteHeader(&tar.Header{Name: "control", Mode: 0644, Size: int64(len(data))}); e != nil {
			return e
		}
		if _, e := w.Write(data); e != nil {
			return e
		}
		script := []byte("#!/bin/sh\nset -e\nif command -v uicache >/dev/null 2>&1; then uicache -p /" + location + "; fi\nexit 0\n")
		if e := w.WriteHeader(&tar.Header{Name: "postinst", Mode: 0755, Size: int64(len(script))}); e != nil {
			return e
		}
		_, e := w.Write(script)
		return e
	})
	if err != nil {
		return err
	}
	data, err := archive(func(w *tar.Writer) error {
		return filepath.WalkDir(bundle, func(path string, d fs.DirEntry, e error) error {
			if e != nil {
				return e
			}
			if d.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("bundle symlink is not supported")
			}
			relative, e := filepath.Rel(bundle, path)
			if e != nil {
				return e
			}
			name := location
			if relative != "." {
				name += "/" + filepath.ToSlash(relative)
			}
			stat, e := d.Info()
			if e != nil {
				return e
			}
			header, e := tar.FileInfoHeader(stat, "")
			if e != nil {
				return e
			}
			header.Name = name
			header.Uid, header.Gid = 0, 0
			if d.IsDir() {
				header.Mode = 0755
			} else if relative == "AGScript" {
				header.Mode = 0755
			} else {
				header.Mode = 0644
			}
			if e = w.WriteHeader(header); e != nil {
				return e
			}
			if !d.IsDir() {
				f, e := os.Open(path)
				if e != nil {
					return e
				}
				_, e = io.Copy(w, f)
				f.Close()
				return e
			}
			return nil
		})
	})
	if err != nil {
		return err
	}
	file, err := os.Create(target + ".tmp")
	if err != nil {
		return err
	}
	ok := false
	defer func() {
		file.Close()
		if !ok {
			os.Remove(target + ".tmp")
		}
	}()
	if _, err = io.WriteString(file, "!<arch>\n"); err != nil {
		return err
	}
	for _, entry := range []struct {
		name string
		data []byte
	}{{"debian-binary", []byte("2.0\n")}, {"control.tar.gz", control}, {"data.tar.gz", data}} {
		if _, err = fmt.Fprintf(file, "%-16s%-12d%-6d%-6d%-8s%-10d`\n", entry.name+"/", 0, 0, 0, "100644", len(entry.data)); err != nil {
			return err
		}
		if _, err = file.Write(entry.data); err != nil {
			return err
		}
		if len(entry.data)%2 != 0 {
			if _, err = file.Write([]byte{'\n'}); err != nil {
				return err
			}
		}
	}
	if err = file.Close(); err != nil {
		return err
	}
	if err = os.Rename(target+".tmp", target); err != nil {
		return err
	}
	ok = true
	return nil
}
