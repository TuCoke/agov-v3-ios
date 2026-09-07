// 本地版:控制台 exe 自带后端 —— 一个 exe 装下前端 + Go 服务端 + SQLite。
//
// 【要解决的事】原来本地包里有两个 exe(控制台 + localserver.exe)还得点 bat 先起服务端,
// 用户嫌乱。现在:Go 服务端二进制在【编译期】被 include_bytes! 嵌进这个控制台 exe,
// 启动时自解压到 data\localserver.exe 再拉起(无窗口),关窗口时收掉。用户只见一个 exe。
//
// 【门控 = Cargo feature "local-server"】。只有 build-portable.ps1 -Local 才开这个 feature,
// build.rs 会把 server\autogov-server.exe 拷进 OUT_DIR 供 include_bytes! 取。
// 在线版【不开】这个 feature → server_bytes() 返回 None → start() 整段跳过,
// 二进制里不含服务端字节、不增体积、行为一个字节不变(也从不碰 server 的 Go 源码)。
//
// 【只桌面端】。安卓端 webview 里跑不了本地服务端,整个 flash 模块本就 #[cfg(desktop)]。

use std::path::{Path, PathBuf};
use std::process::Child;
use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::Mutex;

/// 我们拉起来的那个服务端子进程。关窗口时要收掉(见 stop),不然它变成孤儿常驻、占着 :9091。
static CHILD: Mutex<Option<Child>> = Mutex::new(None);
/// 退出标记:窗口在服务端还没起好时就被关掉(启动头 1 秒内),别再把孤儿 spawn 出来。
static STOPPING: AtomicBool = AtomicBool::new(false);

/// 端口和 store.ts 的默认值一致(127.0.0.1:9091)。改一处要一起改。
const PORT: u16 = 9091;

// 嵌进 exe 的 Go 服务端二进制。只有开了 local-server feature 才真的嵌;
// 否则是 None —— 在线版就是这条,start() 直接返回。
#[cfg(feature = "local-server")]
static SERVER_BIN: &[u8] = include_bytes!(concat!(env!("OUT_DIR"), "/localserver.exe"));

#[cfg(feature = "local-server")]
fn server_bytes() -> Option<&'static [u8]> {
    Some(SERVER_BIN)
}
#[cfg(not(feature = "local-server"))]
fn server_bytes() -> Option<&'static [u8]> {
    None
}

/// 若这是本地包,拉起内嵌 SQLite 服务端。
///
/// 全程放【后台线程】:自解压 ~几十 MB + adb devices 要一点时间,不能占住 setup()
/// 让窗口迟迟不弹。服务端起好前控制台 WS 会每 1.5s 自动重连(见 store.ts 的 connect),
/// 所以不需要等它 —— 窗口先弹,连接自己接上。
pub fn start(app: &tauri::AppHandle) {
    if server_bytes().is_none() {
        return; // 不是本地包(在线版)→ 什么都不做
    }
    let app = app.clone();
    std::thread::spawn(move || start_blocking(&app));
}

fn start_blocking(app: &tauri::AppHandle) {
    let Some(bytes) = server_bytes() else { return };
    // 落脚点:exe 同目录的 data\(SQLite 库 + flows/素材/token.key + 解出来的服务端 + 日志)。
    let Some(dir) = std::env::current_exe().ok().and_then(|p| p.parent().map(Path::to_path_buf)) else {
        return;
    };
    let data = dir.join("data");
    let _ = std::fs::create_dir_all(&data);
    let db = data.join("autogov.db");
    let srv = data.join("localserver.exe");

    // 把嵌进 exe 的服务端二进制解出来。内容变了才重写(热更新/换版本后自动刷新);
    // 大小相等就当没变(省得每次开机重写几十 MB)。写不进去(多半是上次的孤儿实例
    // 还占着这个文件)就沿用磁盘上那份 —— 它服务的是同一个库,连上去照样能用。
    if needs_write(&srv, bytes) {
        let _ = std::fs::remove_file(&srv);
        let _ = std::fs::write(&srv, bytes);
    }
    if !srv.is_file() {
        return; // 既没解出来、磁盘上也没有 —— 放弃(控制台会一直重连,等下次)
    }

    if STOPPING.load(Ordering::SeqCst) {
        return; // 窗口已经关了,别再起
    }
    {
        let mut guard = CHILD.lock().unwrap();
        if guard.is_some() {
            return; // 已经起过了(防重入)
        }
        let mut cmd = std::process::Command::new(&srv);
        cmd.current_dir(&dir)
            .args(["-addr", &format!(":{PORT}")])
            // store.Open 按 file: 前缀选 SQLite 后端(见 server/store/store.go)。
            .env("AUTOGO_MYSQL_DSN", format!("file:{}", db.display()))
            // flows / 素材 / token.key 落这。
            .env("AUTOGO_DATA_DIR", &data)
            // 不设 STRICT = 空 token 匿名进首个租户(本地自用单租户)。
            .env_remove("AUTOGO_STRICT");
        // 无窗口 + 日志落文件:用户看不到黑窗(正是要消掉的),排障看 data\localserver.log。
        if let Ok(f) = std::fs::File::create(data.join("localserver.log")) {
            if let Ok(f2) = f.try_clone() {
                cmd.stdout(std::process::Stdio::from(f)).stderr(std::process::Stdio::from(f2));
            }
        }
        #[cfg(windows)]
        {
            use std::os::windows::process::CommandExt;
            cmd.creation_flags(super::adb::CREATE_NO_WINDOW);
        }
        match cmd.spawn() {
            Ok(child) => *guard = Some(child),
            // 起不来多半是 :9091 被上次没退干净的实例占着 —— 那个实例服务同一个库,
            // 控制台连上去照样能用,不拦启动。
            Err(_) => {}
        }
    }

    // adb reverse:让已连的 USB 手机 / 模拟器的 127.0.0.1:9091 打到本机服务端。
    // 只在启动这一下做(和原 run-local.ps1 一致);之后插进来的用「装机 → 重扫」。
    if let Ok(a) = super::adb_from_app(app) {
        a.start_server();
        for d in a.devices(&[]) {
            if d.state == "device" {
                let _ = a.reverse(&d.serial, PORT);
            }
        }
    }
}

/// 磁盘上那份和要嵌入的字节是否不一致(缺失或大小不同)。
fn needs_write(path: &PathBuf, bytes: &[u8]) -> bool {
    match std::fs::metadata(path) {
        Ok(m) => m.len() != bytes.len() as u64,
        Err(_) => true,
    }
}

/// 关窗口时收掉内嵌服务端(在退出事件里调,见 lib.rs 的 RunEvent::Exit)。
pub fn stop() {
    STOPPING.store(true, Ordering::SeqCst);
    if let Some(mut child) = CHILD.lock().unwrap().take() {
        let _ = child.kill();
        let _ = child.wait();
    }
}
