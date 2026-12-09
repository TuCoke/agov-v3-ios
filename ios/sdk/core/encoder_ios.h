
#include <stdint.h>
#include <VideoToolbox/VideoToolbox.h>
void *agov_avc_create(int width, int height, int bitrate);
OSStatus agov_avc_frame(void *session, const uint8_t *pixels, size_t stride, int width, int height, int64_t micros, int forceKeyFrame);
// Private main-display path; keeps owned raw pixels native until submission.
OSStatus agov_avc_capture_main(void **session, int *width, int *height, int bitrate, int64_t micros);
OSStatus agov_avc_finish(void *session);
OSStatus agov_avc_prepare_secondary(void **session,int width,int height,int bitrate,int display,uint64_t generation,void **frame);
OSStatus agov_avc_submit_prepared(void *session,void *frame,int64_t micros,int forceKeyFrame);
void agov_avc_discard_prepared(void *frame);
int agov_avc_pending(void *session);
void agov_avc_abort(void *session);
