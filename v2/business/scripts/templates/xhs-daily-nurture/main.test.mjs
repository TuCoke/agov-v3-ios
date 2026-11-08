import test from 'node:test';
import assert from 'node:assert/strict';
import { parseCards, inNoteDetail, noteMeta, makePlan, swipeParams, tapPointInCard, tapNode, stillInNote, detailSwipeParams } from './main.mjs';

// 真机采集的两条 desc（小红书当前版本），格式是唯一的稳定特征
const CARD_A = '笔记  和年下弟弟date，感觉自己妈味好浓 来自忧郁的红薯momo 317赞';
const CARD_B = '视频  再见啦，小大人～#徐良演唱会 来自馨瑶 1765赞';
const n = (desc, cx, cy) => ({ id: '', text: '', desc, cx, cy, w: 0.48, h: 0.38, class: 'android.widget.FrameLayout', enabled: true });

test('卡片解析：只认 desc 的三段式', () => {
  const cards = parseCards([n(CARD_A, 0.25, 0.29), n(CARD_B, 0.75, 0.29), n('推荐', 0.1, 0.09), n('', 0.5, 0.5)]);
  assert.equal(cards.length, 2);
  assert.equal(cards[0].kind, '笔记');
  assert.equal(cards[0].title, '和年下弟弟date，感觉自己妈味好浓');
  assert.equal(cards[0].author, '忧郁的红薯momo');
  assert.equal(cards[0].likes, '317');
  assert.equal(cards[1].kind, '视频');
  // 点赞数带"万"也要认
  const wan = parseCards([n('笔记  某某笔记 来自某人 1.8万赞', 0.25, 0.29)]);
  assert.equal(wan[0].likes, '1.8万');
  // 换成别的文案不能误认
  assert.equal(parseCards([n('共 626 条评论', 0.5, 0.5)]).length, 0);
});

test('详情页判据：底部操作栏三条文案', () => {
  const detail = [
    { text: '忧郁的红薯momo', desc: '', cx: 0.2, cy: 0.07, w: 0.2, h: 0.05, enabled: true },
    { text: '点赞 317', desc: '', cx: 0.3, cy: 0.95, w: 0.1, h: 0.05, enabled: true },
    { text: '收藏 65', desc: '', cx: 0.5, cy: 0.95, w: 0.1, h: 0.05, enabled: true },
    { text: '评论 626', desc: '', cx: 0.7, cy: 0.95, w: 0.1, h: 0.05, enabled: true },
  ];
  assert.equal(inNoteDetail(detail), true);
  assert.equal(inNoteDetail([n(CARD_A, 0.25, 0.29)]), false, '首页推荐流不能被当成详情页');
  const meta = noteMeta(detail);
  assert.equal(meta.likeText, '317');
  assert.equal(meta.collectText, '65');
  assert.equal(meta.commentText, '626');
});

test('计划：区间校验与停留分布', () => {
  const plan = makePlan({ browseCount: 3, dwellMinSec: 3, dwellMaxSec: 3 }, lo => lo);
  assert.equal(plan.browseCount, 3);
  assert.equal(plan.dwellMs.length, 3);
  assert.equal(plan.dwellMs[0], 3000);
  // 第 4 条（索引 3）会看更久——用 5 条验证
  const longer = makePlan({ browseCount: 5, dwellMinSec: 3, dwellMaxSec: 3 }, lo => lo);
  assert.ok(longer.dwellMs[3] > 3000, '每 5 条里有一条看得更久');
  assert.throws(() => makePlan({ browseCount: 0 }), /无效/);
  assert.throws(() => makePlan({ browseCount: 41 }), /无效/);
  assert.throws(() => makePlan({ dwellMinSec: 20, dwellMaxSec: 5 }), /无效/);
  assert.throws(() => makePlan({ likeRate: 101 }), /无效/);
  // 点赞/收藏默认关闭：养号默认不该产生写操作
  const d = makePlan({});
  assert.equal(d.likeRate, 0);
  assert.equal(d.collectRate, 0);
});

test('滑动手势参数在合理区间（和真人实测一致）', () => {
  for (const choose of [lo => lo, (_lo, hi) => hi]) {
    const s = swipeParams(choose);
    assert.ok(s.dur >= 500 && s.dur <= 1400, `时长应 500~1400ms，实际 ${s.dur}`);
    assert.ok(s.y - s.y2 >= 0.20 && s.y - s.y2 <= 0.34, `纵向距离应 0.20~0.34 屏，实际 ${(s.y - s.y2).toFixed(3)}`);
    assert.ok(Math.abs(s.x2 - s.x) <= 0.07, '横向漂移不能太大');
    assert.ok(s.y2 > 0 && s.y < 1);
  }
});

// 【拟人化落点】点击必须像人：落在封面区域内、每次位置不同，且不能点到卡片外面。
test('点击落点：在封面内、带随机、不越界', () => {
  const card = { cx: 0.253, cy: 0.287, w: 0.482, h: 0.387 };
  const points = [];
  for (const choose of [lo => lo, (_lo, hi) => hi]) {
    const p = tapPointInCard(card, choose);
    points.push(p);
    assert.ok(p.x > card.cx - card.w / 2 && p.x < card.cx + card.w / 2, `横向越界: ${p.x}`);
    assert.ok(p.y < card.cy && p.y > card.cy - card.h / 2, `必须落在封面上半部: ${p.y}`);
  }
  assert.notDeepEqual(points[0], points[1], '两侧取值不应相同（落点要随机）');

  // 小控件（点赞）也要带抖动，但不能抖到控件外
  const like = { cx: 0.3, cy: 0.95, w: 0.2, h: 0.05 };
  for (const choose of [lo => lo, (_lo, hi) => hi]) {
    const p = tapNode(like, choose);
    assert.ok(Math.abs(p.x - like.cx) <= like.w * 0.1 + 1e-9, '横向抖出控件');
    assert.ok(Math.abs(p.y - like.cy) <= like.h * 0.1 + 1e-9, '纵向抖出控件');
  }
});

// 【线上失败复现】详情页往下拨时把评论面板拉起来了，底部操作栏被盖住 ——
// 不能因此判"离开详情"，更不能让整轮任务失败。
test('评论区被拉起时仍算在笔记里', () => {
  const expanded = [
    // 底部操作栏被评论区盖住了（没有 点赞/收藏/评论 三条），但页面顶部还是作者
    { text: '说点什么...', desc: '', cx: 0.5, cy: 0.97, w: 0.5, h: 0.05, enabled: true },
    { text: '说点什么...', desc: '', cx: 0.5, cy: 0.97, w: 0.5, h: 0.05, enabled: true },
  ];
  assert.equal(inNoteDetail(expanded), false, '底部操作栏确实被盖住了');
  assert.equal(stillInNote(expanded), true, '但仍然是这条笔记的页面');

  // 真的回到列表就不算在笔记里了
  const feed = [{ desc: '笔记  某个标题 来自某人 12赞', text: '', cx: 0.25, cy: 0.3, w: 0.48, h: 0.38, enabled: true }];
  assert.equal(stillInNote(feed), false);
});

// 详情页的拨动必须比列表翻页轻：起点在中间、距离短，避免把面板整张拉起来
test('详情页拨动参数比列表翻页轻', () => {
  for (const choose of [lo => lo, (_lo, hi) => hi]) {
    const d = detailSwipeParams(choose);
    const dy = d.y - d.y2;
    assert.ok(dy >= 0.08 && dy <= 0.17, '详情拨动距离应 0.08~0.17 屏，实际 ' + dy.toFixed(3));
    assert.ok(d.y >= 0.52 && d.y <= 0.64, `起点应在 0.52~0.64，实际 ${d.y}`);
    assert.ok(d.dur >= 420 && d.dur <= 950, `时长应 420~950ms，实际 ${d.dur}`);
  }
});
