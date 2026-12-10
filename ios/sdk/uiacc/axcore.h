#ifndef AUTOGO_UIACC_AXCORE_H
#define AUTOGO_UIACC_AXCORE_H

#include <stddef.h>
#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

// Loads the AX frameworks and screen geometry once, without changing user settings.
int AXBootstrap(void);

// Takes one foreground AX snapshot and returns the existing JSON row array (pixel coordinates).
// The caller frees the UTF-8 result. Failure returns NULL with a diagnostic in err.
char *AXSweepNodesJSON(char *err, size_t errcap);
char *AGUIAccSweep(int display, int pid, int width, int height, double scale, char *err, size_t cap);
char *AGUIAccSweepForContext(int display, int pid, uint32_t contextId, int width, int height, double scale, char *err, size_t cap);
void AGUIAccForget(int display);
int AGUIAccAction(int display, uint64_t handle, int op, const char *text, int start, int end);

#ifdef __cplusplus
}
#endif

#endif // AUTOGO_UIACC_AXCORE_H
