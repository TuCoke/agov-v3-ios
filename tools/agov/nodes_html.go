package main

// nodesHTML 节点助手前端(对标 AutoGo 的详细版,并更方便):
//
//	截图点击定位 + 控件树 + 节点详情(每个属性可"加入/移除"条件)+ 实时生成 uiacc 代码
//	额外:选中即给推荐选择器、实时统计"当前选择器命中几个控件"(唯一性)、一键复制。
const nodesHTML = `<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><title>Gomaton 节点助手</title>
<style>
  *{box-sizing:border-box} body{margin:0;font-family:-apple-system,"Segoe UI","Microsoft YaHei",sans-serif;height:100vh;display:flex;flex-direction:column;background:#eef1f4}
  .bar{padding:8px 12px;background:#0f151e;color:#d6e2ee;display:flex;gap:10px;align-items:center;font-size:13px}
  .bar button{padding:5px 12px;border:1px solid #2a3648;background:#182231;color:#d6e2ee;border-radius:5px;cursor:pointer;font-size:13px}
  .bar button:hover{border-color:#3ecf8e;color:#3ecf8e}
  #main{flex:1;display:flex;overflow:hidden}
  .col{overflow:auto;background:#fff;border-right:1px solid #dfe3e8}
  #left{width:32%;min-width:240px;background:#222;display:flex;align-items:center;justify-content:center;position:relative}
  #wrap{position:relative;display:inline-block;line-height:0}
  #shot{max-width:100%;max-height:calc(100vh - 46px);display:block;cursor:crosshair}
  #hi{position:absolute;border:2px solid #3ecf8e;background:rgba(62,207,142,.18);pointer-events:none;display:none}
  #tree{width:24%;min-width:200px;padding:8px;font-size:12.5px}
  #detail{width:24%;min-width:220px;padding:0}
  #code{flex:1;min-width:220px;padding:10px;background:#0f151e;color:#d6e2ee;display:flex;flex-direction:column}
  h3{margin:0;padding:9px 12px;font-size:13px;background:#f6f8fa;border-bottom:1px solid #e5e9ee;position:sticky;top:0;color:#333}
  ul.tree{list-style:none;margin:0;padding-left:14px} ul.tree.root{padding-left:0}
  .nd{cursor:pointer;padding:1px 4px;border-radius:3px;white-space:nowrap}
  .nd:hover{background:#eef} .nd.on{background:#3ecf8e;color:#053}
  .tg{display:inline-block;width:12px;color:#999;cursor:pointer;user-select:none}
  .row{display:flex;align-items:center;gap:6px;padding:5px 10px;border-bottom:1px solid #f0f2f5;font-size:12.5px}
  .row .k{color:#888;width:112px;flex-shrink:0} .row .v{flex:1;word-break:break-all;color:#222}
  .row button{width:26px;height:24px;border:1px solid #cfd6dd;background:#fafbfc;border-radius:5px;cursor:pointer;color:#3a7;font-weight:700}
  .row button:hover{border-color:#3ecf8e}
  .row.on{background:#eafaf2} .row.on button{background:#3ecf8e;color:#fff;border-color:#3ecf8e}
  .ctitle{display:flex;align-items:center;gap:8px;margin-bottom:8px} .ctitle b{font-size:13px}
  #match{font-size:12px;padding:2px 8px;border-radius:10px}
  #codebox{flex:1;font-family:ui-monospace,Consolas,monospace;font-size:13px;white-space:pre-wrap;word-break:break-all;background:#141c28;border:1px solid #223;border-radius:6px;padding:10px;overflow:auto;color:#dfe9f3}
  .cbtn{margin-top:8px;display:flex;gap:8px} .cbtn button{flex:1;padding:7px;border:1px solid #2a3648;background:#182231;color:#d6e2ee;border-radius:5px;cursor:pointer;font-size:13px}
  .cbtn button.primary{background:#3ecf8e;color:#053;border-color:#3ecf8e;font-weight:700}
  .hint{color:#98a;padding:10px;font-size:12.5px}
</style></head>
<body>
  <div class="bar">
    <button onclick="refresh()">↻ 刷新</button>
    <span id="status">加载中…</span>
    <span style="flex:1"></span>
    <span class="hint" style="color:#7d8">点截图或树选控件 → 详情里点「+」加条件 → 右边复制代码</span>
  </div>
  <div id="main">
    <div id="left"><div id="wrap"><img id="shot" alt="screen"><div id="hi"></div></div></div>
    <div id="tree" class="col"><h3>控件树</h3><div class="hint">加载中…</div></div>
    <div id="detail" class="col"><h3>节点详情(点「+」加入条件)</h3><div class="hint">未选中控件</div></div>
    <div id="code" class="col">
      <div class="ctitle"><b>生成的代码</b><span id="match" style="background:#223;color:#9ab">—</span></div>
      <div id="codebox">// 选一个控件,这里生成 uiacc 代码</div>
      <div class="cbtn">
        <button class="primary" onclick="copyCode()">复制代码</button>
        <button onclick="resetCond()">重置为推荐</button>
        <button onclick="clearCond()">清空条件</button>
      </div>
    </div>
  </div>
<script>
const device = new URLSearchParams(location.search).get('device') || '';
const q = device ? ('?device='+encodeURIComponent(device)) : '';
const shot=document.getElementById('shot'), hi=document.getElementById('hi');
let flat=[], cur=null, chosen=[];

// Android 属性 → uiacc 方法映射(只有这些属性能"加入条件")。
const M = {
  'resource-id': v=>'.Id("'+v+'")',
  'text':        v=>'.Text("'+goStr(v)+'")',
  'content-desc':v=>'.Desc("'+goStr(v)+'")',
  'class':       v=>'.ClassName("'+v+'")',
  'package':     v=>'.PackageName("'+v+'")',
  'index':       v=>'.Index('+v+')',
  'checkable':   v=>'.Checkable('+v+')',
  'checked':     v=>'.Checked('+v+')',
  'clickable':   v=>'.Clickable('+v+')',
  'enabled':     v=>'.Enabled('+v+')',
  'focusable':   v=>'.Focusable('+v+')',
  'focused':     v=>'.Focused('+v+')',
  'long-clickable':v=>'.LongClickable('+v+')',
  'password':    v=>'.Password('+v+')',
  'scrollable':  v=>'.Scrollable('+v+')',
  'selected':    v=>'.Selected('+v+')',
  'bounds':      v=>{const b=parseBounds(v);return b?'.Bounds('+b.join(',')+')':'';},
};
// 详情里的显示顺序 + 中文名。
const ORDER=[['resource-id','资源ID'],['text','文本'],['content-desc','描述'],['class','类名'],['package','包名'],['index','索引'],['bounds','坐标'],['clickable','可点击'],['long-clickable','可长按'],['checkable','可选择'],['checked','已选'],['scrollable','可滚动'],['enabled','可用'],['focusable','可聚焦'],['focused','已聚焦'],['selected','已选中'],['password','密码']];

function goStr(s){return String(s).replace(/\\/g,'\\\\').replace(/"/g,'\\"');}
function parseBounds(s){if(!s)return null;const m=s.match(/-?\d+/g);return m&&m.length>=4?m.slice(0,4).map(Number):null;}
function scale(){return shot.naturalWidth?shot.clientWidth/shot.naturalWidth:1;}
function loadScreen(){shot.src='/screen.png'+q+(q?'&':'?')+'t='+Date.now();}

async function loadTree(){
  document.getElementById('status').textContent='取控件树…';
  try{
    // 【先看状态码再解析】出错时服务端回的是纯文本(说明了到底哪一步失败、下一步该做什么),
    // 直接 .json() 会炸成 "Unexpected token 'u', \"uiautomato\"... is not valid JSON" ——
    // 把真正的原因整个吞掉,只剩一句看不懂的解析错误。
    const res=await fetch('/tree.json'+q);
    if(!res.ok){throw new Error((await res.text()).trim()||('HTTP '+res.status));}
    const root=await res.json();
    flat=[];const t=document.getElementById('tree');t.innerHTML='<h3>控件树</h3>';
    t.appendChild(renderTree(root.children||[],true));
    document.getElementById('status').textContent=flat.length+' 个控件';
  }catch(e){document.getElementById('status').textContent='控件树失败:'+(e&&e.message?e.message:e);}
}
function label(a){return (a['class']||'node').split('.').pop()+(a['resource-id']?(' #'+a['resource-id'].split('/').pop()):'')+((a['text']||a['content-desc'])?(' "'+(a['text']||a['content-desc']).slice(0,14)+'"'):'');}
function renderTree(nodes,root){
  const ul=document.createElement('ul');ul.className='tree'+(root?' root':'');
  for(const n of nodes){
    const li=document.createElement('li'),b=parseBounds(n.attrs.bounds);
    const nd=document.createElement('span');nd.className='nd';nd.textContent=label(n.attrs);
    nd.onmouseenter=()=>highlight(b);nd.onmouseleave=()=>{if(!nd.classList.contains('on'))rehi();};
    const rec={attrs:n.attrs,bounds:b,el:nd};flat.push(rec);nd.onclick=()=>select(rec);
    if(n.children&&n.children.length){
      const tg=document.createElement('span');tg.className='tg';tg.textContent='▾';
      const sub=renderTree(n.children,false);
      tg.onclick=e=>{e.stopPropagation();const h=sub.style.display==='none';sub.style.display=h?'':'none';tg.textContent=h?'▾':'▸';};
      li.append(tg,nd,sub);
    }else{const s=document.createElement('span');s.className='tg';li.append(s,nd);}
    ul.appendChild(li);
  }return ul;
}
function highlight(b){if(!b){return;}const s=scale();hi.style.display='block';hi.style.left=(b[0]*s)+'px';hi.style.top=(b[1]*s)+'px';hi.style.width=((b[2]-b[0])*s)+'px';hi.style.height=((b[3]-b[1])*s)+'px';}
function rehi(){if(cur&&cur.bounds)highlight(cur.bounds);else hi.style.display='none';}

function select(rec){
  if(cur&&cur.el)cur.el.classList.remove('on');
  cur=rec;if(rec.el){rec.el.classList.add('on');rec.el.scrollIntoView({block:'nearest'});}
  highlight(rec.bounds);resetCond();
}
// 推荐条件:优先能唯一定位的(resource-id/text/desc),否则 class。
function resetCond(){
  if(!cur)return;const a=cur.attrs;
  chosen = a['resource-id']?['resource-id'] : a['text']?['text'] : a['content-desc']?['content-desc'] : a['class']?['class'] : [];
  renderDetail();renderCode();
}
function clearCond(){chosen=[];renderDetail();renderCode();}
function toggle(k){const i=chosen.indexOf(k);if(i>=0)chosen.splice(i,1);else chosen.push(k);renderDetail();renderCode();}

function renderDetail(){
  const d=document.getElementById('detail');d.innerHTML='<h3>节点详情(点「+」加入条件)</h3>';
  if(!cur){d.innerHTML+='<div class="hint">未选中控件</div>';return;}
  const a=cur.attrs;
  for(const [k,cn] of ORDER){
    const v=a[k];if(v===undefined||v===''&&k!=='text')continue;if(v==='')continue;
    const on=chosen.includes(k);
    const row=document.createElement('div');row.className='row'+(on?' on':'');
    row.innerHTML='<span class="k">'+cn+'</span><span class="v">'+esc(v)+'</span>';
    const btn=document.createElement('button');btn.textContent=on?'✓':'+';btn.title=on?'移除条件':'加入条件';
    btn.onclick=()=>toggle(k);row.appendChild(btn);d.appendChild(row);
  }
}
function esc(s){return String(s).replace(/[&<>]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;'}[c]));}

function chain(){let c='uiacc.New(0)';for(const k of chosen){if(M[k]&&cur.attrs[k]!==undefined)c+=M[k](cur.attrs[k]);}return c;}
function renderCode(){
  const box=document.getElementById('codebox'),mt=document.getElementById('match');
  if(!cur||chosen.length===0){box.textContent='// 未选条件:在左边详情里点「+」';mt.textContent='—';mt.style.background='#223';mt.style.color='#9ab';return;}
  box.textContent='if o := '+chain()+'.WaitFor(3000); o != nil {\n    o.Click()\n}';
  const n=matchCount();
  if(n===1){mt.textContent='✓ 唯一命中';mt.style.background='#123c28';mt.style.color='#5ee0a0';}
  else{mt.textContent='⚠ 命中 '+n+' 个,建议再加条件';mt.style.background='#3a2a12';mt.style.color='#e0b060';}
}
// 客户端统计:当前选中条件在全部控件里命中几个(判断唯一性)。
function matchCount(){
  return flat.filter(r=>chosen.every(k=>(r.attrs[k]||'')===(cur.attrs[k]||''))).length;
}
function copyCode(){const t=document.getElementById('codebox').textContent;navigator.clipboard&&navigator.clipboard.writeText(t);const m=document.getElementById('match');const o=m.textContent;m.textContent='已复制';setTimeout(()=>renderCode(),700);}

shot.addEventListener('click',e=>{
  const s=scale(),x=Math.round(e.offsetX/s),y=Math.round(e.offsetY/s);
  let best=null,area=Infinity;
  for(const r of flat){const b=r.bounds;if(!b)continue;if(x>=b[0]&&x<=b[2]&&y>=b[1]&&y<=b[3]){const ar=(b[2]-b[0])*(b[3]-b[1]);if(ar<area){area=ar;best=r;}}}
  if(best)select(best);
});
function refresh(){loadScreen();loadTree();}
loadScreen();loadTree();
</script>
</body></html>`
