package main

import (
	"archive/zip"
	"os"
)

func openSourceZip(zipPath string) (*zip.ReadCloser, error) {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return nil, err
	}
	// 安卓和 iOS 删除路径后，已打开的句柄仍可读取；删除失败不影响运行。
	_ = os.Remove(zipPath)
	return r, nil
}
