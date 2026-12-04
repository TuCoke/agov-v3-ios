// libppocr 的 C-ABI 门面:包装 PPOCRv5(ncnn PP-OCRv5,det+rec),供 Go cgo 调。
// 复用 nihui/ncnn-android-ppocrv5 的 det/rec/CTC 逻辑(BSD-3),去掉 Android/draw 部分。
#include "ppocrv5.h"
#include "ppocrv5_dict.h"

#include <opencv2/core/core.hpp>
#include <opencv2/imgproc/imgproc.hpp>
#include <algorithm>
#include <string>
#include <vector>
#include <cstdlib>
#include <cstring>
#include <cstdio>
#include <fstream>
#include <memory>
#include <mutex>

static PPOCRv5* g_ocr = 0;
static std::mutex inference_mu;

struct OCRv2 {
    PPOCRv5 pipeline;
    std::vector<std::string> dictionary;
};

// json_escape:转义 JSON 字符串里的特殊字符;UTF-8 多字节(中文)原样透传(JSON 允许)。
static void json_escape(const char* s, std::string& out)
{
    for (const unsigned char* p = (const unsigned char*)s; *p; ++p)
    {
        unsigned char c = *p;
        if (c == '"') out += "\\\"";
        else if (c == '\\') out += "\\\\";
        else if (c == '\n') out += "\\n";
        else if (c == '\r') out += "\\r";
        else if (c == '\t') out += "\\t";
        else if (c < 0x20) { char b[8]; snprintf(b, sizeof(b), "\\u%04x", c); out += b; }
        else out += (char)c;
    }
}

extern "C" {

// ppocr_load 加载 det/rec ncnn 模型。targetSize 一般 640。0 成功,负数失败。
int ppocr_load(const char* detParam, const char* detBin,
               const char* recParam, const char* recBin, int targetSize)
{
    std::unique_ptr<PPOCRv5> candidate(new PPOCRv5());
    candidate->set_target_size(targetSize > 0 ? targetSize : 640);
    int rc = candidate->load(detParam, detBin, recParam, recBin, false, false);
    if (rc == 0) {
        delete g_ocr;
        g_ocr = candidate.release();
    }
    return rc;
}

// ppocr_detect 对 RGB(w*h*3)整屏做 OCR,返回 malloc 的 JSON(调用方 ppocr_free 释放),失败返回 0。
// JSON: [{"text":"发布","score":0.93,"cx":0.5,"cy":0.4,"x":10,"y":20,"w":100,"h":30}, ...]
//   cx/cy = 文本框中心归一化 0..1(点击用);x/y/w/h = 像素包围盒。
static char* detect_json(PPOCRv5* pipeline, const std::vector<std::string>* dictionary,
                         const unsigned char* rgb, int width, int height)
{
    if (!pipeline || !rgb || width <= 0 || height <= 0) return 0;
    std::lock_guard<std::mutex> inference(inference_mu);
    cv::Mat img(height, width, CV_8UC3, (void*)rgb); // RGB,与 ppocrv5.cpp 的 PIXEL_RGB2BGR 约定一致

    std::vector<Object> objs;
    if (pipeline->detect_and_recognize(img, objs) != 0) return nullptr;

    std::string out = "[";
    bool first = true;
    for (size_t i = 0; i < objs.size(); i++)
    {
        const Object& o = objs[i];
        std::string text;
        for (size_t j = 0; j < o.text.size(); j++)
        {
            int id = o.text[j].id;
            if (dictionary) {
                if (id >= 0 && id < (int)dictionary->size()) text += (*dictionary)[id];
            } else if (id >= 0 && id < character_dict_size) text += character_dict[id];
            else text += " ";
        }
        if (text.empty()) continue;

        cv::Point2f c[4];
        o.rrect.points(c);
        float minx = c[0].x, miny = c[0].y, maxx = c[0].x, maxy = c[0].y;
        for (int k = 1; k < 4; k++)
        {
            minx = std::min(minx, c[k].x); miny = std::min(miny, c[k].y);
            maxx = std::max(maxx, c[k].x); maxy = std::max(maxy, c[k].y);
        }
        float cx = o.rrect.center.x / (float)width;
        float cy = o.rrect.center.y / (float)height;

        std::string esc;
        json_escape(text.c_str(), esc);
        char buf[256];
        if (!first) out += ",";
        first = false;
        out += "{\"text\":\"";
        out += esc;
        snprintf(buf, sizeof(buf),
                 "\",\"score\":%.3f,\"cx\":%.5f,\"cy\":%.5f,\"x\":%d,\"y\":%d,\"w\":%d,\"h\":%d}",
                 o.prob, cx, cy, (int)minx, (int)miny, (int)(maxx - minx), (int)(maxy - miny));
        out += buf;
    }
    out += "]";

    char* r = (char*)malloc(out.size() + 1);
    if (r) memcpy(r, out.c_str(), out.size() + 1);
    return r;
}

char* ppocr_detect(const unsigned char* rgb, int width, int height) {
    return detect_json(g_ocr, nullptr, rgb, width, height);
}

void* ppocr_v2_new(const char* detParam, const char* detBin, const char* recParam,
                   const char* recBin, const char* dict, int* status) {
    if (!status) return nullptr;
    std::unique_ptr<OCRv2> model(new OCRv2());
    std::ifstream chars(dict);
    for (std::string line; std::getline(chars, line); ) {
        if (!line.empty() && line.back() == '\r') line.pop_back();
        if (!line.empty()) model->dictionary.push_back(line);
    }
    if (model->dictionary.empty() || chars.bad()) { *status = -6; return nullptr; }
    if (model->dictionary.back() != " ") model->dictionary.push_back(" ");
    model->pipeline.set_v2_character_count((int)model->dictionary.size());
    *status = model->pipeline.load(detParam, detBin, recParam, recBin, false, false);
    return *status == 0 ? model.release() : nullptr;
}

char* ppocr_v2_detect(void* handle, const unsigned char* rgb, int width, int height) {
    auto* model = static_cast<OCRv2*>(handle);
    return model ? detect_json(&model->pipeline, &model->dictionary, rgb, width, height) : nullptr;
}

void ppocr_v2_close(void* handle) { delete static_cast<OCRv2*>(handle); }

// ppocr_annotate 与 ppocr_detect 相同,但额外把【标注框 + 序号:置信度】画到 rgb 上(就地修改),
// 供实时可视化 demo。中文文字无法用 Hershey 画(需字体),放到返回 JSON 里由上层列出。
char* ppocr_annotate(unsigned char* rgb, int width, int height)
{
    if (!g_ocr || !rgb || width <= 0 || height <= 0) return 0;
    std::lock_guard<std::mutex> inference(inference_mu);
    cv::Mat img(height, width, CV_8UC3, (void*)rgb); // RGB(就地画,色序对显示无碍)

    std::vector<Object> objs;
    g_ocr->detect_and_recognize(img, objs);

    std::string out = "[";
    bool first = true;
    int idx = 0;
    for (size_t i = 0; i < objs.size(); i++)
    {
        const Object& o = objs[i];
        std::string text;
        for (size_t j = 0; j < o.text.size(); j++)
        {
            int id = o.text[j].id;
            if (id >= 0 && id < character_dict_size) text += character_dict[id];
            else text += " ";
        }
        if (text.empty()) continue;

        cv::Point2f c[4];
        o.rrect.points(c);
        float minx = c[0].x, miny = c[0].y, maxx = c[0].x, maxy = c[0].y;
        for (int k = 1; k < 4; k++)
        {
            minx = std::min(minx, c[k].x); miny = std::min(miny, c[k].y);
            maxx = std::max(maxx, c[k].x); maxy = std::max(maxy, c[k].y);
        }
        // 画标注框(绿)+ 序号:置信度(ASCII)
        cv::rectangle(img, cv::Point((int)minx, (int)miny), cv::Point((int)maxx, (int)maxy),
                      cv::Scalar(0, 255, 0), 2);
        char label[32];
        snprintf(label, sizeof(label), "%d:%.2f", idx, o.prob);
        int ty = (int)miny - 4; if (ty < 12) ty = (int)maxy + 16;
        cv::putText(img, label, cv::Point((int)minx, ty), cv::FONT_HERSHEY_SIMPLEX, 0.5,
                    cv::Scalar(255, 0, 0), 1);

        float cx = o.rrect.center.x / (float)width;
        float cy = o.rrect.center.y / (float)height;
        std::string esc;
        json_escape(text.c_str(), esc);
        char buf[256];
        if (!first) out += ",";
        first = false;
        out += "{\"i\":";
        snprintf(buf, sizeof(buf), "%d,\"text\":\"", idx);
        out += buf;
        out += esc;
        snprintf(buf, sizeof(buf),
                 "\",\"score\":%.3f,\"cx\":%.5f,\"cy\":%.5f,\"x\":%d,\"y\":%d,\"w\":%d,\"h\":%d}",
                 o.prob, cx, cy, (int)minx, (int)miny, (int)(maxx - minx), (int)(maxy - miny));
        out += buf;
        idx++;
    }
    out += "]";
    char* r = (char*)malloc(out.size() + 1);
    if (r) memcpy(r, out.c_str(), out.size() + 1);
    return r;
}

void ppocr_free(char* p) { if (p) free(p); }
void ppocr_close() { if (g_ocr) { delete g_ocr; g_ocr = 0; } }

} // extern "C"
