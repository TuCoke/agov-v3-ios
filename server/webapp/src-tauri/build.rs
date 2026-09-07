fn main() {
    // 本地包:把 Go 服务端二进制拷进 OUT_DIR,好让 src/flash/localsrv.rs 用
    // include_bytes! 把它嵌进控制台 exe(一个 exe 装下前后端)。
    //
    // 只有开了 local-server feature 才做(build-portable.ps1 -Local 会开 + 用 LOCALSERVER_BIN
    // 指向 server\autogov-server.exe)。在线构建不开这个 feature → 整段跳过,行为不变。
    if std::env::var("CARGO_FEATURE_LOCAL_SERVER").is_ok() {
        let out = std::env::var("OUT_DIR").expect("cargo 没给 OUT_DIR");
        let dst = std::path::Path::new(&out).join("localserver.exe");
        match std::env::var("LOCALSERVER_BIN") {
            Ok(src) if std::path::Path::new(&src).is_file() => {
                std::fs::copy(&src, &dst).expect("拷贝 localserver 二进制到 OUT_DIR 失败");
                // 源文件内容变了(重编过服务端)要重新走 build.rs,免得嵌的是旧的。
                println!("cargo:rerun-if-changed={src}");
            }
            _ => panic!(
                "开了 local-server feature 但 LOCALSERVER_BIN 没指向存在的服务端二进制。\
                 请先在 server\\ 编出 autogov-server.exe,由 build-portable.ps1 -Local 设置该环境变量。"
            ),
        }
    }
    println!("cargo:rerun-if-env-changed=CARGO_FEATURE_LOCAL_SERVER");
    println!("cargo:rerun-if-env-changed=LOCALSERVER_BIN");

    tauri_build::build()
}
