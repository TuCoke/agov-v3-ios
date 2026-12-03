// ARC reconstruction of the two registration methods in STKit.o.
// Include in the STKit implementation with its shared initializer, lock and callback storage.
+ (void)vdisplaySetTouchCallback:(STVdisplayTouchBlock)callback {
    _stVDInitialize();
    @synchronized (s_vdisplayCallbackLock) {
        s_vdisplayTouchCallback = [callback copy];
    }
}

+ (void)vdisplaySetFrameCallback:(STVdisplayFrameBlock)callback {
    _stVDInitialize();
    @synchronized (s_vdisplayCallbackLock) {
        s_vdisplayFrameCallback = [callback copy];
    }
}
