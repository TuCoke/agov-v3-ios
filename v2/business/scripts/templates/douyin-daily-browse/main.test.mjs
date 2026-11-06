import test from 'node:test';
import assert from 'node:assert/strict';
import run from './main.mjs';

// 固定页面夹具与真实工具签名一致；测试不会访问手机、模型或公网。
function phone({ aiFails = false, duplicateNext = false, inputFails = false } = {}) {
  const prefix = 'com.ss.android.ugc.aweme:id/';
  const calls = [];
  let page = 'home';
  let keyword = '';
  let selected = false;
  let index = 1;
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
      node('content', '这个怎么做？', '', 0.5, 0.45),
      node('close-other', '', '关闭', 0.9, 0.95),
      node('back_btn', '', '关闭', 0.94, 0.36),
    ];
    return [
      node('user_avatar', '', `作者${index}`, 0.9, 0.4),
      node('desc', `视频${index}`, '', 0.4, 0.8),
      node('like', '', '未点赞，喜欢20，按钮', 0.9, 0.5),
      node('comment_container', '', '评论10，按钮', 0.9, 0.6),
    ];
  };
  return { calls, params: { videoCount: 3, watchSec: 3 }, log() {}, sleep: async () => {}, tools: {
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
  assert.deepEqual(result.data.commentSamples, ['这个怎么做？']);
  assert.equal(f.calls.filter(x => x.name === 'ai.task').length, 1);
  assert.match(result.markdown, /观察与建议/);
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
