module app

go 1.25.0

require (
	github.com/Dasongzi1366/AutoGo v0.0.0-00010101000000-000000000000
	github.com/gorilla/websocket v1.5.1
)

require golang.org/x/net v0.17.0 // indirect

// AutoGo SDK 随工程内置(含 core 桩,真实实现由 com.auto.go 运行时提供)
replace github.com/Dasongzi1366/AutoGo => ./AutoGo
