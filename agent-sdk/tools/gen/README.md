# gen —— 单一签名表 → 全链产物(整套一致性的中枢)

输入:能力 API 的签名+注释(来源 = 迁入的 agent 能力包 / 一份 API 定义)
输出(四份,永远同签名,CI 比对):
1. sdk/<pkg>/<pkg>.go            富 API 类型/签名/文档(两端共用)
2. sdk/<pkg>/<pkg>_android.go    cgo 绑定(编组→调 .so 导出)
3. sdk/<pkg>/<pkg>_stub.go       桌面零值空壳
4. sokernel/export/export.go     .so 侧 //export 扁包装(解回富类型→调 agent)
   + sdk/docs/API/*.md 文档
