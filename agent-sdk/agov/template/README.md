# 用户项目模板(agov init 生成)

    myscript/
    ├── agov.toml        name/device/entry/assets/target/garble/[apk]
    ├── go.mod           require autogov.dev/sdk + replace => ./sdk
    ├── main.go          用户业务逻辑,随便写
    ├── sdk/             壳子(agov init 释放;IDE 补全;android 端 cgo 链 .so)
    ├── assets/          图/模型/icon
    └── build/<abi>/     产物(gitignore)
