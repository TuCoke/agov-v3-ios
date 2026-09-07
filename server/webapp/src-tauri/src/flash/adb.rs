// adb 封装:找到随包携带的 adb.exe,把它的输出翻译成结构化结果。
//
// 为什么不用系统里的 adb:装机的人多半没装过 Android SDK;
// 就算装了,版本对不上还会和别的 adb server 打架(实测:v36 和 v41 互相踢掉对方的
// server,正在跑的安装当场断掉)。随包带一个,行为才是确定的。

use std::path::PathBuf;
use std::process::{Command, Output};

/// 不弹黑窗。GUI 程序里每调一次 adb 闪一个 cmd 窗口,装一台手机要闪十几次。
pub const CREATE_NO_WINDOW: u32 = 0x0800_0000;

/// 手机上那个壳的包名。
pub const PKG: &str = "com.autoagent";

/// 设备上的落脚点(和 mod.rs 的 TMP、agent 的 selfupdate.Root 是同一个)。
pub const TMP: &str = "/data/local/tmp";

/// 一台设备【当前】装成什么样。纯展示用 —— 让人在装之前就知道
/// "这台是不是已经装过了、装的是哪一版",而不是装完才发现白装一遍。
#[derive(Clone, Default, serde::Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Installed {
    /// App 装了没
    pub apk: bool,
    pub apk_version: String,
    /// 内核文件在不在
    pub kernel: bool,
    pub kernel_version: String,
    /// 内核进程在不在跑
    pub running: bool,
}

#[derive(Clone, serde::Serialize)]
#[serde(rename_all = "camelCase")]
pub struct Device {
    pub serial: String,
    /// device | unauthorized | offline —— 前两种要给出完全不同的提示
    pub state: String,
    pub model: String,
    /// 设备自报的主 ABI,给人看的
    pub abi: String,
    /// 实际要用哪个架构的内核。
    ///
    /// 【不等于主 ABI】。设备自报的主 ABI 我们不一定出对应内核,而它的 abilist 里
    /// 往往还有别的能跑的 —— 按主 ABI 精确匹配会把一大票机器误判成"不支持"。
    /// 所以拿设备自报的 abilist 逐个去 `Payload::abis()` 里找第一个我们有的:
    /// 设备的偏好顺序说话(x86_64 的机器优先拿 x86_64 内核,包里没有就退到 x86,
    /// 32 位程序在 x86_64 上照跑 —— 补 x86_64 之前雷电走的就是这条退路)。
    pub kernel_abi: String,
    /// 设备【自己】报的序列号(ro.serialno)。
    ///
    /// 和上面那个 serial 不是一回事:那个是 adb 的【通道名】,同一台机器
    /// 可以同时有 emulator-5554 和 127.0.0.1:5555 两条通道;这个才是机器身份。
    /// 去重看它,agent 装上去之后的设备 ID 也是它。
    pub hw_serial: String,
    /// 这个设备我们有没有对应的内核
    pub supported: bool,
    /// 现在装成什么样了(纯展示)。列表里不填 —— 查它要跑 dumpsys,
    /// 每 2 秒轮询一次太重;由 flash_status 单独取。
    pub installed: Option<Installed>,
}

pub struct Adb {
    exe: PathBuf,
}

impl Adb {
    pub fn new(exe: PathBuf) -> Self {
        // mac/linux 上补可执行位:zip 传过来的 adb 常常丢了 x 位(见 payload::ensure_exec)。
        super::payload::ensure_exec(&exe);
        Self { exe }
    }

    pub fn exists(&self) -> bool {
        self.exe.is_file()
    }

    pub fn path(&self) -> &PathBuf {
        &self.exe
    }

    fn run(&self, args: &[&str]) -> std::io::Result<Output> {
        let mut c = Command::new(&self.exe);
        c.args(args);
        // 隐藏窗口是 Windows 独有的;写死在这里的话 mac/Linux 桌面版直接编不过。
        #[cfg(windows)]
        {
            use std::os::windows::process::CommandExt;
            c.creation_flags(CREATE_NO_WINDOW);
        }
        c.output()
    }

    /// 执行并返回 stdout(去掉首尾空白)。失败返回错误文本。
    pub fn out(&self, args: &[&str]) -> Result<String, String> {
        let o = self.run(args).map_err(|e| format!("调用 adb 失败: {e}"))?;
        if !o.status.success() {
            let err = String::from_utf8_lossy(&o.stderr).trim().to_string();
            let out = String::from_utf8_lossy(&o.stdout).trim().to_string();
            // adb 的报错有时在 stdout(比如 install 的 Failure),两边都要看
            return Err(if err.is_empty() { out } else { err });
        }
        Ok(String::from_utf8_lossy(&o.stdout).trim().to_string())
    }

    pub fn start_server(&self) {
        let _ = self.run(&["start-server"]);
    }

    /// 关掉 adb server(app 退出清理用)。adb server 是后台守护进程,不显式关会一直常驻 ——
    /// 关了窗口 adb.exe 还锁着 payload 里的 adb.exe(下次打包报"无法清理 payload"),也白占端口。
    pub fn kill_server(&self) {
        let _ = self.run(&["kill-server"]);
    }

    /// 把 adb 彻底重来一遍,然后去敲模拟器的端口。
    ///
    /// 【"检测不到设备"绝大多数是这两种】:
    ///   1. 别的程序(模拟器自带的 adb,版本还不一样)把我们的 server 踢掉了 ——
    ///      现象是 adb devices 一片空白,而手机明明插着
    ///   2. 模拟器不走 USB,必须 adb connect 到它的端口才看得见
    /// 光重新列一遍设备解决不了这两种,所以要有这条更重的路。
    pub fn rescan(&self) {
        let _ = self.run(&["kill-server"]);
        let _ = self.run(&["start-server"]);
        // 各家模拟器的默认端口。挨个敲一遍,通了就通了,不通几十毫秒就返回。
        //   5555/5557/5559/5561 雷电多开(每多一个 +2)
        //   62001/62025/62026   夜神
        //   21503               MuMu
        //   7555                MuMu 12
        for port in [5555, 5557, 5559, 5561, 62001, 62025, 62026, 21503, 7555] {
            let addr = format!("127.0.0.1:{port}");
            let _ = self.run(&["connect", &addr]);
        }
    }

    /// 取一台设备的属性。取不到就返回空串 —— 属性缺失不该让整个流程失败。
    fn prop(&self, serial: &str, key: &str) -> String {
        self.out(&["-s", serial, "shell", "getprop", key])
            .unwrap_or_default()
            .trim()
            .to_string()
    }

    /// 这台设备能跑哪些架构,按【设备自己给的优先级】排。
    ///
    /// 例:雷电报 "x86_64,x86,arm64-v8a,armeabi-v7a,armeabi" —— 包里有 x86_64 内核就用它,
    /// 没有(比如打包时勾了 -NoX86)才退到 x86,32 位程序在 x86_64 上照跑,实测过。
    /// 老设备可能没有 abilist,退回主 ABI。
    pub fn abis(&self, serial: &str) -> Vec<String> {
        let list = self.prop(serial, "ro.product.cpu.abilist");
        let list = if list.is_empty() {
            self.prop(serial, "ro.product.cpu.abi")
        } else {
            list
        };
        list.split(',')
            .map(|s| s.trim().to_string())
            .filter(|s| !s.is_empty())
            .collect()
    }

    /// 这台设备【现在】装成什么样了。
    ///
    /// 【全部用 adb 直接问设备,不查服务端】。装机器要在"还没连上服务端"的时候
    /// 就能告诉人"这台已经装过了",而那时服务端那边什么都没有。
    ///
    /// 注意 pgrep 在这里是好使的:agent 和 adb shell 都是 shell uid,
    /// 看得见彼此的进程 —— 而 APK 是另一个 uid,所以它只能靠心跳文件判活。
    pub fn installed(&self, serial: &str) -> Installed {
        let mut st = Installed::default();

        // APK:先看装没装(pm path 最轻),装了再去问版本(dumpsys 慢)
        if !self
            .out(&["-s", serial, "shell", "pm", "path", PKG])
            .unwrap_or_default()
            .is_empty()
        {
            st.apk = true;
            let dump = self
                .out(&["-s", serial, "shell", "dumpsys", "package", PKG])
                .unwrap_or_default();
            for line in dump.lines() {
                if let Some(v) = line.trim().strip_prefix("versionName=") {
                    st.apk_version = v.trim().to_string();
                    break;
                }
            }
        }

        // 内核:文件在不在、跑没跑、版本多少
        let ls = self
            .out(&["-s", serial, "shell", "ls", "-l", "/data/local/tmp/agent.bin"])
            .unwrap_or_default();
        st.kernel = !ls.is_empty() && !ls.contains("No such file");
        if st.kernel {
            // 【用 -x 匹进程名,不能用 -f 匹全路径】。
            //
            // 启动命令是 `cd /data/local/tmp; ./agent.bin`,所以进程的 cmdline 里
            // 是【相对路径】 "./agent.bin ..." —— 拿全路径去 -f 匹配永远落空,
            // 而现象是"内核明明在跑却显示未运行"。实测:
            //   pgrep -f /data/local/tmp/agent.bin -> 空
            //   pgrep -f agent.bin                 -> 17897,17898(把看护的 sh 也算进来了)
            //   pgrep -x agent.bin                 -> 17898  ← 只有它是对的
            st.running = !self
                .out(&["-s", serial, "shell", "pgrep", "-x", "agent.bin"])
                .unwrap_or_default()
                .trim()
                .is_empty();
            // 版本写在生效槽的 version 文件里。
            // 【路径必须和 agent 的 selfupdate/slot.go 一致】:
            //   Root      = /data/local/tmp
            //   Dir(slot) = Root/slot_<a|b>        <- 是 slot_a,不是 kernels/a
            //   active 指针 = Root/active
            // 猜错路径的话这里永远读不到,显示成"未标版本",而实际上是有的。
            let slot = self
                .out(&["-s", serial, "shell", "cat", &format!("{TMP}/active")])
                .unwrap_or_default();
            let slot = slot.trim();
            // 读不到一律当 a —— 和 agent 的兜底规则保持一致
            let slot = if slot == "b" { "b" } else { "a" };
            st.kernel_version = self
                .out(&["-s", serial, "shell", "cat", &format!("{TMP}/slot_{slot}/version")])
                .unwrap_or_default()
                .trim()
                .to_string();
        }
        st
    }

    /// 从设备支持的架构里挑一个我们有内核的。挑不到返回空串。
    pub fn pick_abi(&self, serial: &str, have: &[String]) -> String {
        self.abis(serial)
            .into_iter()
            .find(|a| have.iter().any(|h| h == a))
            .unwrap_or_default()
    }

    /// 列出插着的设备。
    ///
    /// `adb devices` 的输出第一行是表头 "List of devices attached",要跳过;
    /// 之后每行是 "<serial>\t<state>"。state 不是 device 时【不去查属性】——
    /// 未授权的设备 shell 是不通的,查属性会白等好几秒。
    ///
    /// 【同一台设备会出现两次,必须去重】。模拟器既被 adb 自动发现成
    /// emulator-5554,又能被我们 connect 成 127.0.0.1:5555(Android 的约定:
    /// emulator-N 的 adb 端口就是 N+1)—— 两条通道通向同一台机器。
    /// 不去重的话,三个模拟器在界面上显示成六台,人会对同一台装两遍。
    ///
    /// 【按 ro.serialno 去重,不能用 android_id】:多开的模拟器是克隆出来的,
    /// android_id 三台完全一样(实测),拿它去重会把三台并成一台。
    pub fn devices(&self, supported_abis: &[String]) -> Vec<Device> {
        let mut list = self.devices_raw(supported_abis);

        // 同一个 serialno 只留一条。留 emulator-N 那条:它是 adb 自动发现的,
        // 重启 adb server 之后还在;而 127.0.0.1:N 那条要重新 connect 才回来。
        list.sort_by_key(|d| !d.serial.starts_with("emulator-"));
        let mut seen = std::collections::HashSet::new();
        list.retain(|d| {
            // 拿不到 serialno 的(未授权/离线)一律保留 —— 它们本来就要显示出来提示用户
            d.hw_serial.is_empty() || seen.insert(d.hw_serial.clone())
        });
        list
    }

    fn devices_raw(&self, supported_abis: &[String]) -> Vec<Device> {
        let raw = match self.out(&["devices"]) {
            Ok(s) => s,
            Err(_) => return vec![],
        };
        raw.lines()
            .skip(1)
            .filter_map(|line| {
                let mut it = line.split_whitespace();
                let serial = it.next()?.to_string();
                let state = it.next()?.to_string();
                if serial.is_empty() {
                    return None;
                }
                let (model, abi, kernel_abi, hw_serial) = if state == "device" {
                    (
                        self.prop(&serial, "ro.product.model"),
                        self.prop(&serial, "ro.product.cpu.abi"),
                        self.pick_abi(&serial, supported_abis),
                        // 设备【自己】的序列号。adb 那个是"通道名",同一台可以有两个;
                        // 这个才是机器身份 —— 去重和"装出来是同一台"都看它。
                        self.prop(&serial, "ro.serialno"),
                    )
                } else {
                    (String::new(), String::new(), String::new(), String::new())
                };
                let supported = state == "device" && !kernel_abi.is_empty();
                Some(Device {
                    serial,
                    state,
                    model,
                    abi,
                    kernel_abi,
                    hw_serial,
                    supported,
                    installed: None,
                })
            })
            .collect()
    }

    pub fn push(&self, serial: &str, local: &std::path::Path, remote: &str) -> Result<(), String> {
        let local = local.to_string_lossy().to_string();
        self.out(&["-s", serial, "push", &local, remote])
            .map(|_| ())
            .map_err(|e| format!("推送 {remote} 失败: {e}"))
    }

    pub fn shell(&self, serial: &str, cmd: &str) -> Result<String, String> {
        self.out(&["-s", serial, "shell", cmd])
    }

    /// 这台设备有没有可用的 root(Magisk/su)。
    ///
    /// 【为什么要探】内核的运行身份必须【一次定死、全程一致】:有 root 就永远以 root 起、
    /// 以 root 杀、文件 root 属主;没 root 就永远 shell。混着来(一会 root 一会 shell)会导致
    /// 一个 uid 建的文件/进程另一个 uid 读不了、杀不掉 —— utils.dex 权限、pkill 杀不动、
    /// 设备挂错租户等一连串问题都是这个总病根。见 flash-pkill-root-bug / utils-bridge-lifecycle。
    pub fn has_root(&self, serial: &str) -> bool {
        matches!(self.shell(serial, "su -c id 2>/dev/null"), Ok(out) if out.contains("uid=0"))
    }

    /// 从设备拉一个文件/目录到本地目录。remote 是设备上的绝对路径,local_dir 是本地目录 ——
    /// adb pull 会把文件放进这个目录、保留原文件名。
    pub fn pull(&self, serial: &str, remote: &str, local_dir: &std::path::Path) -> Result<(), String> {
        let local = local_dir.to_string_lossy().to_string();
        self.out(&["-s", serial, "pull", remote, &local])
            .map(|_| ())
            .map_err(|e| format!("拉取 {remote} 失败: {e}"))
    }

    /// USB 端口转发。填 127.0.0.1 时手机得靠它才能连到这台电脑;拔线即失效。
    pub fn reverse(&self, serial: &str, port: u16) -> Result<(), String> {
        let spec = format!("tcp:{port}");
        self.out(&["-s", serial, "reverse", &spec, &spec]).map(|_| ())
    }

    /// 装 APK。返回 Err 时把 adb 原文带出来 —— 上层要靠里面的
    /// INSTALL_FAILED_USER_RESTRICTED 之类的关键字给出对症的提示。
    pub fn install(&self, serial: &str, apk: &std::path::Path) -> Result<(), String> {
        let apk = apk.to_string_lossy().to_string();
        let o = self
            .run(&["-s", serial, "install", "-r", &apk])
            .map_err(|e| format!("调用 adb 失败: {e}"))?;
        let text = format!(
            "{}{}",
            String::from_utf8_lossy(&o.stdout),
            String::from_utf8_lossy(&o.stderr)
        );
        // adb install 即使失败也常常返回 0,只在输出里写 Failure —— 只看退出码会误判成功
        if o.status.success() && !text.contains("Failure") {
            Ok(())
        } else {
            Err(text.trim().to_string())
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::path::PathBuf;

    /// 拿随包的 adb —— 【和产品代码走同一条定位逻辑】,不写死路径。
    ///
    /// 写死绝对路径的话,测试只在我这台机器上有意义:别人 clone 下来跑,
    /// 它会一路"跳过"然后显示通过 —— 比直接失败更糟,因为看起来是绿的。
    fn bundled() -> Option<Adb> {
        use crate::flash::payload::{dir_of, Payload};
        let exe = std::env::current_exe().ok()?;
        let dir = dir_of(&exe)?;
        // 测试可执行文件在 target/debug/deps/,比真 exe 深一层,两层都试
        let p = Payload::locate(None, Some(dir.clone()))
            .or_else(|| Payload::locate(None, dir_of(&dir)))?;
        Some(Adb::new(p.adb()))
    }

    /// 插着手机时,列表要能认出型号和架构;没插时要返回空而不是报错
    /// (界面上"等待手机"这一屏就靠它,报错会变成一个吓人的弹窗)。
    #[test]
    fn lists_devices_or_returns_empty() {
        let a = match bundled() {
            Some(a) if a.exists() => a,
            // 仓库里没有 deploy-phone 素材(只 clone 了代码)时不算失败
            _ => return,
        };
        a.start_server();
        let devs = a.devices(&["arm64-v8a".to_string()]);
        for d in &devs {
            assert!(!d.serial.is_empty());
            if d.state == "device" {
                assert!(!d.abi.is_empty(), "在线设备必须能读到架构");
                // supported 看的是【能不能挑到一个我们有内核的架构】,不是主 ABI 相等。
                // 雷电报 x86_64,但它的 abilist 里也有 arm64-v8a(ARM 转译),
                // 所以只提供 arm64 内核时它照样装得了 —— 这正是我们要的行为。
                assert_eq!(d.supported, !d.kernel_abi.is_empty());
                if d.supported {
                    assert_eq!(d.kernel_abi, "arm64-v8a", "只给了 arm64,挑出来的只能是它");
                }
                assert!(!d.hw_serial.is_empty(), "在线设备必须能读到自己的序列号(去重靠它)");
            } else {
                // 未授权/离线的设备不去查属性,查了也只是白等几秒
                assert!(d.model.is_empty() && d.abi.is_empty());
            }
        }
    }

    /// adb 路径不对时要给出错误,而不是 panic。
    #[test]
    fn missing_adb_is_an_error_not_a_panic() {
        let a = Adb::new(PathBuf::from(r"Z:\没有的\adb.exe"));
        assert!(!a.exists());
        assert!(a.out(&["devices"]).is_err());
        assert!(a.devices(&[]).is_empty());
    }
}
