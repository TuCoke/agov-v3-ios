// Package teststorages 测试 storages 包(本地 KV 存储)。
package teststorages

import (
	"gomaton.dev/sdk/storages"
	"testdemoSDK/demo/tk"
)

func Run() {
	tk.Sec("storages —— 本地 KV 存储")

	const table = "agov-kvtest"
	tk.A("Put(k1,v1)", storages.PutWithError(table, "k1", "v1") == nil)
	tk.A("Put(k2,v2)", storages.PutWithError(table, "k2", "v2") == nil)
	tk.V("Get(k1)", storages.Get(table, "k1"))
	tk.V("Contains(k2)", storages.Contains(table, "k2"))
	tk.V("Contains(nope)", storages.Contains(table, "nope"))
	tk.V("GetAll count", len(storages.GetAll(table)))
	tk.A("Remove(k1)", storages.RemoveWithError(table, "k1") == nil)
	tk.V("Contains(k1) after remove", storages.Contains(table, "k1"))
	tk.A("Clear(table)", storages.ClearWithError(table) == nil)
	tk.V("GetAll after clear", len(storages.GetAll(table)))
}
