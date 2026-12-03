#import <Foundation/Foundation.h>
#include "../../sdk/ppocr/ppocr.h"
#include "ppocrv5.h"
#include "ppocrv5_dict.h"
#include <opencv2/imgproc.hpp>
#include <algorithm>
#include <cmath>
#include <new>
#include <string>
#include <vector>

struct IOSRecognizer {
    explicit IOSRecognizer(int version) : version(version) {}
    int version;
    PPOCRv5 pipeline;
    std::vector<std::string> dictionary;
};

void *ppocr_new(int version) {
    if (version != 2 && version != 5) return nullptr;
    return new(std::nothrow) IOSRecognizer(version);
}

int ppocr_load(void *handle, int fp16) {
    if (!handle) return -1;
    @autoreleasepool {
        auto &model = *static_cast<IOSRecognizer *>(handle);
        NSString *root = [NSBundle.mainBundle.resourcePath stringByAppendingPathComponent:@"models"];
        NSString *dir = [root stringByAppendingPathComponent:model.version == 2 ? @"ocr-v2" : @"ocr"];
        auto file = [&](NSString *name) { return [[dir stringByAppendingPathComponent:name] fileSystemRepresentation]; };
        if (model.version == 2) {
            NSString *dict = [NSString stringWithContentsOfFile:[dir stringByAppendingPathComponent:@"ppocr_keys_v1.txt"]
                                                       encoding:NSUTF8StringEncoding error:NULL];
            if (!dict) return -2;
            model.dictionary.clear();
            for (NSString *line in [dict componentsSeparatedByCharactersInSet:NSCharacterSet.newlineCharacterSet]) {
                if (line.length) model.dictionary.emplace_back(line.UTF8String);
            }
            if (model.dictionary.empty()) return -2;
            if (model.dictionary.back() != " ") model.dictionary.emplace_back(" ");
            model.pipeline.set_v2_character_count(static_cast<int>(model.dictionary.size()));
        }
        return model.pipeline.load(file(@"det.param"), file(@"det.bin"), file(@"rec.param"), file(@"rec.bin"), fp16 != 0, false);
    }
}

void ppocr_set_target_size(void *handle, int size) {
    if (handle && size > 0) static_cast<IOSRecognizer *>(handle)->pipeline.set_target_size(size);
}
void ppocr_set_threshold(void *handle, float box, float binary) {
    if (handle && box >= 0 && box <= 1 && binary >= 0 && binary <= 1)
        static_cast<IOSRecognizer *>(handle)->pipeline.set_thresholds(box, binary);
}

char *ppocr_ocr(void *handle, const unsigned char *rgba, int w, int h, const char *color) {
    if (!handle || !rgba || w <= 0 || h <= 0 || (int64_t)w*h > 33554432) return nullptr;
    @autoreleasepool {
        auto &model = *static_cast<IOSRecognizer *>(handle);
        cv::Mat rgb;
        cv::cvtColor(cv::Mat(h,w,CV_8UC4,const_cast<unsigned char *>(rgba)),rgb,cv::COLOR_RGBA2RGB);
        if (color && *color) {
            unsigned foreground=0,tolerance=0;
            char extra;
            if (strlen(color)!=13 || sscanf(color,"%6x,%6x%c",&foreground,&tolerance,&extra)!=2) return nullptr;
            cv::Scalar lo,hi;
            for (int c=0;c<3;++c) {
                int shift=(2-c)*8, val=(foreground>>shift)&255, delta=(tolerance>>shift)&255;
                lo[c]=std::max(0,val-delta); hi[c]=std::min(255,val+delta);
            }
            cv::Mat mask;
            cv::inRange(rgb,lo,hi,mask);
            cv::bitwise_not(mask,mask);
            cv::cvtColor(mask,rgb,cv::COLOR_GRAY2RGB);
        }
        std::vector<Object> objects;
        if(model.pipeline.detect_and_recognize(rgb,objects)!=0) return nullptr;
        NSMutableArray *rows=[NSMutableArray arrayWithCapacity:objects.size()];
        for (const auto &object : objects) {
            std::string text;
            for (const auto &ch : object.text) {
                if (ch.id<0) continue;
                if (model.version==2) {
                    if ((size_t)ch.id<model.dictionary.size()) text+=model.dictionary[ch.id];
                } else if (ch.id<character_dict_size) text+=character_dict[ch.id];
                else text+=" ";
            }
            NSString *label=[NSString stringWithUTF8String:text.c_str()];
            if (!label.length) continue;
            cv::Rect box=object.rrect.boundingRect() & cv::Rect(0,0,w,h);
            [rows addObject:@{@"X":@(box.x),@"Y":@(box.y),@"宽":@(box.width),@"高":@(box.height),
                              @"标签":label,@"精度":@(object.prob)}];
        }
        NSData *json=[NSJSONSerialization dataWithJSONObject:rows options:0 error:NULL];
        if(!json) return nullptr;
        return strndup((const char *)json.bytes,json.length);
    }
}

void ppocr_close(void *handle) { delete static_cast<IOSRecognizer *>(handle); }
