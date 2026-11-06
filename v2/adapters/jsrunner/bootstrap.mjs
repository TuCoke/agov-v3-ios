import { createInterface } from 'node:readline';
import { pathToFileURL } from 'node:url';

// stdout 只传协议；每个任务拥有自己的进程、变量和模块缓存。
const write = process.stdout.write.bind(process.stdout);
const exit = process.exit.bind(process);
const send = (value, callback) => write(JSON.stringify(value) + '\n', callback);
let initResolve;
const initialized = new Promise(resolve => { initResolve = resolve; });
let pending;
let sequence = 0;
const lines = createInterface({ input: process.stdin, crlfDelay: Infinity });
lines.on('line', line => {
  try {
    const message = JSON.parse(line);
    if (message.type === 'init') initResolve(message);
    else if (message.type === 'reply' && pending && message.id === pending.id) {
      const current = pending;
      pending = undefined;
      if (message.ok) current.resolve(message.output);
      else current.reject(new Error(message.error || '工具调用失败'));
    } else throw new Error('协议消息无效');
  } catch { exit(2); }
});
lines.on('close', () => exit(2));

const log = (...args) => send({ type: 'log', message: args.map(String).join(' ').slice(0, 2000) });
console.log = console.info = console.warn = console.error = log;

try {
  const input = await initialized;
  const call = (capability, params = {}) => {
    // 同一手机上的工具顺序执行，禁止 Promise.all 抢同一屏幕。
    if (pending) return Promise.reject(new Error('请 await 上一个工具调用后再继续'));
    const id = ++sequence;
    return new Promise((resolve, reject) => {
      pending = { id, resolve, reject };
      send({ type: 'call', id, capability, input: params });
    });
  };
  const module = await import(pathToFileURL(process.argv[2]).href);
  if (typeof module.default !== 'function') throw new Error('模板必须导出默认执行函数');
  const result = await module.default(Object.freeze({
    params: Object.freeze(input.params), deviceId: input.deviceId,
    tools: Object.freeze({ call }), log,
    sleep: ms => new Promise(resolve => setTimeout(resolve, Math.min(60000, Math.max(0, Number(ms) || 0)))),
  }));
  if (pending) throw new Error('模板遗漏 await，工具仍在执行');
  const output = result === undefined ? null : result;
  if (Buffer.byteLength(JSON.stringify(output)) > 16384) throw new Error('模板结果超过 16KB，请保存证据引用');
  // 写完终态立即退出，遗留定时器和打开的句柄不能让已完成任务常驻。
  send({ type: 'done', output }, () => exit(0));
} catch (error) {
  // 只回错误摘要，不回堆栈：模板源码和宿主机路径不进普通用户视野。
  //
  // 【为什么必须回摘要】模板是平台自己的固定脚本，失败时只回一句"执行失败"
  // 会让排查退化成猜。线上真实案例：闲鱼模板失败，日志只有
  // "模板执行失败，请检查模板逻辑与工具记录"，完全看不出卡在哪一步。
  const message = String((error && error.message) || '').slice(0, 300);
  send({ type: 'failed', message }, () => exit(1));
}
