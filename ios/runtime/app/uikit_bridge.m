#import <JavaScriptCore/JavaScriptCore.h>
#import <UIKit/UIKit.h>
#import <QuartzCore/QuartzCore.h>
#import <objc/runtime.h>

// Each context owns its control targets. UIKit does not retain targets.
@interface AGControlTarget : NSObject
@property(nonatomic,strong) JSManagedValue *function;
- (void)invoke:(id)sender;
@end
@implementation AGControlTarget
- (void)invoke:(id)sender {
    [self.function.value callWithArguments:@[sender ?: NSNull.null]];
}
@end

// Represent alloc until initWithFrame:, so ARC always owns an initialized view.
@interface AGUIKitClass : NSObject
@property(nonatomic) Class nativeClass;
@end
@implementation AGUIKitClass
@end

@interface AGObjectAllocation : NSObject
@property(nonatomic) Class objectClass;
@end
@implementation AGObjectAllocation
@end

static id fail(NSString *message) {
    JSContext *js=JSContext.currentContext;
    js.exception=[JSValue valueWithNewErrorFromMessage:message inContext:js];
    return nil;
}

static CGRect rect(NSDictionary *d) {
    return CGRectMake([d[@"x"] doubleValue],[d[@"y"] doubleValue],
                      [d[@"width"] doubleValue],[d[@"height"] doubleValue]);
}

// Script contexts execute trusted project code in the host process.
static const char *plainType(const char *encoding) {
    return encoding + strspn(encoding, "rnNoORV");
}

static BOOL methodFamily(NSString *selector, NSString *family) {
    if (![selector hasPrefix:family]) return NO;
    if (selector.length==family.length) return YES;
    unichar ch=[selector characterAtIndex:family.length];
    return ch<'a' || ch>'z';
}

static id invokeTyped(id receiver, NSString *name, NSArray<JSValue *> *args) {
    if (!receiver || !name.length) return fail(@"Expected a receiver and selector");
    SEL selector=NSSelectorFromString(name);
    if (![receiver respondsToSelector:selector]) return fail([@"Unknown selector: " stringByAppendingString:name]);
    NSMethodSignature *signature=[receiver methodSignatureForSelector:selector];
    if (!signature || signature.numberOfArguments!=args.count+2) return fail(@"Objective-C argument count mismatch");
    if (methodFamily(name,@"init") || methodFamily(name,@"alloc") ||
        [@[@"dealloc",@"retain",@"release",@"autorelease"] containsObject:name])
        return fail(@"Unsupported object lifetime operation");
    NSInvocation *inv=[NSInvocation invocationWithMethodSignature:signature];
    inv.target=receiver;
    inv.selector=selector;
    __attribute__((objc_precise_lifetime)) NSMutableArray *owners=[NSMutableArray array];
    for (NSUInteger i=0;i<args.count;i++) {
        JSValue *v=args[i];
        NSUInteger slot=i+2;
        const char *t=plainType([signature getArgumentTypeAtIndex:slot]);
        if (strcmp(t,"@")==0 || strcmp(t,"#")==0) {
            id obj=v.isNull || v.isUndefined ? nil : v.toObject;
            if ([obj isKindOfClass:AGUIKitClass.class]) obj=[(AGUIKitClass *)obj nativeClass];
            if (*t=='#' && obj && !object_isClass(obj)) return fail(@"Expected an Objective-C class");
            if (obj) [owners addObject:obj];
            [inv setArgument:&obj atIndex:slot];
            continue;
        }
        if (!strcmp(t,":") && v.isString) {
            SEL arg=NSSelectorFromString(v.toString); [inv setArgument:&arg atIndex:slot]; continue;
        }
        NSNumber *number=v.isNumber || v.isBoolean ? v.toNumber : nil;
#define AG_SCALAR(code,ctype,getter) if (!strcmp(t,code) && number) { ctype n=number.getter; [inv setArgument:&n atIndex:slot]; continue; }
        AG_SCALAR("B",bool,boolValue)
        AG_SCALAR("c",signed char,charValue)
        AG_SCALAR("C",unsigned char,unsignedCharValue)
        AG_SCALAR("s",short,shortValue)
        AG_SCALAR("S",unsigned short,unsignedShortValue)
        AG_SCALAR("i",int,intValue)
        AG_SCALAR("I",unsigned int,unsignedIntValue)
        AG_SCALAR("l",long,longValue)
        AG_SCALAR("L",unsigned long,unsignedLongValue)
        AG_SCALAR("q",long long,longLongValue)
        AG_SCALAR("Q",unsigned long long,unsignedLongLongValue)
        AG_SCALAR("f",float,floatValue)
        AG_SCALAR("d",double,doubleValue)
#undef AG_SCALAR
#define AG_STRUCT(type,expr) if (!strcmp(t,@encode(type)) && v.isObject) { type value=(expr); [inv setArgument:&value atIndex:slot]; continue; }
        AG_STRUCT(CGAffineTransform,CGAffineTransformMake([v[@"a"] toDouble],[v[@"b"] toDouble],
            [v[@"c"] toDouble],[v[@"d"] toDouble],[v[@"tx"] toDouble],[v[@"ty"] toDouble]))
        AG_STRUCT(CGRect,v.toRect)
        AG_STRUCT(CGSize,v.toSize)
        AG_STRUCT(CGPoint,v.toPoint)
        AG_STRUCT(NSRange,v.toRange)
        AG_STRUCT(UIEdgeInsets,UIEdgeInsetsMake([v[@"top"] toDouble],[v[@"left"] toDouble],[v[@"bottom"] toDouble],[v[@"right"] toDouble]))
#undef AG_STRUCT
        return fail([NSString stringWithFormat:@"Unsupported argument %lu (%s) for %@",(unsigned long)i,t,name]);
    }
    [inv retainArguments];
    const char *t=plainType(signature.methodReturnType);
    if (!strcmp(t,"v")) { [inv invoke]; return nil; }
    if (!strcmp(t,"@") || !strcmp(t,"#")) {
        [inv invoke];
        void *raw=NULL;
        [inv getReturnValue:&raw];
        if (!raw) return nil;
        if (!strcmp(t,"#")) {
            AGUIKitClass *token=[AGUIKitClass new]; token.nativeClass=(__bridge Class)raw; return token;
        }
        if (methodFamily(name,@"new") || methodFamily(name,@"copy") || methodFamily(name,@"mutableCopy"))
            return (__bridge_transfer id)raw;
        return (__bridge id)raw;
    }
#define AG_RESULT(type,encoding,expression) if (!strcmp(t,encoding)) { type x; [inv invoke]; [inv getReturnValue:&x]; return (expression); }
    AG_RESULT(bool,"B",@(x))
    AG_RESULT(signed char,"c",@(x))
    AG_RESULT(unsigned char,"C",@(x))
    AG_RESULT(short,"s",@(x))
    AG_RESULT(unsigned short,"S",@(x))
    AG_RESULT(int,"i",@(x))
    AG_RESULT(unsigned int,"I",@(x))
    AG_RESULT(long,"l",@(x))
    AG_RESULT(unsigned long,"L",@(x))
    AG_RESULT(long long,"q",@(x))
    AG_RESULT(unsigned long long,"Q",@(x))
    AG_RESULT(float,"f",@(x))
    AG_RESULT(double,"d",@(x))
    AG_RESULT(SEL,":",NSStringFromSelector(x))
    AG_RESULT(CGAffineTransform,@encode(CGAffineTransform),(@{@"a":@(x.a),@"b":@(x.b),
        @"c":@(x.c),@"d":@(x.d),@"tx":@(x.tx),@"ty":@(x.ty)}))
    AG_RESULT(CGRect,@encode(CGRect),[JSValue valueWithRect:x inContext:JSContext.currentContext])
    AG_RESULT(CGPoint,@encode(CGPoint),[JSValue valueWithPoint:x inContext:JSContext.currentContext])
    AG_RESULT(CGSize,@encode(CGSize),[JSValue valueWithSize:x inContext:JSContext.currentContext])
    AG_RESULT(NSRange,@encode(NSRange),[JSValue valueWithRange:x inContext:JSContext.currentContext])
    AG_RESULT(UIEdgeInsets,@encode(UIEdgeInsets),(@{@"top":@(x.top),@"bottom":@(x.bottom),@"left":@(x.left),@"right":@(x.right)}))
#undef AG_RESULT
    return fail([NSString stringWithFormat:@"Unsupported return type %s for %@",t,name]);
}
static id call(id receiver, NSString *selector, NSArray<JSValue *> *args) {
    if ([receiver isKindOfClass:AGUIKitClass.class]) {
        Class native=[(AGUIKitClass *)receiver nativeClass];
        if ([native isSubclassOfClass:NSObject.class] && [selector isEqual:@"alloc"] && !args.count) {
            AGObjectAllocation *allocation=[AGObjectAllocation new];
            allocation.objectClass=native;
            return allocation;
        }
        if (native==UIView.class && [selector isEqual:@"performWithoutAnimation:"] && args.count==1) {
            JSValue *function=args[0];
            if (!function.isObject || ![function isInstanceOf:JSContext.currentContext[@"Function"]])
                return fail(@"Expected a JavaScript function");
            [UIView performWithoutAnimation:^{ [function callWithArguments:@[]]; }];
            return nil;
        }
        if (native==UIButton.class && [selector isEqual:@"buttonWithType:"] && args.count==1)
            return [UIButton buttonWithType:args[0].toInt32];
        if (native==UIFont.class && args.count==1) {
            if ([selector isEqual:@"systemFontOfSize:"]) return [UIFont systemFontOfSize:args[0].toDouble];
            if ([selector isEqual:@"boldSystemFontOfSize:"]) return [UIFont boldSystemFontOfSize:args[0].toDouble];
        }
        if (native==UIColor.class && [selector isEqual:@"colorWithRed:green:blue:alpha:"] && args.count==4)
            return [UIColor colorWithRed:args[0].toDouble green:args[1].toDouble blue:args[2].toDouble alpha:args[3].toDouble];
        if (native==UIColor.class && !args.count) {
            NSDictionary *colors=@{@"redColor":UIColor.redColor,@"whiteColor":UIColor.whiteColor,
                @"blackColor":UIColor.blackColor,@"blueColor":UIColor.blueColor,@"clearColor":UIColor.clearColor};
            if (colors[selector]) return colors[selector];
        }
    } else if ([receiver isKindOfClass:UIColor.class] && [selector isEqual:@"CGColor"] && !args.count) {
        // Keep the owning color alive while JavaScript holds the color handle.
        return receiver;
    } else if ([receiver isKindOfClass:CALayer.class] && args.count==1) {
        CALayer *layer=receiver;
        if ([selector isEqual:@"setCornerRadius:"]) { layer.cornerRadius=args[0].toDouble; return nil; }
        if ([selector isEqual:@"setMasksToBounds:"]) { layer.masksToBounds=args[0].toBool; return nil; }
        if ([selector isEqual:@"setBorderWidth:"]) { layer.borderWidth=args[0].toDouble; return nil; }
        if ([selector isEqual:@"setBorderColor:"] && [args[0].toObject isKindOfClass:UIColor.class]) {
            layer.borderColor=((UIColor *)args[0].toObject).CGColor; return nil;
        }
    } else if ([receiver isKindOfClass:AGObjectAllocation.class]) {
        Class cls=[(AGObjectAllocation *)receiver objectClass];
        if ([cls isSubclassOfClass:UIView.class] && [selector isEqual:@"initWithFrame:"] && args.count==1 && args[0].isObject)
            return [[cls alloc] initWithFrame:rect(args[0].toDictionary)];
        if ([selector isEqual:@"initWithString:"] && args.count==1 && args[0].isString) {
            if ([cls isSubclassOfClass:NSString.class]) return [(NSString *)[cls alloc] initWithString:args[0].toString];
            if ([cls isSubclassOfClass:NSAttributedString.class]) return [(NSAttributedString *)[cls alloc] initWithString:args[0].toString];
        }
        if ([selector isEqual:@"init"] && !args.count) return [[cls alloc] init];
        return fail(@"Unsupported initializer for this class");
    } else if ([receiver isKindOfClass:UIView.class]) {
        UIView *view=receiver;
        if ([selector isEqual:@"layer"] && !args.count) return view.layer;
        if ([view isKindOfClass:UIScrollView.class] && args.count==1) {
            UIScrollView *scroll=(UIScrollView *)view;
            if ([selector isEqual:@"setAlwaysBounceVertical:"]) { scroll.alwaysBounceVertical=args[0].toBool; return nil; }
            if ([selector isEqual:@"setScrollEnabled:"]) { scroll.scrollEnabled=args[0].toBool; return nil; }
        }
        BOOL textControl=[view isKindOfClass:UITextField.class] || [view isKindOfClass:UITextView.class] || [view isKindOfClass:UILabel.class];
        if (textControl) {
            id text=view;
            if ([selector isEqual:@"text"] && !args.count) return [text text];
            if ([selector isEqual:@"setFont:"] && args.count==1 && [args[0].toObject isKindOfClass:UIFont.class]) { [text setFont:args[0].toObject]; return nil; }
            if ([selector isEqual:@"setTextColor:"] && args.count==1 && [args[0].toObject isKindOfClass:UIColor.class]) { [text setTextColor:args[0].toObject]; return nil; }
            if ([selector isEqual:@"setTextAlignment:"] && args.count==1) { [text setTextAlignment:args[0].toInt32]; return nil; }
        }
        if ([view isKindOfClass:UITextField.class] && args.count==1) {
            UITextField *field=(UITextField *)view;
            if ([selector isEqual:@"setPlaceholder:"]) { field.placeholder=args[0].toString; return nil; }
            if ([selector isEqual:@"setBorderStyle:"]) { field.borderStyle=args[0].toInt32; return nil; }
        }
        if ([view isKindOfClass:UITextView.class] && [selector isEqual:@"setEditable:"] && args.count==1) {
            ((UITextView *)view).editable=args[0].toBool; return nil;
        }
        if ([view isKindOfClass:UILabel.class] && [selector isEqual:@"setNumberOfLines:"] && args.count==1) {
            ((UILabel *)view).numberOfLines=args[0].toInt32; return nil;
        }
        if ([view isKindOfClass:UIButton.class] && [selector isEqual:@"setTitleColor:forState:"] && args.count==2 &&
            [args[0].toObject isKindOfClass:UIColor.class]) {
            [(UIButton *)view setTitleColor:args[0].toObject forState:args[1].toUInt32]; return nil;
        }
        if ([selector isEqual:@"setFrame:"] && args.count==1 && args[0].isObject) {
            view.frame=rect(args[0].toDictionary); return nil;
        }
        if ([selector isEqual:@"addSubview:"] && args.count==1) {
            UIView *child=args[0].toObject;
            if (![child isKindOfClass:UIView.class] || child==view || [view isDescendantOfView:child])
                return fail(@"Invalid child view");
            [view addSubview:child]; return nil;
        }
        if ([selector isEqual:@"setBackgroundColor:"] && args.count==1 &&
            [args[0].toObject isKindOfClass:UIColor.class]) { view.backgroundColor=args[0].toObject; return nil; }
        if ([selector isEqual:@"removeFromSuperview"] && !args.count) { [view removeFromSuperview]; return nil; }
        if ([view isKindOfClass:UITextField.class] && [selector isEqual:@"setText:"] && args.count==1) {
            ((UITextField *)view).text=args[0].toString; return nil;
        }
        if ([view isKindOfClass:UITextView.class]) {
            UITextView *text=(UITextView *)view;
            if ([selector isEqual:@"setText:"] && args.count==1) { text.text=args[0].toString; return nil; }
            if ([selector isEqual:@"setTextContainerInset:"] && args.count==1) {
                NSDictionary *d=args[0].toDictionary;
                text.textContainerInset=UIEdgeInsetsMake([d[@"top"] doubleValue],[d[@"left"] doubleValue],
                    [d[@"bottom"] doubleValue],[d[@"right"] doubleValue]); return nil;
            }
            if ([selector isEqual:@"scrollRangeToVisible:"] && args.count==1) {
                NSDictionary *d=args[0].toDictionary;
                NSUInteger pos=[d[@"location"] unsignedIntegerValue], len=[d[@"length"] unsignedIntegerValue];
                if (pos>text.text.length || len>text.text.length-pos) return fail(@"Invalid text range");
                [text scrollRangeToVisible:NSMakeRange(pos,len)]; return nil;
            }
        }
        if ([view isKindOfClass:UILabel.class]) {
            UILabel *label=(UILabel *)view;
            if ([selector isEqual:@"setText:"] && args.count==1) { label.text=args[0].toString; return nil; }
            if ([selector isEqual:@"setTextColor:"] && args.count==1 &&
                [args[0].toObject isKindOfClass:UIColor.class]) { label.textColor=args[0].toObject; return nil; }
        }
        if ([view isKindOfClass:UIButton.class] && [selector isEqual:@"setTitle:forState:"] && args.count==2) {
            [(UIButton *)view setTitle:args[0].toString forState:args[1].toUInt32]; return nil;
        }
        if ([view isKindOfClass:UIControl.class] && [selector isEqual:@"addTarget:action:forControlEvents:"] &&
            args.count==3 && [args[0].toObject isKindOfClass:AGControlTarget.class] && [args[1].toString isEqual:@"invoke:"]) {
            [(UIControl *)view addTarget:args[0].toObject action:@selector(invoke:) forControlEvents:args[2].toUInt32];
            return nil;
        }
    }
    if ([receiver isKindOfClass:AGUIKitClass.class]) receiver=[(AGUIKitClass *)receiver nativeClass];
    return invokeTyped(receiver,selector,args);
}

void AGInstallUIKitBridge(JSContext *context) {
    NSMutableArray *targets=[NSMutableArray array];
    NSMapTable *held=[NSMapTable mapTableWithKeyOptions:NSPointerFunctionsStrongMemory|NSPointerFunctionsObjectPointerPersonality
                                            valueOptions:NSPointerFunctionsStrongMemory];
    context[@"objc"]=@{
        @"class":^id(NSString *name){ Class native=NSClassFromString(name);
            if (!native) return fail(@"Unsupported UIKit class");
            AGUIKitClass *token=[AGUIKitClass new];
            token.nativeClass=native;
            return token; },
        @"point":^id(double x,double y){ return @{@"x":@(x),@"y":@(y)}; },
        @"size":^id(double w,double h){ return @{@"width":@(w),@"height":@(h)}; },
        @"range":^id(int loc,int len){ return @{@"location":@(loc),@"length":@(len)}; },
        @"insets":^id(double t,double l,double b,double r){ return @{@"top":@(t),@"left":@(l),@"bottom":@(b),@"right":@(r)}; },
        @"addr":^id(id obj){ return [NSString stringWithFormat:@"%p",(__bridge void *)obj]; },
        @"retain":^id(id obj){ if (obj) [held setObject:@([[held objectForKey:obj] unsignedIntegerValue]+1) forKey:obj]; return obj; },
        @"release":^(id obj){ if (!obj) return; NSUInteger count=[[held objectForKey:obj] unsignedIntegerValue];
            if (count>1) [held setObject:@(count-1) forKey:obj]; else [held removeObjectForKey:obj]; },
        @"rect":^NSDictionary *(double x,double y,double w,double h){ return @{@"x":@(x),@"y":@(y),@"width":@(w),@"height":@(h)}; },
        @"sel":^NSString *(NSString *name){ return name; },
        @"target":^id(JSValue *function){
            AGControlTarget *target=[AGControlTarget new];
            target.function=[JSManagedValue managedValueWithValue:function];
            [JSContext.currentContext.virtualMachine addManagedReference:target.function withOwner:target];
            [targets addObject:target];
            return target;
        },
        @"call":^id{
            NSArray<JSValue *> *args=JSContext.currentArguments;
            if (args.count<2) return fail(@"objc.call requires a receiver and selector");
            @try { return call(args[0].toObject,args[1].toString,[args subarrayWithRange:NSMakeRange(2,args.count-2)]); }
            @catch (NSException *exc) { return fail(exc.reason ?: exc.name); }
        }
    };
}
