# locate-adapter — LLM 视觉定位适配器

把"截图 + 指令"交给视觉大模型,返回**归一化点击坐标**。服务端 `LLMRecognizer` 通过
`AUTOGO_LLM_URL` 调它,拿到坐标后注入点击 → 实现"看截图→决定点哪→点击"。

## 契约
- 收:`POST /locate` `{"instruction","image_b64"(JPEG base64),"width","height"}`
- 回:`{"found":true,"x":0.xx,"y":0.xx,"label":"..."}` 或 `{"found":false}`(坐标归一化 0~1)

## 推荐模型:通义千问 Qwen-VL(阿里云百炼 / DashScope)
GUI 定位强、中文好、国内直连、OpenAI 兼容、便宜。购买/开通见下方地址。

## 用法
```bat
pip install -r requirements.txt
set LLM_API_KEY=sk-你的key
python app.py                 :: 监听 http://127.0.0.1:8010/locate
```
换模型只改环境变量(默认已是 Qwen-VL):
```bat
:: 通义千问(默认)
set LLM_BASE_URL=https://dashscope.aliyuncs.com/compatible-mode/v1
set LLM_MODEL=qwen-vl-max                :: 或 qwen2.5-vl-72b-instruct / qwen2.5-vl-7b-instruct(更省)
:: 智谱 GLM-4V
set LLM_BASE_URL=https://open.bigmodel.cn/api/paas/v4
set LLM_MODEL=glm-4v-plus
:: OpenAI
set LLM_BASE_URL=https://api.openai.com/v1
set LLM_MODEL=gpt-4o
:: 自建 DeepSeek-VL(vLLM)
set LLM_BASE_URL=http://你的机器:8000/v1
set LLM_MODEL=deepseek-vl2
```

## 接到系统里
```bat
:: 服务端启用 llm 识别器,指向本适配器,然后重启 server
set AUTOGO_LLM_URL=http://127.0.0.1:8010/locate
server.exe -addr :9091 -web web
```
控制台"自动化(识别→点击)"里填指令(如"点击设置"),识别器选 `llm` → 截图上传 LLM →
返回坐标 → 手机点击。
