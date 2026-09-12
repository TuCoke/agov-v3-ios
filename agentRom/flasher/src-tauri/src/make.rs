// make.rs —— 「制作系统包」后端:驱动 WSL 跑 make-rom.sh,把 >>>PHASE: / >>>OUT: / >>>ERROR: 解析成 make-event。
//
// 制作离不开 WSL(simg2img/debugfs/magiskpolicy 那套 Linux 工具,Windows 原生做不了 ext4+sepolicy 手术),
// 是【操作员这端】的功能;刷入(fastboot)才是分发给谁都能用的。

use std::io::BufRead;
use std::path::{Path, PathBuf};
use std::process::{Command, Stdio};
use std::time::{SystemTime, UNIX_EPOCH};

use tauri::{AppHandle, Emitter};

const DISTRO: &str = "agov";

#[cfg(windows)]
fn no_window(c: &mut Command) {
    use std::os::windows::process::CommandExt;
    c.creation_flags(0x0800_0000);
}
#[cfg(not(windows))]
fn no_window(_: &mut Command) {}

fn now() -> String {
    let s = SystemTime::now().duration_since(UNIX_EPOCH).map(|d| d.as_secs()).unwrap_or(0);
    format!("{:02}:{:02}:{:02}", (s / 3600 + 8) % 24, (s / 60) % 60, s % 60)
}

#[derive(Clone, serde::Serialize)]
pub struct MakeEvent {
    #[serde(rename = "type")]
    pub kind: String, // phase | log | out | done | error
    pub phase: String,
    pub level: String,
    pub text: String,
    pub at: String,
}
fn ev(kind: &str, phase: &str, level: &str, text: &str) -> MakeEvent {
    MakeEvent { kind: kind.into(), phase: phase.into(), level: level.into(), text: text.into(), at: now() }
}

// wsl.exe 自己的输出(-l -q)是 UTF-16LE;发行版里程序(wslpath 等)的输出是 UTF-8。按 NUL 交错粗判。
fn decode_wsl(b: &[u8]) -> String {
    let nul_odd = b.iter().skip(1).step_by(2).take(16).filter(|&&x| x == 0).count();
    if b.len() >= 4 && nul_odd >= 2 {
        let u: Vec<u16> = b.chunks(2).filter(|c| c.len() == 2).map(|c| u16::from_le_bytes([c[0], c[1]])).collect();
        String::from_utf16_lossy(&u)
    } else {
        String::from_utf8_lossy(b).into_owned()
    }
}

fn wsl_out(args: &[&str]) -> String {
    let mut c = Command::new("wsl.exe");
    c.args(args);
    no_window(&mut c);
    c.output().map(|o| decode_wsl(&o.stdout)).unwrap_or_default()
}

fn wsl_list() -> Vec<String> {
    wsl_out(&["-l", "-q"])
        .lines()
        .map(|s| s.trim().trim_matches('\0').to_string())
        .filter(|s| !s.is_empty())
        .collect()
}

fn wsl_check_tools() -> bool {
    wsl_out(&[
        "-d", DISTRO, "-u", "root", "--", "bash", "-lc",
        "for t in simg2img img2simg debugfs qemu-aarch64-static; do command -v $t >/dev/null || exit 1; done; echo TOOLSOK",
    ])
    .contains("TOOLSOK")
}

/// 反斜杠 → 正斜杠。【必须】:传 Windows 路径给 wsl.exe 当参数时,反斜杠会被 wsl.exe 途中吃掉
///(`E:\a\b` → 到 wslpath 变成 `E:ab`),换成正斜杠 wslpath 照样认(实测)。所有经 wsl.exe 的路径都要过它。
fn to_fwd(p: &str) -> String {
    p.replace('\\', "/")
}

/// Windows 路径 → WSL 路径(借发行版里的 wslpath)。
fn wslpath(win: &str) -> String {
    wsl_out(&["-d", DISTRO, "--", "wslpath", "-a", &to_fwd(win)]).trim().trim_matches('\0').to_string()
}

/// 找 make-rom.sh:exe 旁 rom-scripts\(分发)→ 开发机仓库 agentRom\。
fn scripts_dir() -> Option<PathBuf> {
    if let Ok(exe) = std::env::current_exe() {
        if let Some(d) = exe.parent() {
            let p = d.join("rom-scripts");
            if p.join("make-rom.sh").is_file() {
                return Some(p);
            }
        }
    }
    for c in [r"E:\Code\autogov1\agentRom"] {
        let p = Path::new(c);
        if p.join("make-rom.sh").is_file() {
            return Some(p.to_path_buf());
        }
    }
    None
}

/// 无头制作(命令行 `--make` 用):和 make_rom 同一套 WSL 调用,但同步跑、把每行写进
/// <输出目录>\make-cli.log(GUI 子系统 exe 的 stdout 到不了终端,靠日志文件看)。返回退出码。
pub fn cli_make(rom_dir: &str, payload_dir: &str, out_dir: &str, server: &str, token: &str) -> i32 {
    let sd = match scripts_dir() {
        Some(s) => s,
        None => return 2,
    };
    let script_wsl = wslpath(&sd.join("make-rom.sh").to_string_lossy());
    if script_wsl.is_empty() {
        return 2;
    }
    let _ = std::fs::create_dir_all(out_dir);
    let mut logf = std::fs::File::create(Path::new(out_dir).join("make-cli.log")).ok();
    let mut emit = |line: &str| {
        println!("{line}");
        if let Some(f) = logf.as_mut() {
            use std::io::Write;
            let _ = writeln!(f, "{line}");
        }
    };
    // 路径经 wsl.exe 前一律转正斜杠(反斜杠会被吃掉,见 to_fwd)。
    let (rom, pay, out) = (to_fwd(rom_dir), to_fwd(payload_dir), to_fwd(out_dir));
    let mut c = Command::new("wsl.exe");
    c.args([
        "-d", DISTRO, "-u", "root", "--", "bash", &script_wsl,
        &rom, &pay, &out, server, token,
    ])
    .stdout(Stdio::piped())
    .stderr(Stdio::piped());
    no_window(&mut c);
    let mut child = match c.spawn() {
        Ok(x) => x,
        Err(e) => {
            emit(&format!("启动 WSL 失败: {e}"));
            return 2;
        }
    };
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
        emit(l.trim_end());
    }
    let _ = h1.join();
    let _ = h2.join();
    match child.wait() {
        Ok(s) if s.success() => 0,
        Ok(s) => s.code().unwrap_or(1),
        Err(_) => 1,
    }
}

/// 制作环境自检:WSL 发行版在?工具齐?脚本找得到?
#[tauri::command]
pub fn make_env() -> serde_json::Value {
    let distros = wsl_list();
    let has = distros.iter().any(|d| d.eq_ignore_ascii_case(DISTRO));
    let tools = if has { wsl_check_tools() } else { false };
    let scripts = scripts_dir().is_some();
    serde_json::json!({ "distro": has, "tools": tools, "scripts": scripts, "distros": distros })
}

/// 开始制作:后台线程驱动 WSL 跑 make-rom.sh,进度经 make-event 回前端。
#[tauri::command]
pub fn make_rom(
    app: AppHandle,
    rom_dir: String,
    payload_dir: String,
    out_dir: String,
    server: String,
    token: String,
) -> Result<(), String> {
    let sd = scripts_dir().ok_or("找不到 make-rom.sh(exe 旁 rom-scripts\\ 或仓库 agentRom\\)")?;
    let script_wsl = wslpath(&sd.join("make-rom.sh").to_string_lossy());
    if script_wsl.is_empty() {
        return Err("wslpath 转换脚本路径失败 —— WSL(agov)没就绪?".into());
    }
    std::thread::spawn(move || {
        let _ = app.emit("make-event", ev("phase", "prep", "info", "开始制作…"));
        // 路径经 wsl.exe 前一律转正斜杠(反斜杠会被吃掉,见 to_fwd)。
        let (rom, pay, out) = (to_fwd(&rom_dir), to_fwd(&payload_dir), to_fwd(&out_dir));
        let mut c = Command::new("wsl.exe");
        c.args([
            "-d", DISTRO, "-u", "root", "--", "bash", &script_wsl,
            &rom, &pay, &out, &server, &token,
        ])
        .stdout(Stdio::piped())
        .stderr(Stdio::piped());
        no_window(&mut c);
        let mut child = match c.spawn() {
            Ok(x) => x,
            Err(e) => {
                let _ = app.emit("make-event", ev("error", "", "err", &format!("启动 WSL 失败: {e}")));
                return;
            }
        };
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
        for line in rx {
            let l = line.trim_end();
            if let Some(p) = l.strip_prefix(">>>PHASE:") {
                let _ = app.emit("make-event", ev("phase", p.trim(), "info", ""));
            } else if let Some(o) = l.strip_prefix(">>>OUT:") {
                let _ = app.emit("make-event", ev("out", "", "ok", o.trim()));
            } else if let Some(e) = l.strip_prefix(">>>ERROR:") {
                let _ = app.emit("make-event", ev("error", "", "err", e.trim()));
            } else if !l.trim().is_empty() {
                let _ = app.emit("make-event", ev("log", "", "info", l));
            }
        }
        let _ = h1.join();
        let _ = h2.join();
        if matches!(child.wait(), Ok(s) if s.success()) {
            let _ = app.emit("make-event", ev("done", "done", "ok", "制作完成"));
        } else {
            let _ = app.emit("make-event", ev("error", "", "err", "制作失败(见上方日志)"));
        }
    });
    Ok(())
}
