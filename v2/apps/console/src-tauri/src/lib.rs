// 桌面/手机客户端的壳。
//
// 一个程序两块,侧栏切换:
//   控制台 —— 和网页版是同一份 React 代码(不 fork),只是接口基址指向远程服务端;
//   装机   —— 内置 adb + APK + 内核,把手机烧好,只在桌面端存在。
//
// 合成一个而不是发两个程序,是因为这两件事本来就是同一个人做的 ——
// 分开发只会让人问"我该开哪个"。

// 烧录只在桌面端:安卓 webview 里没有 adb,也不该背着 300MB 素材。
#[cfg(desktop)]
mod flash;

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    // --selfcheck 不开窗口,只打印"素材找全了没"(打完包验证 + 用户排障)
    #[cfg(desktop)]
    if flash::selfcheck() {
        return;
    }

    let builder = tauri::Builder::default().setup(|app| {
        if cfg!(debug_assertions) {
            app.handle().plugin(
                tauri_plugin_log::Builder::default()
                    .level(log::LevelFilter::Info)
                    .build(),
            )?;
        }
        // 本地包(exe 同目录有 localserver.exe):自己把 SQLite 服务端拉起来 ——
        // 用户只双击这一个 exe,不用再点 bat / 盯后台黑窗。在线包没那文件,这段不触发。
        #[cfg(desktop)]
        flash::localsrv::start(app.handle());
        Ok(())
    });

    #[cfg(desktop)]
    let builder = builder
        .manage(flash::Flash::default())
        .invoke_handler(tauri::generate_handler![
            flash::flash_probe,
            flash::flash_devices,
            flash::flash_rescan,
            flash::flash_status,
            // 登录必须走 Rust:webview 里跨站 cookie 存不住,
            // 在这儿发能拿到会话 id 交给前端当 bearer 用。
            flash::flash_login,
            flash::flash_install,
            // 文件管理(双栏 · 走 adb)。本地磁盘 + 设备 adb 读写。
            flash::fs::fs_local_home,
            flash::fs::fs_local_list,
            flash::fs::fs_local_mkdir,
            flash::fs::fs_local_rename,
            flash::fs::fs_local_delete,
            flash::fs::fs_device_default,
            flash::fs::fs_device_list,
            flash::fs::fs_device_mkdir,
            flash::fs::fs_device_rename,
            flash::fs::fs_device_delete,
            flash::fs::fs_push,
            flash::fs::fs_pull,
        ]);

    builder
        .build(tauri::generate_context!())
        .expect("客户端启动失败")
        .run(|_app, _event| {
            // 退出时关掉随包 adb 的后台 server —— 否则 adb.exe 作为守护常驻,关了窗口它也不退,
            // 锁着 payload 里的 adb.exe(下次打包报"无法清理 payload")、还白占端口/资源。
            // 只在桌面端有 adb / flash 模块;手机端此分支被 cfg 掉,闭包体为空。
            #[cfg(desktop)]
            if let tauri::RunEvent::Exit = _event {
                // 本地包:收掉自带的服务端子进程(不收会变孤儿、占着 :9091)。
                flash::localsrv::stop();
                flash::shutdown_adb(_app);
            }
        });
}
