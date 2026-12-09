#ifndef AGOV_IOS_YOLO_MODEL_H
#define AGOV_IOS_YOLO_MODEL_H
typedef struct { int x, y, w, h, cls; float score; } YoloBox;
void *yolo_model_new_config(const char *param, const char *bin, int target, int version, int threads, int *status);
void yolo_model_close(void *model);
int yolo_model_detect(void *model,const unsigned char *rgb,int width,int height,float prob,float nms,YoloBox *boxes,int capacity);
#endif
