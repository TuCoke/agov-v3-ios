//go:build ios

// Package plugin 仅支持 Android；iOS 保留类型与方法，不加载 APK 或调用 JNI。
package plugin

import "errors"

var errAndroidOnly = errors.New("plugin 仅支持 Android")

type ClassLoader struct{}
type Instance struct{}
type Context struct{}
type AssetManager struct{}

func NewContext() Context                                                           { return Context{} }
func NewAssetManager() AssetManager                                                 { return AssetManager{} }
func LoadApk(apkPath string) *ClassLoader                                           { return nil }
func (cl *ClassLoader) NewInstance(className string, args ...interface{}) *Instance { return nil }
func (inst *Instance) Call(methodName string, args ...interface{}) (interface{}, error) {
	return nil, errAndroidOnly
}
func (inst *Instance) CallInt(methodName string, args ...interface{}) (int, error) {
	return 0, errAndroidOnly
}
func (inst *Instance) CallLong(methodName string, args ...interface{}) (int64, error) {
	return 0, errAndroidOnly
}
func (inst *Instance) CallFloat(methodName string, args ...interface{}) (float32, error) {
	return 0, errAndroidOnly
}
func (inst *Instance) CallDouble(methodName string, args ...interface{}) (float64, error) {
	return 0, errAndroidOnly
}
func (inst *Instance) CallBool(methodName string, args ...interface{}) (bool, error) {
	return false, errAndroidOnly
}
func (inst *Instance) CallString(methodName string, args ...interface{}) (string, error) {
	return "", errAndroidOnly
}
func (inst *Instance) CallVoid(methodName string, args ...interface{}) error { return errAndroidOnly }
func (inst *Instance) Release()                                              {}
func (cl *ClassLoader) Release()                                             {}
