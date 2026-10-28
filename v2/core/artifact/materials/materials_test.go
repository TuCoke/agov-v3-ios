package materials

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// 死锁回归测试。
//
// 早先 dirs() 和写操作共用一把 RWMutex,Save 里 mu.Lock() 之后又经 itemPath 调 dirs() → mu.RLock(),
// Go 的 RWMutex 不可重入,请求就永久卡住了。要命的是它【不报错也不崩】:
// 服务端进程活着、日志一切正常,只有那个 HTTP 请求再也不返回(curl 显示 HTTP 000)。
// 所以这里给每个写操作都加超时兜底 —— 卡住就是失败,而不是让测试也一起挂住。
func withTimeout(t *testing.T, name string, fn func() error) {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- fn() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("%s 返回错误: %v", name, err)
		}
	case <-time.After(3 * time.Second):
		t.Fatalf("%s 超过 3 秒没返回 —— 极可能是重入死锁(持有 mu 时又去取锁)", name)
	}
}

func TestWriteOpsDoNotDeadlock(t *testing.T) {
	SetDir(t.TempDir())

	var saved *Material
	withTimeout(t, "Save", func() error {
		m, err := Save(&Material{Title: "红烧肉的家常做法", Platforms: []string{"xhs", "douyin"}})
		saved = m
		return err
	})
	if saved == nil || saved.ID == "" {
		t.Fatal("Save 没有回填 ID")
	}

	withTimeout(t, "AddPublication", func() error {
		return AddPublication(Publication{MaterialID: saved.ID, DeviceID: "emu1", Platform: "xhs", Status: "done"})
	})
	withTimeout(t, "SaveImage", func() error {
		_, err := SaveImage("a.png", []byte{1, 2, 3})
		return err
	})
	withTimeout(t, "Delete", func() error { return Delete(saved.ID) })
}

// 同一批次连续保存不能撞名。
//
// Windows 时钟精度只有约 0.5~1ms,纯时间戳做文件名会重复 —— 实测一次上传三张图
// 只落地两张,而且【没有任何报错】,前端拿到的 URL 里有两个是一样的。
func TestNoNameCollisionInBatch(t *testing.T) {
	SetDir(t.TempDir())

	seen := map[string]bool{}
	for i := 0; i < 20; i++ {
		url, err := SaveImage("x.jpg", []byte{byte(i)})
		if err != nil {
			t.Fatal(err)
		}
		if seen[url] {
			t.Fatalf("第 %d 张图撞名: %s —— 前一张已被覆盖", i, url)
		}
		seen[url] = true
	}

	ids := map[string]bool{}
	for i := 0; i < 20; i++ {
		m, err := Save(&Material{Title: "t", Platforms: []string{"xhs"}})
		if err != nil {
			t.Fatal(err)
		}
		if ids[m.ID] {
			t.Fatalf("第 %d 条素材撞 ID: %s —— 前一条已被覆盖", i, m.ID)
		}
		ids[m.ID] = true
	}
	if got, _ := List(""); len(got) != 20 {
		t.Errorf("应有 20 条素材,实际 %d 条(差额=被覆盖掉的)", len(got))
	}
}

// 标题为空 / 没选平台必须被挡在存储层,而不是只靠前端禁用按钮 ——
// API 是公开的,前端校验挡不住直接调接口。
func TestSaveValidation(t *testing.T) {
	SetDir(t.TempDir())
	if _, err := Save(&Material{Title: "  ", Platforms: []string{"xhs"}}); err == nil {
		t.Error("标题为空应当报错")
	}
	if _, err := Save(&Material{Title: "x", Platforms: nil}); err == nil {
		t.Error("没有适用平台应当报错")
	}
}

// 平台是【筛选维度】不是归属:一条素材可同时适用多个平台,按任一平台查都应命中。
func TestListFilterByPlatform(t *testing.T) {
	SetDir(t.TempDir())
	if _, err := Save(&Material{Title: "多平台", Platforms: []string{"xhs", "douyin"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := Save(&Material{Title: "只闲鱼", Platforms: []string{"xianyu"}}); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		platform string
		want     int
	}{{"", 2}, {"xhs", 1}, {"douyin", 1}, {"xianyu", 1}, {"kuaishou", 0}} {
		got, err := List(c.platform)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != c.want {
			t.Errorf("List(%q) = %d 条,期望 %d", c.platform, len(got), c.want)
		}
	}
}

// 发布记录:同 素材×设备 只留一条(覆盖更新),失败的不计入已发 —— 允许重投。
func TestPublicationDedupAndCount(t *testing.T) {
	SetDir(t.TempDir())
	m, _ := Save(&Material{Title: "t", Platforms: []string{"xhs"}})

	_ = AddPublication(Publication{MaterialID: m.ID, DeviceID: "emu1", Status: "pending"})
	_ = AddPublication(Publication{MaterialID: m.ID, DeviceID: "emu1", Status: "done"}) // 同组合 → 覆盖
	_ = AddPublication(Publication{MaterialID: m.ID, DeviceID: "emu2", Status: "failed"})

	all, _ := Publications()
	if len(all) != 2 {
		t.Errorf("同一 素材×设备 应只留一条,现有 %d 条", len(all))
	}
	cnt, byMat, _ := SentCount()
	if cnt[m.ID] != 1 {
		t.Errorf("已发数 = %d,期望 1(failed 不计,允许重投)", cnt[m.ID])
	}
	if len(byMat[m.ID]) != 1 || byMat[m.ID][0] != "emu1" {
		t.Errorf("已发设备集合 = %v,期望 [emu1]", byMat[m.ID])
	}
}

// 删素材必须把它独占的图一并删掉:不删的话每删一条就留几个孤儿文件,
// 而图是原图、一张好几 MB。实测清 4 条测试素材后,21 个文件里 18 个是废的。
func TestDeleteRemovesOwnedImages(t *testing.T) {
	d := t.TempDir()
	SetDir(d)
	_, imgDir, _ := dirs()
	if err := os.MkdirAll(imgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	mk := func(name string) string {
		if err := os.WriteFile(filepath.Join(imgDir, name), []byte("IMG"), 0o644); err != nil {
			t.Fatal(err)
		}
		return "/materials/img/" + name
	}
	solo := mk("solo.jpg")     // 只被将被删的素材引用
	shared := mk("shared.jpg") // 两条素材都在用

	a, err := Save(&Material{Title: "要删的", Platforms: []string{"xhs"}, Images: []string{solo, shared}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Save(&Material{Title: "留着的", Platforms: []string{"xhs"}, Images: []string{shared}}); err != nil {
		t.Fatal(err)
	}

	if err := Delete(a.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(imgDir, "solo.jpg")); !os.IsNotExist(err) {
		t.Error("独占的图没被删掉,会留成孤儿文件")
	}
	// 共用的图绝不能删 —— 少删一张只是占空间,多删一张是把别人的素材弄坏
	if _, err := os.Stat(filepath.Join(imgDir, "shared.jpg")); err != nil {
		t.Error("还有别的素材在用这张图,不该删")
	}
}

// 删不存在的素材不该报错(重复点删除、并发删同一条都会走到这)。
func TestDeleteMissingIsNoError(t *testing.T) {
	SetDir(t.TempDir())
	if err := Delete("m-not-exist"); err != nil {
		t.Errorf("删不存在的素材不该报错: %v", err)
	}
}
