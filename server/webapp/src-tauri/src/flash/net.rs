// 地址推导 + 和服务端说话(装机这条链路专用)。
//
// 【为什么装机的请求要绕到 Rust 来发】:登录要拿到会话 cookie,而 webview 里
// 那是跨站 cookie —— 明文 http 上存不住(SameSite=None 必须配 Secure)。
// 在 Rust 里发就没有这个限制,拿到会话 id 之后再交给前端当 bearer 用。
//
// 控制台自己那 30 个接口【不走这里】:服务端已经给客户端来源开了 CORS
// (见 Go 侧的 withCORS),前端直接 fetch + Authorization 头就行。

use std::time::Duration;

#[derive(Clone, serde::Serialize)]
pub struct Endpoints {
    /// agent 连的地址,如 ws://192.168.1.3:9091/agent
    pub ws: String,
    /// 接口前缀,如 http://192.168.1.3:9091
    pub api: String,
}

/// 用户填的是"服务器地址"这种人话(frpc.api-y.cn 或 192.168.1.3:9091),
/// 而 agent 要 ws 地址、登录要 http 地址。推导规则和原来的 bat 保持一致:
///   已经带协议的  -> 原样用
///   带端口的      -> 局域网,用 ws://
///   不带端口的    -> 公网域名,用 wss://(公网基本都在 https 后面)
pub fn endpoints(input: &str) -> Result<Endpoints, String> {
    let s = input.trim().trim_end_matches('/');
    if s.is_empty() {
        return Err("没填服务器地址".into());
    }
    let ws = if s.contains("://") {
        s.to_string()
    } else if s.contains(':') {
        format!("ws://{s}/agent")
    } else {
        format!("wss://{s}/agent")
    };
    let api = ws
        .replace("wss://", "https://")
        .replace("ws://", "http://")
        .trim_end_matches("/agent")
        .to_string();
    Ok(Endpoints { ws, api })
}

pub struct Resp {
    pub status: u16,
    pub body: String,
    /// 登录接口下发的会话 id(从 Set-Cookie 里取出来)。
    ///
    /// 【客户端必须拿到它】:页面跑在 tauri://localhost,访问服务端属于跨站,
    /// 而跨站 cookie 要 SameSite=None + Secure —— 明文 http 的局域网部署
    /// 根本存不住。所以把会话 id 交给前端,让它当 bearer 用
    /// (服务端的 authTenant 认这条路;WebSocket 那边走 ?token=)。
    pub session: String,
}

impl Resp {
    pub fn json(&self) -> serde_json::Value {
        serde_json::from_str(&self.body).unwrap_or(serde_json::Value::Null)
    }
}

/// 一次登录态。cookie 存在这个 client 里,后续请求自动带上。
pub struct Session {
    http: reqwest::blocking::Client,
    pub ep: Endpoints,
}

/// 连不上时给人话,而不是把 reqwest 的英文原样抛出去 ——
/// 这一层的错误几乎总是"地址填错"或"服务端没起来"。
fn friendly(api: &str, e: reqwest::Error) -> String {
    format!("连不上 {api} —— 检查地址是否正确、服务端是否在运行({e})")
}

/// 服务端的会话 cookie 名(和 Go 那边的 sessionCookie 常量一致)。
const SESSION_COOKIE: &str = "autogov_session";

/// 从响应头里挑出会话 id。取不到就返回空串 —— 不是每个响应都带它。
fn session_of(r: &reqwest::blocking::Response) -> String {
    for v in r.headers().get_all(reqwest::header::SET_COOKIE) {
        let Ok(s) = v.to_str() else { continue };
        for part in s.split(';') {
            let part = part.trim();
            if let Some(val) = part.strip_prefix(&format!("{SESSION_COOKIE}=")) {
                if !val.is_empty() {
                    return val.to_string();
                }
            }
        }
    }
    String::new()
}

impl Session {
    pub fn new(server: &str) -> Result<Self, String> {
        let ep = endpoints(server)?;
        let http = reqwest::blocking::Client::builder()
            .timeout(Duration::from_secs(15))
            .cookie_store(true)
            .build()
            .map_err(|e| format!("初始化 HTTP 客户端失败: {e}"))?;
        Ok(Self { http, ep })
    }

    pub fn login(&self, username: &str, password: &str) -> Result<Resp, String> {
        let r = self
            .http
            .post(format!("{}/api/login", self.ep.api))
            .json(&serde_json::json!({ "username": username, "password": password }))
            .send()
            .map_err(|e| friendly(&self.ep.api, e))?;
        Ok(Resp {
            status: r.status().as_u16(),
            session: session_of(&r),
            body: r.text().unwrap_or_default(),
        })
    }

    /// GET。`token` 非空时额外带上卡密(粘卡密那条路要用)。
    pub fn get(&self, path: &str, token: &str) -> Result<Resp, String> {
        let mut req = self.http.get(format!("{}{}", self.ep.api, path));
        if !token.is_empty() {
            req = req.header("Authorization", format!("Bearer {token}"));
        }
        let r = req.send().map_err(|e| friendly(&self.ep.api, e))?;
        Ok(Resp {
            status: r.status().as_u16(),
            session: session_of(&r),
            body: r.text().unwrap_or_default(),
        })
    }

}

#[cfg(test)]
mod tests {
    use super::*;

    // 域名走 wss、局域网走 ws
    #[test]
    fn domain_uses_wss_lan_uses_ws() {
        let e = endpoints("frpc.api-y.cn").unwrap();
        assert_eq!(e.ws, "wss://frpc.api-y.cn/agent");
        assert_eq!(e.api, "https://frpc.api-y.cn");

        let e = endpoints("192.168.1.3:9091").unwrap();
        assert_eq!(e.ws, "ws://192.168.1.3:9091/agent");
        assert_eq!(e.api, "http://192.168.1.3:9091");
    }

    // 已经带协议的原样用
    #[test]
    fn explicit_scheme_is_kept() {
        let e = endpoints("ws://10.0.0.2:9091/agent").unwrap();
        assert_eq!(e.ws, "ws://10.0.0.2:9091/agent");
        assert_eq!(e.api, "http://10.0.0.2:9091");
    }

    // 末尾斜杠和空格不该改变结果
    #[test]
    fn trailing_slash_and_spaces_are_ignored() {
        assert_eq!(
            endpoints("  192.168.1.3:9091/  ").unwrap().ws,
            "ws://192.168.1.3:9091/agent"
        );
    }

    /// 对着真服务端走一遍"登录 → 看权限 → 发卡 → 吊销"。
    ///
    /// 不设环境变量就跳过 —— 别人的机器上不一定有服务端在跑,
    /// 让整个测试套红着不如明确说"这条没跑"。
    ///
    ///   $env:AUTOGO_TEST_SERVER='127.0.0.1:9091'
    ///   $env:AUTOGO_TEST_USER='xxx'; $env:AUTOGO_TEST_PASS='xxx'
    ///
    /// 【会在那个账号下发一张卡再吊销】,所以指向自己的测试环境。
    #[test]
    fn login_then_issue_and_revoke_card() {
        let (srv, user, pass) = match (
            std::env::var("AUTOGO_TEST_SERVER"),
            std::env::var("AUTOGO_TEST_USER"),
            std::env::var("AUTOGO_TEST_PASS"),
        ) {
            (Ok(a), Ok(b), Ok(c)) => (a, b, c),
            _ => return,
        };
        let s = Session::new(&srv).expect("建会话失败");
        let r = s.login(&user, &pass).expect("登录请求失败");
        assert_eq!(r.status, 200, "登录被拒: {}", r.body);

        // cookie 要能自动带上:这一步不通的话,后面每个接口都是 401
        let me = s.get("/api/me", "").expect("/api/me 失败");
        assert_eq!(me.status, 200, "登录后 /api/me 仍然 {}", me.status);
        let perms = me.json();
        let can_issue = perms["perms"]
            .as_array()
            .map(|a| a.iter().any(|p| p == "token:issue"))
            .unwrap_or(false);
        if !can_issue {
            return; // 这个账号本来就不能发卡,后半段不适用
        }

        // 直接用底层 client 发:发卡这件事产品里【走前端】(CORS 通了之后
        // 前端拿当前身份直接调 /api/tokens),Session 上没必要为测试留一个 post。
        let issued = s
            .http
            .post(format!("{}/api/tokens", s.ep.api))
            .json(&serde_json::json!({ "label": "装机器自测", "days": 0, "maxDevices": 1 }))
            .send()
            .expect("发卡失败");
        assert_eq!(issued.status().as_u16(), 200, "发卡被拒");
        let body = issued.text().unwrap_or_default();
        let card = serde_json::from_str::<serde_json::Value>(&body)
            .ok()
            .and_then(|v| v["token"].as_str().map(str::to_string))
            .unwrap_or_default();
        assert!(!card.is_empty(), "发卡成功却没返回明文");

        // 新发的卡必须当场就能用来认身份 —— 这正是待会儿要烧进手机的那串
        let as_card = s.get("/api/me", &card).expect("拿卡认身份失败");
        assert_eq!(as_card.status, 200, "刚发的卡不认: {}", as_card.body);

        // 收尾:吊销,别在库里留垃圾
        let del = s
            .http
            .delete(format!("{}/api/tokens?token={}", s.ep.api, card))
            .send()
            .expect("吊销请求失败");
        assert_eq!(del.status().as_u16(), 200, "吊销失败");
    }
}
