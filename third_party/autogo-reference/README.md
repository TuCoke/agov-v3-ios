# AutoGo 源码参考归档

此目录统一保存已提取的 AutoGo 参考源码，后续版本继续放这里。正式维护源码仍在仓库的 `android/sdk`、`android/java`、`ios/sdk` 和相关运行层中；此处不会自动参与 SDK 构建。

新快照按 `releases/<AutoGo版本>/<提取快照>/` 保存，禁止覆盖旧快照。已有 `android`、`ios`、`ios-2.0.4`、`ios-2.0.5` 等历史目录保留。

## 2.0.9 本次快照

`releases/2.0.9/20261209-readable/` 保存 2,025 个可读源码和文本资源文件，约 42 MB：

- `embedded/`：发布 EXE 内嵌归档中的可读文件，保留原始相对目录。
- `java-runtime/`：反编译得到的 Java，保留包目录。反编译文本并不等于原始作者源码。
- `extractor-native/`、`extractor-audit/`：此次提取工具的 Go 源码。
- `inventory.json`：每个文件的大小、SHA256、来源；同路径同内容去重并保留多个来源，同时记录排除项与原始 EXE 哈希。

这些文件是提取参考，并非全部上游源码，也不意味着可独立编译。DEX、原生库、可执行程序、模型与签名/会话材料未作为源码纳入；发现的二进制 AndroidManifest.xml 也已排除。原样保留源码中的许可和版权声明。反编译缺口、二进制依赖以及我们自己补写的实现应分别追踪，不能将自研实现当成提取原文。

## 后续导入

另存的 `releases/2.0.9/20261209-native-samples/` 是供重新反编译的编译后二进制样本，包含iOS宿主/STKit、Android DEX和SDK ARM64库，与可读源码快照分开。每个样本的来源和SHA256见其inventory.json。
`tools/reference-arm64` 提供带离线依赖的Go静态分析工具；`tools/reference-binaries` 可从原更新EXE重新提取选定样本。原始213 MB EXE没有放入Git，要继续反编译CLI本身仍需另行持有同哈希更新包。

使用仓库 `tools/reference-import` 的 Go 工具，传入版本和唯一快照名称，可重复指定不同分类的输入。示例（从该工具目录运行）：

```powershell
go run . -repo ../.. -version 2.0.9 -snapshot 20261209-next -input embedded=../../out/new-extraction
```

可通过 `-artifact <发布exe路径>` 仅记录 EXE 哈希，不复制 EXE。工具拒绝覆盖已有快照、过滤非源码扩展和带 NUL 的二进制内容，并复制后校验哈希。提交前仍需人工核对许可证、敏感信息及反编译完整性。不要自动运行归档中的脚本。
