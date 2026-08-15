---
name: phone-installer
description: "deploy-phone/ 是给小白的手机端一键安装器(bat+adb+APK+内核就地打包),真机验证通过;三个 bat 坑"
metadata: 
  node_type: memory
  type: project
  originSessionId: 05acff0f-b635-422a-95d8-db43833ffa9d
  modified: 2026-08-12T10:25:21.652Z
---

2026-08-12 建成并真机跑通。`deploy-phone/` **本身就是要整个发出去的文件夹**
(产物就地输出,不再往别处拷第二份 —— 两份的下场必然是发出去的那份是旧的):

- `一键安装.bat` —— 装 APK + 写配置 + 推内核 + 免 root 激活 + **回头验证真的上线了**
- `build-installer.ps1` —— 收集材料 + 编码规范化 + 校验(`-NoX86` 只带真机、`-Zip` 排除本脚本)
- 产物 `app.apk` / `tools/adb` / `agent/` 已按路径精确 gitignore,两个脚本仍进版本库

**用户流程**:双击 → 选 1公网/2局域网(IP 自动检测)/3手动 → 粘贴 token → 插手机 → 自动装完。
配置靠 `am start -n com.autoagent/.MainActivity --es server ... --es token ...` 灌进 APK
(APK 侧 `maybeApplyIntentConfig` 早就支持,不用改);agent 由 adb 拉起,免 root 也能跑。

**三个真机才暴露的 bat 坑(都改对了,别再犯)**:
1. `for /f ... in ('"%ADB%" devices ^| findstr ...')` —— 单引号形式下带引号的 exe 路径
   会被当成路径一部分,报"文件名、目录名或卷标语法不正确",表现是**设备永远检测不到**。
   改 **usebackq + 反引号**,并用 `skip=1` 省掉管道。
2. **`echo %JSON% | findstr` 必炸** —— 返回的 JSON 全是双引号,cmd 把管道符当引号内普通字符,
   结果整条命令被原样打印。改成 **curl 落临时文件再 findstr**。
3. 验证成功那条分支 `goto :done` 忘了先 echo,**验证对了却不告诉用户**。

**还没解决**:①电脑装了模拟器(雷电/Nox)时两把 adb 互相 kill server → 设备闪断、
adb reverse 被清空(见 [[adb-must-use-nox]]),分发后大概率有人遇到,该检测并提示关模拟器;
②整包 219MB(APK 就 149MB,见 [[apk-size-hotupdate]]);③agent 默认用序列号当设备 ID,
和以前手工指定的 `-id xiaomi14` 不是一个,同一台手机会出现两条档案。

**Why**:非 root 手机必须过电脑 adb 这一关(自动开无线调试任何 App 都做不到),
所以把"电脑"这一步做成主路径,顺手把装 APK/激活/配 token 三件事一起吞掉,
比让小白在手机上抄 32 位 token 现实得多。授权码/配对码方案被砍了 —— 安装器跑在电脑上,
token 是 Ctrl+V 粘进去的,不存在手抄问题([[align-before-building]] 里用户当场纠正的)。

相关: [[bat-must-be-ascii]] [[injection-no-root-needed]] [[apk-shell-plan]] [[apk-size-hotupdate]]
