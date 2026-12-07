#ifndef AUTOGO_UIACC_AXCORE_H
#define AUTOGO_UIACC_AXCORE_H

#include <stddef.h>

#ifdef __cplusplus
extern "C" {
#endif

// Loads the AX frameworks and screen geometry once, without changing user settings.
int AXBootstrap(void);

// Takes one foreground AX snapshot and returns the existing JSON row array (pixel coordinates).
// The caller frees the UTF-8 result. Failure returns NULL with a diagnostic in err.
char *AXSweepNodesJSON(char *err, size_t errcap);
char *AXSweepContextNodesJSON(unsigned int context, double scale, int width, int height, char *err, size_t errcap);

#ifdef __cplusplus
}
#endif

#endif // AUTOGO_UIACC_AXCORE_H
