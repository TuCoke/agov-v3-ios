package main

import (
	"bytes"
	"io"
	"io/fs"
	"path"
	"reflect"
	"sort"
	"strings"
	"time"
)

type embedCompatFS struct {
	files map[string][]byte
	dirs  map[string][]embedCompatEntry
}

type embedCompatEntry struct {
	name  string
	path  string
	isDir bool
	size  int64
}

type embedCompatFile struct {
	entry  embedCompatEntry
	reader *bytes.Reader
}

type embedCompatDir struct {
	entry   embedCompatEntry
	entries []embedCompatEntry
	offset  int
}

func getEmbedCompatSymbols() map[string]map[string]reflect.Value {
	return map[string]map[string]reflect.Value{
		"embed/embed": {
			"FS":    reflect.ValueOf((*embedCompatFS)(nil)),
			"NewFS": reflect.ValueOf(newEmbedCompatFS),
		},
	}
}

func newEmbedCompatFS(files map[string][]byte) embedCompatFS {
	embedded := embedCompatFS{
		files: map[string][]byte{},
		dirs:  map[string][]embedCompatEntry{".": {}},
	}

	children := map[string]map[string]embedCompatEntry{
		".": {},
	}

	ensureDir := func(dir string) {
		if _, ok := children[dir]; !ok {
			children[dir] = map[string]embedCompatEntry{}
		}
		if _, ok := embedded.dirs[dir]; !ok {
			embedded.dirs[dir] = nil
		}
	}

	for name, data := range files {
		filePath, err := normalizeEmbedCompatPath(name)
		if err != nil || filePath == "." {
			continue
		}

		buf := append([]byte(nil), data...)
		embedded.files[filePath] = buf

		dir := "."
		parts := strings.Split(filePath, "/")
		for i, part := range parts[:len(parts)-1] {
			ensureDir(dir)
			children[dir][part] = embedCompatEntry{
				name:  part,
				path:  joinEmbedCompatPath(dir, part),
				isDir: true,
			}
			dir = joinEmbedCompatPath(dir, part)
			ensureDir(dir)
			if i == len(parts)-2 {
				break
			}
		}

		base := parts[len(parts)-1]
		ensureDir(dir)
		children[dir][base] = embedCompatEntry{
			name:  base,
			path:  filePath,
			size:  int64(len(buf)),
			isDir: false,
		}
	}

	for dir, entryMap := range children {
		names := make([]string, 0, len(entryMap))
		for name := range entryMap {
			names = append(names, name)
		}
		sort.Strings(names)

		entries := make([]embedCompatEntry, 0, len(names))
		for _, name := range names {
			entries = append(entries, entryMap[name])
		}
		embedded.dirs[dir] = entries
	}

	return embedded
}

func (e embedCompatFS) Open(name string) (fs.File, error) {
	p, err := normalizeEmbedCompatPath(name)
	if err != nil {
		return nil, &fs.PathError{Op: "open", Path: name, Err: err}
	}

	if data, ok := e.files[p]; ok {
		entry := embedCompatEntry{
			name: path.Base(p),
			path: p,
			size: int64(len(data)),
		}
		return &embedCompatFile{
			entry:  entry,
			reader: bytes.NewReader(data),
		}, nil
	}

	if _, ok := e.dirs[p]; ok {
		entry := embedCompatEntry{
			name:  dirName(p),
			path:  p,
			isDir: true,
		}
		return &embedCompatDir{
			entry:   entry,
			entries: append([]embedCompatEntry(nil), e.dirs[p]...),
		}, nil
	}

	return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
}

func (e embedCompatFS) ReadFile(name string) ([]byte, error) {
	p, err := normalizeEmbedCompatPath(name)
	if err != nil {
		return nil, &fs.PathError{Op: "readfile", Path: name, Err: err}
	}

	data, ok := e.files[p]
	if !ok {
		return nil, &fs.PathError{Op: "readfile", Path: name, Err: fs.ErrNotExist}
	}
	return append([]byte(nil), data...), nil
}

func (e embedCompatFS) ReadDir(name string) ([]fs.DirEntry, error) {
	p, err := normalizeEmbedCompatPath(name)
	if err != nil {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: err}
	}

	entries, ok := e.dirs[p]
	if !ok {
		return nil, &fs.PathError{Op: "readdir", Path: name, Err: fs.ErrNotExist}
	}

	result := make([]fs.DirEntry, 0, len(entries))
	for _, entry := range entries {
		result = append(result, embedCompatDirEntry{entry: entry})
	}
	return result, nil
}

func (f *embedCompatFile) Stat() (fs.FileInfo, error) {
	return embedCompatFileInfo{entry: f.entry}, nil
}

func (f *embedCompatFile) Read(p []byte) (int, error) {
	return f.reader.Read(p)
}

func (f *embedCompatFile) Close() error {
	return nil
}

func (d *embedCompatDir) Stat() (fs.FileInfo, error) {
	return embedCompatFileInfo{entry: d.entry}, nil
}

func (d *embedCompatDir) Read([]byte) (int, error) {
	return 0, &fs.PathError{Op: "read", Path: d.entry.path, Err: fs.ErrInvalid}
}

func (d *embedCompatDir) Close() error {
	return nil
}

func (d *embedCompatDir) ReadDir(n int) ([]fs.DirEntry, error) {
	if d.offset >= len(d.entries) && n > 0 {
		return nil, io.EOF
	}

	if n <= 0 || d.offset+n > len(d.entries) {
		n = len(d.entries) - d.offset
	}

	result := make([]fs.DirEntry, 0, n)
	for _, entry := range d.entries[d.offset : d.offset+n] {
		result = append(result, embedCompatDirEntry{entry: entry})
	}
	d.offset += n

	if n == 0 {
		return nil, io.EOF
	}
	return result, nil
}

type embedCompatDirEntry struct {
	entry embedCompatEntry
}

func (d embedCompatDirEntry) Name() string {
	return d.entry.name
}

func (d embedCompatDirEntry) IsDir() bool {
	return d.entry.isDir
}

func (d embedCompatDirEntry) Type() fs.FileMode {
	if d.entry.isDir {
		return fs.ModeDir
	}
	return 0
}

func (d embedCompatDirEntry) Info() (fs.FileInfo, error) {
	return embedCompatFileInfo{entry: d.entry}, nil
}

type embedCompatFileInfo struct {
	entry embedCompatEntry
}

func (i embedCompatFileInfo) Name() string {
	return i.entry.name
}

func (i embedCompatFileInfo) Size() int64 {
	return i.entry.size
}

func (i embedCompatFileInfo) Mode() fs.FileMode {
	if i.entry.isDir {
		return fs.ModeDir | 0555
	}
	return 0444
}

func (i embedCompatFileInfo) ModTime() time.Time {
	return time.Time{}
}

func (i embedCompatFileInfo) IsDir() bool {
	return i.entry.isDir
}

func (i embedCompatFileInfo) Sys() interface{} {
	return nil
}

func normalizeEmbedCompatPath(name string) (string, error) {
	if name == "" || name == "." {
		return ".", nil
	}

	name = strings.TrimPrefix(name, "./")
	name = strings.TrimPrefix(name, "/")
	name = path.Clean(name)

	if name == "." {
		return ".", nil
	}
	if !fs.ValidPath(name) {
		return "", fs.ErrInvalid
	}
	return name, nil
}

func joinEmbedCompatPath(dir, elem string) string {
	if dir == "." || dir == "" {
		return elem
	}
	return dir + "/" + elem
}

func dirName(p string) string {
	if p == "." {
		return "."
	}
	return path.Base(p)
}
