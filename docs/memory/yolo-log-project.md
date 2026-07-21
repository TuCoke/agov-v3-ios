---
name: yolo-log-project
description: "E:\\Code\\yolo-log 商标/Logo检测(YOLOv8 fork)+ Nike真假球鞋检测,含Streamlit前端"
metadata: 
  node_type: memory
  type: reference
  originSessionId: 035c3af9-76aa-4fa3-9587-91d65f37674d
  modified: 2026-07-20T09:12:43.174Z
---

**E:\Code\yolo-log** = Ultralytics YOLOv8 fork,做了两条线(易混):

1. **商标/Logo 检测**:`train_logo.py`(yolov8s,50轮,GPU)训 `dataset/data.yaml`(**nc: 2992**,2992类商标;data.yaml 无 names,类名靠 `copy_names.py` 补)。**训练好的权重 `wept/last.pt`(74MB,在仓库内)**。runs/detect 下一堆 val*。
2. **Nike 球鞋真假检测**:`app.py`(**Streamlit 前端**,`streamlit run app.py --server.port 8501`,conda env `yolo-log-gpu`)。4 类(真/假 AirForce、Jordan1),模型在**外置 F 盘** `F:\dow\RoboflowDatasets\nike_fake_train_*/weights/last.pt`。图片(传图/URL≤5)+视频逐帧检测+真假统计。
3. shoes 模型:`predict_single.py` 用 F 盘 `shoes_train_*/weights/last.pt`。

**关键**:前端 app.py 目前接的是 Nike 模型,**没接商标模型**;想给商标模型做前端,改 app.py 的 MODEL_PATH=wept/last.pt + CLASS_NAMES。F 盘模型没挂盘会加载失败。

**可能的连接点**:autogov1 手机端 YOLO 用 ncnn(.param/.bin,COCO yolov8n);若要在手机上检测商标,需把 `wept/last.pt` 转 onnx→ncnn 再换上(见 [[yolo-ncnn-own-so]]、[[mcp-server-integration]] 的 tap_by_vision)。
