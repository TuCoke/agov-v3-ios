// 工具自动绑定本次设备和租户；脚本不读取用户令牌，也不自行建立 MCP 连接。
export default async ({ tools, log }) => {
  log('开始检查设备状态');
  const info = await tools.call('device.device_info', {});
  return { message: '设备信息读取完成', info };
};
