// 双栏文件管理:本地电脑 <-> 设备,走 adb(插着 USB / adb 无线才通)。
//
// 【为什么走 adb 而不是走服务端 WS】用户明确定的:传输量大,走公网/WS 太费流量;
// adb 是本机直连,快且不占服务器带宽。代价是设备必须 adb 可达(USB 或 adb tcpip)。
//
// 【为什么只在桌面端】「本地电脑」那一栏要读本机磁盘,只有 Tauri 客户端做得到;
// 网页版没有本地磁盘访问。整个模块和 flash 一样挂在 #[cfg(desktop)] 下。
//
// 设备序列号 = 控制台里的设备 ID(USB 时 adb 通道名就是 ro.serialno,两者相等)。
// 设备不 adb 可达时,adb 报 "device not found",这里翻成一句人话。

use std::collections::HashMap;
use tauri::{AppHandle, Emitter};

/// 一个目录项。size = -1 表示未知或目录(目录不显示大小)。
#[derive(Clone, serde::Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Entry {
    pub name: String,
    pub is_dir: bool,
    pub size: i64,
}

/// 列目录的结果。带上 parent,前端「上一级」直接用,不用自己算(Windows 盘符根很难算对)。
#[derive(Clone, serde::Serialize)]
#[serde(rename_all = "camelCase")]
pub struct DirList {
    pub path: String,
    pub parent: String,
    pub entries: Vec<Entry>,
}

/// 传输进度(push/pull 每个文件发一条)。前端按 name 累积成列表。
#[derive(Clone, serde::Serialize)]
#[serde(rename_all = "camelCase")]
struct FsProgress {
    name: String,
    index: u32,
    total: u32,
    done: bool,
    ok: bool,
    err: String,
}

// ── 小工具 ──────────────────────────────────────────────

/// 设备路径塞进 shell 命令时的单引号转义('  ->  '\'')。文件名带空格/特殊字符也安全。
fn dq(p: &str) -> String {
    format!("'{}'", p.replace('\'', "'\\''"))
}

/// 设备端父目录(纯字符串,不碰设备)。/a/b -> /a,/a -> /,/ -> /。
fn dev_parent(p: &str) -> String {
    let p = p.trim_end_matches('/');
    if p.is_empty() {
        return "/".into();
    }
    match p.rfind('/') {
        Some(0) | None => "/".into(),
        Some(i) => p[..i].to_string(),
    }
}

fn base_name(p: &str) -> String {
    p.replace('\\', "/")
        .trim_end_matches('/')
        .rsplit('/')
        .next()
        .unwrap_or(p)
        .to_string()
}

/// 目录在前、再按名字不分大小写。和多数文件管理器一致。
fn sort_entries(v: &mut [Entry]) {
    v.sort_by(|a, b| {
        b.is_dir
            .cmp(&a.is_dir)
            .then_with(|| a.name.to_lowercase().cmp(&b.name.to_lowercase()))
    });
}

/// 从 `ls -lA` 里尽力抠出 名字->大小。列错了就当未知(-1),不影响导航。
///
/// toybox 长格式:perms links user group size date time name。名字在第 8 段起
/// (跳过前 7 段);软链去掉 " -> target"。这只用来【补大小】,名字/是否目录由
/// `ls -1Ap` 那条权威给出 —— 所以这里解析歪了顶多某个文件不显示大小,不会点错。
fn parse_sizes(long: &str) -> HashMap<String, i64> {
    let mut m = HashMap::new();
    for line in long.lines() {
        let line = line.trim_end();
        if line.is_empty() || line.starts_with("total ") {
            continue;
        }
        let ft = line.as_bytes().first().copied().unwrap_or(b'-');
        let mut it = line.split_whitespace();
        let (_p, _l, _u, _g) = (it.next(), it.next(), it.next(), it.next());
        let size: i64 = it.next().and_then(|s| s.parse().ok()).unwrap_or(-1);
        let (_d, _t) = (it.next(), it.next());
        let rest = it.collect::<Vec<_>>().join(" ");
        if rest.is_empty() {
            continue;
        }
        let name = if ft == b'l' {
            rest.split(" -> ").next().unwrap_or(&rest).to_string()
        } else {
            rest
        };
        m.insert(name, if ft == b'd' { -1 } else { size });
    }
    m
}

/// adb 报错翻成人话:最常见的就是设备没 adb 可达。
fn friendly(e: String) -> String {
    if e.contains("not found") || e.contains("no devices") || e.contains("offline") {
        format!("设备未通过 adb 连接:{e}\n(文件传输要插着 USB,或先建立 adb 无线连接)")
    } else {
        e
    }
}

fn emit_fs(app: &AppHandle, name: &str, index: u32, total: u32, done: bool, ok: bool, err: &str) {
    let _ = app.emit(
        "fs:progress",
        FsProgress {
            name: name.to_string(),
            index,
            total,
            done,
            ok,
            err: err.to_string(),
        },
    );
}

// ── 命令:本地(Tauri 读本机磁盘)────────────────────────

/// 本地默认起点:优先桌面,退到用户目录。全用正斜杠(Windows 的 read_dir 也认)。
#[tauri::command]
pub async fn fs_local_home() -> Result<String, String> {
    super::offload(move || {
        let home = std::env::var("USERPROFILE")
            .or_else(|_| std::env::var("HOME"))
            .map_err(|_| "找不到用户目录".to_string())?;
        let desk = std::path::Path::new(&home).join("Desktop");
        let base = if desk.is_dir() {
            desk
        } else {
            std::path::PathBuf::from(&home)
        };
        Ok(base.to_string_lossy().replace('\\', "/"))
    })
    .await
}

#[tauri::command]
pub async fn fs_local_list(path: String) -> Result<DirList, String> {
    super::offload(move || {
        let p = std::path::Path::new(&path);
        let rd = std::fs::read_dir(p).map_err(|e| format!("打不开目录: {e}"))?;
        let mut entries = vec![];
        for e in rd.flatten() {
            let md = e.metadata().ok();
            let is_dir = md.as_ref().map(|m| m.is_dir()).unwrap_or(false);
            entries.push(Entry {
                name: e.file_name().to_string_lossy().to_string(),
                is_dir,
                size: if is_dir {
                    -1
                } else {
                    md.as_ref().map(|m| m.len() as i64).unwrap_or(-1)
                },
            });
        }
        sort_entries(&mut entries);
        let norm = path.replace('\\', "/");
        let parent = p
            .parent()
            .map(|x| x.to_string_lossy().replace('\\', "/"))
            .filter(|s| !s.is_empty())
            .unwrap_or_else(|| norm.clone());
        Ok(DirList { path: norm, parent, entries })
    })
    .await
}

#[tauri::command]
pub async fn fs_local_mkdir(path: String) -> Result<(), String> {
    super::offload(move || std::fs::create_dir_all(&path).map_err(|e| format!("新建文件夹失败: {e}"))).await
}

#[tauri::command]
pub async fn fs_local_rename(from: String, to: String) -> Result<(), String> {
    super::offload(move || std::fs::rename(&from, &to).map_err(|e| format!("重命名失败: {e}"))).await
}

#[tauri::command]
pub async fn fs_local_delete(paths: Vec<String>) -> Result<(), String> {
    super::offload(move || {
        for p in &paths {
            let path = std::path::Path::new(p);
            let r = if path.is_dir() {
                std::fs::remove_dir_all(path)
            } else {
                std::fs::remove_file(path)
            };
            r.map_err(|e| format!("删除 {p} 失败: {e}"))?;
        }
        Ok(())
    })
    .await
}

// ── 命令:设备(走 adb)──────────────────────────────────

/// 设备端默认目录。非 root 也一定可读写的就是 /sdcard。
#[tauri::command]
pub fn fs_device_default() -> String {
    "/sdcard".into()
}

#[tauri::command]
pub async fn fs_device_list(app: AppHandle, serial: String, path: String) -> Result<DirList, String> {
    super::offload(move || {
        let adb = super::adb_from_app(&app)?;
        // 名字 + 是否目录:权威来源。-1 每行一个、-A 含隐藏、-p 目录带 /(名字含空格也不会错行)。
        let names = adb
            .shell(&serial, &format!("ls -1Ap {}", dq(&path)))
            .map_err(friendly)?;
        if names.contains("Permission denied") {
            return Err("无权访问该目录".into());
        }
        if names.contains("No such file") || names.contains("Not a directory") {
            return Err("路径不存在或不是目录".into());
        }
        // 大小:尽力补,解析歪了不影响导航(见 parse_sizes 注释)。
        let sizes = adb
            .shell(&serial, &format!("ls -lA {}", dq(&path)))
            .map(|s| parse_sizes(&s))
            .unwrap_or_default();

        let mut entries = vec![];
        for line in names.lines() {
            let l = line.trim_end_matches('\r');
            if l.is_empty() {
                continue;
            }
            let is_dir = l.ends_with('/');
            let name = l.trim_end_matches('/').to_string();
            if name.is_empty() || name == "." || name == ".." {
                continue;
            }
            let size = if is_dir {
                -1
            } else {
                sizes.get(&name).copied().unwrap_or(-1)
            };
            entries.push(Entry { name, is_dir, size });
        }
        sort_entries(&mut entries);
        Ok(DirList {
            parent: dev_parent(&path),
            path,
            entries,
        })
    })
    .await
}

#[tauri::command]
pub async fn fs_device_mkdir(app: AppHandle, serial: String, path: String) -> Result<(), String> {
    super::offload(move || {
        let adb = super::adb_from_app(&app)?;
        let out = adb
            .shell(&serial, &format!("mkdir -p {} && echo OK", dq(&path)))
            .map_err(friendly)?;
        if out.trim().ends_with("OK") {
            Ok(())
        } else {
            Err(format!("新建文件夹失败: {}", out.trim()))
        }
    })
    .await
}

#[tauri::command]
pub async fn fs_device_rename(app: AppHandle, serial: String, from: String, to: String) -> Result<(), String> {
    super::offload(move || {
        let adb = super::adb_from_app(&app)?;
        let out = adb
            .shell(&serial, &format!("mv -f {} {} && echo OK", dq(&from), dq(&to)))
            .map_err(friendly)?;
        if out.trim().ends_with("OK") {
            Ok(())
        } else {
            Err(format!("重命名失败: {}", out.trim()))
        }
    })
    .await
}

#[tauri::command]
pub async fn fs_device_delete(app: AppHandle, serial: String, paths: Vec<String>) -> Result<(), String> {
    super::offload(move || {
        let adb = super::adb_from_app(&app)?;
        for p in &paths {
            let out = adb
                .shell(&serial, &format!("rm -rf {} && echo OK", dq(p)))
                .map_err(friendly)?;
            if !out.trim().ends_with("OK") {
                return Err(format!("删除 {p} 失败: {}", out.trim()));
            }
        }
        Ok(())
    })
    .await
}

// ── 命令:传输 ──────────────────────────────────────────

/// 本地 -> 设备。locals 是本地绝对路径列表,remote_dir 是设备目录。逐个 push,
/// 每个文件发一条 fs:progress。返回成功个数。
#[tauri::command]
pub async fn fs_push(app: AppHandle, serial: String, locals: Vec<String>, remote_dir: String) -> Result<u32, String> {
    super::offload(move || {
        let adb = super::adb_from_app(&app)?;
        let total = locals.len() as u32;
        let mut ok_n = 0u32;
        for (i, lp) in locals.iter().enumerate() {
            let name = base_name(lp);
            emit_fs(&app, &name, i as u32, total, false, false, "");
            let r = adb.push(&serial, std::path::Path::new(lp), &remote_dir);
            let ok = r.is_ok();
            if ok {
                ok_n += 1;
            }
            emit_fs(&app, &name, i as u32, total, true, ok, &r.err().map(friendly).unwrap_or_default());
        }
        Ok(ok_n)
    })
    .await
}

/// 设备 -> 本地。remotes 是设备绝对路径列表,local_dir 是本地目录。
#[tauri::command]
pub async fn fs_pull(app: AppHandle, serial: String, remotes: Vec<String>, local_dir: String) -> Result<u32, String> {
    super::offload(move || {
        let adb = super::adb_from_app(&app)?;
        let dir = std::path::PathBuf::from(&local_dir);
        let total = remotes.len() as u32;
        let mut ok_n = 0u32;
        for (i, rp) in remotes.iter().enumerate() {
            let name = base_name(rp);
            emit_fs(&app, &name, i as u32, total, false, false, "");
            let r = adb.pull(&serial, rp, &dir);
            let ok = r.is_ok();
            if ok {
                ok_n += 1;
            }
            emit_fs(&app, &name, i as u32, total, true, ok, &r.err().map(friendly).unwrap_or_default());
        }
        Ok(ok_n)
    })
    .await
}
