// 只运行 Node API，不启动浏览器；复现 React StrictMode 的同步效果重放与真正卸载。
const assert = require('node:assert/strict')
const fs = require('node:fs')
const vm = require('node:vm')
const path = require('node:path')
const ts = require('typescript')
const filename = path.join(__dirname, '../src/features/screen/useH264.ts')
const source = fs.readFileSync(filename, 'utf8').replace("new URL('./videoWorker.ts', import.meta.url)", "'mock-worker'")
const code = ts.transpileModule(source, { compilerOptions: { module: ts.ModuleKind.CommonJS, target: ts.ScriptTarget.ES2020 } }).outputText

function mount(failTransfer = false) {
  const effects = [], workers = [], microtasks = [], hints = []
  let transfers = 0
  class Worker {
    constructor() { this.messages = []; workers.push(this) }
    postMessage(message) { this.messages.push(message) }
    terminate() { this.terminated = true }
  }
  class Canvas {
    transferControlToOffscreen() {
      if (failTransfer || this.transferred) throw Error('InvalidStateError: canvas already transferred')
      this.transferred = true; transfers++; return { owner: this }
    }
  }
  const react = { useRef: v => ({ current: v }), useState: v => [v, next => hints.push(next)], useCallback: f => f, useEffect: f => effects.push(f) }
  const context = { exports: {}, require: name => { assert.equal(name, 'react'); return react }, window: { VideoDecoder: function () {} }, Worker, OffscreenCanvas: function () {}, HTMLCanvasElement: Canvas, Uint8Array, URL, console, queueMicrotask: f => microtasks.push(f) }
  vm.runInNewContext(code, context, { filename })
  const canvasRef = { current: new Canvas() }
  context.exports.useH264(canvasRef)
  return { effects, workers, hints, canvasRef, Canvas, transfers: () => transfers, flush: () => microtasks.splice(0).forEach(f => f()) }
}
const run = mount()
const firstCleanup = run.effects.map(f => f())
firstCleanup.forEach(f => typeof f === 'function' && f())
const replayCleanup = run.effects.map(f => f())
run.flush()
assert.equal(run.workers.length, 1, '同步重放不得替换已取得画布的 Worker')
assert.equal(run.transfers(), 1, '同一画布只能转移一次')
assert.equal(run.workers[0].terminated, undefined, '重放清理不得终止仍在使用的 Worker')
assert.ok(run.workers[0].messages.some(m => m.type === 'canvas'))
// 设备画布换成新的 DOM 节点时，仍然应把新画布交给当前 Worker。
run.canvasRef.current = new run.Canvas()
run.effects[1]()
assert.equal(run.transfers(), 2)
replayCleanup.forEach(f => typeof f === 'function' && f())
run.flush()
assert.equal(run.workers[0].terminated, true, '真正卸载必须释放 Worker')
const failure = mount(true)
failure.effects.forEach(f => f())
assert.ok(failure.hints.some(s => String(s).includes('视频画布初始化失败')), '画布失败不能静默黑屏')
console.log('视频生命周期检查通过：StrictMode 重放、画布更换、卸载释放、失败提示')
