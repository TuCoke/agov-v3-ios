package dev.autogov.plugin

import com.intellij.openapi.fileChooser.FileChooserDescriptorFactory
import com.intellij.openapi.project.Project
import com.intellij.openapi.ui.DialogWrapper
import com.intellij.openapi.ui.TextFieldWithBrowseButton
import com.intellij.ui.components.JBCheckBox
import com.intellij.ui.components.JBTextField
import com.intellij.util.ui.FormBuilder
import java.awt.FlowLayout
import javax.swing.JComponent
import javax.swing.JPanel

/** 「其他设置」模态弹窗(对标 AutoGo):选 adb / 勾混淆 / 多选 ABI / 设备序列号。 */
class AgovSettingsDialog(private val project: Project?) : DialogWrapper(project) {
    private val adbPath = TextFieldWithBrowseButton()
    private val garble = JBCheckBox("混淆代码")
    private val cbArm = JBCheckBox("arm64-v8a")
    private val cbX64 = JBCheckBox("x86_64")
    private val cbX86 = JBCheckBox("x86")
    private val serial = JBTextField()

    init {
        title = "其他设置"
        init()
    }

    override fun createCenterPanel(): JComponent {
        adbPath.addBrowseFolderListener(
            "选择 adb 可执行文件", null, project,
            FileChooserDescriptorFactory.createSingleFileDescriptor()
        )
        val s = AgovSettings.instance.state
        adbPath.text = s.adbPath
        garble.isSelected = s.garble
        val set = s.abi.split(",").map { it.trim() }.toSet()
        cbArm.isSelected = set.contains("arm64-v8a")
        cbX64.isSelected = set.contains("x86_64")
        cbX86.isSelected = set.contains("x86")
        serial.text = s.deviceSerial

        val abiPanel = JPanel(FlowLayout(FlowLayout.LEFT, 12, 0)).apply {
            add(cbArm); add(cbX64); add(cbX86)
        }
        val panel = FormBuilder.createFormBuilder()
            .addComponent(garble)
            .addLabeledComponent("ADB 路径:", adbPath)
            .addLabeledComponent("目标 ABI(多选):", abiPanel)
            .addLabeledComponent("设备序列号(留空=唯一设备):", serial)
            .panel
        panel.preferredSize = java.awt.Dimension(620, 170)
        return panel
    }

    override fun doOKAction() {
        val s = AgovSettings.instance.state
        s.adbPath = adbPath.text.trim()
        s.garble = garble.isSelected
        val list = buildList {
            if (cbArm.isSelected) add("arm64-v8a")
            if (cbX64.isSelected) add("x86_64")
            if (cbX86.isSelected) add("x86")
        }
        s.abi = list.joinToString(",")
        s.deviceSerial = serial.text.trim()
        super.doOKAction()
    }
}
