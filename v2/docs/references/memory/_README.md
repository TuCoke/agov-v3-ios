# docs/memory —— Claude Code 的项目记忆

这个目录是 **Claude Code 跨会话的项目记忆真身**(以前放在 `%USERPROFILE%\.claude\projects\<项目编码>\memory\`,跟电脑走、换机就丢;现已搬进项目,跟着项目走)。

- `MEMORY.md` —— 索引,每次开会话被加载进上下文,一行一条指向下面的具体记忆文件。
- `*.md`(带 frontmatter 的)—— 每个是一条记忆(架构决策、踩过的坑、待办等)。
- `_restore-junction.ps1` / `_restore-junction.bat` —— **换电脑/重装后跑一次**,把 `.claude` 里的记忆目录联接回这里。下划线前缀,不是记忆文件。

## 换电脑后怎么恢复

1. 把整个项目拷到新机(路径最好还是 `e:\Code\autogov1`,编码一致最省事;不一样脚本也能自动算)。
2. 双击 `_restore-junction.bat`(或右键用 PowerShell 运行 `_restore-junction.ps1`)。
3. 它会在新机的 `%USERPROFILE%\.claude\projects\<项目编码>\memory` 建一个**目录联接**指向本目录。之后 Claude 读写记忆都落到这里。

原理:Claude 固定从 `.claude` 那个路径读 `MEMORY.md`,所以不能只是挪走;用**目录联接(junction)**让"真身在项目、`.claude` 侧可见"两全。
