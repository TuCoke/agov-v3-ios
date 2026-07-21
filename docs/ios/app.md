# app - 应用
---
app 模块用于启动与管理应用、查询安装信息、打开链接等。脚本中的包名字段对应应用的 **Bundle Identifier**。

以下是 `app` 包中定义的 `AppInfo` 结构体及其字段说明：

| **字段名** | **类型** | **说明** |
|-----------|---------|---------|
| `PackageName` | `string` | 应用的 Bundle Identifier。 |
| `AppName` | `string` | 应用显示名称。 |
| `VersionName` | `string` | 版本号（如 CFBundleShortVersionString）。 |
| `VersionCode` | `string` | 构建号（如 CFBundleVersion）。 |
| `IsSystemApp` | `bool` | 是否为系统应用。 |

## CurrentPackage
<hr style="margin: 0;">

获取当前前台应用的 Bundle Identifier。

```go
bundleID := app.CurrentPackage()
```

## Launch
<hr style="margin: 0;">

通过 Bundle Identifier 启动应用。

- `packageName` {string} 应用 Bundle ID。

**返回** {bool} 是否启动成功。

```go
ok := app.Launch("com.apple.mobilesafari")
```

## ForceStop
<hr style="margin: 0;">

关闭指定应用（系统级终止进程）。

- `packageName` {string} 应用 Bundle ID。

```go
app.ForceStop("com.example.app")
```

## GetList
<hr style="margin: 0;">

获取已安装应用列表。

- `includeSystemApps` {bool} 是否包含系统应用。

```go
list := app.GetList(true)
for _, a := range list {
	fmt.Println(a.PackageName, a.AppName)
}
```

## GetBundlePath
<hr style="margin: 0;">

获取应用安装包(.app)路径

- `packageName` {string} 应用 Bundle ID。

```go
path := app.GetBundlePath("com.auto.go")
```

## GetDataPath
<hr style="margin: 0;">

获取应用数据目录路径

- `packageName` {string} 应用 Bundle ID。

```go
path := app.GetDataPath("com.auto.go")
```

## SelfPackage
<hr style="margin: 0;">

获取当前脚本/宿主自身的包名。

```go
pkg := app.SelfPackage()
```

## GetName
<hr style="margin: 0;">

通过 Bundle ID 获取应用显示名称。

- `packageName` {string} 应用 Bundle ID。

```go
name := app.GetName("com.tencent.xin")
```

## GetVersion
<hr style="margin: 0;">

获取应用版本号字符串。

- `packageName` {string} 应用 Bundle ID。

```go
ver := app.GetVersion("com.tencent.xin")
```

## GetIcon
<hr style="margin: 0;">

获取应用图标 PNG 二进制数据。

- `packageName` {string} 应用 Bundle ID。

**返回** {[]byte} PNG 数据。

```go
data := app.GetIcon("com.apple.mobilesafari")
```

## IsInstalled
<hr style="margin: 0;">

判断是否已安装指定应用。

- `packageName` {string} 应用 Bundle ID。

```go
if app.IsInstalled("com.example.app") {
	fmt.Println("已安装")
}
```

## Uninstall
<hr style="margin: 0;">

卸载应用。

- `packageName` {string} 应用 Bundle ID。

```go
app.Uninstall("com.example.app")
```

## Install
<hr style="margin: 0;">

安装 IPA 文件。

- `path` {string} IPA 文件路径。

```go
app.Install("/var/mobile/Documents/app.ipa")
```

## Clear
<hr style="margin: 0;">

清除应用数据。

- `packageName` {string} 应用 Bundle ID。

```go
app.Clear("com.example.app")
```

## OpenUrl
<hr style="margin: 0;">

使用系统默认方式打开 URL。若未带 `http://` 或 `https://` 前缀，会自动补上 `http://`。

- `url` {string} 网址或 URL Scheme。

```go
app.OpenUrl("https://example.com")
```
