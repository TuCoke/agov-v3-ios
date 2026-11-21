//! AutoAgent SDK 文档插件的代码部分。
//!
//! 面板本身是声明式 web 视图（web/index.html），不需要代码；
//! 这个 wasm 组件只负责：激活时记一条日志、声明插件实体，
//! 以及（以后）提供「构建到设备」的运行配置。

use openidea_plugin::{Context, Error, Invocation, LogLevel, Plugin, host, register_plugin};

#[derive(Default)]
struct AgovDocs;

impl Plugin for AgovDocs {
    fn activate(&mut self, ctx: &Context) -> Result<(), Error> {
        let _ = host::log(
            LogLevel::Info,
            &format!("agov-docs {} activated", ctx.plugin_version),
        );
        Ok(())
    }

    fn deactivate(&mut self) {
        let _ = host::log(LogLevel::Info, "agov-docs deactivated");
    }

    fn run_command(
        &mut self,
        _id: &str,
        _ctx: &Invocation,
        _arg: Option<&str>,
    ) -> Result<Option<String>, Error> {
        Ok(None)
    }
}

register_plugin!(AgovDocs);
