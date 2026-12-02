
#include <stdint.h>
#include <VideoToolbox/VideoToolbox.h>
void *agov_avc_create(int width, int height, int bitrate);
OSStatus agov_avc_frame(void *session, const uint8_t *pixels, size_t stride, int width, int height, int64_t micros, int forceKeyFrame);
OSStatus agov_avc_finish(void *session);
