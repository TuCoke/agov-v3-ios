#import <Foundation/Foundation.h>

typedef NSDictionary *(^AGTextSourceProvider)(int display);
typedef id (^AGTextEditorProvider)(NSDictionary *source,NSError **error);

// Private native transport. Every operation is fenced to a live remote scene.
@interface AGDisplayTextInput : NSObject
- (instancetype)initWithSourceProvider:(AGTextSourceProvider)provider;
- (instancetype)initWithSourceProvider:(AGTextSourceProvider)provider editorProvider:(AGTextEditorProvider)editor;
- (NSDictionary *)sourceForDisplay:(int)display;
- (void)prepareSource:(NSDictionary *)source completion:(void (^)(NSError *))completion;
- (NSDictionary *)insertText:(NSString *)text source:(NSDictionary *)source error:(NSError **)error;
- (void)sendText:(NSString *)text source:(NSDictionary *)source completion:(void (^)(NSDictionary *,NSError *))completion;
- (void)forgetDisplay:(int)display;
@end
