//go:build ios

#import "media_ios.h"
#import <Foundation/Foundation.h>
#import <AVFoundation/AVFoundation.h>
#import <Photos/Photos.h>
#import <MobileCoreServices/MobileCoreServices.h>
#import <objc/message.h>
#import <pthread.h>
#import <stdatomic.h>
#import <string.h>
#import <sys/stat.h>
#import <pwd.h>
#import <unistd.h>
#import <math.h>

static void AGMediaError(char **outError, NSString *message) {
    if (outError) *outError = strdup((message ?: @"iOS media operation failed").UTF8String);
}

static NSURL *AGMediaFile(const char *path, char **outError) {
    NSString *value = path ? [NSString stringWithUTF8String:path] : nil;
    BOOL directory = NO;
    if (!value.length || ![NSFileManager.defaultManager fileExistsAtPath:value isDirectory:&directory] || directory) {
        AGMediaError(outError, @"媒体文件不存在或不是普通文件");
        return nil;
    }
    return [NSURL fileURLWithPath:value];
}

char *BridgeMediaScanFile(const char *path, char **outError) {
    @autoreleasepool {
      NSString *stagingDirectory = nil;
      BOOL ownsStagingDirectory = NO;
      @try {
        if (outError) *outError = NULL;
        NSURL *url = AGMediaFile(path, outError);
        if (!url) return NULL;
        CFStringRef uti = UTTypeCreatePreferredIdentifierForTag(kUTTagClassFilenameExtension,
                                                               (__bridge CFStringRef)url.pathExtension, NULL);
        BOOL image = uti && UTTypeConformsTo(uti, kUTTypeImage);
        BOOL video = uti && UTTypeConformsTo(uti, kUTTypeMovie);
        if (uti) CFRelease(uti);
        if (!image && !video) {
            AGMediaError(outError, @"iOS ScanFile 仅支持将图片和视频导入相册");
            return NULL;
        }
        PHAuthorizationStatus authorization;
        if (@available(iOS 14, *)) authorization = [PHPhotoLibrary authorizationStatusForAccessLevel:PHAccessLevelAddOnly];
        else authorization = [PHPhotoLibrary authorizationStatus];
        BOOL allowed = authorization == PHAuthorizationStatusAuthorized;
        if (@available(iOS 14, *)) allowed = allowed || authorization == PHAuthorizationStatusLimited;
        if (!allowed) {
            AGMediaError(outError, @"没有相册添加权限，请检查 iOS 模板的 Photos 权限");
            return NULL;
        }
        NSError *error = nil;
        NSData *data = nil;
        NSURL *videoURL = nil;
        if (image) {
            // 传原始数据，避免重新编码图片；Photos 服务不能读取某些脚本目录。
            data = [NSData dataWithContentsOfURL:url options:NSDataReadingMappedIfSafe error:&error];
            if (!data.length) { AGMediaError(outError, error.localizedDescription ?: @"媒体文件为空"); return NULL; }
        } else {
            // PhotoKit 的视频导入需文件 URL；仅暂存副本到 mobile 媒体目录，不切换进程 UID。
            struct passwd storage, *mobile = NULL;
            char userBuffer[16384];
            if (getpwnam_r("mobile", &storage, userBuffer, sizeof(userBuffer), &mobile) != 0) mobile = NULL;
            NSString *home = mobile ? [NSString stringWithUTF8String:mobile->pw_dir] : nil;
            if (!home.length) { AGMediaError(outError, @"找不到 mobile 媒体目录"); return NULL; }
            stagingDirectory = [[home stringByAppendingPathComponent:@"Media"] stringByAppendingPathComponent:
                [@".autogo-media-" stringByAppendingString:NSUUID.UUID.UUIDString]];
            if (![NSFileManager.defaultManager createDirectoryAtPath:stagingDirectory withIntermediateDirectories:NO
                 attributes:@{NSFilePosixPermissions:@0755} error:&error]) {
                AGMediaError(outError, error.localizedDescription); return NULL;
            }
            ownsStagingDirectory = YES;
            NSString *stagedPath = [stagingDirectory stringByAppendingPathComponent:url.lastPathComponent];
            if (![NSFileManager.defaultManager copyItemAtURL:url toURL:[NSURL fileURLWithPath:stagedPath] error:&error]) {
                AGMediaError(outError, error.localizedDescription); return NULL;
            }
            if (chmod(stagedPath.fileSystemRepresentation, 0644) != 0 ||
                (getuid() == 0 && (chown(stagingDirectory.fileSystemRepresentation, mobile->pw_uid, mobile->pw_gid) != 0 ||
                                  chown(stagedPath.fileSystemRepresentation, mobile->pw_uid, mobile->pw_gid) != 0))) {
                AGMediaError(outError, @"无法设置视频暂存文件权限"); return NULL;
            }
            videoURL = [NSURL fileURLWithPath:stagedPath];
        }
        __block NSString *identifier = nil;
        BOOL ok = [PHPhotoLibrary.sharedPhotoLibrary performChangesAndWait:^{
            PHAssetCreationRequest *request = [PHAssetCreationRequest creationRequestForAsset];
            PHAssetResourceCreationOptions *options = [PHAssetResourceCreationOptions new];
            options.originalFilename = url.lastPathComponent;
            if (image) [request addResourceWithType:PHAssetResourceTypePhoto data:data options:options];
            else [request addResourceWithType:PHAssetResourceTypeVideo fileURL:videoURL options:options];
            identifier = request.placeholderForCreatedAsset.localIdentifier;
        } error:&error];
        if (!ok || !identifier.length) {
            AGMediaError(outError, error.localizedDescription ?: @"相册导入失败");
            return NULL;
        }
        return strdup(identifier.UTF8String);
    } @catch (NSException *exception) {
        AGMediaError(outError, exception.reason);
        return NULL;
    } @finally {
        if (ownsStagingDirectory) [NSFileManager.defaultManager removeItemAtPath:stagingDirectory error:nil];
    }}
}

// 所有调用共用系统音频会话，但每次播放有独立 player；最后一个调用结束才恢复会话配置。
static pthread_mutex_t s_mediaAudioLock = PTHREAD_MUTEX_INITIALIZER;
static NSUInteger s_mediaAudioUsers;
static NSString *s_mediaOldCategory, *s_mediaOldMode;
static AVAudioSessionCategoryOptions s_mediaOldOptions;

static BOOL AGMediaBeginAudio(NSError **error) {
    pthread_mutex_lock(&s_mediaAudioLock);
    AVAudioSession *session = AVAudioSession.sharedInstance;
    BOOL ok = YES;
    if (s_mediaAudioUsers == 0) {
        s_mediaOldCategory = session.category;
        s_mediaOldMode = session.mode;
        s_mediaOldOptions = session.categoryOptions;
        ok = [session setCategory:AVAudioSessionCategoryPlayback mode:AVAudioSessionModeDefault
                          options:AVAudioSessionCategoryOptionMixWithOthers error:error];
        if (ok) ok = [session setActive:YES error:error];
        if (!ok) [session setCategory:s_mediaOldCategory mode:s_mediaOldMode options:s_mediaOldOptions error:nil];
    }
    if (ok) ++s_mediaAudioUsers;
    pthread_mutex_unlock(&s_mediaAudioLock);
    return ok;
}
static void AGMediaEndAudio(void) {
    pthread_mutex_lock(&s_mediaAudioLock);
    if (--s_mediaAudioUsers == 0) {
        AVAudioSession *session = AVAudioSession.sharedInstance;
        [session setActive:NO withOptions:AVAudioSessionSetActiveOptionNotifyOthersOnDeactivation error:nil];
        [session setCategory:s_mediaOldCategory mode:s_mediaOldMode options:s_mediaOldOptions error:nil];
        s_mediaOldCategory = nil;
        s_mediaOldMode = nil;
    }
    pthread_mutex_unlock(&s_mediaAudioLock);
}

int BridgeMediaPlayMP3(const char *path, char **outError) {
    @autoreleasepool {
        if (outError) *outError = NULL;
        AVAudioEngine *engine = nil;
        AVAudioPlayerNode *player = nil;
        id interruption = nil, configuration = nil;
        BOOL active = NO;
        @try {
            NSURL *url = AGMediaFile(path, outError);
            if (!url) return 0;
            NSError *error = nil;
            AVAudioFile *file = [[AVAudioFile alloc] initForReading:url error:&error];
            if (!file) { AGMediaError(outError, error.localizedDescription); return 0; }
            double duration = (double)file.length / file.processingFormat.sampleRate;
            if (!isfinite(duration) || duration <= 0 || duration > 86400 * 365) {
                AGMediaError(outError, @"无效的音频长度"); return 0;
            }
            active = AGMediaBeginAudio(&error);
            if (!active) { AGMediaError(outError, error.localizedDescription); return 0; }
            engine = [AVAudioEngine new];
            player = [AVAudioPlayerNode new];
            [engine attachNode:player];
            [engine connect:player to:engine.mainMixerNode format:file.processingFormat];
            dispatch_semaphore_t done = dispatch_semaphore_create(0);
            __block atomic_int result;
            atomic_init(&result, 0);
            void (^finish)(int) = ^(int value) {
                int expected = 0;
                if (atomic_compare_exchange_strong(&result, &expected, value)) dispatch_semaphore_signal(done);
            };
            interruption = [NSNotificationCenter.defaultCenter addObserverForName:AVAudioSessionInterruptionNotification
                object:AVAudioSession.sharedInstance queue:nil usingBlock:^(NSNotification *note) {
                    if ([note.userInfo[AVAudioSessionInterruptionTypeKey] unsignedIntegerValue] == AVAudioSessionInterruptionTypeBegan) finish(2);
                }];
            // AudioPlayerNode 的完成回调不依赖 UIKit 主 run loop，Go 工作线程也能同步等待。
            [player scheduleFile:file atTime:nil completionCallbackType:AVAudioPlayerNodeCompletionDataPlayedBack
                completionHandler:^(AVAudioPlayerNodeCompletionCallbackType type) { finish(1); }];
            if (![engine startAndReturnError:&error]) { AGMediaError(outError, error.localizedDescription); return 0; }
            configuration = [NSNotificationCenter.defaultCenter addObserverForName:AVAudioEngineConfigurationChangeNotification
                object:engine queue:nil usingBlock:^(NSNotification *note) { finish(2); }];
            [player play];
            long timeout = dispatch_semaphore_wait(done, dispatch_time(DISPATCH_TIME_NOW, (int64_t)((duration + 10) * NSEC_PER_SEC)));
            if (timeout != 0 || atomic_load(&result) != 1) {
                AGMediaError(outError, timeout ? @"等待音频播放结束超时" : @"音频播放被中断"); return 0;
            }
            return 1;
        } @catch (NSException *exception) {
            AGMediaError(outError, exception.reason);
            return 0;
        } @finally {
            if (interruption) [NSNotificationCenter.defaultCenter removeObserver:interruption];
            if (configuration) [NSNotificationCenter.defaultCenter removeObserver:configuration];
            [player stop];
            [engine stop];
            if (active) AGMediaEndAudio();
        }
    }
}

int BridgeMediaSendSMS(const char *number, const char *message, char **outError) {
    @autoreleasepool { @try {
        if (outError) *outError = NULL;
        NSString *recipient = number ? [NSString stringWithUTF8String:number] : nil;
        NSString *body = message ? [NSString stringWithUTF8String:message] : nil;
        NSCharacterSet *phoneChars = [NSCharacterSet characterSetWithCharactersInString:@"0123456789+ -()"];
        if (!recipient.length || !body || [recipient rangeOfCharacterFromSet:phoneChars.invertedSet].location != NSNotFound ||
            [recipient rangeOfCharacterFromSet:[NSCharacterSet characterSetWithCharactersInString:@"0123456789"]].location == NSNotFound) {
            AGMediaError(outError, @"短信号码为空或格式无效");
            return 0;
        }
        NSCharacterSet *urlChars = [NSCharacterSet characterSetWithCharactersInString:@"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~"];
        NSString *urlString = [NSString stringWithFormat:@"sms:%@&body=%@",
            [recipient stringByAddingPercentEncodingWithAllowedCharacters:urlChars],
            [body stringByAddingPercentEncodingWithAllowedCharacters:urlChars]];
        // 沿用 STKit 的 LaunchServices 打开方式；只预填系统短信编辑页，不自动发送。
        Class cls = NSClassFromString(@"LSApplicationWorkspace");
        SEL shared = NSSelectorFromString(@"defaultWorkspace"), open = NSSelectorFromString(@"openURL:withOptions:");
        id workspace = [cls respondsToSelector:shared] ? ((id (*)(id, SEL))objc_msgSend)(cls, shared) : nil;
        BOOL ok = [workspace respondsToSelector:open] &&
            ((BOOL (*)(id, SEL, id, id))objc_msgSend)(workspace, open, [NSURL URLWithString:urlString], nil);
        if (!ok) AGMediaError(outError, @"无法打开系统短信编辑界面");
        return ok;
    } @catch (NSException *exception) {
        AGMediaError(outError, exception.reason);
        return 0;
    }}
}
