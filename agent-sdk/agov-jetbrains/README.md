# agov JetBrains 插件(照 AutoGo 插件)

右键 12 项 + "agov Console" 窗口;每 action = ProcessBuilder(agov …);配置存 device/pid/adb/garble/abi。
agov + libagov.so 内嵌插件,postStartupActivity 按平台释放到 C:\Users\Public / /Users/Shared,比版本覆盖。
    resources/META-INF/plugin.xml   actions 12 + toolWindow + postStartupActivity
    resources/bin/<platform>/agov
    src/Bootstrap.kt Agov.kt ConsoleToolWindow.kt actions/*.kt
