// AutoGov JetBrains 插件(零逻辑壳:动作 → 调 agov CLI → 输出进工具窗)。
// 构建:gradle buildPlugin(需 Gradle 8.5+ 或先 `gradle wrapper`);产物 build/distributions/*.zip 从磁盘安装。
plugins {
    id("java")
    id("org.jetbrains.kotlin.jvm") version "1.9.24"
    id("org.jetbrains.intellij") version "1.17.4"
}

group = "dev.autogov"
version = "0.1.0"

repositories { mavenCentral() }

// 目标 IntelliJ 平台;IC 产物同样可装进 GoLand。
intellij {
    version.set("2023.1.5")
    type.set("IC")
    plugins.set(emptyList<String>())
}

kotlin { jvmToolchain(17) }

tasks {
    patchPluginXml {
        sinceBuild.set("231")
        untilBuild.set("261.*") // 支持到 2026.1;GoLand 2023.1/2025.1 均可
    }
    buildSearchableOptions { enabled = false }
    // agov 可执行随插件分发:把仓库里编好的 agov 放到 resources/bin/<平台>/,启动时释放(见 AgovRunner)。
}
