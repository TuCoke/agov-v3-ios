//go:build android

#include "exception.h"
#include <cstdio>
#include <mutex>

static std::mutex errorMutex;
static int lastCode;
static char lastMessage[1024];

void agovRecordException(int code, const char* message) {
    std::lock_guard<std::mutex> lock(errorMutex);
    lastCode = code;
    std::snprintf(lastMessage, sizeof(lastMessage), "%s", message);
}
int agovLastError(char* message, int capacity) {
    std::lock_guard<std::mutex> lock(errorMutex);
    if (message && capacity > 0) std::snprintf(message, capacity, "%s", lastMessage);
    return lastCode;
}
void agovClearError() { agovRecordException(0, ""); }
