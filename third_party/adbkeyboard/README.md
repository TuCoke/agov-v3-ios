# ADBKeyBoard(第三方,vendored)

自动化用的开源输入法 —— 让我们能把中文/任意 Unicode **从输入框内部** `commitText` 进去,
而不是从外面 setText。真机实测:小红书搜索框输入中文 + **联想正常触发**,这是 `ui.settext`
经常做不到的(自定义 EditText / 要触发联想的搜索框 / 富文本框)。

## 为什么 vendor(直接提交这个 17KB 的 apk)

- 固定不变的第三方二进制,提交进来打包才不依赖每次联网下载(下载源随时可能变)。
- 全局 `.gitignore` 忽略 `*.apk`,所以用 `!` 例外把这一个放行(见根 .gitignore)。

## 来源与校验

- 上游:https://github.com/senzhk/ADBKeyBoard (Apache-2.0)
- 取自:https://github.com/senzhk/ADBKeyBoard/raw/master/ADBKeyboard.apk
- 取用日期:2026-08-16
- **SHA256**:`e698adea5633135a067b038f9a0cf41baa4de09888713a81593fb2b9682cdc59`
- 大小:17374 字节
- 包名 / 组件:`com.android.adbkeyboard` / `.AdbIME`

换版本时:重新下载后更新上面的 sha256,并在真机复验一次中文输入 + 联想。

## 怎么用(集成要点,真机 63dfa249 / A14 / HyperOS 实测)

1. **必须在设备上 `pm install`,不能从电脑 `adb install`** —— MIUI/HyperOS 的「USB 安装」
   保护会把 adb install 拦成 `INSTALL_FAILED_USER_RESTRICTED`。设备上跑
   `pm install -i com.android.shell /data/local/tmp/ADBKeyboard.apk` 能绕过。
2. 启用 + 切默认:`ime enable com.android.adbkeyboard/.AdbIME` → `ime set com.android.adbkeyboard/.AdbIME`。
   (切之前先 `settings get secure default_input_method` 记下原输入法,用完还原。)
3. 喂字(shell 直接发,不联网):
   - `am broadcast -a ADB_INPUT_B64 --es msg <base64(UTF-8)>` —— 中文走 base64,免 shell 转义坑
   - `ADB_CLEAR_TEXT` 清空、`ADB_EDITOR_CODE` 触发搜索/完成、`ADB_INPUT_CODE` 发键码

装机脚本 / agent 的接入这一步单独做(策略:常驻默认 vs 按需切,待定)。
