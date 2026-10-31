package localapi

// page 是本地配置页。由 agent 自己发（不是模块 webroot），所以任何管理器都能用。
//
// 【为什么是自包含的一页】手机上打开就是它，不需要外网、不需要 CDN、不需要 WebView 桥。
// 改完点保存即生效（写文件后由看护循环重启，不用重启手机）。
const page = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover">
<title>Gomaton 配置</title>
<style>
  :root{--bg:#0f1216;--card:#171c22;--line:#262d36;--fg:#e8edf2;--muted:#8b97a5;
        --accent:#3b82f6;--ok:#22c55e;--bad:#ef4444}
  *{box-sizing:border-box}
  body{margin:0;background:var(--bg);color:var(--fg);font-family:-apple-system,"Segoe UI",Roboto,"Noto Sans CJK SC","Microsoft YaHei",sans-serif;
       padding:16px 16px 40px;-webkit-tap-highlight-color:transparent}
  h1{font-size:20px;margin:4px 0 2px}
  .sub{color:var(--muted);font-size:12px;margin-bottom:16px}
  .card{background:var(--card);border:1px solid var(--line);border-radius:14px;padding:16px;margin-bottom:14px}
  .row{display:flex;align-items:center;justify-content:space-between;gap:10px}
  .dot{width:10px;height:10px;border-radius:50%;background:var(--muted);flex:0 0 auto}
  .dot.on{background:var(--ok);box-shadow:0 0 8px var(--ok)}
  .dot.off{background:var(--bad)}
  .t{font-size:15px;font-weight:600}
  .kv{color:var(--muted);font-size:12px;margin-top:8px;word-break:break-all;line-height:1.6}
  label{display:block;font-size:13px;color:var(--muted);margin:14px 0 6px}
  input{width:100%;background:#0c1015;border:1px solid var(--line);border-radius:10px;color:var(--fg);
        font-size:15px;padding:12px;outline:none}
  input:focus{border-color:var(--accent)}
  .hint{font-size:11px;color:var(--muted);margin-top:5px}
  .btns{display:flex;gap:10px;margin-top:18px}
  button{flex:1;border:0;border-radius:11px;padding:13px;font-size:15px;font-weight:600;color:#fff;background:var(--accent)}
  button.ghost{background:#232a33;color:var(--fg)}
  #toast{position:fixed;left:50%;bottom:28px;transform:translateX(-50%);background:#232a33;color:var(--fg);
         padding:10px 16px;border-radius:10px;font-size:13px;opacity:0;transition:opacity .2s;pointer-events:none}
  #toast.show{opacity:1}
</style>
</head>
<body>
<h1>Gomaton 配置</h1>
<div class="sub">填服务器地址和 token，保存后自动重启 agent（不用重启手机）</div>

<div class="card">
  <div class="row">
    <div><div class="t" id="st">检测中…</div><div class="kv" id="stk"></div></div>
    <div class="dot" id="dot"></div>
  </div>
  <div class="kv" id="info"></div>
  <div class="kv" id="last"></div>
</div>

<div class="card">
  <label>服务器地址</label>
  <input id="server" placeholder="wss://frpc.api-y.cn/agent" autocomplete="off" autocapitalize="off" spellcheck="false">
  <label>Token（卡密）</label>
  <input id="token" placeholder="粘贴你的 token；留空表示不修改" autocomplete="off" autocapitalize="off" spellcheck="false">
  <label>设备 ID（可留空）</label>
  <input id="devid" placeholder="留空则用默认命名" autocomplete="off" autocapitalize="off" spellcheck="false">
  <div class="hint">改了 token 才会覆盖；只改服务器地址时 token 可以留空。</div>
  <div class="btns">
    <button onclick="save()">保存并重启</button>
    <button class="ghost" onclick="load()">刷新状态</button>
  </div>
</div>

<div id="toast"></div>
<script>
const KEY = "__KEY__";
function toast(m){const t=document.getElementById('toast');t.textContent=m;t.className='show';
  setTimeout(()=>t.className='',1800);}
async function api(path, opt){
  opt = opt || {};
  opt.headers = Object.assign({'X-Agov-Key':KEY}, opt.headers||{});
  const r = await fetch(path, opt);
  if(!r.ok) throw new Error(await r.text());
  return r.json();
}
async function load(){
  try{
    const s = await api('/api/status');
    const dot = document.getElementById('dot');
    dot.className = 'dot ' + (s.connected ? 'on' : 'off');
    document.getElementById('st').textContent = s.connected ? '已连接' : '未连接';
    document.getElementById('stk').textContent = '内核 ' + (s.kernel || '未知') + ' · PID ' + s.pid;
    document.getElementById('info').textContent =
      '服务器: ' + (s.server || '未设置') + '\n设备 ID: ' + (s.deviceId || '默认') +
      '\nToken: ' + (s.hasToken ? ('已设置(尾号 ' + s.tokenTail + ')') : '未设置');
    document.getElementById('last').textContent = s.lastLine ? ('最近: ' + s.lastLine) : '';
    const c = await api('/api/config');
    document.getElementById('server').value = c.server || '';
    document.getElementById('devid').value = c.deviceId || '';
  }catch(e){ toast('读取失败: ' + e.message); }
}
async function save(){
  const server = document.getElementById('server').value.trim();
  const token  = document.getElementById('token').value.trim();
  const id     = document.getElementById('devid').value.trim();
  if(!server){ toast('请填服务器地址'); return; }
  try{
    const r = await api('/api/config', {method:'POST', headers:{'Content-Type':'application/json'},
      body: JSON.stringify({server, token, id})});
    if(!r.ok){ toast(r.error || '保存失败'); return; }
    toast('已保存，正在重启 agent…');
    // 保存只写文件；让新配置生效必须重启进程（旧进程的命令行里还是旧 token）。
    // 重启由看护循环负责（模块的 service.sh / APK 壳的守护），这里只请求退出。
    try{ await api('/api/restart', {method:'POST'}); }catch(e){/* 进程退出时连接会被掐断，正常 */}
    setTimeout(load, 4000);
  }catch(e){ toast('保存失败: ' + e.message); }
}
load();
setInterval(load, 5000);
</script>
</body>
</html>
`
