//go:build ios && cgo

#import <Foundation/Foundation.h>
#include <stdint.h>
#include <string.h>
#include <unistd.h>
#include <limits.h>

extern int proc_pidinfo(int,int,uint64_t,void*,int);
extern int proc_pidpath(int,void*,uint32_t);
// Darwin PROC_PIDTASKINFO ABI; same fields used by our SDK's process query.
struct ios_test_taskinfo {
 uint64_t virtual_size,resident_size,total_user,total_system,threads_user,threads_system;
 int32_t policy,faults,pageins,cow_faults,messages_sent,messages_received,syscalls_mach,
 syscalls_unix,csw,threadnum,numrunning,priority;
};
int ios_test_process_sample(int pid,const char *root,double *cpu,unsigned long long *rss) {
 if(pid<=0)return -1;
 if(pid!=getpid()) {
  if(!root||!root[0])return -2;
  char path[4096]={0};
  if(proc_pidpath(pid,path,sizeof(path))<=0)return -3;
  @autoreleasepool {
   NSString *actual=[[NSString stringWithUTF8String:path] stringByResolvingSymlinksInPath];
   NSString *prefix=[[[NSString stringWithUTF8String:root] stringByResolvingSymlinksInPath] stringByAppendingString:@"/"];
   if(!actual||!prefix||![actual hasPrefix:prefix])return -4;
  }
 }
 struct ios_test_taskinfo info={0};
 if(proc_pidinfo(pid,4,0,&info,sizeof(info))!=(int)sizeof(info))return -5;
 *cpu=((double)info.total_user+(double)info.total_system)/1e9;
 *rss=info.resident_size;
 return 0;
}
int ios_test_thermal(void) {
 @autoreleasepool {return (int)NSProcessInfo.processInfo.thermalState;}
}
