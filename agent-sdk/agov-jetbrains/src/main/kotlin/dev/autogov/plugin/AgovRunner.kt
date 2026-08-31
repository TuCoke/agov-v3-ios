package dev.autogov.plugin

import com.intellij.execution.configurations.GeneralCommandLine
import com.intellij.execution.process.OSProcessHandler
import com.intellij.openapi.components.service
import com.intellij.openapi.project.Project
import com.intellij.openapi.wm.ToolWindowManager
import java.nio.charset.StandardCharsets

/**
 * 唯一的"逻辑":把 IDE 动作翻译成 `agov <verb> [args]` 去执行,输出打到工具窗。
 * 通用参数(abi/serial/garble)从设置里取。这就是 AutoGo 插件 buildAGCommand→execAG 的对应物。
 */
object AgovRunner {
    private val running = HashMap<String, OSProcessHandler>()

    private fun resolveAgov(path: String): String =
        if (path.isNotBlank()) path else "agov" // 留空则走 PATH

    fun run(project: Project, verb: String, extra: List<String> = emptyList()) {
        val base = project.basePath
        val console = project.service<AgovConsole>()
        if (base == null) {
            console.error("没有打开的项目目录\n")
            return
        }
        val s = AgovSettings.instance.state
        val args = ArrayList<String>()
        args += verb
        if (verb == "build" || verb == "run" || verb == "deploy") {
            args += listOf("-t", s.abi)
            if (s.garble) args += "-g"
        }
        if (verb == "run" || verb == "deploy" || verb == "stop" || verb == "devices") {
            if (s.deviceSerial.isNotBlank()) args += listOf("-s", s.deviceSerial)
        }
        args += extra

        val cmd = GeneralCommandLine(resolveAgov(s.agovPath))
            .withParameters(args)
            .withWorkDirectory(base)
            .withCharset(StandardCharsets.UTF_8)

        ToolWindowManager.getInstance(project).getToolWindow("AutoGov")?.activate(null)
        console.info("> agov ${args.joinToString(" ")}\n")

        val handler = try {
            OSProcessHandler(cmd)
        } catch (e: Exception) {
            console.error("启动 agov 失败:${e.message}\n(在 Settings → Tools → AutoGov 里设 agov 路径,或把 agov 加到 PATH)\n")
            return
        }
        // 同一项目:新命令先结束上一条(F7 重跑会杀掉旧的 run)。
        running.remove(base)?.let { if (!it.isProcessTerminated) it.destroyProcess() }
        running[base] = handler
        console.attach(handler)
        handler.startNotify()
    }

    /** F8:先发 agov stop(停设备侧),同时结束本地 run 进程。 */
    fun stop(project: Project) {
        project.basePath?.let { running.remove(it)?.let { h -> if (!h.isProcessTerminated) h.destroyProcess() } }
        run(project, "stop")
    }
}
