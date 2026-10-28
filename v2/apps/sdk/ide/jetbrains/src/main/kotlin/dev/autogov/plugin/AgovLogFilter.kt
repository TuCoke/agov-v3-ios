package dev.autogov.plugin

import com.intellij.execution.filters.Filter
import com.intellij.execution.filters.OpenFileHyperlinkInfo
import com.intellij.openapi.project.Project
import com.intellij.openapi.vfs.LocalFileSystem
import com.intellij.openapi.vfs.VirtualFile

/**
 * 控制台过滤器:把编译输出里的 `文件.go:行[:列]` 变成可点链接,点了跳到源码。
 *
 * 难点:agov 是在临时目录(%TEMP%/agov-build/<name>)里换身编译的,go/garble 报错路径指向临时副本;
 * 这里统一映射回【项目真实文件】——绝对临时路径剥回相对、相对路径按项目根解析,点击才落到用户能改的文件。
 */
class AgovLogFilter(private val project: Project) : Filter {
    // 匹配 (可选盘符)路径.go:行(:列),例:./main.go:42:13  main.go:42  C:\...\agov-build\x\main.go:7:2
    private val re = Regex("""((?:[A-Za-z]:)?[\w./\\-]*\.go):(\d+)(?::(\d+))?""")

    override fun applyFilter(line: String, entireLength: Int): Filter.Result? {
        val base = project.basePath ?: return null
        val lineStart = entireLength - line.length
        val items = ArrayList<Filter.ResultItem>()
        for (m in re.findAll(line)) {
            val row = m.groupValues[2].toIntOrNull() ?: continue
            val col = m.groupValues.getOrNull(3)?.toIntOrNull() ?: 0
            val vf = resolve(m.groupValues[1], base) ?: continue
            val info = OpenFileHyperlinkInfo(project, vf, (row - 1).coerceAtLeast(0), (col - 1).coerceAtLeast(0))
            items.add(Filter.ResultItem(lineStart + m.range.first, lineStart + m.range.last + 1, info))
        }
        return if (items.isEmpty()) null else Filter.Result(items)
    }

    /** 把编译输出里的路径解析成项目里的真实文件。 */
    private fun resolve(rawIn: String, base: String): VirtualFile? {
        val raw = rawIn.replace('\\', '/')
        val lfs = LocalFileSystem.getInstance()
        // 1) 临时换身目录 .../agov-build/<name>/<relpath> → 取 <relpath> 落到项目根
        val marker = "agov-build/"
        val idx = raw.indexOf(marker)
        if (idx >= 0) {
            val after = raw.substring(idx + marker.length)
            val slash = after.indexOf('/')
            if (slash >= 0) {
                lfs.findFileByPath("$base/${after.substring(slash + 1)}")?.let { return it }
            }
        }
        // 2) 绝对路径直接找
        if (raw.matches(Regex("^[A-Za-z]:/.*")) || raw.startsWith("/")) {
            lfs.findFileByPath(raw)?.let { return it }
        }
        // 3) 相对项目根(去掉前导 ./ ../)
        lfs.findFileByPath("$base/${raw.trimStart('.', '/')}")?.let { return it }
        return null
    }
}
