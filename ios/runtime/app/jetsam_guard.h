#import <Foundation/Foundation.h>

#ifdef __cplusplus
extern "C" {
#endif

// Disables Jetsam memory limits and idle-exit tracking for long-running automation processes.
void AGBypassJetsam(void);

// Resets BackBoardServices user event timer to prevent screen auto-dimming/locking.
void AGResetIdleTimer(void);

#ifdef __cplusplus
}
#endif
