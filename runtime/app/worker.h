#import "display_host.h"

typedef void (*AGEventHandler)(void *,size_t,void *,size_t);
int AGScriptEval(const void *,size_t,const void *,size_t,void **,size_t *,AGEventHandler);
BOOL AGDispatchWorkerEvent(NSString *context,NSString *message,BOOL wait);
BOOL AGForwardWorkerEvent(NSString *context,NSString *message);
NSDictionary *AGWorkerEval(NSString *context,NSString *script);
int AGRunWorker(void);
BOOL AGStartWorker(UIView *container,UIViewController *(^factory)(NSString *),void (^ended)(int),NSError **error);
void AGControlWorker(NSString *action,void (^done)(NSString *));
