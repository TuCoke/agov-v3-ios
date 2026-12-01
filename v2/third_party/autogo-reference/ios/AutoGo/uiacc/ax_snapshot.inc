static NSMethodSignature *ag_ax_method(id object, SEL selector, NSUInteger argc) {
    if (![object respondsToSelector:selector]) return nil;
    NSMethodSignature *signature = [object methodSignatureForSelector:selector];
    return signature.numberOfArguments == argc + 2 ? signature : nil;
}

static id ag_ax_object(id object, SEL selector) {
    const char *type = ag_ax_method(object, selector, 0).methodReturnType;
    return type && type[0] == '@' ? ((id(*)(id,SEL))objc_msgSend)(object, selector) : nil;
}

static NSDictionary *ag_ax_read_cache(id ui, NSArray *wanted) {
    SEL enable = sel_registerName("enableCache:");
    SEL update = sel_registerName("updateCacheWithAttributes:");
    SEL disable = sel_registerName("disableCache");
    NSMethodSignature *signature = ag_ax_method(ui, update, 1);
    const char *type = [signature getArgumentTypeAtIndex:2];
    const char *enableType = [ag_ax_method(ui, enable, 1) getArgumentTypeAtIndex:2];
    if (!type || type[0] != '@' || !enableType) return nil;
    if (enableType[0] == 'B' || enableType[0] == 'c')
        ((void(*)(id,SEL,BOOL))objc_msgSend)(ui, enable, YES);
    else if (enableType[0] == '@')
        ((void(*)(id,SEL,id))objc_msgSend)(ui, enable, @YES);
    else return nil;
    @try {
        ((void(*)(id,SEL,id))objc_msgSend)(ui, update, wanted);
        id attrs = ag_ax_object(ui, sel_registerName("cachedAttributes"));
        return [attrs isKindOfClass:NSDictionary.class] ? [attrs copy] : nil;
    } @finally {
        if ([ui respondsToSelector:disable]) ((void(*)(id,SEL))objc_msgSend)(ui, disable);
    }
}

static NSDictionary *ag_ax_primary_snapshot(void) {
    ax_initialize_node_services();
    Class cls = NSClassFromString(@"AXElement");
    id root = ag_ax_object(cls, sel_registerName("primaryApp"));
    id ui = ag_ax_object(root, sel_registerName("uiElement"));
    id snapshot = ag_ax_read_cache(ui, @[@(AXK_SNAPSHOT)])[@(AXK_SNAPSHOT)];
    return [snapshot isKindOfClass:NSDictionary.class] ? snapshot : nil;
}
