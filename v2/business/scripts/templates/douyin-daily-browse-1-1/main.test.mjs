import test from 'node:test';
import assert from 'node:assert/strict';
import run, { makePlan, sampleComments } from './main.mjs';

// 固定页面夹具与真实工具签名一致；测试不会访问手机、模型或公网。
function phone({ aiFails = false, duplicateNext = false, inputFails = false, noComments = false, manyComments = false,
  longText = false, interruptWatch = false, cancelWatch = false, vanishComment = false } = {}) {
  const prefix = 'com.ss.android.ugc.aweme:id/';
  const calls = [];
  let page = 'home';
  let keyword = '';
  let selected = false;
  let index = 1;
  let commentGone = false;
  const node = (name, text, desc, cx, cy, extra = {}) => ({
    id: prefix + name, text, desc, cx, cy, w: 0.1, h: 0.05, enabled: true, ...extra,
  });
  const nodes = () => {
    if (page === 'home') return [node('search', '', '搜索', 0.9, 0.06)];
    if (page === 'input') return [
      node('et_search_kw', keyword, '', 0.4, 0.06, { editable: true }),
      node('search', '搜索', '', 0.9, 0.06),
    ];
    if (page === 'results') return [
      node('tab', '视频', '', 0.25, 0.12, { id: 'android:id/text1', selected }),
      node('desc', '离屏旧视频', '', -0.25, 0.5),
      node('desc', '无效旧边界', '', 0.25, 0.5, { h: -0.5 }),
      node('desc', '视频1', '', 0.25, 0.5),
    ];
    if (page === 'comments') return [
      node('e7f', '评论 10', '', 0.2, 0.36),
      ...Array.from({ length: noComments || commentGone ? 0 : manyComments ? 7 : 1 }, (_, item) => node('content',
        longText ? `评论${item}` + '长评论🙂'.repeat(100) : item ? `评论${item}` : '这个怎么做？', '', 0.5, 0.4 + item * 0.06)),
      node('close-other', '', '关闭', 0.9, 0.95),
      node('back_btn', '', '关闭', 0.94, 0.36),
    ];
    return [
      node('user_avatar', '', `作者${index}` + (longText ? '长名称🙂'.repeat(100) : ''), 0.9, 0.4),
      node('desc', `视频${index}` + (longText ? '长视频标题🙂'.repeat(100) : ''), '', 0.4, 0.8),
      node('like', '', '未点赞，喜欢20，按钮', 0.9, 0.5),
      node('comment_container', '', '评论10，按钮', 0.9, 0.6),
    ];
  };
  const sleeps = [];
  return { calls, sleeps, params: { videoMinCount: 3, videoMaxCount: 3, watchMinSec: 3, watchMaxSec: 3,
    commentReadPercent: 100, commentMinCount: 1, commentMaxCount: 1, commentMinSec: 1, commentMaxSec: 1 },
    log() {}, sleep: async ms => {
      sleeps.push(ms);
      if (ms === 3000 && cancelWatch) throw new Error('任务已取消');
      if (ms === 3000 && interruptWatch) page = 'home';
      if (ms === 1000 && page === 'comments' && vanishComment) commentGone = true;
    }, tools: {
    call: async (name, input) => {
      calls.push({ name, input });
      if (name === 'device.wake') return { OK: true };
      if (name === 'device.open_app') { page = 'home'; return { OK: true }; }
      if (name === 'device.current_app') return { OK: true, Msg: 'com.ss.android.ugc.aweme' };
      if (name === 'device.ui_dump') return { OK: true, Data: nodes() };
      if (name === 'device.text') {
        if (inputFails) throw new Error('命令结果未知');
        keyword = input.text; return { OK: true };
      }
      if (name === 'device.tap') {
        assert.ok(input.x > 0 && input.x < 1 && input.y > 0 && input.y < 1);
        if (page === 'home') page = 'input';
        else if (page === 'input' && input.x === 0.9) page = 'results';
        else if (page === 'results' && input.y === 0.12) selected = true;
        else if (page === 'results' && input.y === 0.5) page = 'player';
        else if (page === 'player' && input.y === 0.6) page = 'comments';
        else if (page === 'comments') {
          assert.equal(input.y, 0.36, '不能点中另一个关闭控件'); page = 'player';
        }
        return { OK: true };
      }
      if (name === 'device.swipe') { if (!duplicateNext) index++; return { OK: true }; }
      if (name === 'ai.task') {
        assert.equal(index, 3, 'AI不能提前接管固定采集');
        if (aiFails) throw new Error('模型暂不可用');
        return { ok: true, outcome: 'finished', summary: '## 观察与建议\n评论中有人询问做法。' };
      }
      throw new Error(`未预期的能力：${name}`);
    },
  } };
}

test('固定脚本采集完成后仅调用一次AI，保留原始数据', async () => {
  const f = phone();
  const result = await run(f);
  assert.equal(result.data.recordedCount, 3);
  assert.equal(result.data.analysisState, 'completed');
  assert.deepEqual(result.data.commentSamples.map(item => item.text), ['这个怎么做？', '这个怎么做？', '这个怎么做？']);
  assert.deepEqual(result.data.records.map(item => item.dwellRequestedMs), [3000, 3000, 3000]);
  assert.equal(result.data.plan.count, 3);
  assert.equal(f.calls.filter(x => x.name === 'ai.task').length, 1);
  assert.match(result.markdown, /观察与建议/);
  assert.ok(Buffer.byteLength(JSON.stringify(result)) <= 16384);
});

test('随机区间两端包含，概率0/100及上下限错误明确处理', () => {
  const low = makePlan({}, min => min);
  assert.equal(low.count, 3);
  assert.ok(low.videos.every(item => item.dwellMs === 8000 && item.commentSelected));
  const high = makePlan({}, (_min, max) => max - 1);
  assert.equal(high.count, 5);
  assert.ok(high.videos.every(item => item.dwellMs === 18000 && !item.commentSelected));
  assert.ok(makePlan({ commentReadPercent: 0 }, min => min).videos.every(item => !item.commentSelected));
  const all = makePlan({ commentReadPercent: 100 }, (_min, max) => max - 1);
  assert.ok(all.videos.every(item => item.commentCount === 3 && item.commentDwellMs.every(ms => ms === 5000)));
  for (const invalid of [{ videoMinCount: 5, videoMaxCount: 3 }, { watchMinSec: 20, watchMaxSec: 10 },
    { commentMinCount: 3, commentMaxCount: 1 }, { commentMinSec: 7, commentMaxSec: 2 }, { commentReadPercent: 101 }]) {
    assert.throws(() => makePlan(invalid), /区间无效|概率/);
  }
});

test('可见评论不放回抽样，去重、空白和不足数量都不凑数', () => {
  const result = sampleComments([{ text: '甲' }, { text: '' }, { text: '甲' }, { text: ' 乙 ' }, { text: '丙' }], 2, min => min);
  assert.equal(result.availableCount, 3);
  assert.equal(result.values.length, 2);
  assert.equal(new Set(result.values).size, 2);
  assert.notDeepEqual(result.values, ['甲', '乙'], '应从整个可见集合抽样，不固定截取开头');
  assert.deepEqual(sampleComments([{ text: '甲' }], 3).values, ['甲']);
});

test('未抽中评论不打开面板，评论不足与全局配额如实记录', async () => {
  const skip = phone(); skip.params.commentReadPercent = 0; skip.params.useAI = false;
  const skipped = await run(skip);
  assert.equal(skipped.data.commentSamples.length, 0);
  assert.ok(skipped.data.records.every(item => item.commentRead.decision === 'not_selected'));
  assert.equal(skip.calls.filter(item => item.name === 'device.tap' && item.input.y === 0.6).length, 0);
  const empty = phone({ noComments: true }); empty.params.useAI = false;
  const missing = await run(empty);
  assert.ok(missing.data.records.every(item => item.commentRead.availableCount === 0 && item.commentRead.recordedCount === 0));
  const quota = phone({ manyComments: true });
  quota.params.commentMinCount = quota.params.commentMaxCount = 3;
  quota.params.useAI = false;
  const capped = await run(quota);
  assert.equal(capped.data.commentSamples.length, 6);
  assert.equal(capped.data.records[2].commentRead.decision, 'quota_exhausted');
});

test('上限配置的长资料仍保留原始数据且不超过16KiB', async () => {
  const f = phone({ longText: true, manyComments: true });
  f.params.videoMinCount = f.params.videoMaxCount = 5;
  f.params.commentMinCount = f.params.commentMaxCount = 3;
  f.params.useAI = false;
  const result = await run(f);
  assert.equal(result.data.records.length, 5);
  assert.equal(result.data.commentSamples.length, 6);
  assert.ok(Buffer.byteLength(JSON.stringify(result)) <= 16384);
});

test('关闭AI后完全使用固定工具，AI失败也保留固定采集', async () => {
  const fixed = phone(); fixed.params.useAI = false;
  assert.equal((await run(fixed)).data.analysisState, 'disabled');
  assert.equal(fixed.calls.filter(x => x.name === 'ai.task').length, 0);
  const failing = phone({ aiFails: true });
  const result = await run(failing);
  assert.equal(result.data.analysisState, 'failed');
  assert.equal(result.data.records.length, 3);
});

test('写入未知不重发，页面不切换不虚报完成', async () => {
  const input = phone({ inputFails: true });
  await assert.rejects(run(input), /命令结果未知/);
  assert.equal(input.calls.filter(x => x.name === 'device.text').length, 1);
  assert.equal(input.calls.filter(x => x.name === 'ai.task').length, 0);
  const duplicate = phone({ duplicateNext: true });
  await assert.rejects(run(duplicate), /等待新的视频详情超时/);
  assert.equal(duplicate.calls.filter(x => x.name === 'device.swipe').length, 1);
});

test('参数填反在操作手机前拒绝，切换应用和取消后不继续动作', async () => {
  const invalid = phone(); invalid.params.watchMinSec = 20;
  await assert.rejects(run(invalid), /区间无效/);
  assert.equal(invalid.calls.length, 0);
  for (const config of [{ interruptWatch: true }, { cancelWatch: true }]) {
    const f = phone(config);
    await assert.rejects(run(f), /页面发生变化|任务已取消/);
    assert.equal(f.calls.filter(item => item.name === 'ai.task').length, 0);
    assert.equal(f.calls.filter(item => item.name === 'device.swipe').length, 0);
  }
});

test('评论在停留期间消失时不算作完成采集', async () => {
  const f = phone({ vanishComment: true }); f.params.useAI = false;
  const result = await run(f);
  assert.equal(result.data.commentSamples.length, 0);
  assert.equal(result.data.records[0].commentRead.availableCount, 1);
  assert.equal(result.data.records[0].commentRead.recordedCount, 0);
});
