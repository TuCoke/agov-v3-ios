#ifndef AUTOGO_UIACC_AX_IOS_H
#define AUTOGO_UIACC_AX_IOS_H
#include <stddef.h>
#include <stdint.h>
char *AGUIAccSweep(int display, int pid, int width, int height, double scale, char *err, size_t errcap);
void AGUIAccForget(int display);
int AGUIAccAction(int display, uint64_t handle, int operation, const char *text, int start, int end);
#endif
