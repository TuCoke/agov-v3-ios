// 固定业务模板只接收参数，用户不能替换脚本；模型与设备权限仍由 Go 工具层校验。
export default async ({ params, tools, log }) => {
  log('开始查询天气');
  const result = await tools.call('ai.task', {
    prompt: `打开天气应用，查询城市 ${JSON.stringify(params.city)} 的天气，并汇报看到的结果。`,
    maxSteps: 30,
    timeoutSec: 240,
  });
  return { city: params.city, message: result.message, steps: result.steps, notes: result.notes };
};
