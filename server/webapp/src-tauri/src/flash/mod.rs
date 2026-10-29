// 烧录(装机)能力:把 APK、内核、模型推进手机并拉起来。
//
// 【只在桌面端编译】。安卓端的 webview 里没有 adb,也不该背着 300MB 素材 ——
// 所以整个模块挂在 #[cfg(desktop)] 下面,手机版连编都不编。
//
// 和控制台是同一个程序里的两块:控制台负责"装好之后管它们",
// 这里负责"把它们装出来"。合在一个壳里是因为这两件事本来就是同一个人做的,
// 分成两个程序只会让人问"我该开哪个"。

pub mod adb;
pub mod fs;
pub mod localsrv;
pub mod net;
pub mod payload;

use std::path::PathBuf;
use std::sync::Mutex;

use tauri::{Emitter, Manager};

/// 设备上的落脚点。免 root 时这是唯一确定可写、可执行的目录。
const TMP: &str = "/data/local/tmp";

#[derive(Default)]
pub struct Flash {
    payload: Mutex<Option<payload::Payload>>,
    /// 登录态。装机【先登录再装】,而不是让人去粘一长串卡密 ——
    /// 卡密是给机器用的,人记得住的是账号密码。
    session: Mutex<Option<net::Session>>,
}

#[derive(serde::Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Probe {
    ready: bool,
    /// 素材根目录,给"包不完整"时的提示用
    root: String,
    missing: Vec<String>,
    abis: Vec<String>,
    lan_ip: String,
}

/// 进度事件。前端只管按 level 显示,不解析文本。
#[derive(Clone, serde::Serialize)]
struct Progress {
    /// 【必须带序列号】。一次装多台时,不带的话所有设备的日志会混成一锅,
    /// 出错了根本看不出是哪台 —— 而多台正是最需要看清楚的场景。
    serial: String,
    step: u32,
    total: u32,
    text: String,
    level: &'static str, // info | ok | warn | err
}

fn emit(app: &tauri::AppHandle, serial: &str, step: u32, level: &'static str, text: impl Into<String>) {
    let _ = app.emit(
        "install:progress",
        Progress {
            serial: serial.to_string(),
            step,
            total: 5,
            text: text.into(),
            level,
        },
    );
}

/// 找一个能让手机连上来的本机地址。
///
/// 【不能直接取第一个 IPv4】:那往往是虚拟网卡 —— 198.18.x(Clash/TUN)、
/// 172.17~20.x(Docker/WSL)、192.168.56.x(VirtualBox)。实测取到过 198.18.0.1,
/// 手机连它必然连不上。所以按真实局域网网段排序挑。
pub fn lan_ip() -> String {
    use std::net::Ipv4Addr;
    let mut cmd = std::process::Command::new("ipconfig");
    #[cfg(windows)]
    {
        use std::os::windows::process::CommandExt;
        cmd.creation_flags(adb::CREATE_NO_WINDOW);
    }
    let out = cmd
        .output()
        .map(|o| String::from_utf8_lossy(&o.stdout).to_string())
        .unwrap_or_default();

    let mut found: Vec<Ipv4Addr> = out
        .split(|c: char| !(c.is_ascii_digit() || c == '.'))
        .filter_map(|t| t.parse::<Ipv4Addr>().ok())
        .filter(|ip| {
            let o = ip.octets();
            !ip.is_loopback()
                && !ip.is_unspecified()
                && o[3] != 0
                && o[3] != 255
                && !(o[0] == 198 && o[1] == 18)                 // Clash/TUN
                && !(o[0] == 172 && (17..=20).contains(&o[1]))  // Docker/WSL
                && !(o[0] == 192 && o[1] == 168 && o[2] == 56)  // VirtualBox
        })
        .collect();

    found.sort_by_key(|ip| {
        let o = ip.octets();
        match (o[0], o[1]) {
            (192, 168) => 0,
            (10, _) => 1,
            (172, _) => 2,
            _ => 3,
        }
    });
    found.first().map(|ip| ip.to_string()).unwrap_or_default()
}

fn payload_of(app: &tauri::AppHandle) -> Option<payload::Payload> {
    let res = app.path().resource_dir().ok();
    let exe = std::env::current_exe().ok().and_then(|p| payload::dir_of(&p));
    payload::Payload::locate(res, exe)
}

/// 把一段【会阻塞的活】挪到工作线程上跑。
///
/// 【这里的每个命令都必须走它】。Tauri 的同步命令跑在【主线程】上,
/// 而主线程就是 webview 的事件循环 —— 一个 adb push 40MB、一次 15 秒超时的
/// 网络请求,期间整个界面完全没有响应,看起来就是"点一下就卡死了"。
///
/// spawn_blocking 用的是专门跑阻塞任务的线程池,不会占住 async 运行时,
/// 也不会碰主线程。命令声明成 async fn 之后,Tauri 才会在别的线程上驱动它。
async fn offload<T, F>(f: F) -> Result<T, String>
where
    F: FnOnce() -> Result<T, String> + Send + 'static,
    T: Send + 'static,
{
    tauri::async_runtime::spawn_blocking(f)
        .await
        .map_err(|e| format!("任务异常退出: {e}"))?
}

#[tauri::command]
pub async fn flash_probe(app: tauri::AppHandle) -> Probe {
    // 探测要跑 ipconfig、还要遍历目录,虽然快但一样不该占主线程
    offload(move || Ok(probe_blocking(&app))).await.unwrap_or(Probe {
        ready: false,
        root: String::new(),
        missing: vec!["检查安装包时出错".into()],
        abis: vec![],
        lan_ip: String::new(),
    })
}

fn probe_blocking(app: &tauri::AppHandle) -> Probe {
    let state = app.state::<Flash>();
    match payload_of(app) {
        Some(p) => {
            let missing = p.missing();
            let probe = Probe {
                ready: missing.is_empty(),
                root: payload::show(&p.root),
                missing,
                abis: p.abis(),
                lan_ip: lan_ip(),
            };
            *state.payload.lock().unwrap() = Some(p);
            probe
        }
        None => Probe {
            ready: false,
            root: String::new(),
            missing: vec![
                "找不到安装素材(app.apk / agent 内核)。这个包不完整,请重新解压整个压缩包,不要只拷贝 exe。"
                    .into(),
            ],
            abis: vec![],
            lan_ip: lan_ip(),
        },
    }
}

fn adb_of(state: &Flash) -> Result<adb::Adb, String> {
    let g = state.payload.lock().unwrap();
    let p = g.as_ref().ok_or("还没检测安装包")?;
    let a = adb::Adb::new(p.adb());
    if !a.exists() {
        return Err(format!("包里缺 adb:{}", a.path().display()));
    }
    Ok(a)
}

/// 从随包 adb 建一个 Adb,【不依赖装机流程是否跑过】—— 直接按 exe/资源目录定位素材。
/// 文件管理可能在没进过「装机」页时就打开,不能用 adb_of(它要求 payload 已被探测)。
fn adb_from_app(app: &tauri::AppHandle) -> Result<adb::Adb, String> {
    let p = payload_of(app).ok_or("找不到随包 adb(安装包不完整?只拷了 exe?)")?;
    let a = adb::Adb::new(p.adb());
    if !a.exists() {
        return Err(format!("包里缺 adb:{}", a.path().display()));
    }
    Ok(a)
}

/// app 退出时关掉随包 adb 的 server —— adb 是后台守护,不关会常驻,锁着 payload 里的 adb.exe
///(下次打包报"无法清理 payload")、还占端口。只关随包那个 adb,不碰系统里别处的 adb。
pub fn shutdown_adb(app: &tauri::AppHandle) {
    if let Ok(a) = adb_from_app(app) {
        a.kill_server();
    }
}

/// 一台设备现在装成什么样了(App 版本 / 内核版本 / 在不在跑)。
///
/// 【单独一条命令,不塞进设备列表】:查它要跑 dumpsys,几百毫秒起步,
/// 而设备列表是每 2 秒轮询的 —— 塞进去就是持续占着 adb。
/// 界面在设备出现时取一次、点刷新时再取,足够了。
#[tauri::command]
pub async fn flash_status(app: tauri::AppHandle, serial: String) -> Result<adb::Installed, String> {
    offload(move || {
        let state = app.state::<Flash>();
        let a = adb_of(&state)?;
        Ok(a.installed(&serial))
    })
    .await
}

/// 重扫:重启 adb + 敲一遍模拟器端口,然后返回设备列表。
///
/// 给"插着却检测不到"用。比普通刷新重(要杀 adb server,秒级),
/// 所以做成单独一个按钮,而不是让每 2 秒的轮询去干这件事。
#[tauri::command]
pub async fn flash_rescan(app: tauri::AppHandle) -> Result<Vec<adb::Device>, String> {
    offload(move || {
        let state = app.state::<Flash>();
        let abis = {
            let g = state.payload.lock().unwrap();
            g.as_ref().map(|p| p.abis()).unwrap_or_default()
        };
        let a = adb_of(&state)?;
        a.rescan();
        Ok(a.devices(&abis))
    })
    .await
}

#[tauri::command]
pub async fn flash_devices(app: tauri::AppHandle) -> Result<Vec<adb::Device>, String> {
    // 【这个每 2 秒就跑一次】。adb devices + 两次 getprop 要几百毫秒,
    // 放主线程上的话界面会持续一顿一顿的,而且很难联想到是设备轮询造成的。
    offload(move || {
        let state = app.state::<Flash>();
        let abis = {
            let g = state.payload.lock().unwrap();
            g.as_ref().map(|p| p.abis()).unwrap_or_default()
        };
        let a = adb_of(&state)?;
        a.start_server();
        Ok(a.devices(&abis))
    })
    .await
}

#[derive(serde::Serialize)]
#[serde(rename_all = "camelCase")]
pub struct LoginResult {
    ok: bool,
    account: serde_json::Value,
    /// 这个账号能不能自己发卡(owner 能,operator 不能)
    can_issue: bool,
    /// 会话 id。前端拿它当 bearer,控制台那边的接口和 WebSocket 都靠它。
    /// 详见 net.rs 里 Resp.session 的说明。
    session: String,
    message: String,
}

/// 用账号密码登录。
///
/// 【为什么是登录而不是粘卡密】:卡密是给机器用的凭证(32 位十六进制),
/// 人记得住的是账号密码。而且粘错卡密不会报错,只会把手机装进【别人的账号】,
/// 然后在自己的控制台里死活看不到它 —— 踩过一次,排查了很久。
#[tauri::command]
pub async fn flash_login(
    app: tauri::AppHandle,
    server: String,
    username: String,
    password: String,
) -> Result<LoginResult, String> {
    // 网络请求最长要等 15 秒超时 —— 放主线程上就是"点了登录界面直接僵住"
    offload(move || login_blocking(&app, server, username, password)).await
}

fn login_blocking(
    app: &tauri::AppHandle,
    server: String,
    username: String,
    password: String,
) -> Result<LoginResult, String> {
    let state = app.state::<Flash>();
    let s = net::Session::new(&server)?;
    let r = s.login(username.trim(), &password)?;
    if r.status == 401 {
        return Ok(LoginResult {
            ok: false,
            account: serde_json::Value::Null,
            can_issue: false,
            session: String::new(),
            message: "账号或密码不对。".into(),
        });
    }
    if r.status != 200 {
        return Ok(LoginResult {
            ok: false,
            account: serde_json::Value::Null,
            can_issue: false,
            session: String::new(),
            message: format!("登录失败,服务端返回 {}。{}", r.status, r.body.trim()),
        });
    }
    // 登录成功之后再问一次 /api/me:登录接口的返回未必带全权限点,
    // 而"能不能发卡"要靠它决定下一屏长什么样。
    let account = s.get("/api/me", "")?.json();
    let can_issue = account
        .get("perms")
        .and_then(|p| p.as_array())
        .map(|a| a.iter().any(|p| p.as_str() == Some("token:issue")))
        .unwrap_or(false);
    let sid = r.session.clone();
    *state.session.lock().unwrap() = Some(s);
    Ok(LoginResult {
        ok: true,
        account,
        can_issue,
        session: sid,
        message: String::new(),
    })
}

/// 发卡这件事【放在前端做】:CORS 通了之后前端直接调 /api/tokens 就行,
/// 用的就是当前登录身份 —— 在这里再维护一套会话是重复的。

#[tauri::command]
pub async fn flash_install(
    app: tauri::AppHandle,
    serial: String,
    server: String,
    token: String,
    retry_after_usb_install: bool,
    // 【只推送内核】:跳过装 APK / am start / 输入法,只推内核并拉起。
    // 用于没开「USB 安装(安全设置)」的手机 —— 装 APK 那步会被 MIUI 拦
    // (INSTALL_FAILED_USER_RESTRICTED),而 agent 的 server/token 本来就走命令行、
    // 和 APK 无关,所以跳过 APK 照样能连公网(见 apkless-mode)。
    // 代价:没有 APK 的开机自启/停止勾选/日志界面 —— 内核靠 nohup 守护循环自己活。
    kernel_only: bool,
) -> Result<String, String> {
    // 【最长的一个】:装 APK + 推 40MB 文件 + 等 6 秒验证上线,整整半分钟。
    // 之前它跑在主线程上,所以一点「开始安装」整个界面就死住 ——
    // 而进度条本身就是发给界面的,界面卡住了连进度都刷不出来,
    // 用户看到的是"点了没反应",最坏的一种失败样子。
    offload(move || {
        install_blocking(&app, serial, server, token, retry_after_usb_install, kernel_only)
    })
    .await
}

fn install_blocking(
    app: &tauri::AppHandle,
    serial: String,
    server: String,
    token: String,
    retry_after_usb_install: bool,
    kernel_only: bool,
) -> Result<String, String> {
    let state = app.state::<Flash>();
    let token = token.trim().to_string();
    let ep = net::endpoints(&server)?;
    let a = adb_of(&state)?;

    // 【一次定死内核运行身份】有 root 就全程 root、没 root 就全程 shell(见 adb::has_root 注释)。
    // 之前不判 root:客户端总以 shell 起、aa.bat 有 root 走 APK、我又用 su 杀 —— 同机多 uid 混用,
    // 才有 utils.dex 读不了 / pkill 杀不动 / 挂错租户那一连串坑。这里探一次,启动与杀进程都按它走。
    let use_root = a.has_root(&serial);
    emit(&app, &serial, 1, "info",
        if use_root { "检测到 root:内核将以 root 运行(统一身份)" } else { "无 root:内核以 shell 运行(免 root)" });

    let (apk, bin, extras, kernel_ver, adbkb) = {
        let g = state.payload.lock().unwrap();
        let p = g.as_ref().ok_or("还没检测安装包")?;
        // 按设备自报的 abilist 挑,不是按主 ABI ——
        // x86_64 的机器(模拟器常见)跑我们的 x86 内核完全没问题。
        let abi = a.pick_abi(&serial, &p.abis());
        if abi.is_empty() {
            let has = a.abis(&serial).join("/");
            return Err(format!(
                "这台设备支持的架构是 {has},而这个包里只有 {} —— 请找发给你的人要完整版。",
                p.abis().join("/")
            ));
        }
        let bin = p
            .agent_bin(&abi)
            .ok_or_else(|| format!("这个包里没有 {abi} 架构的内核,请找发给你的人要完整版。"))?;
        let extras: Vec<(PathBuf, String)> = p
            .extras(&abi)
            .into_iter()
            .map(|i| (i.local, i.remote.to_string()))
            .collect();
        (p.apk(), bin, extras, p.kernel_version(&abi), p.adbkeyboard())
    };

    // 填了 127.0.0.1 的话手机根本没法连到这台电脑,除非借 adb 端口转发。
    // 自动建上,省得人对着"装完了却不在线"发懵。注意:拔线即失效。
    if server.contains("127.0.0.1") || server.contains("localhost") {
        let _ = a.reverse(&serial, 9091);
        emit(&app, &serial, 1, "warn", "已建立 USB 端口转发(拔线后失效)");
    }

    if kernel_only {
        // 只推内核:不装 APK、不写 am start。内核的 server/token 走命令行(见下面的 launch),
        // 和 APK 无关。心跳目录 APK 装了才会自动建 —— 这里没有 APK,自己建一下,
        // 免得内核写心跳文件失败、手机上误显示"未运行"。
        emit(&app, &serial, 1, "info", "只推送内核模式:跳过 App 安装(适合没开 USB 安装的手机)");
        let hbdir = format!("/sdcard/Android/data/{}/files", adb::PKG);
        let _ = a.shell(&serial, &format!("mkdir -p '{hbdir}'"));
        emit(&app, &serial, 2, "ok", "跳过 App 配置(地址/卡密由内核命令行直接接收)");
    } else {
        emit(&app, &serial, 1, "info", "正在安装 App…");
        if let Err(e) = a.install(&serial, &apk) {
            if e.contains("INSTALL_FAILED_USER_RESTRICTED") && !retry_after_usb_install {
                return Err("USB_INSTALL_BLOCKED".into());
            }
            return Err(format!("App 安装失败:\n{e}"));
        }
        emit(&app, &serial, 1, "ok", "App 已安装");

        // 把地址和卡密用启动参数灌进 App(MIUI 上只有 Activity 这条路可靠)。
        // App 里配好只是为了用户能看日志、重启、开机自启 —— 内核由下一步直接拉起。
        emit(&app, &serial, 2, "info", "写入服务器地址和卡密…");
        let _ = a.shell(
            &serial,
            &format!(
                "am start -n com.autoagent/.MainActivity --es server '{}' --es token '{}'",
                ep.ws, token
            ),
        );
        emit(&app, &serial, 2, "ok", "配置已写入 App");
    }

    emit(&app, &serial, 3, "info", "推送内核和模型(约 20 秒)…");
    a.push(&serial, &bin, &format!("{TMP}/agent.bin"))?;
    for (local, remote) in &extras {
        a.push(&serial, local, &format!("{TMP}/{remote}"))?;
    }
    emit(&app, &serial, 3, "ok", format!("已推送 {} 个文件", extras.len() + 1));

    // ADBKeyBoard:自动化中文输入法(可选)。走 commitText,顽固搜索框 setText 塞不进时靠它触发联想。
    // 必须【设备上 pm install】,不能 adb install —— MIUI/HyperOS 拦 adb 发起的安装
    // (INSTALL_FAILED_USER_RESTRICTED);-i com.android.shell 绕过。A14 实测通。
    // 只装 + enable,【不设默认】—— 它没可见键盘,设成默认人就打不了字了(养号机要人登录/验证码)。
    // agent 用时临时切过去、用完切回(见 agent/motion/ime.go)。缺失或装失败自动退回桥,不拦装机。
    if let Some(kb) = &adbkb {
        if kernel_only {
            // 只推内核模式不装任何 App(输入法也是 App)。缺了它 agent 自动退回桥输入。
            emit(&app, &serial, 3, "info", "只推内核:跳过自动化输入法安装");
        } else {
        let ok = a
            .push(&serial, kb, &format!("{TMP}/ADBKeyboard.apk"))
            .and_then(|_| {
                a.shell(
                    &serial,
                    &format!("pm install -r -i com.android.shell {TMP}/ADBKeyboard.apk"),
                )
            });
        if ok.is_ok() {
            let _ = a.shell(&serial, "ime enable com.android.adbkeyboard/.AdbIME");
            emit(&app, &serial, 3, "ok", "已装自动化输入法(ADBKeyBoard,用时切换)");
        }
        }
    }

    emit(&app, &serial, 4, "info", "启动内核…");
    a.shell(&serial, &format!("chmod 755 {TMP}/agent.bin"))?;

    // 【给内核打上版本号】。
    //
    // version 文件原来只有【热更新】那条路会写(服务端推包时带过来),
    // 而首次装机是直接 push agent.bin —— 槽和 version 都没建。后果:
    //   1. 手机上显示"内核 未标版本"
    //   2. 以后热更新想"比版本决定要不要更新"时没有基准
    // 路径要和 agent 的 selfupdate 完全一致:active 指针 + slot_<a|b>/version。
    if !kernel_ver.is_empty() {
        let _ = a.shell(
            &serial,
            &format!(
                "mkdir -p {TMP}/slot_a && echo -n '{kernel_ver}' > {TMP}/slot_a/version \
                 && echo -n a > {TMP}/active"
            ),
        );
        emit(&app, &serial, 4, "info", format!("内核版本 {kernel_ver}"));
    }

    // 【先把旧 agent + 所有看护循环彻底清掉,新的才能拿到单例锁(抽象 socket @autogov1-agent)】。
    //
    // 旧写法只 `pkill -f agent.bin`,是 adb shell(uid 2000)身份。
    // 但设备一旦被 root 激活过 / 自更新到 slot_a,旧 agent 是【root】——shell 杀不动 root 进程,
    // 旧 agent 赖着占锁 → 新 agent bind 失败退 rc=3 → 看护判 "another agent holds the lock" →
    // 新卡密的 agent 永远起不来,设备一直挂在【旧卡密】的租户下,新控制台里死活不显示。踩过。
    //
    // 修:优先用 root 杀(能杀 root 旧 agent),再用 shell 兜底;-9 连看护 sh 循环一起清
    // (它们 cmdline 里也含 agent.bin,会被 -f 匹配到,不清就每次装机叠一个、都在抢锁)。
    //
    // 【补:把脱机版(com.gomaton.local)彻底卸掉,一台机只留云控这一个产品】。
    // 云控 agent.bin 和脱机 kernel.bin 同源、共用【同一把】单例锁 @autogov1-agent —— 脱机版先跑
    // 就把锁占死 → 云控新 agent bind 失败退 rc=3 → 看护每 5 分钟撞墙、永远起不来
    // (真机 63dfa249 踩过:ss -lxp 实锤锁被 kernel.bin 占着,pkill -x agent.bin 名字对不上杀不到)。
    // 【顺序要紧:先杀内核、再卸 APK】。kernel.bin 是 setsid detached(ppid=1)的孤儿进程,
    // 卸 APK 杀不掉它 —— 只卸不杀则孤儿内核仍占锁,只杀不卸则开机自启又抢回来;两步都做才根治、扛重启。
    let kill_all = "P='[a]gent[^ ]*\\.bin'; K='[k]ernel[^ ]*\\.bin'; \
         su -c \"pkill -9 -f \\\"$P\\\"; pkill -9 -f \\\"$K\\\"\" 2>/dev/null; \
         pkill -9 -f \"$P\" 2>/dev/null; pkill -9 -f \"$K\" 2>/dev/null; true";
    let _ = a.shell(&serial, kill_all);
    // 【杀完要确认真的没了】。进程退了,内核态释放抽象 socket 还要一点时间;
    // 抢锁失败时 agent 退 rc=3,而看护要等 5 分钟才会重试 ——
    // 装机当场看起来就是"装完了却没起来"。这里最多重试 10 次、每次 300ms。
    for _ in 0..10 {
        std::thread::sleep(std::time::Duration::from_millis(300));
        let left = a
            .shell(
                &serial,
                "su -c 'pgrep -f \"[a]gent\"' 2>/dev/null || pgrep -f \"[a]gent\" 2>/dev/null",
            )
            .unwrap_or_default();
        if left.trim().is_empty() {
            break;
        }
        let _ = a.shell(&serial, kill_all);
    }
    // 顺手清掉改名副本,免得下次又有人用它们占锁。
    // 只删 agent-*.bin / agent_*.bin 这类非规范名:agent.bin 马上被新包覆盖,.bak 是回滚用的,都不动。
    let _ = a.shell(
        &serial,
        "su -c 'rm -f /data/local/tmp/agent-*.bin /data/local/tmp/agent_*.bin' 2>/dev/null; \
         rm -f /data/local/tmp/agent-*.bin /data/local/tmp/agent_*.bin 2>/dev/null; pm uninstall com.gomaton.local 2>/dev/null; true",
    );
    // 等内核退出、内核态释放那个抽象 socket 锁,否则新进程 bind 仍 EADDRINUSE。
    std::thread::sleep(std::time::Duration::from_millis(600));
    // 脱离 adb 运行(拔线也不停)+ 看护循环(被系统杀掉后 2 秒重启)。
    // nohup ... & exit 这个写法是必须的:不 detach 的话 adb shell 一断,内核跟着死。
    // 【必须带 -heartbeat】。APK 壳是另一个 uid,看不见 shell 起的进程,
    // 它判断"agent 在不在跑"【只能】靠这个心跳文件(20 秒不更新就算死)。
    // 不传的话 agent 根本不写它 —— 于是手机上永远显示"未运行",
    // 而内核其实跑得好好的。踩过:免 root 装的机器全是这个现象。
    //
    // 路径是 APK 的外部私有目录:shell 写得进去,app 读得出来 ——
    // /data/local/tmp 是 shell 私有的,app 一个字节都读不到。
    let hb = format!("/sdcard/Android/data/{}/files/agent.alive", adb::PKG);
    let _ = a.shell(&serial, &format!("mkdir -p $(dirname {hb})"));
    // 【用绝对路径起,不要 ./agent.bin】。
    //
    // 这是"内核在跑却显示未运行"的根源:cd 之后用 ./agent.bin 起来的进程,
    // cmdline 里只有相对路径,谁都没法从进程本身判断它是不是我们那个 ——
    // 于是 APK、装机器、看护脚本各自去猜 pgrep 的匹配模式,各猜各的,
    // 错法还不一样(实测 pgrep -f 全路径永远落空)。
    // 绝对路径起之后,进程自己带着完整身份,任何一方怎么匹都对得上。
    //
    // cd 仍然要:模型文件(yolov8n.param / ocr_*.bin)是按 cwd 读的。
    // 【看护循环每轮先看一眼闸文件】。
    //
    // 闸 = APK 里那个「停止内核」勾选框写的 agent.paused(和心跳文件同目录)。
    // 不看的话就是"勾了停止却还在线":这个循环是 adb 起的、setsid 过、PPID=1,
    // 和 APK 毫无关系,读不了 APK 私有的 SharedPreferences,压根不知道用户勾了停止。
    // APK 那边 pkill 掉 agent,2 秒后它就给拉回来了(真机实测过)。
    //
    // 用 continue 不用 break:勾选框是可以取消的,守护得等在那儿随时能恢复 ——
    // break 掉的话取消勾选之后就再没人看着它了,而非 root 机器上 agent 会被 LMK 静默回收。
    let pause = format!("{}/agent.paused", hb.rsplit_once('/').map(|(d, _)| d).unwrap_or(TMP));
    // 先抬闸。之前被停过的机器重装时,agent 启动查到闸会立刻退 ——
    // 现象是"装完了却一直不上线",而日志里什么错都没有。装机本身就是"要它跑"的意思。
    //
    // 【连 .local 一起删】那个是"人在手机上亲手勾的停止"的标记(见下面的轮询)。
    // 不删的话重装完这台永远不问服务端,唤醒对它就是失效的。
    let _ = a.shell(&serial, &format!("rm -f {pause} {pause}.local"));
    // 【远程唤醒:轮询只能由这个 sh 做】。落闸之后 agent 就退出了,服务端从此
    // 够不着这台手机 —— 唯一还活着的就是这个循环,所以只能由它每 60 秒回来问一句。
    //
    // 地址烧在命令行里,和 -server/-token 同一个来源(都是装机配置)。三处别扭写法
    // 都是被 sh 逼的:URL 里不能有 &(在【解析期】就被当成后台运算符,整条命令
    // 当场断掉且毫无痕迹,所以设备 id 走路径段);判等写 x$R 是因为 curl 失败时
    // $R 为空、不加 x 就是语法错;curl 不是每个 ROM 都有,所以拿 wget 兜底。
    //
    // 【闸分两种,问法也分两种】。agent.paused.local = 人在手机上亲手勾的停止
    // (APK 勾选框)。这种时候问 .../wake/<id>/local,服务端只有在【真有人按过唤醒】
    // 时才答 run —— 单纯的"库里没记录"要答 stop,否则手机上刚勾的停止 60 秒后自己复活。
    // 同样因为不能有 &,标记走路径段而不是 &local=1。
    let wake = format!("{}/api/agent/wake", ep.api);
    // 【整条看护循环用 su -c(root)或 sh -c(shell)起】。
    //
    // 关键:重定向必须在 su【里面】—— Magisk 的 `su -c "cmd" >>log` 只回传退出码、【不回传子进程
    // stdout/stderr】(真机实测:只看到 rc,agent 日志一个字没有)。所以不能"外层 sh、内层 su 包 agent",
    // 那样 agent.log 会是空的、诊断全瞎。正解:让整条循环(agent 输出 + 看护日志 + truncate)都在
    // su 的 root sh 里跑 —— 日志一致落 agent.log(root 属主 0644,shell 仍可读),身份也一致。
    // (循环体内无单引号,所以 su -c '…' / sh -c '…' 单引号包裹都安全。)
    let runner = if use_root { "su -c" } else { "sh -c" };
    let ws = ep.ws.clone();
    let launch = format!(
        "nohup {runner} ': >{TMP}/agent.log; cd {TMP}; \
         G(){{ curl -s -m 8 $1 || wget -q -O - $1; }}; \
         WB={wake}/$(getprop ro.serialno); TK=?token={token}; \
         while true; do \
         if [ -f {pause} ]; then \
         U=$WB$TK; if [ -f {pause}.local ]; then U=$WB/local$TK; fi; \
         R=$(G $U); [ x$R = xrun ] && rm -f {pause} {pause}.local && continue; \
         sleep 60; continue; fi; \
         LD_LIBRARY_PATH={TMP} {TMP}/agent.bin -server {ws} -token {token} -heartbeat {hb} >>{TMP}/agent.log 2>&1; \
         rc=$?; \
         if [ $rc = 3 ]; then echo watchdog: another agent holds the lock, recheck in 5min >>{TMP}/agent.log; sleep 300; continue; fi; \
         echo watchdog: agent exited rc=$rc, restart in 2s >>{TMP}/agent.log; sleep 2; done' \
         </dev/null >/dev/null 2>&1 & exit"
    );
    let _ = a.shell(&serial, &launch);
    emit(&app, &serial, 4, "ok", "内核已启动");

    // 装完就报"成功"是不负责任的:地址填错、网络不通时 App 装好了、内核也跑着,
    // 但控制台里根本没有这台手机。回头查一次才算闭环。
    emit(&app, &serial, 5, "info", "确认设备是否已上线…");
    std::thread::sleep(std::time::Duration::from_secs(6));
    let probe = net::Session::new(&server)?;
    match probe.get("/api/devices", &token) {
        Ok(r) if r.status == 200 => {
            if r.body.contains(&serial) {
                emit(&app, &serial, 5, "ok", "已上线!控制台里现在能看到这台手机了");
                Ok("online".into())
            } else {
                emit(
                    &app,
                    &serial,
                    5,
                    "warn",
                    "服务端连上了,但列表里还没有这台手机 —— 内核可能还在启动,过半分钟刷新控制台再看",
                );
                Ok("pending".into())
            }
        }
        Ok(r) if r.status == 401 => {
            emit(&app, &serial, 5, "err", "服务端不认这个卡密(手机仍会不停重试)");
            Ok("bad_token".into())
        }
        Ok(r) => {
            emit(&app, &serial, 5, "warn", format!("服务端返回了 {},无法自动确认", r.status));
            Ok("unknown".into())
        }
        Err(e) => {
            emit(&app, &serial, 5, "err", e);
            Ok("offline".into())
        }
    }
}

/// --selfcheck:不开窗口,直接打印"素材找全了没"。
///
/// 打完包必须能验证【素材真的在包里】,而不是碰巧读到了开发机上的仓库 ——
/// 这种错误在自己电脑上永远发现不了,发出去才炸("在我这好好的")。
/// 顺便也是给用户的排障手段:双击没反应时,命令行加这个参数就知道缺什么。
pub fn selfcheck() -> bool {
    if !std::env::args().any(|a| a == "--selfcheck") {
        return false;
    }
    let exe = std::env::current_exe().ok();
    let dir = exe.as_deref().and_then(payload::dir_of);
    println!(
        "程序位置: {}",
        exe.as_deref().map(payload::show).unwrap_or_default()
    );
    match payload::Payload::locate(None, dir) {
        Some(p) => {
            println!("素材根目录: {}", payload::show(&p.root));
            println!("  app.apk : {}", p.apk().is_file());
            println!("  adb     : {} ({})", p.adb().is_file(), payload::show(&p.adb()));
            println!("  内核架构: {:?}", p.abis());
            let miss = p.missing();
            if miss.is_empty() {
                println!("结论: 完整,可以发出去");
            } else {
                println!("结论: 【不完整】缺 {miss:?}");
            }
        }
        None => println!("结论: 【找不到素材】—— exe 旁边应该有一个 payload 目录"),
    }
    println!("本机局域网地址: {}", lan_ip());
    true
}
