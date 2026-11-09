import test from 'node:test';
import assert from 'node:assert/strict';
import run, { makePlan, parseImages, pickCircles, findAlbumDropdown,
  isPublishMenu, isAlbumPicker, isEditor, isPublishPage, renderResult, FINISH_LABEL } from './main.mjs';

const n = (text, cx, cy, extra = {}) => ({ id: '', text, desc: '', cx, cy, w: 0.12, h: 0.05,
  class: 'android.widget.TextView', enabled: true, ...extra });

// ── 参数与纯函数 ─────────────────────────────────────────────────────

test('图片参数：数组与"一行一条"都接受，非法地址被挑出来', () => {
  const fromArray = parseImages(['https://a.com/1.jpg', ' https://a.com/2.jpg ', 'https://a.com/1.jpg']);
  assert.deepEqual(fromArray.images, ['https://a.com/1.jpg', 'https://a.com/2.jpg'], '重复要去掉');
  const fromText = parseImages('https://a.com/1.jpg\n\nftp://x/2.jpg\nhttps://a.com/3.jpg');
  assert.deepEqual(fromText.images, ['https://a.com/1.jpg', 'https://a.com/3.jpg']);
  assert.equal(fromText.invalid.length, 1, 'ftp 地址应被记为非法');
  assert.equal(parseImages(Array.from({ length: 12 }, (_, i) => `https://a.com/${i}.jpg`)).images.length, 9, '最多 9 张');
});

test('计划：标题截 20 字、正文截 1000 字、张数受 maxImages 限制', () => {
  const plan = makePlan({ images: ['https://a.com/1.jpg', 'https://a.com/2.jpg'],
    title: '这个标题一共有三十多个字符需要被截断掉这样才能测到截断行为', body: 'x'.repeat(1200), maxImages: 1 });
  assert.equal(Array.from(plan.title).length, 20);
  assert.equal(Array.from(plan.body).length, 1000);
  assert.equal(plan.images.length, 1, 'maxImages=1 时只用一张');
  assert.equal(plan.finish, 'stop', '默认停在发布页');
});

test('计划：结束动作支持 stop/draft/publish，并兼容旧的 publish 布尔', () => {
  assert.equal(makePlan({ images: ['https://a.com/1.jpg'], finish: 'draft' }).finish, 'draft');
  assert.equal(makePlan({ images: ['https://a.com/1.jpg'], finish: 'publish' }).finish, 'publish');
  assert.equal(makePlan({ images: ['https://a.com/1.jpg'], publish: true }).finish, 'publish', '旧参数等价');
  assert.equal(makePlan({ images: ['https://a.com/1.jpg'], publish: false }).finish, 'stop');
});

test('计划：参数非法要报清楚', () => {
  assert.throws(() => makePlan({ images: [] }), /没有可用的图片地址/);
  assert.throws(() => makePlan({ images: ['https://a.com/1.jpg'], maxImages: 0 }), /1~9/);
  assert.throws(() => makePlan({ images: ['https://a.com/1.jpg'], finish: 'send' }), /停在发布页/);
  assert.throws(() => makePlan({ images: ['https://a.com/1.jpg'], prePublishWaitSec: 99 }), /0~60/);
  assert.throws(() => makePlan({ images: ['https://a.com/1.jpg'], endAction: 'sleep' }), /无效/);
});

// ── 页面识别 ─────────────────────────────────────────────────────────

const circle = (cx, cy) => ({ id: '', text: '', desc: '', cx, cy, w: 0.128, h: 0.058,
  class: 'android.widget.FrameLayout', enabled: true });
const imageCell = (cx, cy) => ({ id: '', text: '', desc: '', cx, cy, w: 0.328, h: 0.147,
  class: 'android.widget.ImageView', enabled: true });

test('勾选圈：按几何特征识别并按阅读顺序排序，不会被图片格骗到', () => {
  const nodes = [
    circle(0.599, 0.174), circle(0.264, 0.174), circle(0.935, 0.174),
    imageCell(0.164, 0.219), imageCell(0.499, 0.219), imageCell(0.835, 0.219),
    circle(0.264, 0.325),
  ];
  const points = pickCircles(nodes);
  assert.equal(points.length, 4);
  assert.deepEqual(points.slice(0, 3).map(p => Number(p.x.toFixed(3))), [0.264, 0.599, 0.935]);
  assert.equal(Number(points[3].y.toFixed(3)), 0.325, '第二行排在后面');
});

test('页面识别：菜单 / 相册 / 编辑页 / 发布页 各自能认出来', () => {
  assert.equal(isPublishMenu([n('从相册选择', 0.5, 0.708)]), true);
  assert.equal(isAlbumPicker([n('草稿箱', 0.852, 0.068), n('全部', 0.1, 0.116)]), true);
  assert.equal(isEditor([n('滤镜', 0.099, 0.965), n('下一步', 0.857, 0.95)]), true);
  assert.equal(isPublishPage([n('发布笔记', 0.648, 0.928), n('添加标题', 0.519, 0.24)]), true);
  assert.equal(isPublishPage([n('滤镜', 0.099, 0.965)]), false);
});

test('相簿下拉：取顶部左侧那个显示当前相簿名的节点', () => {
  const nodes = [n('关闭', 0.086, 0.068), n('全部', 0.217, 0.068), n('草稿箱', 0.852, 0.068)];
  assert.equal(findAlbumDropdown(nodes).text, '全部');
});

test('结果正文：三种结束动作说法不同', () => {
  const plan = { images: ['https://a.com/1.jpg'], title: '标题', body: '正文' };
  assert.match(renderResult(plan, { finished: 'stop', uploaded: 1 }), /停在发布页/);
  assert.match(renderResult(plan, { finished: 'draft', uploaded: 1 }), /已存草稿/);
  assert.match(renderResult(plan, { finished: 'publish', uploaded: 1 }), /已点「发布笔记」/);
  assert.equal(FINISH_LABEL.stop.includes('未发布'), true);
});

// ── 整条流程（假手机）─────────────────────────────────────────────────

function phone({ albumHas = 3 } = {}) {
  let page = 'home';
  let selected = 0;
  let title = '';
  let body = '';
  const calls = [];
  const circles = Array.from({ length: albumHas }, (_, i) => circle(0.264 + (i % 3) * 0.335, 0.174 + Math.floor(i / 3) * 0.151));
  const cells = Array.from({ length: albumHas }, (_, i) => imageCell(0.164 + (i % 3) * 0.335, 0.219 + Math.floor(i / 3) * 0.151));
  const nodes = () => {
    if (page === 'home') return [n('首页', 0.1, 0.956), n('发布', 0.5, 0.956)];
    if (page === 'menu') return [n('从相册选择', 0.5, 0.708), n('拍摄', 0.5, 0.788), n('写文字', 0.5, 0.869)];
    if (page === 'picker') return [
      n('关闭', 0.086, 0.068), n('flowImage', 0.269, 0.068), n('草稿箱', 0.852, 0.068),
      n('全部', 0.1, 0.116), n('照片', 0.5, 0.116),
      ...circles, ...cells,
      ...(selected ? [n(String(selected), 0.284, 0.165)] : []),
      n('一键成片', 0.281, 0.949), n(`下一步(${selected})`, 0.737, 0.95),
    ];
    if (page === 'albumlist') return [n('全部', 0.22, 0.135), n('Screenshots', 0.287, 0.219), n('flowImage', 0.27, 0.302)];
    if (page === 'editor') return [n('返回', 0.069, 0.069), n('选择音乐', 0.5, 0.069), n('下一步', 0.857, 0.95),
      n('滤镜', 0.099, 0.965), n('文字', 0.206, 0.965)];
    if (page === 'done') return [n('首页', 0.1, 0.956), n('我', 0.9, 0.956)];
    return [n('返回', 0.069, 0.072), n('添加标题', 0.519, 0.24, { class: 'android.widget.EditText' }),
      n('添加正文', 0.5, 0.39, { class: 'android.widget.EditText' }),
      n('存草稿', 0.174, 0.928), n('发布笔记', 0.648, 0.928, { class: 'android.widget.Button' })];
  };
  const hit = (input, node) => Math.abs(input.x - node.cx) < 0.06 && Math.abs(input.y - node.cy) < 0.04;
  return {
    calls,
    params: { images: ['https://a.com/1.jpg', 'https://a.com/2.jpg', 'https://a.com/3.jpg'],
      title: '测试标题', body: '测试正文', maxImages: 3, finish: 'stop', prePublishWaitSec: 0 },
    log() {},
    sleep: async () => {},
    tools: { call: async (name, input) => {
      calls.push({ name, input, page });
      if (name === 'device.wake' || name === 'device.open_app' || name === 'device.current_app') return { OK: true, Msg: 'com.xingin.xhs' };
      if (name === 'device.ime_on' || name === 'device.ime_off' || name === 'device.key') return { OK: true };
      if (name === 'device.clear_dir') return { OK: true, Msg: '已清空' };
      if (name === 'device.download') return { OK: true, Data: { size: 12345 } };
      if (name === 'device.file_list') return { OK: true, Data: { entries: [1, 2, 3].map(i => ({ name: `p${i}.jpg`, isDir: false, size: 12345 })) } };
      if (name === 'device.text') {
        const lastTap = calls.filter(c => c.name === 'device.tap').at(-1)
        if (page === 'publish' && lastTap && Math.abs(lastTap.input.y - 0.24) < 0.05) title = input.text
        else body = input.text
        return { OK: true }
      }
      if (name === 'device.ui_dump') return { OK: true, Data: nodes() };
      if (name === 'device.tap') {
        if (page === 'home' && hit(input, nodes()[1])) { page = 'menu'; return { OK: true }; }
        if (page === 'menu' && hit(input, nodes()[0])) { page = 'picker'; return { OK: true }; }
        if (page === 'picker' && Math.abs(input.y - 0.068) < 0.04 && input.x < 0.4) { page = 'albumlist'; return { OK: true }; }
        if (page === 'albumlist' && Math.abs(input.y - 0.302) < 0.04) { page = 'picker'; return { OK: true }; }
        if (page === 'picker') {
          const idx = circles.findIndex(circleNode => hit(input, circleNode));
          if (idx >= 0) { selected = Math.max(selected, idx + 1); return { OK: true }; }
          if (Math.abs(input.y - 0.95) < 0.03 && selected) { page = 'editor'; return { OK: true }; }
        }
        if (page === 'editor' && Math.abs(input.y - 0.95) < 0.03) { page = 'publish'; return { OK: true }; }
        if (page === 'publish' && Math.abs(input.y - 0.928) < 0.03) { page = 'done'; return { OK: true }; }
        return { OK: true };
      }
      return { OK: true };
    } },
    get title() { return title; },
    get body() { return body; },
    get page() { return page; },
  };
}

const tapsOn = (device, x, y) => device.calls.filter(c => c.name === 'device.tap' &&
  Math.abs(c.input.x - x) < 0.06 && Math.abs(c.input.y - y) < 0.03);

test('整条流程：默认停在发布页，存草稿和发布两个按钮都不点', async () => {
  const device = phone({ albumHas: 3 });
  const result = await run({ ...device, params: device.params });
  assert.equal(result.data.published, false);
  assert.equal(result.data.drafted, false);
  assert.equal(result.data.stoppedAt, 'publish_page');
  assert.equal(result.data.uploaded, 3);
  assert.equal(tapsOn(device, 0.174, 0.928).length, 0, '默认不能点存草稿');
  assert.equal(tapsOn(device, 0.648, 0.928).length, 0, '默认不能点发布');
  assert.equal(device.calls.filter(c => c.name === 'device.download').length, 3, '三张都要下载');
  assert.equal(device.title, '测试标题');
  assert.equal(device.body, '测试正文');
  assert.equal(device.page, 'publish', '页面停在发布页');
});

test('结束动作=存草稿：只点存草稿，不点发布', async () => {
  const device = phone({ albumHas: 3 });
  const result = await run({ ...device, params: { ...device.params, finish: 'draft' } });
  assert.equal(tapsOn(device, 0.174, 0.928).length, 1, '要点存草稿');
  assert.equal(tapsOn(device, 0.648, 0.928).length, 0, '不能点发布');
  assert.equal(result.data.drafted, true);
  assert.equal(result.data.published, false);
  assert.equal(result.data.stoppedAt, 'drafted');
});

test('结束动作=直接发布：只点发布笔记', async () => {
  const device = phone({ albumHas: 3 });
  const result = await run({ ...device, params: { ...device.params, finish: 'publish' } });
  assert.equal(tapsOn(device, 0.648, 0.928).length, 1, '要点发布笔记');
  assert.equal(tapsOn(device, 0.174, 0.928).length, 0, '不能点存草稿');
  assert.equal(result.data.published, true);
  assert.equal(result.data.stoppedAt, 'published');
});

test('整条流程：相册里图不够时明确失败，不去点下一步', async () => {
  const device = phone({ albumHas: 2 });
  await assert.rejects(() => run({ ...device, params: device.params }), /只有 2 个可选格子/);
  assert.equal(tapsOn(device, 0.737, 0.95).length, 0, '不该点下一步');
});