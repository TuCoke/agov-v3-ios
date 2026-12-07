#import <Foundation/Foundation.h>
int AGRunOverlayHost(void);
BOOL AGStartOverlayHost(NSError **error);
void AGStopOverlayHost(void);
int AGToggleOverlayPreview(const char *bundle);
BOOL AGStartDevelopmentHost(NSError **error);
char *AGDevPreview(const char *bundle);
char *AGDevBuiltin(void);
