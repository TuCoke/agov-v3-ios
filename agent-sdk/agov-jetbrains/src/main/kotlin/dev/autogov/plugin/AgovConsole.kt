package dev.autogov.plugin

import com.intellij.execution.filters.TextConsoleBuilderFactory
import com.intellij.execution.process.ProcessAdapter
import com.intellij.execution.process.ProcessEvent
import com.intellij.execution.process.ProcessHandler
import com.intellij.execution.process.ProcessOutputTypes
import com.intellij.execution.ui.ConsoleView
import com.intellij.execution.ui.ConsoleViewContentType
import com.intellij.openapi.components.Service
import com.intellij.openapi.project.Project
import com.intellij.openapi.util.Key

/** 项目级控制台:承载 agov 的输出,显示在 "Gomaton" 工具窗。 */
@Service(Service.Level.PROJECT)
class AgovConsole(private val project: Project) {
    val view: ConsoleView by lazy {
        val builder = TextConsoleBuilderFactory.getInstance().createBuilder(project)
        builder.addFilter(AgovLogFilter(project)) // 编译报错的 文件:行 可点跳转到源码
        builder.console
    }

    fun info(text: String) = view.print(text, ConsoleViewContentType.SYSTEM_OUTPUT)
    fun error(text: String) = view.print(text, ConsoleViewContentType.ERROR_OUTPUT)

    /**
     * 手动转发进程输出(不用 view.attachToProcess)。
     * attachToProcess 会把进程的原始命令行(含 agov.exe 绝对路径)当系统输出回显出来,
     * 这里自己转发:只打真正的 stdout/stderr,系统输出里含 "agov" 的命令回显那行丢掉。
     */
    fun attach(handler: ProcessHandler) {
        handler.addProcessListener(object : ProcessAdapter() {
            override fun onTextAvailable(event: ProcessEvent, outputType: Key<*>) {
                if (outputType == ProcessOutputTypes.SYSTEM && event.text.contains("agov")) return
                val ct = when (outputType) {
                    ProcessOutputTypes.STDERR -> ConsoleViewContentType.ERROR_OUTPUT
                    ProcessOutputTypes.SYSTEM -> ConsoleViewContentType.SYSTEM_OUTPUT
                    else -> ConsoleViewContentType.NORMAL_OUTPUT
                }
                view.print(event.text, ct)
            }
        })
    }

    /** 清空控制台(每次运行前调用,避免多次运行日志累积)。 */
    fun clear() = view.clear()
}
