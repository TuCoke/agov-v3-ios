; AutoAgent云控台 安装版（Inno Setup 6）
;
; 【为什么用 Inno 而不是 Tauri 自带 NSIS/MSI】
; Tauri 打 MSI 要走 WiX、打 NSIS 要下载 NSIS 工具链，两者都从 GitHub 拉，
; 这台机器连不上 GitHub（实测 curl 超时），打包会卡在 "failed to bundle project: timeout"。
; Inno Setup 本机已装（F:\Program Files (x86)\Inno Setup 6），离线可编，
; 而且是标准的 Windows 安装体验：开始菜单、桌面快捷方式、卸载项、per-user 免 UAC。
;
; 【装完的东西】就是便携包那一套：exe + payload\（app.apk / 双架构内核 / libs / models / adb）。
; 装机页从安装目录的 payload\ 读素材，和便携版完全同一条代码路径。
;
; 编译（由 deploy\console\build-installer.bat 调用）：
;   ISCC.exe /DAppVer=0.1.5 /DSrcDir="...\dist\AutoAgent云控台-便携版-0.1.5-win-x64" /DOutDir="...\dist" installer.iss

#ifndef AppVer
  #define AppVer "0.1.5"
#endif
#ifndef SrcDir
  #define SrcDir "..\..\dist\AutoAgent云控台-便携版-0.1.5-win-x64"
#endif
#ifndef OutDir
  #define OutDir "..\..\dist"
#endif

[Setup]
AppId={{9F2C41A7-5B3E-4C8A-9E1D-2A6B7C3D4E5F}
AppName=AutoAgent云控台
AppVersion={#AppVer}
AppVerName=AutoAgent云控台 {#AppVer}
AppPublisher=AutoAgent
DefaultDirName={localappdata}\AutoAgent云控台
DefaultGroupName=AutoAgent云控台
DisableProgramGroupPage=yes
; per-user 安装：不弹 UAC，装在 %LOCALAPPDATA%，卸载也干净
PrivilegesRequired=lowest
OutputDir={#OutDir}
OutputBaseFilename=AutoAgent云控台-安装版-{#AppVer}-win-x64
; payload 里是已压缩过的 apk / so，lzma2/max 还能再挤一点，但别开 solid 之外的花样
Compression=lzma2/max
SolidCompression=yes
WizardStyle=modern
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
UninstallDisplayName=AutoAgent云控台 {#AppVer}
UninstallDisplayIcon={app}\AutoAgent云控台.exe
; 体积大（294MB），装的时候给个明确进度
SetupLogging=yes

[Languages]
; 【文件名是 Chinese.isl，没有 ChineseSimplified.isl】Inno 6 自带的简体中文就是这个名字，
; 写成后者会报 "Couldn't open include file"。装机界面本来也只需要中文一种。
Name: "chs"; MessagesFile: "compiler:Languages\Chinese.isl"

[Tasks]
Name: "desktopicon"; Description: "创建桌面快捷方式"; GroupDescription: "附加任务:"; Flags: checkedonce

[Files]
; 整个便携目录（exe + payload）原样装进去：不做任何改名/裁剪，
; 这样"安装版"和"便携版"是同一份素材，出了问题只查一处。
Source: "{#SrcDir}\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs createallsubdirs

[Icons]
Name: "{group}\AutoAgent云控台"; Filename: "{app}\AutoAgent云控台.exe"
Name: "{group}\卸载 AutoAgent云控台"; Filename: "{uninstallexe}"
Name: "{autodesktop}\AutoAgent云控台"; Filename: "{app}\AutoAgent云控台.exe"; Tasks: desktopicon

[Run]
; 装完直接启动（静默安装时不启动，方便自检/自动化）
Filename: "{app}\AutoAgent云控台.exe"; Description: "立即运行 AutoAgent云控台"; Flags: nowait postinstall skipifsilent

[UninstallDelete]
; 运行时可能生成日志/缓存，卸载时一并清掉
Type: filesandordirs; Name: "{app}\logs"
