package dev.autogov.plugin.actions

import com.intellij.openapi.actionSystem.AnAction
import com.intellij.openapi.actionSystem.AnActionEvent
import com.intellij.openapi.ui.Messages
import dev.autogov.plugin.AgovRunner

/** F7:编译 + 部署 + 运行(跟日志)。 */
class RunAction : AnAction() {
    override fun actionPerformed(e: AnActionEvent) {
        e.project?.let { AgovRunner.run(it, "run") }
    }
}

/** F8:停止。 */
class StopAction : AnAction() {
    override fun actionPerformed(e: AnActionEvent) {
        e.project?.let { AgovRunner.stop(it) }
    }
}

class BuildAction : AnAction() {
    override fun actionPerformed(e: AnActionEvent) {
        e.project?.let { AgovRunner.run(it, "build") }
    }
}

class DeployAction : AnAction() {
    override fun actionPerformed(e: AnActionEvent) {
        e.project?.let { AgovRunner.run(it, "deploy") }
    }
}

class DevicesAction : AnAction() {
    override fun actionPerformed(e: AnActionEvent) {
        e.project?.let { AgovRunner.run(it, "devices") }
    }
}

class DoctorAction : AnAction() {
    override fun actionPerformed(e: AnActionEvent) {
        e.project?.let { AgovRunner.run(it, "doctor") }
    }
}

/** 检查更新:强制重抽内嵌 agov + SDK 家目录,再报版本。 */
class CheckUpdateAction : AnAction() {
    override fun actionPerformed(e: AnActionEvent) {
        e.project?.let { AgovRunner.checkUpdate(it) }
    }
}

/** 初始化项目:弹框问名字 → agov init <name>(在当前项目目录下建子项目)。 */
class InitAction : AnAction() {
    override fun actionPerformed(e: AnActionEvent) {
        val project = e.project ?: return
        val name = Messages.showInputDialog(
            project, "新项目名(将在当前目录下创建):", "AutoGov 初始化项目",
            Messages.getQuestionIcon(), "myscript", null
        ) ?: return
        if (name.isNotBlank()) AgovRunner.run(project, "init", listOf(name.trim()))
    }
}
