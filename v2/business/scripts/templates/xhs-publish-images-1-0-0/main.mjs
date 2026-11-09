// 小红书图文发布：素材/直链 → 相册 → 编辑页 → 发布页（默认停在这里）。
//
// 【坐标与选择器来源】2026-11-09 在 2211133C / Android 14 / 1080x2400 上逐屏实测：
//
//   底部导航      首页(0.10) 市集(0.30) 发布(0.50) 消息(0.70) 我(0.90)  cy=0.956
//   发布菜单      从相册选择(0.500,0.708) 拍摄(0.788) 写文字(0.869) 取消(0.950)
//   相册选择器    关闭(0.086,0.068) 相簿下拉(0.217,0.068) 草稿箱(0.852,0.068)
//                 标签 全部/视频/照片/实况图/全屏图 (cy 0.116)
//                 网格 ImageView w=0.328 h=0.147，三列 cx=0.164/0.499/0.835，行距 0.151
//                 勾选圈 FrameLayout w=0.128 h=0.058，位于每个格子右上
//                 底部 一键成片(0.281,0.949) 下一步(N)(0.737,0.950)
//   编辑页        返回(0.069,0.072) 下一步(0.857,0.950) 底部滤镜/文字/贴纸…
//   发布页        添加标题(0.519,0.240) 添加正文(0.500,0.390)
//                 存草稿(0.174,0.928) 发布笔记(0.648,0.928)
//
// 【三个坑（都踩过）】
//   ① 勾选必须点"圈"，点图片中心会进单图预览页，后面全错
//   ② 相册默认停在「全部」，必须显式切到 flowImage 相簿
//   ③ 下载后必须入媒体库（download 的 on=true），否则相册里没有这个相簿
//
// 本模板默认【不点发布笔记】：publish=false 时停在发布页，留给人工复核。

import { performance } from 'node:perf_hooks';

const pkg = 'com.xingin.xhs';
// 固定目录：每次发布前清空，勾选是按位置点的，留着上次的图必然选错。
const IMAGE_DIR = '/sdcard/Pictures/flowImage';
const ALBUM_NAME = 'flowImage';

const clip = (text, length) => Array.from(String(text ?? '')).slice(0, length).join('');
export const normalize = text => String(text ?? '').replace(/[\u200b-\u200d\u2060\ufeff]/g, '').replace(/\s+/g, ' ').trim();
const label = node => normalize(node?.text) || normalize(node?.desc);

// ── 纯函数：参数与页面识别（测试直接覆盖这些）──────────────────────────

// parseImages 接收数组或"一行一条"的文本，校验成 http(s) 地址。
export function parseImages(value) {
  const list = Array.isArray(value) ? value : typeof value === 'string' ? value.split(/\r?\n/) : [];
  const out = [];
  const bad = [];
  for (const raw of list) {
    const url = normalize(raw);
    if (!url) continue;
    if (!/^https?:\/\/[^\s]+$/i.test(url)) { bad.push(clip(url, 60)); continue; }
    if (!out.includes(url)) out.push(url);
    if (out.length >= 9) break;
  }
  return { images: out, invalid: bad };
}

export function makePlan(params) {
  const { images, invalid } = parseImages(params.images);
  const title = clip(normalize(params.title), 20);
  const body = clip(String(params.body ?? ''), 1000);
  const maxImages = params.maxImages ?? 3;
  // finish 决定最后一步做什么：stop=停在发布页(默认)、draft=存草稿、publish=直接发布。
  // 兼容旧参数：以前是布尔 publish，true 视同 publish。
  const legacyPublish = params.publish === true;
  const finish = params.finish ?? (legacyPublish ? 'publish' : 'stop');
  const prePublishWaitSec = params.prePublishWaitSec ?? 5;
  const endAction = params.endAction ?? 'home';
  if (!images.length) throw new Error(`没有可用的图片地址${invalid.length ? `（${invalid.length} 条格式不对）` : ''}`);
  if (!Number.isInteger(maxImages) || maxImages < 1 || maxImages > 9) throw new Error('最多用几张必须在 1~9 之间');
  if (!['stop', 'draft', 'publish'].includes(finish)) throw new Error('结束动作只能是 停在发布页 / 存草稿 / 直接发布');
  if (!Number.isInteger(prePublishWaitSec) || prePublishWaitSec < 0 || prePublishWaitSec > 60) throw new Error('发布前停留必须在 0~60 秒');
  if (!['home', 'lock', 'none'].includes(endAction)) throw new Error('结束后设备状态无效');
  return { images: images.slice(0, maxImages), invalid, title, body, maxImages, finish, prePublishWaitSec, endAction };
}

export const isPublishMenu = nodes => nodes.some(n => label(n) === '从相册选择');
export const isAlbumPicker = nodes => nodes.some(n => label(n) === '草稿箱') && nodes.some(n => /^(全部|视频|照片|实况图|全屏图)$/.test(label(n)));
export const isEditor = nodes => nodes.some(n => label(n) === '滤镜') && nodes.some(n => /^下一步/.test(label(n)));
export const isPublishPage = nodes => nodes.some(n => label(n) === '发布笔记') && nodes.some(n => label(n) === '添加标题');

// findText 返回第一个文字匹配的节点（精确优先，其次包含）。
export function findText(nodes, text, { contains = false } = {}) {
  return nodes.find(n => label(n) === text) || (contains ? nodes.find(n => label(n).includes(text)) : undefined);
}

// pickCircles 找出所有勾选圈，按阅读顺序返回点击点。
//
// 用几何特征而不是文字：圈是 FrameLayout，尺寸约 0.128×0.058，没有文字。
// 图片格是 ImageView，0.328×0.147 —— 两者尺寸差一倍，不会混。
export function pickCircles(nodes) {
  const circles = nodes.filter(n =>
    /FrameLayout/.test(n.class || '') && !label(n) &&
    n.w >= 0.10 && n.w <= 0.16 && n.h >= 0.04 && n.h <= 0.07 &&
    n.cy > 0.14 && n.cy < 0.92 && n.cx > 0.1 && n.cx < 0.98);
  const seen = new Set();
  return circles
    .sort((a, b) => (a.cy - b.cy) || (a.cx - b.cx))
    .filter(n => {
      const key = `${n.cx.toFixed(2)},${n.cy.toFixed(2)}`;
      if (seen.has(key)) return false;
      seen.add(key);
      return true;
    })
    .map(n => ({ x: n.cx, y: n.cy }));
}

export function findAlbumDropdown(nodes) {
  // 相册页顶部左侧显示当前相簿名（"全部"或"flowImage"），点在它上面弹出相簿列表。
  const header = nodes.filter(n => n.cy < 0.1 && n.cx > 0.15 && n.cx < 0.4 && label(n));
  return header.find(n => n.text) || header[0];
}

export const findNext = nodes => findText(nodes, '下一步', { contains: true });

// 结束动作的中文说法，正文和结果里共用一份。
export const FINISH_LABEL = { stop: '停在发布页（未发布）', draft: '已存草稿', publish: '已点「发布笔记」' };

// renderResult 组装给人看的正文。
export function renderResult(plan, outcome) {
  const line = value => clip(value ?? '', 160).replace(/\s+/g, ' ');
  return [
    '# 小红书图文发布',
    `状态：${FINISH_LABEL[outcome.finished] || FINISH_LABEL.stop}；图片 ${outcome.uploaded} 张；标题：${line(plan.title) || '未填'}。`,
    '## 图片',
    ...plan.images.map((url, i) => `${i + 1}. ${line(url)}`),
    '## 正文（摘要）',
    line(plan.body) || '（空）',
    '## 说明',
    '图片先落到设备相册的 flowImage 目录并入库，再从小红书相册里按位置勾选。最后一步由「做完之后」决定：停在发布页 / 存草稿 / 直接发布。',
  ].join('\n\n');
}

// ── 主流程 ───────────────────────────────────────────────────────────

export default async function run({ params, tools, log, sleep }) {
  const plan = makePlan(params);
  const started = performance.now();
  let requests = 0;
  let imeOpen = false;

  const call = async (name, input = {}) => {
    if (requests >= 240 || performance.now() - started > 830000) throw new Error('已到任务时间或调用预算上限');
    requests++;
    const result = await tools.call(name, input);
    if (result?.OK === false) throw new Error(result.Msg || `设备工具 ${name} 未完成`);
    return result;
  };
  const read = async () => {
    const result = await call('device.ui_dump');
    if (!Array.isArray(result?.Data)) throw new Error('设备控件树格式不匹配');
    return result.Data.filter(n => n.enabled !== false && n.w > 0 && n.h > 0 && n.cx > 0 && n.cx < 1 && n.cy > 0 && n.cy < 1);
  };
  const tapAt = async (x, y, purpose) => {
    await call('device.tap', { x, y });
    log(`${purpose} @(${x.toFixed(3)},${y.toFixed(3)})`);
  };
  const tapNode = async (node, purpose) => tapAt(node.cx, node.cy, purpose);
  const waitFor = async (name, test, tries = 12, optional = false) => {
    for (let i = 0; i < tries; i++) {
      const nodes = await read();
      if (test(nodes)) return nodes;
      await sleep(900);
    }
    if (optional) return null;
    throw new Error(`等待${name}超时`);
  };
  const closeIME = async () => { if (imeOpen) { await call('device.ime_off'); imeOpen = false; } };

  try {
    log(`发布计划：${plan.images.length} 张图，标题「${clip(plan.title, 20) || '空'}」，结束动作：${FINISH_LABEL[plan.finish]}`);

    // ① 准备图片：清空目录 → 逐张下载并入库
    await call('device.wake');
    await sleep(300);
    await call('device.clear_dir', { path: IMAGE_DIR });
    const saved = [];
    for (const [index, url] of plan.images.entries()) {
      const path = `${IMAGE_DIR}/p${index + 1}.jpg`;
      const result = await call('device.download', { val: url, path, value: 60, on: true });
      const size = Number(result?.Data?.size ?? 0);
      if (!size) throw new Error(`第 ${index + 1} 张下载失败：${url}`);
      saved.push({ path, size });
      log(`第 ${index + 1}/${plan.images.length} 张已入库：${size} 字节`);
    }
    const listing = await call('device.file_list', { path: IMAGE_DIR });
    const files = Array.isArray(listing?.Data?.entries) ? listing.Data.entries.filter(e => !e.isDir) : [];
    if (files.length < saved.length) throw new Error(`相册目录只有 ${files.length} 张，少于预期的 ${saved.length}`);

    // ② 打开小红书并进入发布
    await call('device.open_app', { pkg });
    await sleep(4000);
    let nodes = await read();
    const draft = findText(nodes, '存草稿');
    if (draft) { // 上次没发完的笔记会弹「继续编辑」，点存草稿收起，绝不点去编辑
      await tapNode(draft, '收起上次的草稿弹窗');
      await sleep(1500);
      nodes = await read();
    }
    const publishTab = nodes.find(n => label(n) === '发布' && n.cy > 0.9);
    if (!publishTab) throw new Error('找不到底部「发布」入口');
    await tapNode(publishTab, '点底部发布');
    nodes = await waitFor('发布菜单', isPublishMenu);
    await tapNode(findText(nodes, '从相册选择'), '从相册选择');

    // ③ 相册：可能先弹相册权限（一次性）
    nodes = await waitFor('相册选择器', isAlbumPicker, 12, true);
    if (!nodes) {
      const allow = findText(await read(), '允许访问全部照片');
      if (!allow) throw new Error('没进入相册选择页');
      await tapNode(allow, '允许小红书访问相册');
      nodes = await waitFor('相册选择器', isAlbumPicker);
    }

    // ④ 切到 flowImage 相簿
    const dropdown = findAlbumDropdown(nodes);
    if (!dropdown) throw new Error('找不到相簿下拉');
    await tapNode(dropdown, '打开相簿列表');
    await sleep(1200);
    const albumNodes = await read();
    const album = findText(albumNodes, ALBUM_NAME);
    if (!album) throw new Error(`相簿列表里没有 ${ALBUM_NAME}（图片可能没入媒体库）`);
    await tapNode(album, `切到 ${ALBUM_NAME} 相簿`);
    await sleep(1500);

    // ⑤ 逐张勾选（点圈，不点图片中心）
    nodes = await read();
    const circles = pickCircles(nodes);
    if (circles.length < plan.images.length) throw new Error(`相册里只有 ${circles.length} 个可选格子，少于 ${plan.images.length} 张`);
    for (let i = 0; i < plan.images.length; i++) {
      await tapAt(circles[i].x, circles[i].y, `勾选第 ${i + 1} 张`);
      await sleep(500);
    }
    const picked = await read();
    const nextWithCount = picked.find(n => new RegExp(`下一步\\(${plan.images.length}\\)`).test(label(n)));
    if (!nextWithCount) throw new Error(`勾选后没有出现「下一步(${plan.images.length})」，勾选可能没生效`);
    await tapNode(nextWithCount, `下一步（已选 ${plan.images.length} 张）`);

    // ⑥ 编辑页 → 下一步 → 发布页
    nodes = await waitFor('编辑页', isEditor);
    await tapNode(findNext(nodes), '编辑页下一步');
    nodes = await waitFor('发布页', isPublishPage);
    log('已到发布页');

    // ⑦ 填标题与正文
    if (plan.title) {
      const titleField = findText(nodes, '添加标题') || nodes.find(n => /EditText/.test(n.class || '') && n.cy < 0.3);
      if (!titleField) throw new Error('找不到标题输入框');
      await tapNode(titleField, '聚焦标题');
      await sleep(600);
      await call('device.ime_on'); imeOpen = true;
      await call('device.text', { text: plan.title });
      await sleep(600);
    }
    if (plan.body) {
      const bodyField = findText(nodes, '添加正文') || nodes.find(n => /EditText/.test(n.class || '') && n.cy > 0.3 && n.cy < 0.6);
      if (!bodyField) throw new Error('找不到正文输入框');
      await tapNode(bodyField, '聚焦正文');
      await sleep(600);
      if (!imeOpen) { await call('device.ime_on'); imeOpen = true; }
      await call('device.text', { text: plan.body });
      await sleep(600);
    }
    await closeIME();

    // 【键盘会挡住底部「发布笔记」——这里刻意不做任何"收键盘"动作】
    //
    // 实测过三种做法，都不安全：
    //   · 按返回键：键盘开着时只收键盘，但键盘已收起时会退到编辑页（真机踩到过，
    //     整轮跑完人却停在编辑页，容易误判"发出去了"）
    //   · 点键盘上方工具栏的「完成」：那个按钮不在控件树里，只能写死坐标，
    //     坐标随键盘高度变，不同机型必错
    //   · 点空白处：正文框本身很高，空白点基本都落在正文里，键盘不会收
    // 所以这里保持键盘原样：内容已经填好，剩下的"收键盘/发布"由人来做。

    // ⑧ 最后一步按 plan.finish 决定：停在发布页 / 存草稿 / 直接发布
    if (plan.prePublishWaitSec > 0) await sleep(plan.prePublishWaitSec * 1000);

    if (plan.finish === 'stop') {
      log('停在发布页（未点存草稿也未发布）；需要发或存草稿请在手机上操作');
      return {
        markdown: renderResult(plan, { finished: 'stop', uploaded: saved.length }),
        data: { schemaVersion: 1, templateVersion: '1.0.0', platform: 'xhs', plan,
          uploaded: saved.length, published: false, drafted: false, stoppedAt: 'publish_page',
          requests, source: 'visible_ui', independentlyVerified: false },
      };
    }

    // 两个按钮都在发布页底部：存草稿(0.174,0.928) / 发布笔记(0.648,0.928)。
    // 用文字找，找不到就用固定坐标兜底（真机实测位置稳定，两个按钮同一行）。
    const finalNodes = await read();
    const target = plan.finish === 'draft' ? '存草稿' : '发布笔记';
    const button = findText(finalNodes, target);
    if (!button) throw new Error(`发布页上找不到「${target}」`);
    await tapNode(button, plan.finish === 'draft' ? '点存草稿' : '点发布笔记');
    await sleep(4000);

    // 离开发布页 = 动作生效；仍停在发布页多半是被拦住了（内容不合规/网络等）。
    const after = await read();
    const left = !isPublishPage(after);
    if (plan.finish === 'draft') {
      log(left ? '已存草稿，可在小红书「草稿箱」继续编辑' : '点了存草稿但仍在发布页，请人工确认');
      return {
        markdown: renderResult(plan, { finished: 'draft', uploaded: saved.length }) +
          (left ? '' : '\n\n注意：点击存草稿后仍停在发布页，可能没存上，需要人工确认。'),
        data: { schemaVersion: 1, templateVersion: '1.0.0', platform: 'xhs', plan,
          uploaded: saved.length, published: false, drafted: left, stoppedAt: left ? 'drafted' : 'publish_page',
          requests, source: 'visible_ui', independentlyVerified: false },
      };
    }
    log(left ? '已发布' : '点了发布但仍在发布页，请人工确认是否发出');
    return {
      markdown: renderResult(plan, { finished: 'publish', uploaded: saved.length }) +
        (left ? '' : '\n\n注意：点击后仍停在发布页，可能没发出去，需要人工确认。'),
      data: { schemaVersion: 1, templateVersion: '1.0.0', platform: 'xhs', plan,
        uploaded: saved.length, published: left, drafted: false, stoppedAt: left ? 'published' : 'publish_page',
        requests, source: 'visible_ui', independentlyVerified: false },
    };
  } finally {
    try { await closeIME(); } catch { /* 收尾失败不影响结果 */ }
    if (plan.endAction === 'none') return;
    try {
      await tools.call('device.key', { key: 3 });
      if (plan.endAction === 'lock') { await sleep(600); await tools.call('device.key', { key: 223 }); }
    } catch { /* 忽略收尾错误 */ }
  }
}
