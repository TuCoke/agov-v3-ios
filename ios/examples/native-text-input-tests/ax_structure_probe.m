// Compile the real parser in an isolated test translation unit. Rename its C
// exports so this fixture cannot replace the SDK's live AX registry/services.
#define AXBootstrap AGFixtureAXBootstrap
#define AXDescribeSnapshotJSON AGFixtureAXDescribeSnapshotJSON
#define AXSweepNodesJSON AGFixtureAXSweepNodesJSON
#define AGUIAccSweep AGFixtureUIAccSweep
#define AGUIAccForget AGFixtureUIAccForget
#define AGUIAccAction AGFixtureUIAccAction
#define AXInitializeMobileServices AGFixtureAXInitializeMobileServices
#if __has_include("../../sdk/uiacc/axcore.m")
#include "../../sdk/uiacc/axcore.m"
#else
#include "../../../sdk/uiacc/axcore.m"
#endif

static NSDictionary *FixtureNode(CGRect frame,NSString *label,NSArray *children) {
    return @{@"UIAccessibilitySnapshotKeyAttributes":@{
        @2003:[NSValue valueWithCGRect:frame],@2001:label,@5003:@"UIView",@5034:@YES},
        @"UIAccessibilitySnapshotKeyChildren":children};
}
char *AGRunAXStructureProbe(void) { @autoreleasepool {
    NSMutableDictionary *result=[NSMutableDictionary new];
    NSDictionary *leaf=FixtureNode(CGRectMake(10,20,30,40),@"leaf",@[]);
    NSArray *frames=@[[NSValue valueWithCGRect:CGRectZero],
        [NSValue valueWithCGRect:CGRectMake(2000,2000,10,10)],
        [NSValue valueWithCGRect:CGRectMake(NAN,0,1,1)]];
    NSArray *names=@[@"empty-parent",@"offscreen-parent",@"invalid-parent"];
    int failures=0;
    for(NSUInteger n=0;n<frames.count;n++) {
        NSDictionary *root=FixtureNode([frames[n] CGRectValue],@"parent",@[leaf]);
        NSMutableArray *rows=[NSMutableArray new];
        NSMapTable *ids=[NSMapTable strongToStrongObjectsMapTable];
        NSMutableDictionary *handles=[NSMutableDictionary new];
        aguiRows(root,CGRectZero,-1,-1,0,rows,nil,ids,handles,2,CGRectMake(0,0,100,100));
        NSDictionary *child=rows.count==2 ? rows[1] : nil;
        BOOL ok=rows.count==2 && [child[@"label"] isEqual:@"leaf"] &&
            [child[@"parentIndex"] intValue]==0 && [rows[0][@"childCount"] intValue]==1 &&
            ![rows[0][@"visible"] boolValue] && [child[@"visible"] boolValue] &&
            [child[@"x"] intValue]==20 && [child[@"y"] intValue]==40 &&
            [child[@"w"] intValue]==60 && [child[@"h"] intValue]==80;
        result[names[n]]=@(ok);if(!ok)failures++;
    }
    result[@"failures"]=@(failures);
    NSData *json=[NSJSONSerialization dataWithJSONObject:result options:NSJSONWritingSortedKeys error:NULL];
    return strdup([[NSString alloc] initWithData:json encoding:NSUTF8StringEncoding].UTF8String);
}}
