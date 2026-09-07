package dev.autogov.plugin.actions

import com.intellij.ide.BrowserUtil
import com.intellij.openapi.actionSystem.ActionUpdateThread
import com.intellij.openapi.actionSystem.AnAction
import com.intellij.openapi.actionSystem.AnActionEvent
import com.intellij.openapi.components.service
import com.intellij.openapi.fileChooser.FileChooser
import com.intellij.openapi.fileChooser.FileChooserDescriptorFactory
import com.intellij.openapi.wm.ToolWindowManager
import dev.autogov.plugin.AgovConsole
import dev.autogov.plugin.AgovRunner
import dev.autogov.plugin.AgovSettings
import dev.autogov.plugin.AgovSettingsDialog

/** 尚未实现的功能:在工具窗里如实提示「开发中」,先把菜单占位撑起来(对标 AutoGo 菜单)。 */
private fun comingSoon(e: AnActionEvent, name: String, hint: String = "") {
    val project = e.project ?: return
    ToolWindowManager.getInstance(project).getToolWindow("Gomaton")?.activate(null)
    val msg = if (hint.isNotEmpty()) "「$name」功能开发中,敬请期待。$hint\n" else "「$name」功能开发中,敬请期待。\n"
    project.service<AgovConsole>().info(msg)
}

/**
 * 所有 Gomaton 动作的基类:声明 update 走后台线程(BGT)。
 * 不声明的话,新版 IDE(2022.3+)会把 update 丢到 EDT 上执行,并在每次弹右键菜单时反复告警,
 * 表现就是编辑器右键卡顿/卡死。这里统一走 BGT,菜单不再占用 UI 线程。
 */
abstract class AgovAction : AnAction() {
    override fun getActionUpdateThread() = ActionUpdateThread.BGT

    /** 没有打开项目时禁用(灰掉),避免在欢迎页/无项目场景误触。 */
    override fun update(e: AnActionEvent) {
        e.presentation.isEnabled = e.project != null
    }
}

/** F7:编译 + 部署 + 运行(跟日志)。 */
class RunAction : AgovAction() {
    override fun actionPerformed(e: AnActionEvent) {
        e.project?.let { AgovRunner.run(it, "run") }
    }
}

/** F8:停止。 */
class StopAction : AgovAction() {
    override fun actionPerformed(e: AnActionEvent) {
        e.project?.let { AgovRunner.stop(it) }
    }
}

class BuildAction : AgovAction() {
    override fun actionPerformed(e: AnActionEvent) {
        e.project?.let { AgovRunner.run(it, "build") }
    }
}

class DeployAction : AgovAction() {
    override fun actionPerformed(e: AnActionEvent) {
        e.project?.let { AgovRunner.run(it, "deploy") }
    }
}

class DevicesAction : AgovAction() {
    override fun actionPerformed(e: AnActionEvent) {
        e.project?.let { AgovRunner.run(it, "devices") }
    }
}

class DoctorAction : AgovAction() {
    override fun actionPerformed(e: AnActionEvent) {
        e.project?.let { AgovRunner.run(it, "doctor") }
    }
}

/** 准备环境:检查并自动下载缺失的 go / ndk / adb,进度打到控制台(新电脑一键就绪)。 */
class SetupAction : AgovAction() {
    override fun actionPerformed(e: AnActionEvent) {
        e.project?.let { AgovRunner.run(it, "setup") }
    }
}

/** 检查更新:强制重抽内嵌 agov + SDK 家目录,再报版本。 */
class CheckUpdateAction : AgovAction() {
    override fun actionPerformed(e: AnActionEvent) {
        e.project?.let { AgovRunner.checkUpdate(it) }
    }
}

/** 选择 adb:弹文件选择器选 adb 可执行文件,存进设置(供 agov 用作 AGOV_ADB)。 */
class PickAdbAction : AgovAction() {
    override fun actionPerformed(e: AnActionEvent) {
        val project = e.project
        val desc = FileChooserDescriptorFactory.createSingleFileDescriptor().withTitle("选择 adb 可执行文件")
        val vf = FileChooser.chooseFile(desc, project, null) ?: return
        AgovSettings.instance.state.adbPath = vf.path
        project?.service<AgovConsole>()?.info("已设置 adb 路径:${vf.path}\n")
        project?.let { AgovRunner.run(it, "doctor") } // 顺手自检确认
    }
}

/** 官方文档:浏览器打开 Gomaton 文档站。 */
class DocAction : AgovAction() {
    override fun actionPerformed(e: AnActionEvent) {
        BrowserUtil.browse("https://tucoke.github.io/Gomaton/")
    }
}

/** 其他设置:弹出模态设置框(直接选 adb / 勾混淆 / 选 ABI / 设备序列号)。 */
class SettingsAction : AgovAction() {
    override fun actionPerformed(e: AnActionEvent) {
        AgovSettingsDialog(e.project).show()
    }
}

/** 初始化项目:就地把当前工程接上 SDK(agov init 无参),不再建子目录。 */
class InitAction : AgovAction() {
    override fun actionPerformed(e: AnActionEvent) {
        e.project?.let { AgovRunner.run(it, "init") }
    }
}

/** 初始项目 → Android(当前唯一平台;iOS 后续)。 */
class InitAndroidAction : AgovAction() {
    override fun actionPerformed(e: AnActionEvent) {
        e.project?.let { AgovRunner.run(it, "init") }
    }
}

/** 初始项目 → 示例 Demo:agov init -demo,额外带上 demo/ 目录(每个能力一个用法示例,供参考)。 */
class InitDemoAction : AgovAction() {
    override fun actionPerformed(e: AnActionEvent) {
        e.project?.let { AgovRunner.run(it, "init", listOf("-demo")) }
    }
}

/** 编译子菜单:按指定 ABI 编译(显式 -t,不受设置里勾选影响)。 */
open class BuildAbiAction(private val abi: String) : AgovAction() {
    override fun actionPerformed(e: AnActionEvent) {
        e.project?.let { AgovRunner.run(it, "build", listOf("-t", abi)) }
    }
}

class BuildArm64Action : BuildAbiAction("arm64-v8a")
class BuildX64Action : BuildAbiAction("x86_64")
class BuildX86Action : BuildAbiAction("x86")

/** 快速调试(F6):端上解释器免编译快速迭代 —— 尚未实现,先占位。 */
class QuickDebugAction : AgovAction() {
    override fun actionPerformed(e: AnActionEvent) {
        comingSoon(e, "快速调试", "当前请用「运行项目(F7)」。")
    }
}

/** 节点助手:agov nodes 起本地服务,浏览器里看控件树+截图、点击定位、生成 uiacc 选择器。 */
class NodeHelperAction : AgovAction() {
    override fun actionPerformed(e: AnActionEvent) {
        e.project?.let { AgovRunner.run(it, "nodes") }
    }
}

/** 推送文件:选文件推到设备 —— 尚未实现,先占位。 */
class PushFileAction : AgovAction() {
    override fun actionPerformed(e: AnActionEvent) {
        comingSoon(e, "推送文件")
    }
}
