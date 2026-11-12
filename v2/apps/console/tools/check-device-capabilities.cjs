// 只执行能力判断函数，不启动浏览器或访问手机。
const fs=require('node:fs');const path=require('node:path');const assert=require('node:assert/strict');const ts=require('typescript');
const source=fs.readFileSync(path.join(__dirname,'../src/shared/deviceCapabilities.ts'),'utf8');
const code=ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS}}).outputText;
const mod={exports:{}};new Function('require','module','exports',code)(require,mod,mod.exports);
const {supportsCommand,supportsKey}=mod.exports;
const android={platform:'android'};const ios={platform:'ios',commands:['tap','key','text']};
assert.equal(supportsCommand(android,'switch_conn'),true);
assert.equal(supportsKey(android,4),true);
assert.equal(supportsCommand(ios,'tap'),true);
assert.equal(supportsCommand(ios,'switch_conn'),false);
assert.equal(supportsCommand(ios,'keepalive'),false);
assert.equal(supportsKey(ios,3),true);
assert.equal(supportsKey(ios,4),false);
assert.equal(supportsKey(ios,187),false);
assert.equal([android,ios].every(d=>supportsKey(d,4)),false);
assert.equal([android,ios].every(d=>supportsKey(d,3)),true);
assert.equal(supportsCommand(undefined,'tap'),false);
console.log('混合设备能力判断通过，安卓原有入口保持可用');
