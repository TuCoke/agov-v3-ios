// YOLOv8 目标检测(C++,ncnn 推理,经 cgo extern "C" 调用)。
// 后端 = ncnn(仿 AutoGo 的验证方案);解码严格照 ncnn 官方 yolov8 例子:
//   输入 blob "images"(RGB->BGR, letterbox 到 32 倍数, /255 归一);
//   输出 blob "output"(每点 4*16 DFL 框分布 + 80 类分);strides {8,16,32};
//   DFL softmax -> ltrb*stride -> 中心解框 -> sigmoid 类分 -> NMS。
#include "net.h"
#include "layer.h"
#include "cpu.h"
#include <vector>
#include <algorithm>
#include <cmath>
#include <cfloat>
#include <memory>
#include <mutex>
#include <new>

struct YoloModel {
    ncnn::Net net;
    int target;
    int version;
};
static std::mutex legacy_mu;
static std::unique_ptr<YoloModel> legacy_model;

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
    const int num_class = pred.w - 64, reg = 16;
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

class YoloV5Focus : public ncnn::Layer {
public:
    YoloV5Focus() { one_blob_only = true; }
    int forward(const ncnn::Mat& src, ncnn::Mat& dst, const ncnn::Option& opt) const override {
        if (src.elempack != 1 || src.elemsize != sizeof(float) || src.w%2 || src.h%2) return -1;
        dst.create(src.w/2, src.h/2, src.c*4, sizeof(float), opt.blob_allocator);
        if (dst.empty()) return -100;
        for (int k=0; k<dst.c; ++k) {
            int tile=k/src.c;
            ncnn::Mat plane=src.channel(k%src.c);
            float* output=dst.channel(k);
            for(int y=0; y<dst.h; ++y) {
                const float* row=plane.row(2*y+tile%2);
                for(int x=0;x<dst.w;++x) *output++=row[2*x+tile/2];
            }
        }
        return 0;
    }
};
DEFINE_LAYER_CREATOR(YoloV5Focus)

static bool decodeV5(const ncnn::Mat& head,int level,int width,int height,float threshold,std::vector<Obj>& objects) {
    static const float anchors[3][6]={{10,13,16,30,33,23},{30,61,62,45,59,119},{116,90,156,198,373,326}};
    const int stride=8<<level, cols=width/stride;
    if(head.dims!=3 || head.c!=3 || head.w<=5 || head.h!=cols*(height/stride) || head.elempack!=1 || head.elemsize!=4) return false;
    for(int a=0;a<3;++a) {
        ncnn::Mat plane=head.channel(a);
        for(int i=0;i<head.h;++i) {
            const float* row=plane.row(i);
            float score=sigmoid(row[4]);
            if(score<threshold) continue;
            int label=int(std::max_element(row+5,row+head.w)-(row+5));
            score*=sigmoid(row[5+label]);
            if(score<threshold) continue;
            float cx=(sigmoid(row[0])*2-.5f+i%cols)*stride, cy=(sigmoid(row[1])*2-.5f+i/cols)*stride;
            float w=2*sigmoid(row[2]),h=2*sigmoid(row[3]);
            w=w*w*anchors[level][2*a];h=h*h*anchors[level][2*a+1];
            objects.push_back({cx-w/2,cy-h/2,w,h,label,score});
        }
    }
    return true;
}


extern "C" {

// 与 cgo 侧结构体逐字段对齐(5 个 int + 1 个 float = 24 字节)。
typedef struct { int x, y, w, h, cls; float score; } YoloBox;

// yolo_load 从文件加载 ncnn 模型(param + bin)。返回 0 成功,负数失败。
void* yolo_model_new_config(const char* paramPath, const char* binPath, int targetSize, int version,int threads,int* status) {
    if (!status) return nullptr;
    std::unique_ptr<YoloModel> model(new (std::nothrow) YoloModel);
    if (!model) { *status = -3; return nullptr; }
    model->target = targetSize > 0 ? targetSize : 640;
    if ((version!=5 && version!=8) || threads<0) { *status=-4; return nullptr; }
    model->version=version;
    model->net.opt.num_threads = threads>0 ? threads : ncnn::get_big_cpu_count();
    if(version==5) model->net.register_custom_layer("YoloV5Focus",YoloV5Focus_layer_creator);
    if (model->net.load_param(paramPath) != 0) { *status = -1; return nullptr; }
    if (model->net.load_model(binPath) != 0) { *status = -2; return nullptr; }
    *status = 0;
    return model.release();
}

void* yolo_model_new(const char* paramPath,const char* binPath,int targetSize,int* status) {
    return yolo_model_new_config(paramPath,binPath,targetSize,8,0,status);
}

int yolo_model_detect(void* handle, const unsigned char* rgb, int width, int height,
                      float prob_thr, float nms_thr, YoloBox* out, int maxOut) {
    const YoloModel* model = static_cast<YoloModel*>(handle);
    if (!model) return -1;
    if (!rgb || !out || maxOut <= 0 || width <= 0 || height <= 0) return -4;
    int target = model->target;

    // 等比缩放到 target,长边对齐;再 pad 到 32 倍数
    int w = width, h = height;
    float scale;
    if (w > h) { scale = (float)target / w; w = target; h = (int)(height * scale); }
    else       { scale = (float)target / h; h = target; w = (int)(width * scale); }

    w = std::max(1, w); h = std::max(1, h);
    ncnn::Mat in = ncnn::Mat::from_pixels_resize(rgb, model->version==5 ? ncnn::Mat::PIXEL_RGB : ncnn::Mat::PIXEL_RGB2BGR, width, height, w, h);
    int wpad = (w + 31) / 32 * 32 - w;
    int hpad = (h + 31) / 32 * 32 - h;
    ncnn::Mat in_pad;
    ncnn::copy_make_border(in, in_pad, hpad / 2, hpad - hpad / 2, wpad / 2, wpad - wpad / 2,
                           ncnn::BORDER_CONSTANT, model->version==5 ? 114.f : 0.f);
    const float norm[3] = {1 / 255.f, 1 / 255.f, 1 / 255.f};
    in_pad.substract_mean_normalize(0, norm);

    ncnn::Extractor ex = model->net.create_extractor();
    const auto& inputs=model->net.input_names();
    const auto& outputs=model->net.output_names();
    if(inputs.size()!=1 || ex.input(inputs[0],in_pad)!=0) return -5;
    std::vector<Obj> objs;
    if(model->version==5) {
        if(outputs.size()!=3) return -6;
        bool seen[3]={};
        for(const char* name:outputs) {
            ncnn::Mat head;
            if(ex.extract(name,head)!=0) return -5;
            int level=0;
            for(;level<3;++level) {
                int stride=8<<level;
                if(head.h==(in_pad.w/stride)*(in_pad.h/stride)) break;
            }
            if(level==3 || seen[level] || !decodeV5(head,level,in_pad.w,in_pad.h,prob_thr,objs)) return -6;
            seen[level]=true;
        }
    } else {
        ncnn::Mat outm;
        if(outputs.size()!=1 || ex.extract(outputs[0],outm)!=0) return -5;
        const int strides[3]={8,16,32};
        std::vector<GridStride> gs;
        gen_grids(in_pad.w,in_pad.h,strides,3,gs);
        if(outm.dims!=2 || outm.w<=64 || outm.h!=(int)gs.size() || outm.elempack!=1 || outm.elemsize!=4) return -6;
        decode(gs,outm,prob_thr,objs);
    }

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

void yolo_model_close(void* handle) { delete static_cast<YoloModel*>(handle); }

int yolo_load(const char* paramPath, const char* binPath, int targetSize) {
    std::lock_guard<std::mutex> lock(legacy_mu);
    int status;
    auto* model = static_cast<YoloModel*>(yolo_model_new(paramPath, binPath, targetSize, &status));
    if (model) legacy_model.reset(model);
    return status;
}

int yolo_detect(const unsigned char* rgb, int width, int height,
                float prob_thr, float nms_thr, YoloBox* out, int maxOut) {
    std::lock_guard<std::mutex> lock(legacy_mu);
    return yolo_model_detect(legacy_model.get(), rgb, width, height, prob_thr, nms_thr, out, maxOut);
}

void yolo_close() {
    std::lock_guard<std::mutex> lock(legacy_mu);
    legacy_model.reset();
}

} // extern "C"
