// fastboot 逻辑(从 Go 版 fastboot.go 移植;两版共用同一份界面 web/index.html)。
// 枚举 fastboot 设备、取 product/unlocked、按分区刷、解析 sparse 分片进度,全程发 flash-event。

use std::io::BufRead;
use std::path::Path;
use std::process::{Command, Stdio};
use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::Arc;
use std::time::{SystemTime, UNIX_EPOCH};

use tauri::{AppHandle, Emitter};

// —— 数据模型(字段名对齐 Go 版 / 前端 JS)——

#[derive(Clone, serde::Serialize)]
pub struct Device {
    pub serial: String,
    pub product: String,
    pub unlocked: bool,
    pub model: String,
}

#[derive(Clone, Default, serde::Serialize, serde::Deserialize)]
pub struct Rom {
    pub dir: String,
    pub name: String,
    pub product: String,
    pub android: String,
    pub verity: bool,
    pub system: String,
    pub boot: String,
    pub vbmeta: String,
    pub ok: bool,
    pub warn: String,
}

#[derive(Clone, serde::Deserialize)]
#[serde(rename_all = "camelCase")]
pub struct Opts {
    pub reboot: bool,
    pub disable_vbmeta: bool,
    #[serde(default)]
    pub concurrency: usize,
}

#[derive(Clone, serde::Serialize)]
pub struct Event {
    #[serde(rename = "type")]
    pub kind: String,
    pub serial: String,
    pub phase: String,
    pub pct: i32,
    pub state: String,
    pub level: String,
    pub text: String,
    pub at: String,
}

impl Event {
    pub fn alldone() -> Self {
        Event {
            kind: "alldone".into(),
            serial: String::new(),
            phase: String::new(),
            pct: 0,
            state: String::new(),
            level: String::new(),
            text: String::new(),
            at: String::new(),
        }
    }
}

// —— 工具 ——

#[cfg(windows)]
fn no_window(c: &mut Command) {
    use std::os::windows::process::CommandExt;
    c.creation_flags(0x0800_0000); // CREATE_NO_WINDOW,别每次闪黑窗
}
#[cfg(not(windows))]
fn no_window(_: &mut Command) {}

fn now() -> String {
    let s = SystemTime::now().duration_since(UNIX_EPOCH).map(|d| d.as_secs()).unwrap_or(0);
    // +8 当东八区,给日志一个大致本地时刻(不引 chrono)
    format!("{:02}:{:02}:{:02}", (s / 3600 + 8) % 24, (s / 60) % 60, s % 60)
}

/// 找 fastboot:①同目录 tools\fastboot.exe / 同目录 ②开发机 android-sdk ③交给 PATH。
pub fn locate_fastboot() -> String {
    let name = if cfg!(windows) { "fastboot.exe" } else { "fastboot" };
    if let Ok(exe) = std::env::current_exe() {
        if let Some(dir) = exe.parent() {
            for c in [dir.join("tools").join(name), dir.join(name)] {
                if c.is_file() {
                    return c.to_string_lossy().into_owned();
                }
            }
        }
    }
    for c in [r"C:\Users\Public\android-sdk\platform-tools\fastboot.exe"] {
        if Path::new(c).is_file() {
            return c.to_string();
        }
    }
    name.to_string()
}

fn first_existing(dir: &str, names: &[&str]) -> String {
    for n in names {
        let p = Path::new(dir).join(n);
        if p.is_file() {
            return p.to_string_lossy().into_owned();
        }
    }
    String::new()
}

/// read_rom 从一个目录读定制镜像 + 可选 rom.json(机型/verity 用于刷前校验)。
pub fn read_rom(dir: &str) -> Rom {
    let mut r = Rom::default();
    if let Ok(b) = std::fs::read_to_string(Path::new(dir).join("rom.json")) {
        if let Ok(m) = serde_json::from_str::<Rom>(&b) {
            r = m;
        }
    }
    r.dir = dir.to_string();
    r.system = first_existing(dir, &["system_agov.img", "system.img"]);
    r.boot = first_existing(dir, &["boot_agov.img", "boot.img"]);
    if r.vbmeta.is_empty() {
        r.vbmeta = first_existing(dir, &["vbmeta.img"]);
    }
    if r.name.is_empty() {
        r.name = Path::new(dir).file_name().map(|s| s.to_string_lossy().into_owned()).unwrap_or_default();
    }
    if r.system.is_empty() || r.boot.is_empty() {
        r.warn = "缺 system_agov.img 或 boot_agov.img —— 先用 agentRom 做好镜像放进这个目录".into();
    } else if r.product.is_empty() {
        r.ok = true;
        r.warn = "无 rom.json/product,无法机型校验(刷前请人工确认机型一致,刷错包会变砖)".into();
    } else {
        r.ok = true;
    }
    r
}

fn run_out(fb: &str, args: &[&str]) -> String {
    let mut c = Command::new(fb);
    c.args(args);
    no_window(&mut c);
    match c.output() {
        Ok(o) => {
            let mut s = String::from_utf8_lossy(&o.stdout).into_owned();
            s.push_str(&String::from_utf8_lossy(&o.stderr));
            s
        }
        Err(_) => String::new(),
    }
}

/// 跑一条 fastboot(带 -s serial),stdout+stderr 按行喂给 on_line(进度解析靠它)。
fn run_stream(fb: &str, serial: &str, mut on_line: impl FnMut(&str), args: &[&str]) -> Result<(), String> {
    let mut c = Command::new(fb);
    c.arg("-s").arg(serial).args(args).stdout(Stdio::piped()).stderr(Stdio::piped());
    no_window(&mut c);
    let mut child = c.spawn().map_err(|e| e.to_string())?;
    let out = child.stdout.take().unwrap();
    let err = child.stderr.take().unwrap();
    let (tx, rx) = std::sync::mpsc::channel::<String>();
    let tx2 = tx.clone();
    let h1 = std::thread::spawn(move || {
        for l in std::io::BufReader::new(out).lines().map_while(Result::ok) {
            let _ = tx.send(l);
        }
    });
    let h2 = std::thread::spawn(move || {
        for l in std::io::BufReader::new(err).lines().map_while(Result::ok) {
            let _ = tx2.send(l);
        }
    });
    for l in rx {
        let t = l.trim();
        if !t.is_empty() {
            on_line(t);
        }
    }
    let _ = h1.join();
    let _ = h2.join();
    match child.wait() {
        Ok(st) if st.success() => Ok(()),
        Ok(st) => Err(format!("exit {:?}", st.code())),
        Err(e) => Err(e.to_string()),
    }
}

fn getvar(fb: &str, serial: &str, key: &str) -> String {
    let out = run_out(fb, &["-s", serial, "getvar", key]);
    let pfx = format!("{key}:");
    for ln in out.lines() {
        let ln = ln.trim();
        if let Some(rest) = ln.strip_prefix(&pfx) {
            return rest.trim().to_string();
        }
    }
    String::new()
}

/// 枚举 fastboot 模式设备 + 逐台取 product/unlocked。
pub fn devices(fb: &str) -> Vec<Device> {
    let mut c = Command::new(fb);
    c.arg("devices");
    no_window(&mut c);
    let out = c.output().map(|o| String::from_utf8_lossy(&o.stdout).into_owned()).unwrap_or_default();
    let mut v = vec![];
    for ln in out.lines() {
        let f: Vec<&str> = ln.split_whitespace().collect();
        if f.len() >= 2 && f[1] == "fastboot" {
            let serial = f[0].to_string();
            let product = getvar(fb, &serial, "product");
            let unlocked = getvar(fb, &serial, "unlocked").eq_ignore_ascii_case("yes");
            let model = product.clone();
            v.push(Device { serial, product, unlocked, model });
        }
    }
    v
}

/// 从一行里解析 "N/M"(sparse 分片进度)。
fn parse_sparse(l: &str) -> Option<(i32, i32)> {
    for tok in l.split(|c: char| !(c.is_ascii_digit() || c == '/')) {
        if let Some((a, b)) = tok.split_once('/') {
            if let (Ok(x), Ok(y)) = (a.parse::<i32>(), b.parse::<i32>()) {
                if y > 0 {
                    return Some((x, y));
                }
            }
        }
    }
    None
}

fn flash_part(
    fb: &str,
    serial: &str,
    part: &str,
    img: &str,
    on_pct: Option<&dyn Fn(i32)>,
    log: &dyn Fn(&str, &str),
) -> Result<(), String> {
    run_stream(
        fb,
        serial,
        |l| {
            log("info", l);
            if let Some(f) = on_pct {
                if l.to_lowercase().contains("sending") {
                    if let Some((cur, tot)) = parse_sparse(l) {
                        f(cur * 100 / tot);
                    }
                }
            }
        },
        &["flash", part, img],
    )
}

/// 一台设备的完整刷入流水线(校验 → vbmeta → system → boot → reboot),全程发 flash-event。
/// 参数全 owned:它跑在独立线程上。
pub fn flash_one(app: AppHandle, fb: String, d: Device, rom: Rom, opts: Opts, stop: Arc<AtomicBool>) {
    let prog = |state: &str, level: &str, text: &str, pct: i32, phase: &str| {
        let _ = app.emit(
            "flash-event",
            Event {
                kind: "progress".into(),
                serial: d.serial.clone(),
                phase: phase.into(),
                pct,
                state: state.into(),
                level: level.into(),
                text: text.into(),
                at: now(),
            },
        );
    };
    let logln = |level: &str, text: &str| {
        let _ = app.emit(
            "flash-event",
            Event {
                kind: "log".into(),
                serial: d.serial.clone(),
                phase: String::new(),
                pct: 0,
                state: String::new(),
                level: level.into(),
                text: text.into(),
                at: now(),
            },
        );
    };

    // —— 安全校验:机型一致 + BL 解锁 ——
    prog("run", "info", "校验设备…", 0, "check");
    if stop.load(Ordering::SeqCst) {
        prog("fail", "warn", "已取消", 100, "check");
        return;
    }
    if !rom.product.is_empty() && !d.product.is_empty() && !d.product.eq_ignore_ascii_case(&rom.product) {
        prog("fail", "err", &format!("机型不符:设备={} 包={},已跳过", d.product, rom.product), 100, "check");
        logln("err", "机型不符 → 拒刷(防变砖)");
        return;
    }
    if !d.unlocked {
        prog("fail", "warn", "bootloader 未解锁,已跳过 — 先解锁再重扫", 100, "check");
        logln("warn", "BL 未解锁 → 跳过");
        return;
    }

    // —— verity 开则先关 vbmeta 校验 ——
    if rom.verity && opts.disable_vbmeta {
        if rom.vbmeta.is_empty() {
            logln("warn", "verity 开但包里没有 vbmeta.img,跳过 disable(可能刷完不开机)");
        } else {
            prog("run", "info", "关 vbmeta 校验…", 5, "vbmeta");
            if run_stream(&fb, &d.serial, |l| logln("info", l),
                &["--disable-verity", "--disable-verification", "flash", "vbmeta", &rom.vbmeta]).is_err()
            {
                prog("fail", "err", "刷 vbmeta 失败", 100, "vbmeta");
                return;
            }
        }
    }

    // —— system(大、带分片进度)——
    prog("run", "info", "刷 system…", 10, "system");
    let sys_pct = |p: i32| prog("run", "info", &format!("刷 system… {}%", p), 10 + p * 70 / 100, "system");
    if flash_part(&fb, &d.serial, "system", &rom.system, Some(&sys_pct), &|lvl, t| logln(lvl, t)).is_err() {
        prog("fail", "err", "刷 system 失败(见日志)", 100, "system");
        return;
    }
    if stop.load(Ordering::SeqCst) {
        prog("fail", "warn", "已取消", 100, "system");
        return;
    }

    // —— boot ——
    prog("run", "info", "刷 boot…", 85, "boot");
    if flash_part(&fb, &d.serial, "boot", &rom.boot, None, &|lvl, t| logln(lvl, t)).is_err() {
        prog("fail", "err", "刷 boot 失败(见日志)", 100, "boot");
        return;
    }

    // —— reboot ——
    if opts.reboot {
        prog("run", "info", "重启…", 95, "reboot");
        let _ = run_stream(&fb, &d.serial, |l| logln("info", l), &["reboot"]);
    }
    let txt = if opts.reboot { "完成 · 已重启" } else { "完成" };
    prog("done", "ok", txt, 100, "done");
    logln("ok", "完成");
}
