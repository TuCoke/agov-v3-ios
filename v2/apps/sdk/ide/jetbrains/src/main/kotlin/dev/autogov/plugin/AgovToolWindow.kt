package dev.autogov.plugin

import com.intellij.openapi.components.service
import com.intellij.openapi.project.Project
import com.intellij.openapi.wm.ToolWindow
import com.intellij.openapi.wm.ToolWindowFactory
import com.intellij.ui.content.ContentFactory

/** 注册底部 "Gomaton" 工具窗,内容就是 AgovConsole 的控制台组件。 */
class AgovToolWindow : ToolWindowFactory {
    override fun createToolWindowContent(project: Project, toolWindow: ToolWindow) {
        val console = project.service<AgovConsole>()
        val content = ContentFactory.getInstance().createContent(console.view.component, "", false)
        toolWindow.contentManager.addContent(content)
    }
}
