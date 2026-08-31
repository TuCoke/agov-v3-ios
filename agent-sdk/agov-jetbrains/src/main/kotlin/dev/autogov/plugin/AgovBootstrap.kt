package dev.autogov.plugin

import java.io.File

/**
 * 内嵌 agov 的启动释放(对标 AutoGo 内嵌 ag 启动释放)。
 * 插件把各平台的 agov 打进 resources/bin/<os>/;首次用时释放到 ~/.autogov/bin/ 并按版本比对更新。
 * 可选:若打进了整套 SDK 家目录(resources/home/,含 sdk/stub/libs/dex/models + FILES.txt 清单),
 * 也一并释放,agov 用它当 AGOV_HOME —— 这样用户零配置(仍需机器上有 NDK/adb,见 agov doctor)。
 */
object AgovBootstrap {
    private val homeRoot = File(System.getProperty("user.home"), ".autogov")
    private val binDir = File(homeRoot, "bin")
    private val homeDir = File(homeRoot, "home")

    /** (资源子目录, 可执行名)。 */
    private fun osKey(): Pair<String, String> {
        val os = System.getProperty("os.name").lowercase()
        val arch = System.getProperty("os.arch").lowercase()
        return when {
            os.contains("win") -> "win_x64" to "agov.exe"
            os.contains("mac") ->
                (if (arch.contains("aarch64") || arch.contains("arm")) "mac_arm64" else "mac_x64") to "agov"
            else -> "linux_x64" to "agov"
        }
    }

    private fun res(path: String) = AgovBootstrap::class.java.getResourceAsStream(path)

    private fun bundledVersion(): String =
        res("/bin/version.txt")?.bufferedReader()?.use { it.readText().trim() } ?: "0"

    /**
     * 确保释放好 agov,返回其绝对路径;插件未打入 agov 二进制时返回 null(调用方回退 PATH/设置)。
     * force=true 强制重抽(检查更新用)。
     */
    fun ensureAgov(force: Boolean = false): String? {
        val (dir, exe) = osKey()
        val stream = res("/bin/$dir/$exe") ?: return null
        val out = File(binDir, exe)
        val stamp = File(homeRoot, "agov.version")
        val ver = bundledVersion()
        val cur = if (stamp.exists()) stamp.readText().trim() else ""
        if (force || !out.exists() || cur != ver) {
            binDir.mkdirs()
            stream.use { input -> out.outputStream().use { input.copyTo(it) } }
            out.setExecutable(true)
            stamp.writeText(ver)
        } else {
            stream.close()
        }
        return out.absolutePath
    }

    /**
     * 确保释放好 SDK 家目录,返回其路径(作 AGOV_HOME);未打入则返回 null。
     * 打包约定:resources/home/ 下放整套 home,并生成 /home/FILES.txt(每行一个相对路径)供枚举释放。
     */
    fun ensureHome(force: Boolean = false): String? {
        val list = res("/home/FILES.txt")?.bufferedReader()?.use { it.readLines() } ?: return null
        val stamp = File(homeRoot, "home.version")
        val ver = bundledVersion()
        val cur = if (stamp.exists()) stamp.readText().trim() else ""
        if (force || !homeDir.exists() || cur != ver) {
            for (rel in list) {
                val r = rel.trim()
                if (r.isEmpty()) continue
                val input = res("/home/$r") ?: continue
                val f = File(homeDir, r)
                f.parentFile?.mkdirs()
                input.use { i -> f.outputStream().use { i.copyTo(it) } }
                if (r.endsWith(".so") || !r.contains('.')) f.setExecutable(true)
            }
            stamp.writeText(ver)
        }
        return homeDir.absolutePath
    }
}
