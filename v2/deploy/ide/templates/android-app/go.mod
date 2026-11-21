module app

go 1.25.0

require github.com/TuCoke/agov-sdk v0.1.0

// 本地 SDK（与 AutoGo 的 ./AutoGo 同一套路）：项目自带壳，不依赖网络
replace github.com/TuCoke/agov-sdk => ./sdk
