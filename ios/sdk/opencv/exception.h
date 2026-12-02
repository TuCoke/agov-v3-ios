#pragma once
#ifdef __cplusplus
#include <opencv2/core.hpp>
void agovRecordException(int code, const char* message);
#define AGOV_CV_RECOVER(...) \
    catch (const cv::Exception& e) { agovRecordException(e.code, e.what()); return __VA_ARGS__; } \
    catch (const std::exception& e) { agovRecordException(cv::Error::StsError, e.what()); return __VA_ARGS__; }
extern "C" {
#endif
typedef struct { int Code; char* Message; int Length; } OpenCVResult;
int agovLastError(char* message, int capacity);
void agovClearError(void);
#ifdef __cplusplus
}
#endif
