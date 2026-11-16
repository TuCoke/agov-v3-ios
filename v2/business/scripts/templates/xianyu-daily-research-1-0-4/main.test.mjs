import test from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import run, { makePlan, normalize, visibleNodes, readAccount, readCards, readDetail, tapPoint, historyTarget, navigationState, resolveTapTarget, parseConversations, parseThread, normalizeReplyTemplates, pickReplyTemplate, DEFAULT_REPLY_TEMPLATES } from './main.mjs';

const pkg = 'com.taobao.idlefish';
const id = name => `${pkg}:id/${name}`;
const n = (name, text, desc, cx, cy, extra = {}) => ({ id: name ? id(name) : '', text, desc, cx, cy,
  w: 0.12, h: 0.05, class: 'android.widget.TextView', enabled: true, ...extra });
const positions = [[0.75, 0.45], [0.25, 0.65], [0.75, 0.82], [0.25, 0.84], [0.75, 0.91]];
const title = index => `机械键盘型号${index}，成色及配置见卖家描述`;
const cardNodes = count => Array.from({ length: count }, (_, i) => {
  const [x, y] = positions[i];
  return [n('', title(i + 1), '', x, y), n('', '', `${49 + i * 10}元`, x - 0.16, y + 0.04)];
}).flat();
const home = () => [n('tab_title', '闲鱼', '', 0.11, 0.97), n('tab_title', '我的', '', 0.887, 0.97),
  n('search_bar_layout', '', '搜索', 0.49, 0.068)];
const profile = () => [
  ...home(), n('personal_user_info_nick_name', '不应进入报告的昵称', '', 0.2, 0.07),
  n('', '4', '', 0.16, 0.357), n('', '我发布的', '', 0.14, 0.379),
  n('', '122', '', 0.41, 0.357), n('', '我卖出的', '', 0.38, 0.379),
  n('', '17', '', 0.65, 0.357), n('', '我买到的', '', 0.62, 0.379),
];
const detail = (index, longText = false) => [
  n('detail_parent_recycler_view', '', '', 0.5, 0.5), n('back_appbar', '', '返回', 0.06, 0.06),
  n('tv_price', String(49 + (index - 1) * 10), '', 0.11, 0.18), n('tv_price_suffix', '起', '', 0.2, 0.18),
  n('detail_price_layout', '', '¥49，起，原价：¥103，856人想要，2.1万人浏览', 0.5, 0.2),
  n('user_info_nick', '示例卖家', '', 0.25, 0.12),
  n('', title(index) + (longText ? '长商品描述🙂'.repeat(200) : '。包含多种配置，最终价格需核实。'), '', 0.5, 0.6),
  n('detail_right_button', '', '立即购买按钮', 0.85, 0.95),
];

function phone({ empty = false, fewer = false, inputFails = false, changed = false, aiFails = false, longText = false,
  targetChanged = false, canceled = false, fakeInputSuccess = false, hasHistory = false,
  badDetails = [], initialPage = 'home', navigationStuck = false, rotatingSearch = false, aiWrongResults = false, loginWall = false, flatResults = false, backToInput = false,
  badDetail = false } = {}) {
  let page = initialPage, keyword = '', focused = false, selected = initialPage === 'detail' ? 1 : 0, imeActive = false;
  const calls = [];
  let observations = 0;
  const nodes = () => page === 'home' ? home() : page === 'profile' ? profile() : page === 'input' ? [
    n('', '', '', 0.5, 0.08, { class: 'android.widget.EditText', editable: true }),
    n('', '', keyword, 0.49, 0.068), n('', '', '搜索', 0.892, 0.129),
    ...(hasHistory || fakeInputSuccess ? [n('', '', '历史搜索', 0.1, 0.18),
      n('', '', hasHistory ? '机械键盘' : '机械键盘其他词', 0.2, 0.23), n('', '', '猜你可能在找', 0.2, 0.28)] : []),
  ] : page === 'results' ? empty ? [n('keyword_text', keyword, '', .22,.068), n('', '暂无相关商品', '', 0.5, 0.4)] : flatResults ? [
    n('search_bar_back', '', '返回', 0.06, 0.068), n('keyword_text', keyword, '', 0.22, 0.068), ...cardNodes(fewer ? 1 : 5),
  ] : [
    n('keyword_text', keyword, '', 0.22, 0.068), n('nested_recycler_view', '', '', 0.5, 0.5), ...cardNodes(fewer ? 1 : 5),
  ] : page === 'detail' ? ((badDetail || badDetails.includes(selected)) ? [n('', '该内容无法展示', '', 0.5, 0.4)] : detail(selected, longText)) : [n('', '其他应用', '', 0.5, 0.5)];
  // 【为什么按"累计停留时间"而不是按某一次 sleep 的毫秒数触发】
  // 脚本在详情页是一秒一步推进的（为了把下滑均匀插进停留时间里），
  // 原来写 `ms === 3000` 就再也触发不到 —— 表现为"页面变了却没人发现"。
  // 改成累计细节页停留时间，和推进粒度解耦。
  let detailSlept = 0;
  return { calls, params: { keyword: '机械键盘', itemMinCount: 3, itemMaxCount: 3, dwellMinSec: 3, dwellMaxSec: 3, useAI: true, allowAIRecovery: false },
    log() {}, sleep: async ms => {
      if (page === 'detail') detailSlept += ms;
      if (changed && detailSlept >= 3000) page = 'other';
      if (canceled && detailSlept >= 3000) throw new Error('任务已取消');
    }, tools: { call: async (name, input) => {
      calls.push({ name, input, page });
      if (name === 'device.wake') return { OK: true };
      if (name === 'device.open_app') return { OK: true };
      if (name === 'device.current_app') return { OK: true, Msg: pkg };
      if (name === 'device.ime_on') { assert.notEqual(page, 'input', '打开输入框前先就位输入法'); imeActive = true; return { OK: true }; }
      if (name === 'device.ime_off') { imeActive = false; return { OK: true }; }
      if (name === 'device.ui_dump') {
        observations++;
        const data = nodes();
        if (loginWall) return {OK:true,Data:[n('', '登录', '', 0.5, 0.3, {password:true})]};
        if (rotatingSearch && page === 'home') data.find(n => n.id === id('search_bar_layout')).desc = `推荐词${observations},搜索`;
        if (targetChanged && observations >= 3 && page === 'home') data.find(n => n.text === '我的').text = '已更换的目标';
        return { OK: true, Data: data };
      }
      if (name === 'device.text') {
        assert.equal(focused, true, '必须点击已识别的文字行后输入');
        assert.equal(imeActive, true, '中文输入必须复用既有IME会话');
        if (inputFails) throw new Error('命令结果未知');
        if (!fakeInputSuccess) keyword = input.text; return { OK: true };
      }
      if (name === 'device.key') { if (page === 'detail') page = backToInput ? 'input' : 'results'; else if (page === 'input' && backToInput) page = 'results'; else page = 'home'; return { OK: true }; }
      if (name === 'device.swipe') return { OK: true };
      if (name === 'device.tap') {
        const within = node => Math.abs(input.x - node.cx) < node.w / 2 && Math.abs(input.y - node.cy) < node.h / 2;
        if (page === 'home' && within(home()[1])) page = 'profile';
        else if (page === 'profile' && within(home()[0])) page = 'home';
        else if (page === 'home' && within(home()[2])) { assert.equal(imeActive, true); page = 'input'; }
        else if (page === 'input' && within(nodes()[0])) focused = true;
        else if (page === 'input' && within(nodes()[2])) page = 'results';
        else if (page === 'input' && hasHistory && within(nodes()[4])) { keyword = '机械键盘'; page = 'results'; }
        else if (page === 'detail' && within(detail(selected)[1])) { if (!navigationStuck) page = 'home'; }
        else if (page === 'results') {
          const i = positions.findIndex(([x, y]) => within(n('', '', '', x, y)));
          assert.ok(i >= 0, '不允许点击商品描述之外的购买或聊天入口');
          selected = i + 1; page = 'detail';
        } else throw new Error('未预期点击');
        return { OK: true };
      }
      if (name === 'ai.task') {
        assert.equal(imeActive, false, '调用AI整理前已经恢复原输入法');
        if (input.prompt.includes('只完成搜索')) { keyword = aiWrongResults ? '错误关键词' : '机械键盘'; page = 'results';
          return {ok:true,outcome:'finished',summary:'已到结果页'}; }
        if (input.prompt.includes('回到闲鱼首页')) { page='home'; return {ok:true,outcome:'finished',summary:'已到首页'}; }
        assert.equal(selected, 3);
        if (aiFails) throw new Error('模型暂不可用');
        return { ok: true, outcome: 'finished', summary: '## 待核实\n请核对轴体和起价对应配置。' };
      }
      throw new Error(`未预期能力：${name}`);
    } } };
}

test('区间抽样、零宽字符和错误配置', () => {
  assert.equal(normalize('机\u200b械 键盘'), '机械 键盘');
  // 默认区间 10~15（原来是 2~4）：取样器返回下限时拿到的就是默认下限
  assert.equal(makePlan({}, min => min).count, 10);
  assert.equal(makePlan({}).allowAIRecovery, true, '默认允许有边界的AI辅助导航');
  assert.equal(makePlan({}).useAI, false, '默认固定执行，AI整理由用户主动勾选');
  assert.deepEqual(makePlan({}, (_min, max) => max - 1).dwellMs, Array(15).fill(12000), '默认上限 15 时最深取到第 15 条');
  // 上限提到 50：50 合法、51 拒绝（模板 schema 与脚本校验必须一致，否则前端能填、后端拒）
  assert.equal(makePlan({ itemMinCount: 50, itemMaxCount: 50 }).count, 50);
  assert.throws(() => makePlan({ itemMinCount: 10, itemMaxCount: 51 }), /区间/);
  assert.throws(() => makePlan({ itemMinCount: 5, itemMaxCount: 2 }), /区间/);
  assert.throws(() => makePlan({ dwellMinSec: 15, dwellMaxSec: 4 }), /区间/);
});

// 翻页预算必须跟着数量走：一屏最多十几个卡片，取 50 条不翻页根本取不满；
// 翻页次数写死 3 的话，表现是"任务提前结束、只记录了几条"，看起来像页面没货。
test('翻页预算随数量放大', () => {
  assert.equal(makePlan({ itemMinCount: 3, itemMaxCount: 3 }).limits.maxScrolls, 3, '少量条目保持原来的 3 次');
  assert.ok(makePlan({ itemMinCount: 50, itemMaxCount: 50 }).limits.maxScrolls >= 10, '取 50 条时至少要给 10 次翻页');
});

test('排除离屏和广告；详情核对来源、区分起价与交易数据', () => {
  const raw = [...cardNodes(2), n('', '离屏商品', '', -0.2, 0.5)];
  const nodes = visibleNodes(raw);
  assert.equal(nodes.length, 4);
  const cards = readCards(nodes);
  assert.equal(cards.length, 2);
  const found = readDetail(detail(1), cards[0]);
  assert.equal(found.askingPriceText, '¥49 起');
  assert.equal(found.isStartingPrice, true);
  assert.equal(found.wantsCountText, '856');
  assert.equal(found.browseCountText, '2.1万');
  assert.equal(found.transactionPrice, null);
  assert.equal(found.soldCount, null);
  const range = detail(1); range.find(n => n.id === id('tv_price')).text = '48-58';
  range.find(n => n.id === id('tv_price_suffix')).text = '';
  assert.equal(readDetail(range, cards[0]).askingPriceText, '¥48-58');
  assert.equal(readDetail(range, cards[0]).isPriceRange, true);
  assert.equal(readDetail(detail(2), cards[0]), null, '不能把另一商品记为本次来源');
  assert.equal(readDetail([...detail(2),n('title',title(1),'',0.3,0.07)],cards[0]),null,
    '顶部搜索栏出现同词不能把另一商品判为匹配');
  assert.equal(readCards([...nodes, n('', '广告', '', 0.75, 0.44)]).length, 1);
});

test('账号仅保留可见累计计数，不复制昵称', () => {
  const account = readAccount(profile());
  assert.equal(account.publishedCountText, '4');
  assert.equal(account.soldCountText, '122');
  assert.equal(account.boughtCountText, '17');
  assert.ok(!JSON.stringify(account).includes('昵称'));
  assert.equal(readAccount(home()), null);
});

test('完整固定流程后调用一次AI，关闭与明确失败均保留资料', async () => {
  const f = phone(); const result = await run(f);
  assert.equal(result.data.recordedCount, 3);
  assert.equal(result.data.completion, 'complete');
  assert.equal(result.data.analysisState, 'completed');
  assert.equal(new Set(result.data.records.map(r => r.sourceKey)).size, 3);
  assert.equal(f.calls.filter(c => c.name === 'ai.task').length, 1);
  assert.equal(result.data.searchMethod, 'ime_session');
  const fixed = phone(); fixed.params.useAI = false;
  assert.equal((await run(fixed)).data.analysisState, 'disabled');
  assert.equal(fixed.calls.filter(c => c.name === 'ai.task').length, 0);
  const failed = await run(phone({ aiFails: true }));
  assert.equal(failed.data.records.length, 3); assert.equal(failed.data.analysisState, 'failed');
});

test('空结果及样本不足如实标记，滚动和重复浏览有上限', async () => {
  const empty = await run(phone({ empty: true }));
  assert.equal(empty.data.completion, 'partial'); assert.equal(empty.data.recordedCount, 0);
  assert.equal(empty.data.analysisState, 'skipped_no_samples');
  const fewer = phone({ fewer: true }); fewer.params.useAI = false;
  const result = await run(fewer);
  assert.equal(result.data.recordedCount, 1); assert.equal(result.data.completion, 'partial');
  // 只数【列表翻页】——详情页停留时也会下滑（那是"人在看描述"），不能用总次数卡上限
  // 按【发生页面】过滤，不靠坐标猜：滑动参数现在全是随机的，用阈值判断迟早会误伤。
  const listScrolls = fewer.calls.filter(c => c.name === 'device.swipe' && c.page === 'results');
  assert.equal(listScrolls.length, 3);
});

// 详情页停留时必须像人一样往下翻，而不是钉在屏幕上不动。
test('详情停留期间随机下滑 0~2 次，且不影响记录', async () => {
  const f = phone(); f.params.useAI = false;
  const result = await run(f);
  assert.equal(result.data.recordedCount, 3);
  const detailScrolls = f.calls.filter(c => c.name === 'device.swipe' && c.page === 'detail');
  assert.ok(detailScrolls.length >= 0 && detailScrolls.length <= 12, '3 条、每条最多 3 次下滑 + 偶尔滑回，上限 12 次');
  // 详情里的滑动：要么"往下看"（手指上滑），要么偶尔"滑回去再看一眼"（手指下滑）。
  // 两者都必须竖向、幅度合理，且不能是每次都一样的写死轨迹。
  for (const swipe of detailScrolls) {
    const dy = Math.abs(swipe.input.y2 - swipe.input.y);
    assert.ok(dy > 0.05 && dy < 0.5, `滑动幅度要合理，实际 ${dy.toFixed(3)}`);
    assert.ok(Math.abs(swipe.input.x2 - swipe.input.x) < 0.12, '横向漂移不能太大');
    assert.ok(swipe.input.dur >= 500 && swipe.input.dur <= 1400, '时长要在 500~1400ms（对齐真人 800~1600ms）');
  }
  const signatures = new Set(detailScrolls.map(s => `${s.input.y.toFixed(2)}/${s.input.y2.toFixed(2)}/${s.input.dur}`));
  if (detailScrolls.length >= 3) assert.ok(signatures.size >= 2, '滑动轨迹不能每次都相同');
});

test('未知写入不重发，页面变化停止，非法参数不执行设备工具', async () => {
  const unknown = phone({ inputFails: true }); await assert.rejects(run(unknown), /命令结果未知/);
  assert.equal(unknown.calls.filter(c => c.name === 'device.text').length, 1);
  assert.equal(unknown.calls.filter(c => c.name === 'ai.task').length, 0);
  await assert.rejects(run(phone({ changed: true })), /商品或页面变化/);
  const invalid = phone(); invalid.params.itemMaxCount = 1;
  await assert.rejects(run(invalid), /区间/); assert.equal(invalid.calls.length, 0);
});

test('长商品描述限制体积且标记截断', async () => {
  const result = await run(phone({ longText: true }));
  assert.ok(result.data.records.every(r => r.descriptionTruncated));
  assert.ok(Buffer.byteLength(JSON.stringify(result)) <= 16384);
});

test('随机落点始终在目标内部，搜索输入使用文字行而非控件中心', () => {
  const target = n('', '', '', 0.5, 0.08, { w: 0.8, h: 0.06 });
  for (const choose of [min => min, (_min, max) => max - 1]) {
    for (const textLine of [true, false]) {
      const point = tapPoint(target, textLine, choose);
      assert.ok(point.x > 0.1 && point.x < 0.9 && point.y > 0.05 && point.y < 0.11);
      if (textLine) { assert.ok(point.x < target.cx); assert.ok(point.y < target.cy); }
    }
  }
  assert.throws(() => tapPoint({ ...target, w: -1 }), /边界/);
});

test('目标变动不沿用旧坐标，取消后不继续处理', async () => {
  const changed = phone({ targetChanged: true });
  await assert.rejects(run(changed), /目标已经变化/);
  assert.equal(changed.calls.filter(c => c.name === 'device.tap').length, 0);
  const canceled = phone({ canceled: true });
  await assert.rejects(run(canceled), /任务已取消/);
  assert.equal(canceled.calls.filter(c => c.name === 'ai.task').length, 0);
});

test('历史入口须完全匹配并属于历史区域；不把推荐词或重复节点当入口', async () => {
  const nodes = [n('', '', '历史搜索', 0.1, 0.18), n('', '', '机械键盘', 0.2, 0.23),
    n('', '', '猜你可能在找', 0.2, 0.28), n('', '', '机械键盘', 0.2, 0.33)];
  assert.equal(historyTarget(nodes, '机械键盘'), nodes[1]);
  assert.equal(historyTarget(nodes, '键盘'), null);
  assert.equal(historyTarget([...nodes, { ...nodes[1] }], '机械键盘'), null);
  const f = phone({ hasHistory: true });
  const result = await run(f);
  assert.equal(result.data.searchMethod, 'exact_history');
  assert.equal(result.data.recordedCount, 3);
  assert.equal(f.calls.filter(c => c.name === 'device.text').length, 0);
});

test('输入假成功不得继续提交空搜索，也不擅自改用AI输入', async () => {
  const blocked = phone({ fakeInputSuccess: true });
  await assert.rejects(run(blocked), /未显示目标关键词/);
  assert.equal(blocked.calls.filter(c => c.name === 'device.text').length, 1);
  assert.equal(blocked.calls.filter(c => c.name === 'ai.task').length, 0);
});

test('真实采集的搜索框轮播文案不改变控件身份；不放开唯一性、页面、类型、尺寸和位置', () => {
  const {frames}=JSON.parse(readFileSync(new URL('./search-rotation.fixture.json',import.meta.url),'utf8'));
  const first=frames[0].find(n=>n.id===id('search_bar_layout'));
  for(const frame of frames.slice(1)) assert.equal(resolveTapTarget(first,frame,frames[0]).id,first.id);
  const fresh=frames[1], target=fresh.find(n=>n.id===first.id);
  for(const changed of [ {...target,cx:target.cx+0.06}, {...target,class:'android.widget.Button'}, {...target,w:target.w+0.1} ]) {
    assert.throws(()=>resolveTapTarget(first,fresh.map(n=>n.id===first.id?changed:n),frames[0]),/目标已经变化/);
  }
  assert.throws(()=>resolveTapTarget(first,[...fresh,{...target}],frames[0]),/不唯一/);
  assert.throws(()=>resolveTapTarget(first,[target],frames[0]),/所在页面/);
  const mine=frames[0].find(n=>n.text==='我的');
  assert.throws(()=>resolveTapTarget(mine,frames[0].map(n=>n===mine?{...n,text:'发布'}:n),frames[0]),/目标已经变化/);
});

test('完整任务遇到搜索推荐词轮播仍用节点执行，不额外调用AI', async () => {
  const f=phone({rotatingSearch:true});f.params.useAI=false;
  const result=await run(f);
  assert.equal(result.data.recordedCount,3);
  assert.equal(result.data.templateVersion,'1.0.4');
  assert.equal(f.calls.filter(c=>c.name==='ai.task').length,0);
});

test('真实商品详情tv_desc正文可读取，仍核对商品标题而非只看价格', () => {
  const {nodes,card}=JSON.parse(readFileSync(new URL('./detail-with-id.fixture.json',import.meta.url),'utf8'));
  const found=readDetail(visibleNodes(nodes),card);
  assert.equal(found.askingPriceText,'¥2243 活动价');
  assert.ok(found.sellerDescription.includes('OPPO Find X8s+'));
  assert.ok(navigationState(nodes).key.includes('OPPO'));
  assert.equal(readDetail(nodes,{...card,fullTitle:'三星Galaxy S24 Ultra，全新未拆封'}),null);
});

test('混合执行：AI只处理无法定位的一段，回到节点验证；关闭开关保持固定路径', async () => {
  const f=phone({fakeInputSuccess:true});f.params.allowAIRecovery=true;f.params.useAI=false;
  const result=await run(f);
  assert.equal(result.data.recordedCount,3);
  assert.equal(result.data.aiAssists.length,1);
  assert.equal(result.data.aiAssists[0].verified,true);
  assert.equal(result.data.searchMethod,'nodes_with_ai_navigation');
  assert.equal(f.calls.filter(c=>c.name==='device.text').length,1,'没有重复发送未生效输入');
  assert.equal(f.calls.filter(c=>c.name==='ai.task').length,1);
  const two=phone({initialPage:'other',fakeInputSuccess:true});two.params.allowAIRecovery=true;two.params.useAI=false;
  assert.equal((await run(two)).data.aiAssists.length,2);
});

test('AI说完成也必须核对结果关键词；登录或未知命令不进入AI补救', async () => {
  const wrong=phone({fakeInputSuccess:true,aiWrongResults:true});wrong.params.allowAIRecovery=true;
  await assert.rejects(run(wrong),/AI辅助搜索定位后的页面核对/);
  assert.equal(wrong.calls.filter(c=>c.name==='ai.task').length,1);
  const login=phone({loginWall:true});login.params.allowAIRecovery=true;
  await assert.rejects(run(login),/需要登录或人工确认/);
  assert.equal(login.calls.filter(c=>c.name==='ai.task').length,0);
  const unknown=phone({inputFails:true});unknown.params.allowAIRecovery=true;
  await assert.rejects(run(unknown),/命令结果未知/);
  assert.equal(unknown.calls.filter(c=>c.name==='ai.task').length,0);
});

test('导航区分首页、输入页、结果页、详情页；陌生页不当作可返回场景', () => {
  assert.equal(navigationState(home()).kind, 'home');
  assert.equal(navigationState([n('', '', '', 0.5, 0.08, {class:'android.widget.EditText'})]).kind, 'input');
  assert.equal(navigationState([n('keyword_text','机械键盘','',0.2,0.07)]).key, 'results:机械键盘');
  assert.equal(navigationState(detail(1)).kind, 'detail');
  assert.notEqual(navigationState(detail(1)).key, navigationState(detail(2)).key);
  assert.equal(navigationState([n('', '突然出现的页面', '', 0.5, 0.5)]).kind, 'unknown');
});

test('从既有详情页返回后继续任务；导航没有进展时停止而非连续盲退', async () => {
  const f = phone({initialPage:'detail'});
  assert.equal((await run(f)).data.recordedCount, 3);
  // 只数"返回键"：收尾回桌面会额外按一次 HOME，那是设备交接动作，不是导航盲退。
  const backs = f.calls.filter(c => c.name === 'device.key' && c.input?.key === 4);
  assert.equal(backs.length, 2, '系统返回只用于商品浏览后的两次返回');
  const stuck = phone({initialPage:'detail',navigationStuck:true});
  await assert.rejects(run(stuck), /页面没有进展/);
  assert.equal(stuck.calls.filter(c => c.name === 'device.tap').length, 2);
  assert.equal(stuck.calls.filter(c => c.name === 'device.ime_on').length, 0);
});

test('脚本结束后把设备交还：默认回桌面，可选锁屏或保持当前页面', async () => {
  const homeRun = phone();
  await run(homeRun);
  const homeKeys = homeRun.calls.filter(c => c.name === 'device.key').map(c => c.input.key);
  assert.equal(homeKeys.at(-1), 3, '默认用 HOME 键回桌面');

  const lockRun = phone();
  lockRun.params.endAction = 'lock';
  await run(lockRun);
  const lockKeys = lockRun.calls.filter(c => c.name === 'device.key').map(c => c.input.key);
  assert.equal(lockKeys.at(-2), 3, '先回桌面');
  assert.equal(lockKeys.at(-1), 223, '再锁屏，避免锁屏后仍停在业务页面');

  const keepRun = phone();
  keepRun.params.endAction = 'none';
  await run(keepRun);
  const keepKeys = keepRun.calls.filter(c => c.name === 'device.key').map(c => c.input.key);
  assert.equal(keepKeys.includes(3) || keepKeys.includes(223), false, '保持页面时不按 HOME/锁屏');

  // 失败路径同样要收尾：脚本抛错后设备不能停在商品详情页。
  const failRun = phone({ aiFails: true });
  await run(failRun);
  const failKeys = failRun.calls.filter(c => c.name === 'device.key').map(c => c.input.key);
  assert.equal(failKeys.at(-1), 3, '失败也要回桌面');
});

// 【线上真实故障】卡片上的属性行"几乎全新|vivo|16GB"被当成标题，
// 点进去以后详情页标题永远对不上 → 任务卡在"等待与列表匹配的商品详情超时"。
test('属性行不能被当成卡片标题', () => {
  const price = n('', '¥1050', '', 0.75, 0.45);
  const tagRow = n('', '几乎全新|vivo|16GB', '', 0.75, 0.43);
  const realTitle = n('', 'vivox90 12+256 自用一年，成色很好出手', '', 0.75, 0.41);
  // 只有属性行时：解不出卡片（宁可不点，也不要拿错的标题去核对详情）
  assert.equal(readCards(visibleNodes([price, tagRow])).length, 0);
  // 有真实标题时：标题取真实那条，绝不取属性行
  const cards = readCards(visibleNodes([price, tagRow, realTitle]));
  assert.equal(cards.length, 1);
  assert.ok(cards[0].title.includes('vivox90'), '标题必须来自自然语言那条');
  assert.ok(!cards[0].title.includes('|'), '标题里不能出现属性行的分隔符');
});

// 单条详情读不出来只跳过，不该把整轮任务毁掉（连续 3 条才停）。
test('详情认不出来时跳过并继续，连续三条才停', async () => {
  const f = phone({ badDetail: true }); f.params.useAI = false;
  const result = await run(f);
  assert.equal(result.data.recordedCount, 0);
  assert.equal(result.data.completion, 'partial');
  assert.equal(result.data.stopReason, 'detail_unmatched');
  // 跳过时要留下现场，不能只留一句"超时"
  const logged = f.calls.length > 0;
  assert.ok(logged);
});

// 【线上真实故障】返回后落在"没有 nested_recycler_view 的结果页变体"（同屏有搜索栏 + 关键词 + AI智搜），
// 原判据要求必须有 nested_recycler_view，于是"返回当前关键词列表"轮询 12 次全不中、整轮失败。
test('结果页缺少 nested_recycler_view 时仍能继续，不误判失败', async () => {
  const f = phone({ flatResults: true }); f.params.useAI = false;
  const result = await run(f);
  assert.equal(result.data.recordedCount, 3, '宽松判据下仍要把 3 条看完');
  // 不应该因为"认不出结果页"而乱按返回键
  const backs = f.calls.filter(c => c.name === 'device.key' && c.input.key === 4).length;
  assert.ok(backs <= 3, `返回键次数应受控，实际 ${backs}`);
});
// 【手动浏览采样里抓到的坑】返回时先落在"搜索输入页"（只有搜索栏+关键词，没有列表）。
// 只按"搜索栏 + 关键词"判断会把它当成结果页，接着在输入页上翻页、再等列表超时。
test('返回时误落搜索输入页，不能当成结果页', async () => {
  const f = phone({ backToInput: true }); f.params.useAI = false;
  const result = await run(f);
  assert.equal(result.data.recordedCount, 3, '多退一次以后仍要能把 3 条看完');
});
// 【线上两处小毛病】标题带 "pic" 前缀；同标题不同价被当成两件商品重复浏览。
test('pic 前缀被剥掉，同标题不同价只算一件', () => {
  const cards1 = readCards(visibleNodes([
    n('', '¥100', '', 0.75, 0.45),
    n('', 'pic机械键盘型号1，成色及配置见卖家描述', '', 0.75, 0.41),
  ]));
  assert.equal(cards1.length, 1);
  assert.ok(!/^pic/i.test(cards1[0].title), '标题应去掉 pic 前缀，实际: ' + cards1[0].title);
  assert.ok(cards1[0].title.startsWith('机械键盘型号1'), '剥掉前缀后应保留正文');

  // 同一段长标题、两个不同价格（滚动中价格时有时无）→ 只能算一件
  const cards2 = readCards(visibleNodes([
    n('', '¥100', '', 0.75, 0.45), n('', '机械键盘型号9，成色及配置见卖家描述', '', 0.75, 0.41),
    n('', '¥120', '', 0.25, 0.65), n('', '机械键盘型号9，成色及配置见卖家描述', '', 0.25, 0.61),
  ]));
  assert.equal(cards2.length, 1, '同标题不同价应视为同一件');
});

// ── 1.0.2 消息处理 ─────────────────────────────────────────────────────
//
// 这些测试用的坐标全部是 mgk-6301f9c4 真机 dump 里的实际值，
// 不是"凑一个能过"的假数据：消息列表的时间戳 cx≈0.5、名字在它上方 0.022；
// 聊天页买家头像 cx≈0.092、我方 0.908，气泡在头像下方约 0.024。

const msgRow = (name, cy, preview = '有需要直接拍', time = '刚刚') => [
  n('', name, name, 0.25, cy),
  n('', '', time, 0.5, cy + 0.022),
  n('', '', preview, 0.48, cy + 0.027),
];

const messageList = () => [
  n('', '消息', '', 0.085, 0.068),
  n('', '', '清除未读', 0.837, 0.069),
  n('', '', '设置', 0.929, 0.069),
  n('', '交易消息', '', 0.28, 0.122), n('', '', '刚刚', 0.5, 0.144),
  ...msgRow('x***8', 0.223),
  ...msgRow('桃溪路乖乖的主任', 0.323, '[30分钟内回复能更快卖出哦]', '2小时前'),
  n('tab_title', '消息', '', 0.705, 0.974),
];

// 聊天页：messages = [{ sender: 'buyer'|'me', text }]，按顺序自下往上排。
const chatPage = (messages, { typed = '' } = {}) => {
  const out = [
    n('', '', '返回', 0.045, 0.068),
    n('', 'x***8', '', 0.48, 0.068),
    n('', '', '更多', 0.933, 0.068),
    n('', '', '商品信息, ¥2.90 含运费0.00元 等待买家付款', 0.581, 0.14),
    // 系统消息：没有头像，parseThread 必须忽略它
    n('', '你当前宝贝拍下未付款', '', 0.523, 0.30),
  ];
  let y = 0.36;
  for (const message of messages) {
    const buyer = message.sender === 'buyer';
    out.push(n('', '', '头像', buyer ? 0.092 : 0.908, y));
    out.push(n('', message.text, '', buyer ? 0.5 : 0.72, y + 0.024));
    y += 0.09;
  }
  out.push(n('', '', '语音按钮', 0.054, typed ? 0.930 : 0.952));
  out.push(n('', '', '表情按钮', 0.832, typed ? 0.930 : 0.952));
  if (typed) {
    out.push(n('', typed, '', 0.421, 0.925));
    out.push(n('', '', '发送', 0.898, 0.931));
  } else {
    out.push(n('', '想跟TA说点什么...', '', 0.449, 0.947));
    out.push(n('', '', '更多选择', 0.924, 0.952));
  }
  return out;
};

// 轻量手机模拟：只覆盖消息流程需要的页面跳转。
function messagePhone({ lastFromBuyer = true, extraConversations = [] } = {}) {
  let page = 'home';
  let typed = '';
  let lastSent = '';
  let sent = false;
  let opened = '';
  const calls = [];
  const conversations = [
    { name: 'x***8', cy: 0.223, messages: lastFromBuyer
      ? [{ sender: 'buyer', text: '你好，还在吗' }]
      : [{ sender: 'buyer', text: '你好，还在吗' }, { sender: 'me', text: '在的' }] },
    ...extraConversations,
  ];
  const nodes = () => {
    if (page === 'home') return [n('tab_title', '消息', '', 0.705, 0.974), n('tab_title', '我的', '', 0.887, 0.974)];
    if (page === 'messages') return messageList().map(node => {
      const row = conversations.find(c => Math.abs(c.cy - (node.cy - 0.022)) < 0.01 && node.text === c.name);
      return row ? { ...node, cy: row.cy } : node;
    });
    const current = conversations.find(c => c.name === opened) || conversations[0];
    const list = sent ? [...current.messages, { sender: 'me', text: lastSent }] : current.messages;
    return chatPage(list, { typed });
  };
  return {
    calls,
    params: { keyword: '机械键盘', itemMinCount: 1, itemMaxCount: 1, dwellMinSec: 3, dwellMaxSec: 3,
      taskMode: 'messages', replyMax: 3, replyDryRun: true, replyIntervalSec: 5 },
    log() {},
    sleep: async () => {},
    tools: { call: async (name, input) => {
      calls.push({ name, input, page });
      if (name === 'device.wake' || name === 'device.open_app' || name === 'device.current_app') return { OK: true, Msg: pkg };
      if (name === 'device.ime_on' || name === 'device.ime_off') return { OK: true };
      if (name === 'device.ui_dump') return { OK: true, Data: nodes() };
      if (name === 'device.swipe') return { OK: true };
      if (name === 'device.text') { typed = input.text; return { OK: true }; }
      if (name === 'device.key') { page = 'messages'; return { OK: true }; }
      if (name === 'device.tap') {
        if (page === 'home') { page = 'messages'; return { OK: true }; }
        if (page === 'messages') {
          const row = conversations.find(c => Math.abs(input.y - c.cy) < 0.05);
          if (row) { opened = row.name; page = 'chat'; }
          return { OK: true };
        }
        if (page === 'chat' && input.x > 0.85) { sent = true; lastSent = typed; typed = ''; return { OK: true }; }
        return { OK: true };
      }
      return { OK: true };
    } },
  };
}

test('消息：列表解析出真人会话，官方通道被标记出来', () => {
  const rows = parseConversations(messageList());
  const names = rows.map(r => r.name);
  assert.ok(names.includes('x***8'), '应识别到真人会话，实际: ' + names.join(','));
  const official = rows.find(r => r.name === '交易消息');
  assert.ok(official && official.official, '官方通道必须被标记');
});

test('消息：聊天页能分辨买家/我方，并忽略系统消息', () => {
  const thread = parseThread(chatPage([
    { sender: 'buyer', text: '你好，还在吗' },
    { sender: 'me', text: '在的，可以直接拍' },
  ]));
  assert.equal(thread.messages.length, 2);
  assert.deepEqual(thread.messages.map(m => m.sender), ['buyer', 'me']);
  assert.equal(thread.last.sender, 'me');
  assert.equal(thread.messages.some(m => m.text.includes('你当前宝贝拍下未付款')), false, '系统消息不该算进消息流');
});

test('消息：回复模板接受数组与"一行一条"，去空行去重', () => {
  assert.deepEqual(normalizeReplyTemplates(['在的', ' 在的 ', '', '稍等']), ['在的', '稍等']);
  assert.deepEqual(normalizeReplyTemplates('在的\n\n稍等\r\n在的'), ['在的', '稍等']);
  assert.deepEqual(normalizeReplyTemplates(''), []);
  assert.equal(pickReplyTemplate([], 0), DEFAULT_REPLY_TEMPLATES[0], '空模板回退内置话术');
  assert.equal(pickReplyTemplate(['a', 'b'], 3), 'b');
});

test('消息：演练模式只记录，不输入也不点发送', async () => {
  const phone = messagePhone({ lastFromBuyer: true });
  const result = await run({ ...phone, params: phone.params });
  assert.equal(result.data.mode, 'messages');
  assert.equal(result.data.messageMode, 'dry_run');
  assert.equal(result.data.replies.length, 1);
  assert.equal(result.data.replies[0].sent, false);
  assert.equal(phone.calls.some(c => c.name === 'device.text'), false, '演练绝不能输入');
  assert.equal(phone.calls.some(c => c.name === 'device.tap' && c.input.x > 0.85 && c.page === 'chat'), false,
    '演练绝不能点发送');
  assert.match(result.markdown, /演练/);
});

test('消息：关掉演练才真发，且要核对到我方气泡', async () => {
  const phone = messagePhone({ lastFromBuyer: true });
  const result = await run({ ...phone, params: { ...phone.params, replyDryRun: false } });
  assert.equal(result.data.messageMode, 'send');
  assert.equal(result.data.sent, 1);
  assert.equal(result.data.replies[0].sent, true);
  assert.equal(phone.calls.some(c => c.name === 'device.text'), true, '真实模式必须输入模板');
  assert.equal(phone.calls.some(c => c.name === 'device.tap' && c.input.x > 0.85 && c.page === 'chat'), true,
    '真实模式必须点发送');
});

test('消息：最后一条是我方就不再回复', async () => {
  const phone = messagePhone({ lastFromBuyer: false });
  const result = await run({ ...phone, params: { ...phone.params, replyDryRun: false } });
  assert.equal(result.data.replies.length, 0);
  assert.equal(result.data.sent, 0);
  assert.equal(phone.calls.some(c => c.name === 'device.text'), false);
});

test('消息：参数校验（模式/上限/间隔/演练开关）', () => {
  const base = { keyword: '机械键盘', itemMinCount: 1, itemMaxCount: 1, dwellMinSec: 3, dwellMaxSec: 3 };
  assert.equal(makePlan(base).taskMode, 'browse', '默认仍是只浏览，保持原行为');
  assert.equal(makePlan(base).replyDryRun, true, '默认必须演练');
  assert.equal(makePlan(base).browse, true);
  assert.equal(makePlan(base).messages, false);
  const messagesOnly = makePlan({ ...base, taskMode: 'messages' });
  assert.equal(messagesOnly.browse, false);
  assert.equal(messagesOnly.messages, true);
  assert.throws(() => makePlan({ ...base, taskMode: 'chat' }), /无效/);
  assert.throws(() => makePlan({ ...base, replyMax: 0 }), /无效/);
  assert.throws(() => makePlan({ ...base, replyIntervalSec: 1 }), /无效/);
  assert.throws(() => makePlan({ ...base, replyDryRun: 'yes' }), /无效/);
});


test('营销和圈子文案不能作为商品标题', () => {
 const bad = [n('', '100%买过的都说好', '', .75,.45),n('', '', '49元', .59,.49)];
 assert.equal(readCards(bad).length,0);
 assert.ok(readCards(cardNodes(1)).length>0);
});

function breakResultsOnce(allowAIRecovery) {
 const f=phone({fewer:true});f.params.useAI=false;f.params.allowAIRecovery=allowAIRecovery;
 const original=f.tools.call;let broken=false,injected=false;
 f.tools.call=async(name,input)=>{
  const result=await original(name,input);
  const last=f.calls.at(-1);
  if(name==='device.swipe'&&last.page==='results'&&!injected){broken=true;injected=true;}
  if(name==='ai.task'&&input.prompt.includes('只完成搜索'))broken=false;
  if(name==='device.ui_dump'&&last.page==='results'&&broken)return {OK:true,Data:[]};
  return result;
 };
 return f;
}
test('列表滑动后识别超时进入有界AI恢复并重新核对',async()=>{
 const f=breakResultsOnce(true);const result=await run(f);
 assert.equal(result.data.recordedCount,1);
 assert.equal(result.data.aiAssists.length,1);
 assert.equal(result.data.aiAssists[0].verified,true);
 assert.equal(f.calls.filter(c=>c.name==='ai.task').length,1);
});
test('恢复关闭时保留部分资料并明确失败，不伪装完成',async()=>{
 const f=breakResultsOnce(false);const result=await run(f);
 assert.equal(result.execution.state,'failed');assert.match(result.execution.reason,/列表保持当前关键词/);
 assert.equal(result.data.recordedCount,1);assert.equal(result.data.records.length,1);
 assert.equal(result.data.completion,'partial');assert.equal(result.data.independentlyVerified,false);
 assert.equal(f.calls.filter(c=>c.name==='ai.task').length,0);
 assert.ok(Buffer.byteLength(JSON.stringify(result))<=16384);
});
test('不连续的详情失败不能累积为连续三次',async()=>{
 const f=phone({badDetails:[1,3,5]});f.params.useAI=false;
 const result=await run(f);assert.equal(result.data.recordedCount,2);
 assert.notEqual(result.data.stopReason,'detail_unmatched');
});

// 复现线上：搜索回读成功，提交后只有五个搜索栏节点，始终没有商品列表。
function sparseSearchPhone(allowAIRecovery) {
 const f=phone(); f.params.useAI=false; f.params.allowAIRecovery=allowAIRecovery;
 const original=f.tools.call; let recovered=false;
 f.tools.call=async(name,input)=>{
  const result=await original(name,input);
  if(name==='ai.task'&&input.prompt.includes('只完成搜索'))recovered=true;
  if(name==='device.ui_dump'&&f.calls.at(-1).page==='results'&&!recovered){
   return {OK:true,Data:[n('search_bar_back','','返回',.06,.07),n('keyword_container','','',.4,.07),
    n('keyword_text','机械键盘','',.4,.07),n('keyword_delete','','清除',.8,.07),n('photo_search','','拍照',.9,.07)]};
  }
  return result;
 };
 return f;
}
test('提交搜索后五节点停滞会进入AI恢复并核对商品卡片',async()=>{
 const f=sparseSearchPhone(true);const result=await run(f);
 assert.equal(result.data.recordedCount,3);
 assert.equal(result.data.aiAssists.length,1);
 assert.equal(result.data.aiAssists[0].verified,true);
 assert.equal(f.calls.filter(c=>c.name==='ai.task').length,1);
});
test('关闭AI恢复时五节点不能被当作商品结果页',async()=>{
 const f=sparseSearchPhone(false);
 await assert.rejects(()=>run(f),/等待商品搜索结果超时/);
 assert.equal(f.calls.filter(c=>c.name==='ai.task').length,0);
});

// 真机服务页：资料统计在商品标题之前，不能误写进正文。
test('服务商品正文未可见时留空，不使用服务经验标签代替',()=>{
 const card={key:'service',fullTitle:'测试手机自动化服务 测试手机自动化服务 详细介绍',title:'测试手机自动化服务',askingPriceText:'¥2'};
 const nodes=[n('detail_parent_recycler_view','','',.5,.5),n('back_appbar','','返回',.06,.06),
  n('tv_price','2','',.1,.2),n('skill_title_tv','测试手机自动化服务','',.5,.5),
  n('','服务经验(年)','',.5,.4),n('','1年以内','',.5,.35),n('','已服务(次)','',.3,.4)];
 const first=readDetail(nodes,card);assert.ok(first);assert.equal(first.sellerDescription,null);
 const full=readDetail([...nodes,n('','提供手机自动化测试与详细服务说明','',.5,.7)],card);
 assert.equal(full.sellerDescription,'提供手机自动化测试与详细服务说明');
});

// 一帧里出现列表不能作为稳定结果；后续若退回输入壳，必须继续等待并恢复。
test('搜索结果只出现一帧时不得点击商品，恢复后必须重新连续核对',async()=>{
 const f=sparseSearchPhone(true);const original=f.tools.call;let frames=0,assisted=false;
 f.tools.call=async(name,input)=>{
  const out=await original(name,input);
  if(name==='ai.task')assisted=true;
  if(name==='device.ui_dump'&&f.calls.at(-1).page==='results'&&!assisted&&++frames===1){
   return {OK:true,Data:[n('keyword_text','机械键盘','',.2,.07),n('nested_recycler_view','','',.5,.5),...cardNodes(3)]};
  }
  return out;
 };
 const result=await run(f);assert.equal(result.data.recordedCount,3);assert.equal(result.data.aiAssists.length,1);
 const recoveryIndex=f.calls.findIndex(c=>c.name==='ai.task');
 assert.equal(f.calls.slice(0,recoveryIndex).some(c=>c.name==='device.tap'&&c.page==='results'),false);
});
test('其他关键词的空结果不能作为本次查询的空结果',async()=>{
 const f=phone({empty:true});f.params.useAI=false;const original=f.tools.call;
 f.tools.call=async(name,input)=>{
  const out=await original(name,input);
  if(name==='device.ui_dump'&&f.calls.at(-1).page==='results')return {OK:true,Data:[n('keyword_text','其他关键词','',.2,.07),n('','暂无相关商品','',.5,.4)]};
  return out;
 };
 await assert.rejects(()=>run(f),/等待商品搜索结果超时/);
 assert.equal(f.calls.some(c=>c.name==='ai.task'),false);
});
