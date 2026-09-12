// Gomaton Flasher —— 原生桌面版(Tauri):双击是个自带窗口的程序,不是浏览器。
// 界面复用 ../web/index.html(它靠 window.__TAURI__ 自动走原生 invoke 通道);
// fastboot 逻辑在 fastboot.rs。和 Go/HTTP 版共存,互不删除。
#![cfg_attr(not(debug_assertions), windows_subsystem = "windows")]

mod fastboot;
mod make;
use fastboot::{devices, flash_one, locate_fastboot, read_rom, Device, Event, Opts, Rom};

use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::{Arc, Mutex};
use tauri::{AppHandle, Emitter, State};

struct Flasher {
    fb: String,
    rom: Mutex<Rom>,
    devs: Mutex<Vec<Device>>,
    stop: Arc<AtomicBool>,
    busy: Arc<AtomicBool>,
}

#[tauri::command]
fn list_devices(state: State<Flasher>) -> serde_json::Value {
    let ds = devices(&state.fb);
    *state.devs.lock().unwrap() = ds.clone();
    let rom = state.rom.lock().unwrap().clone();
    serde_json::json!({ "rom": rom, "devices": ds, "fastboot": state.fb })
}

#[tauri::command]
fn load_rom(state: State<Flasher>, dir: String) -> Rom {
    if !std::path::Path::new(&dir).is_dir() {
        return Rom { warn: format!("目录不存在:{dir}"), ..Default::default() };
    }
    let rom = read_rom(&dir);
    *state.rom.lock().unwrap() = rom.clone();
    rom
}

#[tauri::command]
fn flash(app: AppHandle, state: State<Flasher>, serials: Vec<String>, opts: Opts) -> Result<usize, String> {
    let rom = state.rom.lock().unwrap().clone();
    if !rom.ok {
        return Err("还没选好可用的镜像包".into());
    }
    if state.busy.load(Ordering::SeqCst) {
        return Err("正在刷,别重复点".into());
    }
    let devs = state.devs.lock().unwrap().clone();
    let targets: Vec<Device> = devs.into_iter().filter(|d| serials.contains(&d.serial)).collect();
    if targets.is_empty() {
        return Err("没有选中任何设备".into());
    }
    let conc = if opts.concurrency == 0 { 3 } else { opts.concurrency };
    state.stop.store(false, Ordering::SeqCst);
    state.busy.store(true, Ordering::SeqCst);

    let fb = state.fb.clone();
    let stop = state.stop.clone();
    let busy = state.busy.clone();
    let count = targets.len();

    // 编排线程:命令立刻返回,刷机在后台跑、进度靠 flash-event 回前端。
    std::thread::spawn(move || {
        // 分批控制并发(USB 带宽)——每批 conc 台同时刷,刷完再下一批。
        for chunk in targets.chunks(conc) {
            let handles: Vec<_> = chunk
                .iter()
                .cloned()
                .map(|d| {
                    let app = app.clone();
                    let fb = fb.clone();
                    let rom = rom.clone();
                    let opts = opts.clone();
                    let stop = stop.clone();
                    std::thread::spawn(move || flash_one(app, fb, d, rom, opts, stop))
                })
                .collect();
            for h in handles {
                let _ = h.join();
            }
        }
        busy.store(false, Ordering::SeqCst);
        let _ = app.emit("flash-event", Event::alldone());
    });

    Ok(count)
}

#[tauri::command]
fn stop(state: State<Flasher>) {
    state.stop.store(true, Ordering::SeqCst);
}

fn main() {
    // 无头制作模式:gomaton-flasher.exe --make <ROM目录> <payload目录> <输出目录> [server] [token]
    // 和「制作」tab 背后同一套逻辑(make::cli_make),不开窗口,做完就退。给脚本化/CI/演示用。
    let args: Vec<String> = std::env::args().collect();
    if let Some(i) = args.iter().position(|a| a == "--make") {
        let r = &args[i + 1..];
        if r.len() < 3 {
            eprintln!("用法: --make <ROM目录> <payload目录> <输出目录> [server] [token]");
            std::process::exit(2);
        }
        let code = make::cli_make(
            &r[0], &r[1], &r[2],
            r.get(3).map(String::as_str).unwrap_or(""),
            r.get(4).map(String::as_str).unwrap_or(""),
        );
        std::process::exit(code);
    }

    tauri::Builder::default()
        .plugin(tauri_plugin_dialog::init())
        .manage(Flasher {
            fb: locate_fastboot(),
            rom: Mutex::new(Rom::default()),
            devs: Mutex::new(vec![]),
            stop: Arc::new(AtomicBool::new(false)),
            busy: Arc::new(AtomicBool::new(false)),
        })
        .invoke_handler(tauri::generate_handler![
            list_devices, load_rom, flash, stop,
            make::make_env, make::make_rom
        ])
        .run(tauri::generate_context!())
        .expect("Gomaton Flasher 启动失败");
}
