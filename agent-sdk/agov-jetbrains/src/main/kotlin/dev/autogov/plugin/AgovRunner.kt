package dev.autogov.plugin

import com.intellij.execution.configurations.GeneralCommandLine
import com.intellij.execution.process.OSProcessHandler
import com.intellij.execution.process.ProcessAdapter
import com.intellij.execution.process.ProcessEvent
import com.intellij.openapi.components.service
import com.intellij.openapi.project.Project
import com.intellij.openapi.vfs.LocalFileSystem
import com.intellij.openapi.vfs.VfsUtil
import com.intellij.openapi.wm.ToolWindowManager
import java.io.File
import java.nio.charset.StandardCharsets

/**
 * 唯一的"逻辑":把 IDE 动作翻译成 `agov <verb> [args]` 去执行,输出打到工具窗。
 * 通用参数(abi/serial/garble)从设置里取。对标 AutoGo 插件 buildAGCommand→execAG→toolWindow。
 * agov 解析顺序:设置里的路径 → 插件内嵌释放(AgovBootstrap)→ PATH 里的 agov。
 */
object AgovRunner {
    private val running = HashMap<String, OSProcessHandler>()

    /** 解析 agov 可执行:设置 > 内嵌释放 > PATH。 */
    private fun resolveAgov(): String {
        val p = AgovSettings.instance.state.agovPath
        if (p.isNotBlank() && File(p).exists()) return p
        AgovBootstrap.ensureAgov(false)?.let { return it }
        return "agov"
    }

    /** 解析 AGOV_HOME:设置 > 内嵌释放 > 不设(由 agov 自行搜索)。 */
    private fun resolveHome(): String? {
        val h = AgovSettings.instance.state.agovHome
        if (h.isNotBlank() && File(h).isDirectory) return h
        return AgovBootstrap.ensureHome(false)
    }

    fun run(project: Project, verb: String, extra: List<String> = emptyList()) {
        val base = project.basePath
        val console = project.service<AgovConsole>()
        if (base == null) {
            console.error("没有打开的项目目录\n")
            return
        }
        val s = AgovSettings.instance.state
        val abis = s.abi.split(",").map { it.trim() }.filter { it.isNotEmpty() }
        val args = ArrayList<String>()
        args += verb
        // build:离线,用第一个勾选的 ABI;run/deploy:不传 -t,agov 自动探测设备 ABI(勾选只约束 build)。
        // 若调用方在 extra 里已显式给了 -t(编译子菜单按 ABI 选),就不再从设置补,避免重复。
        if (verb == "build" && extra.none { it == "-t" }) {
            abis.firstOrNull()?.let { args += listOf("-t", it) }
        }
        if (verb == "build" || verb == "run" || verb == "deploy") {
            if (s.garble) args += "-g"
        }
        if (verb == "run" || verb == "deploy" || verb == "stop" || verb == "devices") {
            if (s.deviceSerial.isNotBlank()) args += listOf("-s", s.deviceSerial)
        }
        args += extra

        val cmd = GeneralCommandLine(resolveAgov())
            .withParameters(args)
            .withWorkDirectory(base)
            .withCharset(StandardCharsets.UTF_8)
        resolveHome()?.let { cmd.withEnvironment("AGOV_HOME", it) }
        s.adbPath.takeIf { it.isNotBlank() }?.let { cmd.withEnvironment("AGOV_ADB", it) }

        ToolWindowManager.getInstance(project).getToolWindow("Gomaton")?.activate(null)
        // 编译/部署/运行这类主动作,每次先清空控制台,日志不累积。
        if (verb == "run" || verb == "build" || verb == "deploy") console.clear()
        // 只报动作 + 项目名,不暴露 agov 可执行路径与原始命令。
        val label = when (verb) {
            "run" -> "运行"; "build" -> "编译"; "deploy" -> "部署"
            "stop" -> "停止"; "devices" -> "设备列表"; "doctor" -> "环境自检"
            "setup" -> "环境检测"; "nodes" -> "节点助手"
            "init" -> "初始化"; "version" -> "版本"; else -> verb
        }
        console.info("▶ $label ${File(base).name}\n")

        val handler = try {
            OSProcessHandler(cmd)
        } catch (e: Exception) {
            console.error("启动 agov 失败:${e.message}\n(在 Settings → Tools → Gomaton 设 agov 路径,或把 agov 加入 PATH)\n")
            return
        }
        running.remove(base)?.let { if (!it.isProcessTerminated) it.destroyProcess() }
        running[base] = handler
        console.attach(handler)
        // 进程结束后刷新 VFS:agov 在磁盘建/改了文件(尤其 init 新建项目),让 GoLand 立刻看到,免手动刷新。
        handler.addProcessListener(object : ProcessAdapter() {
            override fun processTerminated(event: ProcessEvent) {
                refreshProject(base)
            }
        })
        handler.startNotify()
    }

    /** 刷新项目目录的 VFS,让 agov 在磁盘上新建/改动的文件立刻在 GoLand 里可见。 */
    private fun refreshProject(basePath: String) {
        val vf = LocalFileSystem.getInstance().refreshAndFindFileByPath(basePath) ?: return
        VfsUtil.markDirtyAndRefresh(true, true, true, vf)
    }

    /** F8:结束本地 run 进程 + agov stop(停设备侧)。 */
    fun stop(project: Project) {
        project.basePath?.let { running.remove(it)?.let { h -> if (!h.isProcessTerminated) h.destroyProcess() } }
        run(project, "stop")
    }

    /** 检查更新:强制重抽内嵌 agov + home,再跑 agov version。 */
    fun checkUpdate(project: Project) {
        val console = project.service<AgovConsole>()
        val a = AgovBootstrap.ensureAgov(true)
        val h = AgovBootstrap.ensureHome(true)
        console.info("已释放内嵌 agov: ${a ?: "(未内嵌,使用 PATH/设置)"}\n")
        if (h != null) console.info("已释放 SDK 家目录: $h\n")
        run(project, "version")
    }
}
