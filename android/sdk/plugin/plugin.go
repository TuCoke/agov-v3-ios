package plugin

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"gomaton.dev/sdk/internal/bridge"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
)

var ErrUnavailable = errors.New("plugin: local Android runtime unavailable")

type Context struct{}
type AssetManager struct{}

func NewContext() Context           { return Context{} }
func NewAssetManager() AssetManager { return AssetManager{} }

type bundle struct {
	mu   sync.Mutex
	refs int
	dir  string
}

func (b *bundle) retain() { b.mu.Lock(); b.refs++; b.mu.Unlock() }
func (b *bundle) drop() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refs--
	if b.refs == 0 {
		os.RemoveAll(b.dir)
	}
}

type handle struct {
	mu    sync.Mutex
	id    int64
	files *bundle
}
type ClassLoader struct{ h handle }
type Instance struct{ h handle }

func request(q map[string]any) (string, error) {
	data, err := json.Marshal(q)
	if err != nil {
		return "", err
	}
	reply, ok := bridge.Exec("plugin " + string(data))
	if !ok {
		return "", fmt.Errorf("plugin: %s", reply)
	}
	return strings.TrimSpace(strings.TrimPrefix(reply, "ok")), nil
}
func copyFile(path string, src io.Reader) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0400)
	if err != nil {
		return err
	}
	_, err = io.Copy(f, src)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}
func LoadAPK(path string) (*ClassLoader, error) {
	source, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer source.Close()
	dir, err := os.MkdirTemp(filepath.Dir(os.Args[0]), ".agov-plugin-")
	if err != nil {
		return nil, err
	}
	files := &bundle{refs: 1, dir: dir}
	ok := false
	defer func() {
		if !ok {
			files.drop()
		}
	}()
	apk := filepath.Join(dir, "plugin.apk")
	if err = copyFile(apk, source); err != nil {
		return nil, err
	}
	zipFile, err := zip.OpenReader(apk)
	if err != nil {
		return nil, err
	}
	defer zipFile.Close()
	abi := map[string]string{"arm64": "arm64-v8a", "arm": "armeabi-v7a", "amd64": "x86_64", "386": "x86"}[runtime.GOARCH]
	prefix := "lib/" + abi + "/"
	dex := false
	for _, entry := range zipFile.File {
		if entry.Name == "classes.dex" {
			dex = true
		}
		name, found := strings.CutPrefix(entry.Name, prefix)
		if !found || filepath.Base(name) != name || !strings.HasSuffix(name, ".so") {
			continue
		}
		reader, err := entry.Open()
		if err != nil {
			return nil, err
		}
		err = copyFile(filepath.Join(dir, name), reader)
		reader.Close()
		if err != nil {
			return nil, err
		}
	}
	if !dex {
		return nil, errors.New("plugin: APK contains no classes.dex")
	}
	reply, err := request(map[string]any{"op": "load", "apk": apk, "dir": dir})
	if err != nil {
		return nil, err
	}
	id, err := strconv.ParseInt(reply, 10, 64)
	if err != nil {
		return nil, err
	}
	ok = true
	return &ClassLoader{h: handle{id: id, files: files}}, nil
}
func LoadApk(path string) *ClassLoader { cl, _ := LoadAPK(path); return cl }

type arg struct {
	T string `json:"t"`
	V any    `json:"v"`
}

func encode(values []any) ([]arg, error) {
	out := make([]arg, len(values))
	for i, x := range values {
		var k string
		switch v := x.(type) {
		case nil:
			k = "null"
		case int:
			k = "int"
			if int(int32(v)) != v {
				return nil, errors.New("plugin: int exceeds Java int")
			}
		case int32:
			k = "int"
		case int64:
			k = "long"
			x = strconv.FormatInt(v, 10)
		case float32:
			k = "float"
		case float64:
			k = "double"
		case bool:
			k = "boolean"
		case string:
			k = "string"
		case []byte:
			k = "bytes"
			if v == nil {
				x = []byte{}
			}
		case Context:
			k = "context"
		case AssetManager:
			k = "assets"
		case *image.NRGBA:
			if v == nil {
				k = "null"
				break
			}
			var b bytes.Buffer
			if err := png.Encode(&b, v); err != nil {
				return nil, err
			}
			k = "bitmap"
			x = b.Bytes()
		default:
			return nil, fmt.Errorf("plugin: unsupported argument %T", x)
		}
		out[i] = arg{k, x}
	}
	return out, nil
}
func (h *handle) invoke(op, name string, values []any) (string, error) {
	if h.id == 0 {
		return "", errors.New("plugin: released handle")
	}
	args, err := encode(values)
	if err != nil {
		return "", err
	}
	return request(map[string]any{"op": op, "name": name, "args": args, "id": h.id})
}
func (cl *ClassLoader) NewInstance(name string, args ...interface{}) *Instance {
	if cl == nil {
		return nil
	}
	h := &cl.h
	h.mu.Lock()
	defer h.mu.Unlock()
	reply, err := h.invoke("new", name, args)
	if err != nil {
		return nil
	}
	id, err := strconv.ParseInt(reply, 10, 64)
	if err != nil {
		return nil
	}
	h.files.retain()
	return &Instance{h: handle{id: id, files: h.files}}
}
func (inst *Instance) Call(name string, args ...interface{}) (interface{}, error) {
	if inst == nil {
		return nil, errors.New("plugin: nil instance")
	}
	h := &inst.h
	h.mu.Lock()
	defer h.mu.Unlock()
	reply, err := h.invoke("call", name, args)
	if err != nil {
		return nil, err
	}
	var result struct {
		T string
		V *string
	}
	if err = json.Unmarshal([]byte(reply), &result); err != nil {
		return nil, err
	}
	if result.V == nil {
		return nil, nil
	}
	v := *result.V
	switch result.T {
	case "int":
		return strconv.Atoi(v)
	case "long":
		return strconv.ParseInt(v, 10, 64)
	case "boolean":
		return strconv.ParseBool(v)
	case "float":
		n, e := strconv.ParseFloat(v, 32)
		return float32(n), e
	case "double":
		return strconv.ParseFloat(v, 64)
	case "java.lang.String":
		return v, nil
	}
	return nil, fmt.Errorf("plugin: unsupported result %s", result.T)
}
func (h *handle) release() {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.id == 0 {
		return
	}
	request(map[string]any{"op": "release", "id": h.id})
	h.id = 0
	h.files.drop()
}
func (cl *ClassLoader) Release() {
	if cl != nil {
		cl.h.release()
	}
}
func (inst *Instance) Release() {
	if inst != nil {
		inst.h.release()
	}
}

func (inst *Instance) CallInt(methodName string, args ...interface{}) (int, error) {
	result, err := inst.Call(methodName, args...)
	if err != nil {
		return 0, err
	}
	if v, ok := result.(int); ok {
		return v, nil
	}
	return 0, fmt.Errorf("result is not int, got %T", result)
}

// CallLong 调用返回long的方法
func (inst *Instance) CallLong(methodName string, args ...interface{}) (int64, error) {
	result, err := inst.Call(methodName, args...)
	if err != nil {
		return 0, err
	}
	if v, ok := result.(int64); ok {
		return v, nil
	}
	return 0, fmt.Errorf("result is not long, got %T", result)
}

// CallFloat 调用返回float的方法
func (inst *Instance) CallFloat(methodName string, args ...interface{}) (float32, error) {
	result, err := inst.Call(methodName, args...)
	if err != nil {
		return 0, err
	}
	if v, ok := result.(float32); ok {
		return v, nil
	}
	return 0, fmt.Errorf("result is not float, got %T", result)
}

// CallDouble 调用返回double的方法
func (inst *Instance) CallDouble(methodName string, args ...interface{}) (float64, error) {
	result, err := inst.Call(methodName, args...)
	if err != nil {
		return 0, err
	}
	if v, ok := result.(float64); ok {
		return v, nil
	}
	return 0, fmt.Errorf("result is not double, got %T", result)
}

// CallBool 调用返回boolean的方法
func (inst *Instance) CallBool(methodName string, args ...interface{}) (bool, error) {
	result, err := inst.Call(methodName, args...)
	if err != nil {
		return false, err
	}
	if v, ok := result.(bool); ok {
		return v, nil
	}
	return false, fmt.Errorf("result is not bool, got %T", result)
}

// CallString 调用返回String的方法
func (inst *Instance) CallString(methodName string, args ...interface{}) (string, error) {
	result, err := inst.Call(methodName, args...)
	if err != nil {
		return "", err
	}
	if result == nil {
		return "", nil
	}
	if v, ok := result.(string); ok {
		return v, nil
	}
	return "", fmt.Errorf("result is not string, got %T", result)
}

// CallVoid 调用无返回值的方法
func (inst *Instance) CallVoid(methodName string, args ...interface{}) error {
	_, err := inst.Call(methodName, args...)
	return err
}
