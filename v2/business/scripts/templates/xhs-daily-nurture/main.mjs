// 小红书「日常养号」——在推荐流里像人一样浏览。
//
// 写这个模板前先在真机上把两屏结构摸了一遍（mgk-6301f9c4 / 小红书当前版本），
// 得到三条能直接依赖的事实：
//
//   1) 首页卡片：控件 id 全是 0_resource_name_obfuscated，唯一稳定的特征是 content-desc，
//      格式固定为「笔记  <标题> 来自<作者> <N赞>」（视频同理，类型是"视频"）。
//      所以卡片解析只认 desc，不认 id、也不认坐标。
//   2) 打开笔记：按 desc 做无障碍点击（device.ui_click by=desc）能稳定进详情；
//      按坐标点卡片封面不可靠（试过，页面不动）。
//   3) 详情页特征：底部一条操作栏，文字分别是「点赞 N」「收藏 N」「评论 N」；作者名在最上方。
//      用「点赞」这一条就能判断"已经在详情里"，不需要 id。
//
// 安全边界（刻意为之）：
//   · 只做浏览，发布/关注/评论/私信一律不碰
//   · 点赞、收藏默认关闭（写操作会被账号记录），要开必须显式给比例
//   · 认不出页面时最多问 AI 两次，问不出来就停，不瞎点

import { randomInt } from 'node:crypto';

const PKG = 'com.xingin.xhs';
const MAX_RESULT_BYTES = 16384; // 平台对单次输出的硬上限

const normalize = text => String(text ?? '')
  .replace(/[\u200b-\u200f\ufeff]/g, '')
  .replace(/\s+/g, ' ')
  .trim();

const label = node => normalize(node?.text) || normalize(node?.desc);
const clip = (value, max) => {
  const chars = Array.from(String(value ?? ''));
  return chars.length <= max ? String(value ?? '') : chars.slice(0, max).join('') + '…';
};
// 整数随机：[lo, hi] 闭区间。choose 的形状统一成 (lo, hi)，方便测试注入固定值。
const pickInt = (lo, hi) => lo + randomInt(0, Math.max(1, hi - lo + 1));
const pick = (choose, lo, hi) => choose(lo, hi);

// 卡片 desc 的三段式：「笔记  标题 来自作者 317赞」/「视频  标题 来自作者 1.8万赞」
const CARD_RE = /^(笔记|视频)\s+(.+?)\s+来自\s*(\S+?)\s+(\d+(?:\.\d+)?万?)\s*赞$/;

export function parseCards(nodes) {
  const out = [];
  for (const node of nodes || []) {
    const desc = normalize(node?.desc);
    if (!desc) continue;
    const m = CARD_RE.exec(desc);
    if (!m) continue;
    const [, kind, title, author, likes] = m;
    if (!title || !author) continue;
    out.push({
      kind, title: clip(title, 120), author: clip(author, 40), likes,
      key: `${title}\u0000${author}`,
      desc, cx: node.cx, cy: node.cy, w: node.w, h: node.h,
    });
  }
  return out;
}

// tapPointInCard 在卡片【封面区域】取一个带抖动的落点（归一化坐标）。
//
// 【为什么挑封面而不是卡片中心】小红书卡片是一个 FrameLayout，中心常落在标题与
// 作者之间的空隙上，按中心点会"点了但没反应"（真机验证过）；封面在卡片上半部，
// 偏上 5%~30% 的位置稳定能打开。
//
// 【为什么在这里抖动】要随机的是"人点哪里"：不同卡片、不同次点击落点都不同。
// 内核只负责"怎么按下去"（落指停顿、按压时长、抖动），落点由调用方给。
export function tapPointInCard(card, choose = pickInt) {
  const w = Number.isFinite(card?.w) && card.w > 0 ? card.w : 0.48;
  const h = Number.isFinite(card?.h) && card.h > 0 ? card.h : 0.38;
  const jitterX = (choose(0, 1000) / 1000 - 0.5) * w * 0.45;  // 横向 ±22% 卡宽
  const updepth = 0.05 + (choose(0, 1000) / 1000) * 0.25;     // 纵向 5%~30% 卡高
  const clamp = v => Math.min(0.96, Math.max(0.04, Number(v.toFixed(4))));
  return { x: clamp(card.cx + jitterX), y: clamp(card.cy - h * (0.5 - updepth)) };
}

// tapNode 小控件（点赞/收藏）中心取点，带 ±10% 抖动
export function tapNode(node, choose = pickInt) {
  const w = Number.isFinite(node?.w) && node.w > 0 ? node.w : 0.08;
  const h = Number.isFinite(node?.h) && node.h > 0 ? node.h : 0.05;
  const clamp = v => Math.min(0.96, Math.max(0.04, Number(v.toFixed(4))));
  return {
    x: clamp(node.cx + (choose(0, 1000) / 1000 - 0.5) * w * 0.2),
    y: clamp(node.cy + (choose(0, 1000) / 1000 - 0.5) * h * 0.2),
  };
}


// detailSwipeParams 详情页用的"轻拨"：距离短、起点靠中间、时长偏短。
// 小红书详情是可拖动面板，长距离拖动会把评论区整张拉起来（线上踩过）。
export function detailSwipeParams(choose = pickInt) {
  const startX = choose(44, 56) / 100 + (pickInt(0, 6) - 3) / 1000;
  const driftX = (pickInt(0, 10) - 5) / 100;
  const startY = choose(52, 64) / 100;
  const distance = choose(8, 16) / 100;
  const clamp = v => Math.min(0.96, Math.max(0.04, Number(v.toFixed(3))));
  return { x: clamp(startX), y: clamp(startY), x2: clamp(startX + driftX), y2: clamp(startY - distance),
    dur: choose(420, 950) };
}

// stillInNote 比 inNoteDetail 宽松：只要还在这条笔记的页面里就算"没走"。
// inNoteDetail 依赖底部操作栏（点赞/收藏/评论），而评论区被拉起来时那一条会被盖住 ——
// 用它判断"有没有离开详情"会误判成离开，把整轮任务判死。
export function stillInNote(nodes) {
  if (inNoteDetail(nodes)) return true;
  const texts = (nodes || []).map(label).filter(Boolean);
  return texts.some(t => /^共\s*\d+\s*条评论$/.test(t)) ||
    texts.some(t => /^关注$/.test(t)) ||
    texts.some(t => /说点什么|写下你的评论/.test(t)) ||
    texts.some(t => /^[^|]{1,20}$/.test(t) && /回复$/.test(t));
}
// 详情页：底部操作栏的三条文案，任一条就足以说明"在笔记里"
export function inNoteDetail(nodes) {
  const texts = (nodes || []).map(label).filter(Boolean);
  return texts.some(t => /^点赞\s*\d|^点赞$/.test(t)) ||
    texts.some(t => /^收藏\s*\d/.test(t) && texts.some(x => /^评论\s*\d/.test(x))) ||
    texts.some(t => /^共\s*\d+\s*条评论$/.test(t));
}

export function noteMeta(nodes) {
  const texts = (nodes || []).map(label).filter(Boolean);
  const pickText = re => texts.find(t => re.test(t)) || '';
  const like = /^点赞\s*(\d+(?:\.\d+)?万?)/.exec(texts.find(t => /^点赞/.test(t)) || '');
  return {
    likeText: like ? like[1] : '',
    collectText: (/^收藏\s*(\d+(?:\.\d+)?万?)/.exec(texts.find(t => /^收藏/.test(t)) || '') || [])[1] || '',
    commentText: (/^评论\s*(\d+(?:\.\d+)?万?)/.exec(texts.find(t => /^评论/.test(t)) || '') || [])[1] || '',
    commentHeader: pickText(/^共\s*\d+\s*条评论$/) || '',
  };
}

export function makePlan(params, choose = pickInt) {
  const browseCount = params.browseCount ?? 12;
  const dwellMin = params.dwellMinSec ?? 6, dwellMax = params.dwellMaxSec ?? 20;
  const openDetailRate = params.openDetailRate ?? 80;
  const likeRate = params.likeRate ?? 0, collectRate = params.collectRate ?? 0;
  const allowAIRecovery = params.allowAIRecovery ?? true;
  const endAction = params.endAction ?? 'home';
  const isInt = v => Number.isInteger(v);
  if (!isInt(browseCount) || browseCount < 1 || browseCount > 40 ||
      !isInt(dwellMin) || !isInt(dwellMax) || dwellMin < 2 || dwellMax > 60 || dwellMin > dwellMax ||
      !isInt(openDetailRate) || openDetailRate < 0 || openDetailRate > 100 ||
      !isInt(likeRate) || likeRate < 0 || likeRate > 100 ||
      !isInt(collectRate) || collectRate < 0 || collectRate > 100 ||
      typeof allowAIRecovery !== 'boolean' || !['home', 'lock', 'none'].includes(endAction)) {
    throw new Error('浏览数量、停留区间、点开/点赞/收藏比例、收尾方式无效；下限不能大于上限');
  }
  return {
    browseCount, dwellMin, dwellMax, openDetailRate, likeRate, collectRate, allowAIRecovery, endAction,
    // 每条笔记的停留时长：偏"扫一眼"，偶尔看久一点
    dwellMs: Array.from({ length: browseCount }, (_, i) => {
      const base = choose(dwellMin * 1000, dwellMax * 1000 + 1);
      // 20% 概率看更久（真人刷到感兴趣的会停）
      return i % 5 === 3 ? Math.round(base * 1.4) : base;
    }),
  };
}

// 手势参数随机化（和闲鱼模板同一套思路：起止点/距离/时长都不固定）
export function swipeParams(choose = pickInt) {
  const startX = choose(42, 58) / 100 + (pickInt(0, 6) - 3) / 1000;
  const driftX = (pickInt(0, 12) - 6) / 100;
  const startY = choose(64, 78) / 100;
  const distance = choose(20, 34) / 100;
  const clamp = v => Math.min(0.96, Math.max(0.04, Number(v.toFixed(3))));
  return { x: clamp(startX), y: clamp(startY), x2: clamp(startX + driftX), y2: clamp(startY - distance),
    dur: choose(500, 1400) };
}

export const HANDOFF_KEYS = { home: 3, sleep: 223 };

async function handoff(env, endAction) {
  const { tools, log, sleep } = env;
  if (endAction === 'none') return;
  try {
    await tools.call('device.key', { key: HANDOFF_KEYS.home });
    await sleep(400);
    if (endAction === 'lock') {
      await sleep(300);
      await tools.call('device.key', { key: HANDOFF_KEYS.sleep });
    }
    log('收尾完成：回到桌面' + (endAction === 'lock' ? '并锁屏' : ''));
  } catch (error) {
    log(`收尾失败（不影响业务结果）：${error?.message || error}`);
  }
}

export default async ({ params, tools, log, sleep }) => {
  const plan = makePlan(params);
  try {
    const started = performance.now();
    const callBudget = Math.min(560, 90 + plan.browseCount * 10);
    const timeBudget = 1_700_000;
    let calls = 0;
    const call = async (name, input = {}) => {
      if (calls >= callBudget || performance.now() - started > timeBudget) throw new Error('已到任务时间或调用预算上限');
      calls++;
      const result = await tools.call(name, input);
      if (result?.OK === false) throw new Error(result.Msg || '设备工具未完成');
      return result;
    };
    const read = async () => {
      const result = await call('device.ui_dump');
      if (!Array.isArray(result?.Data)) throw new Error('设备控件树格式不匹配');
      const nodes = result.Data.filter(n => n && n.enabled !== false && n.w > 0 && n.h > 0 &&
        n.cx > 0 && n.cx < 1 && n.cy > 0 && n.cy < 1);
      if (nodes.some(n => /^(请先登录|登录后继续|安全验证|拖动滑块|访问过于频繁)/.test(label(n)))) {
        throw new Error('需要登录或人工确认，停止任务，不处理密码或验证码');
      }
      return nodes;
    };
    const waitFor = async (name, test, rounds = 10) => {
      for (let i = 0; i < rounds; i++) {
        const nodes = await read();
        if (test(nodes)) return nodes;
        await sleep(700);
      }
      return null;
    };

    // ---- 进入 App，停在推荐流 ----
    await call('device.wake');
    await sleep(300);
    await call('device.open_app', { pkg: PKG });
    // 【打开 App 不一定落在推荐流】小红书会回到上次停留的页面（笔记详情、评论页、搜索页）。
    // 先等一会儿推荐流卡片；等不到就按返回退，最多退两次 —— 退不出来才判失败。
    let nodes = await waitFor('首页推荐流', items => parseCards(items).length >= 2, 8);
    for (let back = 1; !nodes && back <= 2; back++) {
      log(`打开后没看到推荐流，按返回第${back}次`);
      await call('device.key', { key: 4 });
      await sleep(pickInt(700, 1400));
      nodes = await waitFor('首页推荐流', items => parseCards(items).length >= 2, 8);
    }
    if (!nodes) throw new Error('打开小红书后没有识别到推荐流卡片，可能停在了登录页或活动页');

    const seen = new Set();
    const records = [];
    const aiAssists = [];
    let stopReason = '';
    let feedScrolls = 0;
    const maxFeedScrolls = Math.max(6, Math.ceil(plan.browseCount / 2));

    while (records.length < plan.browseCount) {
      const cards = parseCards(nodes).filter(c => !seen.has(c.key));
      if (!cards.length) {
        if (feedScrolls >= maxFeedScrolls) { stopReason = 'insufficient_cards'; break; }
        await call('device.swipe', swipeParams());
        feedScrolls++;
        await sleep(pickInt(500, 1500));
        nodes = await waitFor('推荐流保持可见', items => parseCards(items).length > 0, 8);
        if (!nodes) { stopReason = 'feed_lost'; break; }
        continue;
      }
      const card = cards[0];
      const dwellMs = plan.dwellMs[records.length];
      const openDetail = pickInt(0, 100) < plan.openDetailRate;

      if (!openDetail) {
        seen.add(card.key);   // 只看封面也要记住，否则下轮又挑中同一张
        // 只看封面：像人一样扫一眼就走
        log(`浏览${records.length + 1}/${plan.browseCount}（只看封面）：${card.title}`);
        await sleep(Math.max(1200, Math.round(dwellMs * 0.45)));
        records.push({ ...card, opened: false, dwellRequestedMs: dwellMs, dwellElapsedMs: 0, liked: false, collected: false });
        continue;
      }

      // 【点击用坐标，不用无障碍点击】
      //
      // 两件事：
      //  1) 无障碍点击（device.ui_click by=desc）在真机上匹配不上 —— 我们手上的 desc 是
      //     去过零宽字符的，而 a11y 查找按原始文本精确匹配，于是永远"未找到控件"
      //     （线上冒烟就是这个现象：167 个控件里找不到那条 desc）。
      //  2) 就算能匹配，无障碍点击根本不产生触摸事件，和"人点了一下"不是一回事。
      //
      // 所以改成：每次点击前重新读一遍（列表会重排），在卡片封面区域取一个带抖动的落点，
      // 用 device.tap 点下去 —— 内核那边负责落指停顿、按压时长与抖动。
      let clicked = false;
      for (let attempt = 0; attempt < 3 && !clicked; attempt++) {
        const freshCards = parseCards(await read()).filter(c => !seen.has(c.key));
        if (!freshCards.length) {
          await call('device.swipe', swipeParams());
          feedScrolls++;
          await sleep(pickInt(600, 1400));
          continue;
        }
        const fresh = freshCards[0];
        seen.add(fresh.key);
        try {
          const point = tapPointInCard(fresh);
          await sleep(pickInt(150, 600));   // 点开前有个自然的停顿
          await call('device.tap', point);
          clicked = true;
          Object.assign(card, fresh);
        } catch (error) {
          log(`点击第${records.length + 1}条失败（第${attempt + 1}次），换一条：${error?.message || error}`);
          await sleep(pickInt(400, 900));
        }
      }
      if (!clicked) {
        log(`第${records.length + 1}条连续 3 次点不开，跳过`);
        await sleep(pickInt(800, 1600));
        nodes = await read();
        continue;
      }
      const detail = await waitFor('笔记详情', items => inNoteDetail(items), 10);
      if (!detail) {
        // 点开了却没进详情：记一笔就跳过，不硬等（单条失败不该毁整轮）
        log(`第${records.length + 1}条笔记未能进入详情，已跳过：${card.title}`);
        await call('device.key', { key: 4 });
        await sleep(pickInt(600, 1200));
        nodes = await waitFor('推荐流保持可见', items => parseCards(items).length > 0, 8);
        if (!nodes) { stopReason = 'feed_lost'; break; }
        records.push({ ...card, opened: false, enterFailed: true, dwellRequestedMs: dwellMs, dwellElapsedMs: 0, liked: false, collected: false });
        continue;
      }

      const meta = noteMeta(detail);
      log(`浏览${records.length + 1}/${plan.browseCount}：${card.title}（赞${meta.likeText || card.likes || '未知'}）`);
      const dwellStart = performance.now();

      // 像人一样往下翻正文/评论：0~2 次，均匀分布在停留时间里
      const slides = pickInt(0, 2);
      let slid = 0;
      let leftDetail = false;
      for (let elapsed = 0; elapsed < dwellMs;) {
        const step = Math.min(pickInt(350, 1400), dwellMs - elapsed);
        await sleep(step);
        elapsed += step;
        if (slid >= slides) continue;
        const at = Math.round(dwellMs * (slid + 1) / (slides + 1));
        if (elapsed < at) continue;
        // 【详情页下拉要用"轻轻一拨"，不能套列表那套参数】
        // 小红书笔记详情是一张可拖动的面板：起点 0.64~0.78、一次拖 0.2~0.34 屏，
        // 很容易把评论区整张拉起来，底部"点赞/收藏/评论"跟着消失 —— 判据于是以为
        // "离开了详情"，整轮任务在最后一条上失败（线上任务 bZCC4NW23HL6QOE5NYUGJBHTP2H-1）。
        await call('device.swipe', detailSwipeParams());
        slid++;
        await sleep(pickInt(400, 1200));
        nodes = await read();
        if (stillInNote(nodes)) continue;
        // 面板可能被拉起来了：按一次返回收回去，再判一次；还不行就当作离开了这条
        await call('device.key', { key: 4 });
        await sleep(pickInt(500, 1000));
        nodes = await read();
        if (!stillInNote(nodes)) { leftDetail = true; break; }
      }

      // 【停留期间离开了这条笔记：记一笔跳过，不要让整轮失败】
      // 线上这条任务就是在最后一条上因"详情页已离开"整轮判死（前面 10 条都成功了）。
      if (leftDetail) {
        log(`第${records.length + 1}条停留期间离开了详情，按跳过处理`);
        await call('device.key', { key: 4 });
        await sleep(pickInt(600, 1200));
        nodes = await waitFor('回到推荐流', items => parseCards(items).length > 0, 8);
        if (!nodes) { stopReason = 'feed_lost'; break; }
        records.push({ ...card, opened: false, leftDetail: true, dwellRequestedMs: dwellMs, dwellElapsedMs: 0, liked: false, collected: false });
        continue;
      }

      let liked = false, collected = false;
      if (plan.likeRate > 0 && pickInt(0, 100) < plan.likeRate) {
        const like = nodes.find(n => /^点赞/.test(label(n)));
        if (like) {
          await sleep(pickInt(200, 700));   // 点赞前也停一下，别读完立刻点
          await call('device.tap', tapNode(like));
          liked = true;
          await sleep(pickInt(500, 1200));
        }
      }
      if (plan.collectRate > 0 && pickInt(0, 100) < plan.collectRate) {
        const star = nodes.find(n => /^收藏/.test(label(n)));
        if (star) {
          await sleep(pickInt(200, 700));
          await call('device.tap', tapNode(star));
          collected = true;
          await sleep(pickInt(400, 1000));
        }
      }

      records.push({
        ...card, opened: true, dwellRequestedMs: dwellMs,
        dwellElapsedMs: Math.round(performance.now() - dwellStart),
        liked, collected, ...meta,
        // 详情页拿不到点赞数时，回退用卡片上的那个数（卡片 desc 里一定有）
        likeText: meta.likeText || card.likes,
      });

      await call('device.key', { key: 4 });
      await sleep(pickInt(500, 1200));
      nodes = await waitFor('回到推荐流', items => parseCards(items).length > 0, 8);
      if (!nodes) {
        // 认不出推荐流时问 AI 一次（最多两次），问不出来就停
        if (!plan.allowAIRecovery || aiAssists.length >= 2) { stopReason = 'back_to_feed_failed'; break; }
        const answer = await call('ai.task', {
          prompt: '当前在小红书某个页面。请只做一件事：回到首页的推荐流（底部"首页"标签）。' +
            '不要点赞、不要关注、不要评论、不要发布。完成后简述你做了什么。',
        });
        aiAssists.push({ stage: '回到推荐流', reason: '返回后未识别到推荐流', verified: false });
        log(`AI 辅助返回：${answer?.summary || '已尝试'}`);
        nodes = await waitFor('回到推荐流', items => parseCards(items).length > 0, 6);
        if (!nodes) { stopReason = 'back_to_feed_failed'; break; }
      }
    }

    // ---- 结果组装（平台上限 16KiB，按四级降级，绝不为体积丢整轮）----
    const opened = records.filter(r => r.opened).length;
    const liked = records.filter(r => r.liked).length;
    const collected = records.filter(r => r.collected).length;
    let compact = false;
    let dropped = 0;
    const render = () => [
      '# 小红书日常养号记录',
      `本次计划 ${plan.browseCount} 条，实际浏览 ${records.length} 条（点开 ${opened} 条，点赞 ${liked}，收藏 ${collected}）。` +
        (stopReason ? `停止原因：${stopReason}。` : '计划已完成。') +
        (dropped ? `其中 ${dropped} 条因结果体积上限未写入正文。` : ''),
      '## 浏览明细',
      ...(compact ? ['正文已精简，明细见结构化数据。'] : records.map((r, i) =>
        `${i + 1}. ${r.title}｜${r.author}｜${r.likes}赞${r.opened ? '｜已点开' : ''}${r.liked ? '｜已点赞' : ''}${r.collected ? '｜已收藏' : ''}`)),
      '## 说明',
      `只做浏览${plan.likeRate ? `与按比例点赞(${plan.likeRate}%)` : ''}${plan.collectRate ? `与收藏(${plan.collectRate}%)` : ''}；不发布、不关注、不评论、不私信。本记录不证明账号权重提升。`,
    ].join('\n\n');

    const output = { markdown: render(), data: {
      schemaVersion: 1, templateVersion: '1.0.0', platform: 'xhs', plan,
      requestedCount: plan.browseCount, recordedCount: records.length, openedCount: opened,
      likedCount: liked, collectedCount: collected, completion: records.length === plan.browseCount ? 'complete' : 'partial',
      stopReason: stopReason || null, aiAssists, records, source: 'visible_ui', independentlyVerified: false,
    } };
    const size = () => Buffer.byteLength(JSON.stringify(output));
    if (size() > MAX_RESULT_BYTES) { compact = true; output.data.presentationCompacted = true; output.markdown = render(); }
    while (size() > MAX_RESULT_BYTES && output.data.records.length > 1) {
      output.data.records.pop();
      dropped++;
      output.data.recordDropped = dropped;
      output.data.recordsTruncated = true;
      output.markdown = render();
    }
    if (size() > MAX_RESULT_BYTES) throw new Error('单条结果已超过 16KiB 上限，请减少浏览数量');
    log(`结束：计划${plan.browseCount}条、记录${records.length}条（点开${opened}）`);
    return output;
  } finally {
    await handoff({ tools, log, sleep }, plan.endAction);
  }
};
