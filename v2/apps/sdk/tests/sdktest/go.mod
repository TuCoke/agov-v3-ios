module sdktest

go 1.25.0

require gomaton.dev/sdk v0.0.0

// 本地开发指向真身 SDK；用 agov build -real 时会被改写。
replace gomaton.dev/sdk => ../../../../sdk/script
