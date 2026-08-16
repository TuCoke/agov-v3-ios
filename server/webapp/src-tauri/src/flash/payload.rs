// 安装素材(APK + 内核 + so + 模型)在哪。
//
// 三处都要找得到,因为运行形态有三种:
//   1. cargo tauri dev     —— 素材在仓库的 deploy-phone/ 下
//   2. 打包后的便携目录     —— 素材在 exe 同级的 payload/ 下
//   3. 装到 Program Files  —— 素材在 Tauri 的 resource 目录下
// 找不到就明确说"包不完整",而不是等到推文件时报一行 adb 的英文错误。

use std::path::{Path, PathBuf};

pub struct Payload {
    pub root: PathBuf,
}

/// 每种架构要推哪些文件。remote 是设备上的落点(agent 按这些固定名字找)。
pub struct Item {
    pub local: PathBuf,
    pub remote: &'static str,
}

impl Payload {
    /// 按优先级找素材根目录。
    ///
    /// 开发态那条【不数 ".." 的层数】,而是从 exe 所在目录一路往上找
    /// `<某级>/deploy-phone/app.apk`。数层数的写法一挪目录就错,
    /// 而且错了只在开发态出现(打包后反而是好的),于是很久都没人发现。
    pub fn locate(resource_dir: Option<PathBuf>, exe_dir: Option<PathBuf>) -> Option<Self> {
        let mut cands: Vec<PathBuf> = vec![];
        if let Some(d) = resource_dir {
            cands.push(d.join("payload"));
            cands.push(d);
        }
        if let Some(d) = exe_dir {
            cands.push(d.join("payload"));
            for up in d.ancestors() {
                cands.push(up.join("deploy-phone"));
            }
        }
        cands
            .into_iter()
            .map(|p| p.canonicalize().unwrap_or(p))
            .find(|p| p.join("app.apk").is_file())
            .map(|root| Self { root })
    }

    pub fn apk(&self) -> PathBuf {
        self.root.join("app.apk")
    }

    pub fn adb(&self) -> PathBuf {
        self.root.join("tools/adb/adb.exe")
    }

    /// ADBKeyBoard 输入法 apk(自动化中文输入用,可选)。装机脚本把它放在包根,
    /// 缺了不影响别的 —— 输入会退回桥(setText)。返回 None 表示这个包没带。
    pub fn adbkeyboard(&self) -> Option<PathBuf> {
        let p = self.root.join("ADBKeyboard.apk");
        p.is_file().then_some(p)
    }

    /// 这个包带了哪些架构的内核。列表是给设备列表标"支持/不支持"用的。
    pub fn abis(&self) -> Vec<String> {
        [("arm64-v8a", "agent.bin"), ("x86", "agent-386.bin")]
            .iter()
            .filter(|(abi, bin)| {
                self.root.join("agent").join(bin).is_file()
                    && self.root.join("agent/resources/libs").join(abi).is_dir()
            })
            .map(|(abi, _)| abi.to_string())
            .collect()
    }

    /// 这个包里的内核版本号。
    ///
    /// 【装机必须给内核打上版本】。version 文件原来只有【热更新】那条路会写
    /// (服务端推包时带过来),而首次装机是直接 push agent.bin —— 槽和 version
    /// 都没建。后果有两个:手机上显示"内核 未标版本";更要紧的是以后热更新
    /// 要"比较版本决定要不要更新"时没有基准,只能每次都推一遍。
    ///
    /// 版本取【内核文件的修改时间 + 大小】:同一个包装出来的机器版本一致,
    /// 换了包就变。不用 git 描述之类的,因为发出去的包不一定跟着仓库走。
    pub fn kernel_version(&self, abi: &str) -> String {
        let Some(bin) = self.agent_bin(abi) else {
            return String::new();
        };
        let Ok(m) = bin.metadata() else {
            return String::new();
        };
        let secs = m
            .modified()
            .ok()
            .and_then(|t| t.duration_since(std::time::UNIX_EPOCH).ok())
            .map(|d| d.as_secs())
            .unwrap_or(0);
        // 形如 k20260811-1329-10.6M:看得出是哪天的包、多大,一眼能对上
        format!("k{}-{:.1}M", stamp(secs), m.len() as f64 / 1_048_576.0)
    }

    pub fn agent_bin(&self, abi: &str) -> Option<PathBuf> {
        let name = match abi {
            "arm64-v8a" => "agent.bin",
            "x86" => "agent-386.bin",
            _ => return None,
        };
        let p = self.root.join("agent").join(name);
        p.is_file().then_some(p)
    }

    /// 除 agent.bin 之外要推的东西:so 和模型。
    ///
    /// 模型在设备上要改名(det.param -> ocr_det.param)—— agent 就是按这些名字读的,
    /// 名字对不上的表现是"OCR 静默不工作",不会报错。
    pub fn extras(&self, abi: &str) -> Vec<Item> {
        let libs = self.root.join("agent/resources/libs").join(abi);
        let models = self.root.join("agent/resources/models");
        let mut v = vec![];
        for so in [
            "libyolo.so",
            "libopencv_java4.so",
            "libc++_shared.so",
            "libppocr.so",
        ] {
            v.push(Item {
                local: libs.join(so),
                remote: match so {
                    "libyolo.so" => "libyolo.so",
                    "libopencv_java4.so" => "libopencv_java4.so",
                    "libc++_shared.so" => "libc++_shared.so",
                    _ => "libppocr.so",
                },
            });
        }
        for (rel, remote) in [
            ("yolo/yolov8n.param", "yolov8n.param"),
            ("yolo/yolov8n.bin", "yolov8n.bin"),
            ("ocr/det.param", "ocr_det.param"),
            ("ocr/det.bin", "ocr_det.bin"),
            ("ocr/rec.param", "ocr_rec.param"),
            ("ocr/rec.bin", "ocr_rec.bin"),
        ] {
            v.push(Item {
                local: models.join(rel),
                remote,
            });
        }
        v.retain(|i| i.local.is_file());
        v
    }

    /// 缺什么。装之前一次性说清楚,而不是推到一半才发现。
    pub fn missing(&self) -> Vec<String> {
        let mut miss = vec![];
        for (p, what) in [
            (self.apk(), "app.apk(手机 App)"),
            (self.adb(), "tools/adb/adb.exe"),
        ] {
            if !p.is_file() {
                miss.push(what.to_string());
            }
        }
        if self.abis().is_empty() {
            miss.push("agent 内核(agent/agent.bin 及配套 so)".into());
        }
        miss
    }
}

pub fn dir_of(p: &Path) -> Option<PathBuf> {
    p.parent().map(|d| d.to_path_buf())
}

/// Unix 秒 -> "20260811-1329"(本地时区无所谓,这只是个可比较的标识)。
///
/// 自己算而不是拉个时间库:只为了拼一个版本号,不值得为它加依赖。
fn stamp(secs: u64) -> String {
    let days = secs / 86_400;
    let (h, mi) = ((secs % 86_400) / 3600, (secs % 3600) / 60);
    // 从 1970-01-01 起按民用历推日期
    let (mut y, mut d) = (1970u64, days);
    loop {
        let leap = (y % 4 == 0 && y % 100 != 0) || y % 400 == 0;
        let len = if leap { 366 } else { 365 };
        if d < len {
            break;
        }
        d -= len;
        y += 1;
    }
    let leap = (y % 4 == 0 && y % 100 != 0) || y % 400 == 0;
    let ml = [31, if leap { 29 } else { 28 }, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31];
    let mut m = 0usize;
    while m < 12 && d >= ml[m] {
        d -= ml[m];
        m += 1;
    }
    format!("{y:04}{:02}{:02}-{h:02}{mi:02}", m + 1, d + 1)
}

#[cfg(test)]
mod stamp_tests {
    use super::stamp;

    /// 拿几个已知时刻对一遍。手写历法最容易在闰年和月末上翻车,
    /// 而版本号错了不会报错,只会让"哪个包装的"永远对不上。
    #[test]
    fn stamp_matches_known_instants() {
        assert_eq!(stamp(0), "19700101-0000");
        assert_eq!(stamp(86_399), "19700101-2359");
        assert_eq!(stamp(86_400), "19700102-0000");
        // 2020-02-29 是闰日,跨过它最容易错一天
        assert_eq!(stamp(1_582_934_400), "20200229-0000");
        assert_eq!(stamp(1_583_020_800), "20200301-0000");
        // 20677 天 + 62940 秒 = 2026-08-12 17:29 UTC(手算核对过)
        assert_eq!(stamp(1_786_555_740), "20260812-1729");
    }
}

/// 给人看的路径。
///
/// Windows 上 canonicalize() 会返回 `\\?\E:\...` 这种扩展长度前缀 ——
/// 路径本身没问题(那前缀正是用来支持超长路径的),但直接显示给用户
/// 会让人以为是坏路径,拿去和别的路径做字符串比较也会莫名其妙不相等。
pub fn show(p: &Path) -> String {
    let s = p.to_string_lossy();
    s.strip_prefix(r"\\?\").unwrap_or(&s).to_string()
}

#[cfg(test)]
mod tests {
    use super::*;

    /// 开发态(cargo tauri dev)必须能从 target/debug 回溯到仓库的 deploy-phone。
    /// 这条路径靠数 ".." 的层数,数错一层就是"包不完整",而且只在开发态出现 ——
    /// 打包后反而是好的,于是很容易一直没人发现。
    #[test]
    fn locates_payload_from_dev_exe_dir() {
        let exe = std::env::current_exe().expect("拿不到当前可执行文件路径");
        let dir = dir_of(&exe).expect("拿不到所在目录");
        // 测试可执行文件在 target/debug/deps/,比真正的 exe 深一层,两条候选都试
        let found = Payload::locate(None, Some(dir.clone()))
            .or_else(|| Payload::locate(None, dir_of(&dir)));
        // 仓库里【确实有】素材时,定位就必须成功 —— 否则这个测试会一路"跳过"
        // 然后显示通过,那比直接失败更糟(看起来是绿的)。
        // CARGO_MANIFEST_DIR 由 cargo 在编译时给出,不是写死的绝对路径。
        let manifest = PathBuf::from(env!("CARGO_MANIFEST_DIR"));
        let repo = manifest
            .ancestors()
            .map(|d| d.join("deploy-phone"))
            .find(|d| d.join("app.apk").is_file())
            .unwrap_or_else(|| manifest.join("deploy-phone"));
        let repo_has_payload = repo.join("app.apk").is_file();
        let p = match found {
            Some(p) => p,
            None if !repo_has_payload => return, // 只 clone 了代码,没素材,跳过
            None => panic!(
                "仓库里有 {} 却没定位到 —— 回溯的 \"..\" 层数数错了",
                repo.display()
            ),
        };
        assert!(p.apk().is_file(), "定位到了 {} 但里面没有 app.apk", p.root.display());
        assert!(p.adb().is_file(), "定位到了 {} 但里面没有 adb", p.root.display());
        assert!(!p.abis().is_empty(), "一个架构的内核都没有");
    }

    /// 只有内核和 so 都齐了才算支持这个架构。
    /// 半套(有 agent.bin 没 so)会一路装到最后一步才炸在设备上。
    #[test]
    fn abi_needs_both_kernel_and_libs() {
        let p = Payload {
            root: PathBuf::from(r"Z:\不存在的目录"),
        };
        assert!(p.abis().is_empty());
        assert!(p.agent_bin("arm64-v8a").is_none());
        assert!(p.agent_bin("mips").is_none(), "没听过的架构要直接拒绝");
    }
}
