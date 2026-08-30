# binding —— cgo 绑定(我们这边,不发给用户)

和 sdk/ 同 module 路径(autogov.dev/sdk),签名一字不差,但函数体是 cgo:调 libagov.so 的导出函数。
`agov build` 时把用户 go.mod 的 `replace autogov.dev/sdk => ./sdk` 改指到本目录(临时),
NDK 编译链接 libs/<abi>/libagov.so。用户桌面永远用纯 Go 的 sdk/,这里只在编译瞬间参与。

libs/<abi>/libagov.so 由 ../sokernel 编出(复用 agent 能力)。cgo 只存在于此,不进用户 SDK。
