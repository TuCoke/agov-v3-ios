module sdktest

go 1.25.0

require github.com/TuCoke/agov-sdk v0.1.0

// 本地开发指向真身 SDK；用 agov build -real 时会被改写。
replace github.com/TuCoke/agov-sdk => ../../go
