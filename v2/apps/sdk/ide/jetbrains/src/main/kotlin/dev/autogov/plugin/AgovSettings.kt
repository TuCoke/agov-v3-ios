package dev.autogov.plugin

import com.intellij.openapi.application.ApplicationManager
import com.intellij.openapi.components.PersistentStateComponent
import com.intellij.openapi.components.Service
import com.intellij.openapi.components.State
import com.intellij.openapi.components.Storage

/** 应用级配置:agov 路径、目标 ABI、设备序列号、是否 garble。全局持久化。 */
@Service(Service.Level.APP)
@State(name = "AgovSettings", storages = [Storage("autogov.xml")])
class AgovSettings : PersistentStateComponent<AgovSettings.St> {
    data class St(
        var agovPath: String = "",        // 留空则用内嵌释放的 agov,再退到 PATH
        var agovHome: String = "",        // 留空则用内嵌释放的 home,再由 agov 自行搜索
        var adbPath: String = "",         // adb 路径;留空则 agov 走 Android SDK/PATH 探测
        var abi: String = "arm64-v8a,x86_64,x86", // CSV,多选
        var deviceSerial: String = "",
        var garble: Boolean = false,
    )

    private var st = St()
    override fun getState() = st
    override fun loadState(s: St) { st = s }

    companion object {
        val instance: AgovSettings
            get() = ApplicationManager.getApplication().getService(AgovSettings::class.java)
    }
}
