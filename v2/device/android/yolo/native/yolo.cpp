// YOLOv8 目标检测(C++,ncnn 推理,经 cgo extern "C" 调用)。
// 后端 = ncnn(仿 AutoGo 的验证方案);解码严格照 ncnn 官方 yolov8 例子:
//   输入 blob "images"(RGB->BGR, letterbox 到 32 倍数, /255 归一);
//   输出 blob "output"(每点 4*16 DFL 框分布 + 80 类分);strides {8,16,32};
//   DFL softmax -> ltrb*stride -> 中心解框 -> sigmoid 类分 -> NMS。
#include "net.h"
#include "cpu.h"
#include <vector>
#include <algorithm>
#include <cmath>
#include <cfloat>

static ncnn::Net g_net;
static bool g_loaded = false;
static int  g_target = 640;

struct GridStride { int g0, g1, stride; };
struct Obj { float x, y, w, h; int label; float prob; };

static inline float sigmoid(float x) { return 1.0f / (1.0f + expf(-x)); }

static void gen_grids(int tw, int th, const int* strides, int ns, std::vector<GridStride>& gs) {
    for (int i = 0; i < ns; i++) {
        int s = strides[i], nw = tw / s, nh = th / s;
        for (int y = 0; y < nh; y++)
            for (int x = 0; x < nw; x++) { GridStride g; g.g0 = x; g.g1 = y; g.stride = s; gs.push_back(g); }
    }
}

// YOLOv8 头解码:每点 pred[0..63]=4 边×16 bin 的 DFL 分布,pred[64..143]=80 类分。
static void decode(const std::vector<GridStride>& gs, const ncnn::Mat& pred,
                   float prob_thr, std::vector<Obj>& objs) {
    const int num_class = 80, reg = 16;
    for (int i = 0; i < (int)gs.size(); i++) {
        const float* row = pred.row(i);
        const float* scores = row + 4 * reg;
        int label = -1; float best = -FLT_MAX;
        for (int k = 0; k < num_class; k++)
            if (scores[k] > best) { best = scores[k]; label = k; }
        float prob = sigmoid(best);
        if (prob < prob_thr) continue;

        // DFL:对每条边的 16 个 bin 做 softmax,再求期望距离
        float ltrb[4];
        for (int e = 0; e < 4; e++) {
            const float* b = row + e * reg;
            float mx = -FLT_MAX; for (int l = 0; l < reg; l++) if (b[l] > mx) mx = b[l];
            float sum = 0.f, dis = 0.f, sm[16];
            for (int l = 0; l < reg; l++) { sm[l] = expf(b[l] - mx); sum += sm[l]; }
            for (int l = 0; l < reg; l++) dis += l * (sm[l] / sum);
            ltrb[e] = dis * gs[i].stride;
        }
        float cx = (gs[i].g0 + 0.5f) * gs[i].stride;
        float cy = (gs[i].g1 + 0.5f) * gs[i].stride;
        Obj o;
        o.x = cx - ltrb[0]; o.y = cy - ltrb[1];
        o.w = (cx + ltrb[2]) - o.x; o.h = (cy + ltrb[3]) - o.y;
        o.label = label; o.prob = prob;
        objs.push_back(o);
    }
}

static float iou(const Obj& a, const Obj& b) {
    float x0 = std::max(a.x, b.x), y0 = std::max(a.y, b.y);
    float x1 = std::min(a.x + a.w, b.x + b.w), y1 = std::min(a.y + a.h, b.y + b.h);
    float inter = std::max(0.f, x1 - x0) * std::max(0.f, y1 - y0);
    float uni = a.w * a.h + b.w * b.h - inter;
    return uni > 0 ? inter / uni : 0.f;
}

static void nms(std::vector<Obj>& objs, std::vector<int>& picked, float nms_thr) {
    std::sort(objs.begin(), objs.end(), [](const Obj& a, const Obj& b) { return a.prob > b.prob; });
    for (int i = 0; i < (int)objs.size(); i++) {
        bool keep = true;
        for (int j = 0; j < (int)picked.size(); j++)
            if (iou(objs[i], objs[picked[j]]) > nms_thr) { keep = false; break; }
        if (keep) picked.push_back(i);
    }
}

extern "C" {

// 与 cgo 侧结构体逐字段对齐(5 个 int + 1 个 float = 24 字节)。
typedef struct { int x, y, w, h, cls; float score; } YoloBox;

// yolo_load 从文件加载 ncnn 模型(param + bin)。返回 0 成功,负数失败。
int yolo_load(const char* paramPath, const char* binPath, int targetSize) {
    g_net.clear();
    ncnn::set_cpu_powersave(2);
    ncnn::set_omp_num_threads(ncnn::get_big_cpu_count());
    g_net.opt = ncnn::Option();
    g_net.opt.num_threads = ncnn::get_big_cpu_count();
    if (g_net.load_param(paramPath) != 0) return -1;
    if (g_net.load_model(binPath) != 0) return -2;
    g_target = targetSize > 0 ? targetSize : 640;
    g_loaded = true;
    return 0;
}

// yolo_detect 对 RGB 图(w*h*3)做检测。out 至多写 maxOut 个,返回个数;负数为错误。
int yolo_detect(const unsigned char* rgb, int width, int height,
                float prob_thr, float nms_thr, YoloBox* out, int maxOut) {
    if (!g_loaded) return -1;
    if (!rgb || width <= 0 || height <= 0) return -4;

    // 等比缩放到 target,长边对齐;再 pad 到 32 倍数
    int w = width, h = height;
    float scale;
    if (w > h) { scale = (float)g_target / w; w = g_target; h = (int)(height * scale); }
    else       { scale = (float)g_target / h; h = g_target; w = (int)(width * scale); }

    ncnn::Mat in = ncnn::Mat::from_pixels_resize(rgb, ncnn::Mat::PIXEL_RGB2BGR, width, height, w, h);
    int wpad = (w + 31) / 32 * 32 - w;
    int hpad = (h + 31) / 32 * 32 - h;
    ncnn::Mat in_pad;
    ncnn::copy_make_border(in, in_pad, hpad / 2, hpad - hpad / 2, wpad / 2, wpad - wpad / 2,
                           ncnn::BORDER_CONSTANT, 0.f);
    const float norm[3] = {1 / 255.f, 1 / 255.f, 1 / 255.f};
    in_pad.substract_mean_normalize(0, norm);

    ncnn::Extractor ex = g_net.create_extractor();
    ex.input("images", in_pad);
    ncnn::Mat outm;
    if (ex.extract("output", outm) != 0) return -5;

    const int strides[3] = {8, 16, 32};
    std::vector<GridStride> gs;
    gen_grids(in_pad.w, in_pad.h, strides, 3, gs);
    std::vector<Obj> objs;
    decode(gs, outm, prob_thr, objs);

    std::vector<int> picked;
    nms(objs, picked, nms_thr);

    int n = 0;
    for (int k = 0; k < (int)picked.size() && n < maxOut; k++) {
        const Obj& o = objs[picked[k]];
        // 撤销 pad/scale,还原到原图像素并裁剪
        float x0 = (o.x - wpad / 2) / scale;
        float y0 = (o.y - hpad / 2) / scale;
        float x1 = (o.x + o.w - wpad / 2) / scale;
        float y1 = (o.y + o.h - hpad / 2) / scale;
        x0 = std::max(0.f, std::min(x0, (float)(width - 1)));
        y0 = std::max(0.f, std::min(y0, (float)(height - 1)));
        x1 = std::max(0.f, std::min(x1, (float)(width - 1)));
        y1 = std::max(0.f, std::min(y1, (float)(height - 1)));
        out[n].x = (int)x0; out[n].y = (int)y0;
        out[n].w = (int)(x1 - x0); out[n].h = (int)(y1 - y0);
        out[n].cls = o.label; out[n].score = o.prob;
        n++;
    }
    return n;
}

void yolo_close() { g_net.clear(); g_loaded = false; }

} // extern "C"
