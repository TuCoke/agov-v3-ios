package dev.autogov.plugin

import com.intellij.openapi.options.Configurable
import com.intellij.openapi.ui.TextFieldWithBrowseButton
import com.intellij.openapi.fileChooser.FileChooserDescriptorFactory
import com.intellij.ui.components.JBCheckBox
import com.intellij.ui.components.JBTextField
import com.intellij.util.ui.FormBuilder
import javax.swing.JComponent
import javax.swing.JPanel

/** 设置页(Settings → Tools → Gomaton)。 */
class AgovConfigurable : Configurable {
    private val agovPath = TextFieldWithBrowseButton()
    private val agovHome = TextFieldWithBrowseButton()
    private val adbPath = TextFieldWithBrowseButton()
    private val serial = JBTextField()
    private val garble = JBCheckBox("编译时 garble 混淆")
    private var panel: JPanel? = null

    override fun getDisplayName() = "Gomaton"

    override fun createComponent(): JComponent {
        agovPath.addBrowseFolderListener(
            "选择 agov 可执行文件", null, null,
            FileChooserDescriptorFactory.createSingleFileDescriptor()
        )
        agovHome.addBrowseFolderListener(
            "选择 agent-sdk 目录(含 sdk/ stub/)", null, null,
            FileChooserDescriptorFactory.createSingleFolderDescriptor()
        )
        adbPath.addBrowseFolderListener(
            "选择 adb 可执行文件", null, null,
            FileChooserDescriptorFactory.createSingleFileDescriptor()
        )
        panel = FormBuilder.createFormBuilder()
            .addLabeledComponent("agov 路径(留空=内嵌/PATH):", agovPath)
            .addLabeledComponent("AGOV_HOME(留空=内嵌/自动):", agovHome)
            .addLabeledComponent("adb 路径(留空=自动探测):", adbPath)
            .addLabeledComponent("设备序列号(留空=唯一设备):", serial)
            .addComponent(garble)
            .addComponentFillVertically(JPanel(), 0)
            .panel
        reset()
        return panel!!
    }

    override fun isModified(): Boolean {
        val s = AgovSettings.instance.state
        return agovPath.text != s.agovPath || agovHome.text != s.agovHome || adbPath.text != s.adbPath ||
                       serial.text != s.deviceSerial || garble.isSelected != s.garble
    }

    override fun apply() {
        val s = AgovSettings.instance.state
        s.agovPath = agovPath.text.trim()
        s.agovHome = agovHome.text.trim()
        s.adbPath = adbPath.text.trim()
        s.deviceSerial = serial.text.trim()
        s.garble = garble.isSelected
    }

    override fun reset() {
        val s = AgovSettings.instance.state
        agovPath.text = s.agovPath
        agovHome.text = s.agovHome
        adbPath.text = s.adbPath
        serial.text = s.deviceSerial
        garble.isSelected = s.garble
    }
}
