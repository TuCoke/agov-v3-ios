// Package testfiles 测试 files 包(设备侧文件系统)。
package testfiles

import (
	"gomaton.dev/sdk/files"
	"testdemoSDK/demo/tk"
)

func Run() {
	tk.Sec("files —— 设备侧文件系统")

	base := "/data/local/tmp/agov-filetest"
	tk.A("EnsureDir", files.EnsureDirWithError(base) == nil)

	a := base + "/a.txt"
	tk.A("Write(a.txt,\"hello\")", files.WriteWithError(a, "hello") == nil)
	s, _ := files.ReadWithError(a)
	tk.V("Read(a.txt)", s)
	tk.A("Append(a.txt,\" world\")", files.AppendWithError(a, " world") == nil)
	s2, _ := files.ReadWithError(a)
	tk.V("Read after Append", s2)
	b, _ := files.ReadBytesWithError(a)
	tk.V("ReadBytes len", len(b))

	tk.V("Exists(a.txt)", files.Exists(a))
	tk.V("IsFile(a.txt)", files.IsFile(a))
	tk.V("IsDir(base)", files.IsDir(base))

	c := base + "/b.txt"
	tk.A("Copy(a->b)", files.CopyWithError(a, c) == nil)
	d := base + "/c.txt"
	tk.A("Move(b->c)", files.MoveWithError(c, d) == nil)
	tk.A("Rename(c->d.txt)", files.RenameWithError(d, "d.txt") == nil)

	tk.V("GetName(a.txt)", files.GetName(a))
	tk.V("GetNameWithoutExtension", files.GetNameWithoutExtension(a))
	tk.V("GetExtension(a.txt)", files.GetExtension(a))
	md5, _ := files.GetMd5WithError(a)
	tk.V("GetMd5(a.txt)", md5)

	entries, _ := files.ListDirEntries(base)
	tk.V("ListDir count", len(entries))
	for _, e := range entries {
		tk.N("  entry: %s dir=%v size=%d", e.Name, e.IsDir, e.Size)
	}

	tk.V("Path(\"x\")", files.Path("x"))
	tk.V("ResDir()", files.ResDir())

	n, _ := files.ClearDir(base)
	tk.V("ClearDir removed", n)
	tk.A("Remove(base)", files.RemoveWithError(base) == nil)
}
