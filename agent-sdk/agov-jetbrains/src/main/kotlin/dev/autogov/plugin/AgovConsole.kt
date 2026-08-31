package dev.autogov.plugin

import com.intellij.execution.filters.TextConsoleBuilderFactory
import com.intellij.execution.process.ProcessHandler
import com.intellij.execution.ui.ConsoleView
import com.intellij.execution.ui.ConsoleViewContentType
import com.intellij.openapi.components.Service
import com.intellij.openapi.project.Project

/** 项目级控制台:承载 agov 的输出,显示在 "AutoGov" 工具窗。 */
@Service(Service.Level.PROJECT)
class AgovConsole(private val project: Project) {
    val view: ConsoleView by lazy {
        TextConsoleBuilderFactory.getInstance().createBuilder(project).console
    }

    fun info(text: String) = view.print(text, ConsoleViewContentType.SYSTEM_OUTPUT)
    fun error(text: String) = view.print(text, ConsoleViewContentType.ERROR_OUTPUT)
    fun attach(handler: ProcessHandler) = view.attachToProcess(handler)
}
