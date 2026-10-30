package com.autogov.utils;

import android.graphics.Rect;
import android.media.MediaCodec;
import android.media.MediaCodecInfo;
import android.media.MediaCodecList;
import android.media.MediaFormat;
import android.net.LocalServerSocket;
import android.net.LocalSocket;
import android.os.Bundle;
import android.os.IBinder;
import android.view.Surface;

import java.io.DataOutputStream;
import java.io.OutputStream;
import java.lang.reflect.Method;
import java.nio.ByteBuffer;

/**
 * 投屏视频源 —— 虚拟屏 + MediaCodec 硬件编码,H.264 走独立 socket 送给 Go 侧。
 *
 * <p>【为什么在这里做,而不是在 Go/原生里做】
 * 同一条链路我在真机上两种写法都验过:
 * <ul>
 *   <li>原生(cgo 直调 libgui):Android 8.1 能跑,但 <b>Android 9 上 5 个关键符号全部消失</b>
 *       (setDisplaySurface/setDisplayProjection/setDisplayLayerStack/open|closeGlobalTransaction
 *        搬进了 C++ 的 Transaction 类,而它的默认构造函数不导出);而且从 Surface 里抠
 *        IGraphicBufferProducer 要靠猜内存偏移,猜错就是 SIGSEGV —— 崩了会把整个 agent 带走。</li>
 *   <li>这里(Java 反射):同一份 dex,8.1 和 9 都<b>一次跑通</b>。
 *       {@code createInputSurface()} 直接给 Surface,{@code setDisplaySurface(IBinder, Surface)}
 *       直接吃 Surface,框架自己解包,压根没有"抠 producer"这一步。
 *       反射失败只是抛异常(可 catch、可降级),不会崩进程。</li>
 * </ul>
 * 还有一条反直觉的实测:Android 9 上 Java 的 {@code SurfaceControl.openTransaction()} <b>还在</b>,
 * 而同一个系统的 C++ 符号 {@code openGlobalTransaction} 已被删除 ——
 * <b>Java 层 hidden API 的存活期明显长于 C++ 符号</b>。scrcpy 正是靠这一点支撑 Android 5.0~15。
 *
 * <p>【为什么不用 DisplayManager.createVirtualDisplay】
 * 它要 Context,而我们是 app_process 起的进程、不是 App,没有 Context。所以走
 * {@code SurfaceControl.createDisplay} 反射 —— scrcpy 同理。
 *
 * <p>【为什么视频单开一条 socket】
 * 命令通道({@code autogov-bridge})是<b>严格一问一答、串行加锁</b>的:Go 侧持锁写请求、读回执。
 * 视频是持续推流,塞进去要改协议和两侧读循环,而且大流量会和控件树/注入互相拖累
 * (服务端"慢客户端拖垮全场"就是这个教训)。分开之后视频崩了也不影响点击和控件树。
 *
 * <p>【转屏不在这里处理】Go 侧本来就在轮询屏幕尺寸(H264Stream.watchSize 那套),
 * 尺寸变了由它发 vid.stop + vid.start 重开。Java 侧保持简单,不重复实现一遍。
 */
final class VideoEncoder {

    /** 视频专用 socket 名。Go 侧 DialUnix("@autogov-video") 连。 */
    private static final String SOCKET_NAME = "autogov-video";

    /** 单例状态。全部读写都在 VideoEncoder.class 上同步 —— 命令线程和编码线程会并发碰它。 */
    private static LocalServerSocket server;
    private static MediaCodec codec;
    private static IBinder display;
    private static Surface inputSurface;
    private static Thread pumpThread;
    private static volatile boolean running;
    /** 当前已连上的观看端。null = Go 侧还没连上来,此时编码出的帧直接丢弃。 */
    private static volatile OutputStream client;
    private static volatile LocalSocket clientSocket;
    /** accept 线程只起一次,长期活着 —— 见 ensureAcceptor 的注释(避免线程泄漏)。 */
    private static Thread acceptThread;
    /** pump 线程退出信号。stop() 等它,确保 codec 只被它自己释放(见 pumpLoop)。 */
    private static final Object PUMP_DONE = new Object();
    private static volatile boolean pumpAlive;
    private static final Object LIFECYCLE = new Object();

    private VideoEncoder() {
    }

    /**
     * 组装编码器 MediaFormat。withProfile=true 时钉 Constrained Baseline profile ——
     * 硬解兼容性最广(所有平台/WebView 都吃)。个别编码器不认 profile 会 configure 失败,
     * 调用方据此去掉 profile 重来(见 start)。
     */
    private static MediaFormat buildFormat(int w, int h, int bitRate, int fps, boolean withProfile, boolean withPrepend) {
        MediaFormat fmt = MediaFormat.createVideoFormat(MediaFormat.MIMETYPE_VIDEO_AVC, w, h);
        fmt.setInteger(MediaFormat.KEY_COLOR_FORMAT, MediaCodecInfo.CodecCapabilities.COLOR_FormatSurface);
        fmt.setInteger(MediaFormat.KEY_BIT_RATE, bitRate);
        fmt.setInteger(MediaFormat.KEY_FRAME_RATE, fps > 0 ? fps : 30);
        // 【真正限制输入帧率】KEY_FRAME_RATE 只是给码率分配的提示,管不住 Surface 的输入帧率。
        // 120Hz 屏的虚拟屏会按刷新率狂产帧(实测 ~114fps),码率被摊糊。max-fps-to-encoder 才是
        // Surface 编码器真正的输入帧率上限(scrcpy 同款,Google 内部 key)。
        try { fmt.setFloat("max-fps-to-encoder", (float) (fps > 0 ? fps : 30)); } catch (Throwable ignored) {}
        // 关键帧间隔【1 秒】。
        //
        // 原设计 10 秒 + 新观众加入时按需催(vid.key / PARAMETER_KEY_REQUEST_SYNC_FRAME),省带宽。
        // 但实测:模拟器的软件编码器 OMX.google.h264.encoder 不认这个请求,而静止画面下
        // 几乎不产新帧 —— 后加入的观众永远等不到 IDR,一直黑屏。
        // 现象就是控制台"WebRTC 显示已连接,但画面没了"。
        //
        // 1 秒的代价是 I 帧更密(静止画面码率约多 10~20%),换来"任何时刻加入最多黑 1 秒",
        // 不再依赖编码器是否肯配合。vid.key 保留:配合的编码器仍会立即出图。
        fmt.setInteger(MediaFormat.KEY_I_FRAME_INTERVAL, 1);
        // 实时优先级 + 最小排队(降延迟)。老机型忽略即可。
        try { fmt.setInteger("priority", 0); fmt.setInteger("latency", 1); } catch (Throwable ignored) {}
        // 每个 I 帧自带 SPS/PPS(API 26+):WebRTC 观众随时加入,裸 IDR 解不了码会黑屏。平台级正规解。
        //
        // 【为什么受 withPrepend 控制,而不是无脑 try/catch】setInteger 到 MediaFormat 上永远不抛 ——
        // 真正拒绝它的是 configure():模拟器的软件编码器(OMX.google.h264.encoder)不认这个 key,
        // configure 直接 -1010 挂掉(logcat: "could not be configured to emit SPS/PPS before IDR frames"),
        // 而不是忽略。所以 try/catch 包不住,必须让调用方在 configure 失败后把它【摘掉】重试。
        // 摘掉它不丢功能:发布端(publisher.go)本就有 SPS/PPS 兜底,会给裸 IDR 补上参数集。
        if (withPrepend) {
            try { fmt.setInteger(MediaFormat.KEY_PREPEND_HEADER_TO_SYNC_FRAMES, 1); } catch (Throwable ignored) {}
        }
        // 静止画面不黑屏:超过 100ms 没新帧就把上一帧再编一次(极小 P 帧),编码器持续产出,关键帧请求随时兑现。
        try { fmt.setLong(MediaFormat.KEY_REPEAT_PREVIOUS_FRAME_AFTER, 100000L); } catch (Throwable ignored) {}
        // 【硬解兼容】Constrained Baseline 是硬件解码器支持最广的 profile。打包 exe 的 WebView 无软解器,
        // profile 不对就整个解不了 —— 钉成 Baseline 最保险(代价:同码率画质略降,无 CABAC/B 帧)。
        if (withProfile) {
            try {
                fmt.setInteger(MediaFormat.KEY_PROFILE, MediaCodecInfo.CodecProfileLevel.AVCProfileConstrainedBaseline);
                fmt.setInteger(MediaFormat.KEY_LEVEL, MediaCodecInfo.CodecProfileLevel.AVCLevel4);
            } catch (Throwable ignored) {}
        }
        return fmt;
    }

    // ---------------------------------------------------------------- 对外命令

    /**
     * 起流。同步做完"选编码器 → configure → createInputSurface → 建虚拟屏 → start",
     * 成功才返回 ok —— <b>这样 Go 侧能立刻知道这台机器行不行,并据此决定要不要回退 screenrecord</b>。
     * 异步做的话 Go 侧只能靠"等几秒看有没有帧"来猜,降级判断会变得又慢又不可靠。
     *
     * @return {@code "ok <w>x<h>"} 或 {@code "err <原因>"}
     */
    static String start(int screenW, int screenH, int encW, int encH, int bitRate, int fps) {
        synchronized (LIFECYCLE) {
            return startLocked(screenW, screenH, encW, encH, bitRate, fps);
        }
    }

    private static synchronized String startLocked(int screenW, int screenH, int encW, int encH, int bitRate, int fps) {
        if (running) return "ok " + encW + "x" + encH; // 已在跑,幂等
        // 旧输出线程拥有旧 codec/Surface，未退出前不能覆盖这些共享资源。
        if (pumpAlive) return "err pump_still_alive";
        try {
            if (screenW <= 0 || screenH <= 0 || encW <= 0 || encH <= 0) {
                return "err bad_size";
            }
            // 对齐由 Go 侧的 ScreenSpec 统一做(对齐 16),这里只兜底防越界。
            int w = Math.max(16, encW / 16 * 16);
            int h = Math.max(16, encH / 16 * 16);

            String enc = pickEncoder();
            if (enc == null) {
                // 连软件 AVC 编码器都没有 —— 这台确实编不了,让 Go 侧回退 screenrecord
                // (系统内部另有它自己的编码路径)。
                return "err no_avc_encoder";
            }
            boolean sw = isSoftwareEncoder(enc);

            // 三档递降 configure,每档换个更"素"的 format 重试(每次都 release + 重建 codec,
            // 因为 configure 失败后的 codec 处于 error 态,不能复用):
            //   ① profile + prepend(全量:硬解兼容最广 + 每 IDR 自带参数集)—— 真机硬编走这档
            //   ② 去 profile           —— 个别编码器不认 Constrained Baseline profile
            //   ③ 再去 prepend         —— 模拟器软件编码器不认 PREPEND_HEADER(-1010),摘掉才配得上
            // withProfile / withPrepend 见 buildFormat 的注释。三档全挂才认这台真编不了。
            boolean[][] tiers = {{true, true}, {false, true}, {false, false}};
            Throwable lastCfgErr = null;
            boolean configured = false;
            for (boolean[] t : tiers) {
                try {
                    codec = MediaCodec.createByCodecName(enc);
                    codec.configure(buildFormat(w, h, bitRate, fps, t[0], t[1]), null, null, MediaCodec.CONFIGURE_FLAG_ENCODE);
                    configured = true;
                    break;
                } catch (Throwable e) {
                    lastCfgErr = e;
                    try { if (codec != null) codec.release(); } catch (Throwable ignored) {}
                    codec = null;
                }
            }
            if (!configured) {
                // 三档都配不上 —— 让 Go 侧回退 screenrecord。原因带回去便于查(常见 -1010 = 某个 key 不认)。
                return "err configure:" + (lastCfgErr == null ? "?" : lastCfgErr.getMessage());
            }
            inputSurface = codec.createInputSurface();

            display = createDisplay("autogov-screen");
            if (display == null) {
                cleanupLocked();
                return "err create_display_failed";
            }
            // 【两组尺寸各归其位】:源矩形 = 设备真实尺寸(抓整块主屏),
            // 目标矩形 = 编码框内按源比例居中(比例不符补黑边)。见 attachDisplay 注释。
            attachDisplay(display, inputSurface, screenW, screenH, w, h);

            ensureAcceptor();

            codec.start();
            running = true;
            pumpAlive = true;

            final MediaCodec owner = codec;
            pumpThread = new Thread(() -> pumpLoop(owner), "autogov-video-pump");
            pumpThread.setDaemon(true);
            pumpThread.start();
            // 把编码器名带回去:Go 的起流日志能看到走了哪颗编码器、是不是软编(模拟器路径),
            // 兼容性数据只能从真实设备群里长出来。ok 前缀不变(Go 侧只按前缀判成败)。
            return "ok " + w + "x" + h + (sw ? " sw:" : " hw:") + enc;
        } catch (Throwable e) {
            cleanupLocked();
            // 原因要带回去 —— Go 侧的降级日志里能看到到底是编码器不行还是虚拟屏不行,
            // 否则线上只会看到"投屏用了 screenrecord",查不出为什么。
            return "err " + e.getClass().getSimpleName() + ":" + e.getMessage();
        }
    }

    /**
     * 停流并释放虚拟屏。幂等。
     *
     * <p>【codec 由 pump 线程独占,这里只发信号】。MediaCodec 不是线程安全的:
     * 一边 dequeueOutputBuffer 一边 release,是这类代码最经典的 native crash ——
     * 而桥崩了会连带把注入和控件树一起带走。
     * 所以停止流程是:置 running=false → 等 pump 线程自己收尾(它释放 codec/虚拟屏)。
     * 成熟实现同样是"单线程拥有 codec"(scrcpy 的 ScreenEncoder、AOSP screenrecord)。
     */
    static String stop() {
        synchronized (LIFECYCLE) {
            return stopOwned();
        }
    }

    private static String stopOwned() {
        // 【只有"发信号"这一步进锁,等待必须在锁外】。
        //
        // 这里原来整个方法是 static synchronized —— 是个货真价实的锁反转:
        // stop() 端着 VideoEncoder.class 等 pump 线程收尾,而 pump 线程收尾时
        // 恰恰要拿这把锁(releaseOwned 里 synchronized (VideoEncoder.class))。
        // 于是每次停流都是:等满 2 秒 → 返回 err pump_still_alive → 松锁 → pump 才收尾。
        // 真机 logcat 抓到过实证:
        //   Long monitor contention with owner main at VideoEncoder.stop() ... releaseOwned for 1.863s
        // 代价不只是那句假的 err:桥是【一问一答串行】的,main 卡 2 秒 = 这 2 秒里
        // 点击/控件树/粘贴全部排在后面等着。投屏起停很频繁(有人点开详情就来一次),
        // 于是表现成"用着用着控件操作偶发超时",根本联想不到是投屏停流。
        if (!running && !pumpAlive) return "ok";
        synchronized (VideoEncoder.class) {
            running = false; // pump 线程看到它就收尾(volatile,不需要拿锁去读)
        }
        // 输出线程可能阻塞在 socket 写入，关闭整个 socket 才能让它退出。
        LocalSocket socket = clientSocket;
        clientSocket = null;
        client = null;
        try { if (socket != null) socket.close(); } catch (Throwable ignored) {}
        // 等 pump 线程收尾。给 2 秒:它最长阻塞在 200ms 的 dequeue 超时上,够了。
        // 等不到也继续(总比死等住命令通道好),下次 start 会看到 pumpAlive 仍为 true 而拒绝。
        long deadline = android.os.SystemClock.elapsedRealtime() + 2000;
        synchronized (PUMP_DONE) {
            while (pumpAlive && android.os.SystemClock.elapsedRealtime() < deadline) {
                try {
                    PUMP_DONE.wait(100);
                } catch (InterruptedException ignored) {
                    break;
                }
            }
        }
        if (pumpAlive) return "err pump_still_alive";
        return "ok";
    }

    /**
     * 运行中改码率 —— <b>不重启编码器、不断流</b>。这是换掉 screenrecord 的首要理由:
     * 它的 --bit-rate 是启动参数,改一次就要重开流、画面断 1~2 秒。
     *
     * <p>顺带请求一个关键帧:码率刚变时画面质量会有一跳,给个 I 帧让它立刻收敛。
     */
    static synchronized String setBitRate(int bps) {
        if (!running || codec == null) return "err not_running";
        try {
            Bundle p = new Bundle();
            p.putInt(MediaCodec.PARAMETER_KEY_VIDEO_BITRATE, bps);
            p.putInt(MediaCodec.PARAMETER_KEY_REQUEST_SYNC_FRAME, 0);
            codec.setParameters(p);
            return "ok";
        } catch (Throwable e) {
            return "err " + e.getMessage();
        }
    }

    /**
     * 请求一个关键帧。新观众加入时用 —— 有了它,服务端那套"等下一个关键帧才有画面"
     * 和"静止画面 IDR 被扣留导致黑屏"两个老问题就从根上没了。
     */
    static synchronized String requestKeyFrame() {
        if (!running || codec == null) return "err not_running";
        try {
            Bundle p = new Bundle();
            p.putInt(MediaCodec.PARAMETER_KEY_REQUEST_SYNC_FRAME, 0);
            codec.setParameters(p);
            return "ok";
        } catch (Throwable e) {
            return "err " + e.getMessage();
        }
    }

    static boolean isRunning() {
        return running;
    }

    // ---------------------------------------------------------------- 出帧

    /**
     * 编码输出泵。一条线程干两件事:等 Go 侧连上来、把编码器吐出的 H.264 写给它。
     *
     * <p>【为什么没客户端也要照常 dequeue】编码器的输出队列满了会把编码线程堵住,
     * 进而拖住整个 SurfaceFlinger 合成路径。所以没人看时也得把帧取出来丢掉。
     */
    private static void pumpLoop(MediaCodec mine) {
        try {
            MediaCodec.BufferInfo info = new MediaCodec.BufferInfo();
            while (running && codec == mine) {
                try {
                    int idx = mine.dequeueOutputBuffer(info, 200_000); // 200ms
                    if (idx >= 0) {
                        try {
                        ByteBuffer buf = mine.getOutputBuffer(idx);
                        OutputStream out = client; // 取一次快照,避免中途被置 null
                        if (out != null && buf != null && info.size > 0) {
                            buf.position(info.offset);
                            buf.limit(info.offset + info.size);
                            byte[] frame = new byte[info.size];
                            buf.get(frame);
                            try {
                                // 帧格式:[8B PTS][4B len][数据]。PTS = 编码器给的真实采集时刻。
                                writeFrame(out, frame, info.presentationTimeUs);
                            } catch (Throwable e) {
                                // 对端断了(控制台关了/网断了/agent 退了)。
                                // 【没有消费者就别继续编码】:白耗电、白占虚拟屏。
                                // Go 侧那边也会把流置为未运行,下次要看画面时重新 vid.start。
                                synchronized (VideoEncoder.class) {
                                    if (client == out && codec == mine) {
                                        client = null;
                                        running = false;
                                    }
                                }
                            }
                        }
                        } finally {
                            mine.releaseOutputBuffer(idx, false);
                        }
                    }
                    // idx < 0(超时/格式变化)什么都不用做:静止画面本来就不出帧,
                    // 需要画面时由 requestKeyFrame 主动催。
                } catch (Throwable e) {
                    // codec 已失效不能无限吞异常重试，释放连接让 Go 明确观察到断流。
                    synchronized (VideoEncoder.class) {
                        if (codec == mine) running = false;
                    }
                    break;
                }
            }
        } finally {
            // 【codec 和虚拟屏只在这里释放】—— 本线程是它们的唯一拥有者,
            // 这样就不存在"一边 dequeue 一边 release"的竞态(那是会 native crash 的)。
            releaseOwned(mine);
            synchronized (PUMP_DONE) {
                pumpAlive = false;
                PUMP_DONE.notifyAll();
            }
        }
    }

    /** 由 pump 线程在退出时调用,释放它拥有的编码器/Surface/虚拟屏。 */
    private static void releaseOwned(MediaCodec mine) {
        try { if (mine != null) mine.stop(); } catch (Throwable ignored) {}
        try { if (mine != null) mine.release(); } catch (Throwable ignored) {}
        synchronized (VideoEncoder.class) {
            if (codec != mine) return;
            codec = null;
            LocalSocket socket = clientSocket;
            clientSocket = null;
            client = null;
            try { if (socket != null) socket.close(); } catch (Throwable ignored) {}
            try { if (inputSurface != null) inputSurface.release(); } catch (Throwable ignored) {}
            inputSurface = null;
            if (display != null) { destroyDisplay(display); display = null; }
            running = false;
        }
    }

    /**
     * 确保 accept 线程在跑。
     *
     * <p>【只起一次、永不退出】。第一版把 accept 放在 pump 线程里、跟着流起停 ——
     * 但 accept 是阻塞的,stop 时它还卡在 accept 上不会退出,下次 start 又起一条,
     * 于是每次起停都泄漏一个线程。
     * 而 accept 本身和"有没有在投屏"无关(它只是等 Go 侧连上来),
     * 所以让它长期活着、独立于编码器生命周期,结构反而更简单。
     */
    private static void ensureAcceptor() throws java.io.IOException {
        if (server == null) server = new LocalServerSocket(SOCKET_NAME);
        if (acceptThread != null && acceptThread.isAlive()) return;
        acceptThread = new Thread(() -> {
            while (true) {
                LocalSocket incoming = null;
                try {
                    LocalSocket s = server.accept();
                    incoming = s;
                    s.setSoTimeout(2000);
                    OutputStream next = new DataOutputStream(s.getOutputStream());
                    LocalSocket old;
                    synchronized (VideoEncoder.class) {
                        if (!running) { s.close(); continue; }
                        old = clientSocket;
                        clientSocket = s;
                        client = next;
                    }
                    incoming = null; // 已移交给当前视频会话负责关闭。
                    // 旧连接换新:老的要关掉,否则 agent 重连几次就攒一堆半死的 socket。
                    try { if (old != null) old.close(); } catch (Throwable ignored) {}
                    // 新观众接上就立刻催一个关键帧 —— 否则他要等到下一个 I 帧(最长 3 秒)才有画面。
                    requestKeyFrame();
                } catch (Throwable e) {
                    try { if (incoming != null) incoming.close(); } catch (Throwable ignored) {}
                    sleep(200); // server 挂了就慢速重试,不烧 CPU
                }
            }
        }, "autogov-video-accept");
        acceptThread.setDaemon(true);
        acceptThread.start();
    }

    // 帧格式:[8 字节大端 PTS(微秒)][4 字节大端长度][H264 数据]。
    // PTS = 编码器的 presentationTimeUs = 帧的真实采集时刻。Go 侧据此打 WebRTC 的 RTP 时间戳
    // (不再按固定 1/fps 猜)——变帧率下时间轴才是真的、画面才平顺。这是 scrcpy 的传输协议做法。
    private static void writeFrame(OutputStream out, byte[] frame, long ptsUs) throws java.io.IOException {
        out.write(new byte[]{
                (byte) (ptsUs >>> 56), (byte) (ptsUs >>> 48), (byte) (ptsUs >>> 40), (byte) (ptsUs >>> 32),
                (byte) (ptsUs >>> 24), (byte) (ptsUs >>> 16), (byte) (ptsUs >>> 8), (byte) ptsUs,
                (byte) (frame.length >>> 24), (byte) (frame.length >>> 16),
                (byte) (frame.length >>> 8), (byte) frame.length});
        out.write(frame);
        out.flush();
    }

    // ---------------------------------------------------------------- 虚拟屏(反射)

    /**
     * 建虚拟屏。{@code SurfaceControl} 是 hidden API,只能反射。
     * secure 传 false —— true 需要 CAPTURE_SECURE_VIDEO_OUTPUT(signature|privileged 级),
     * shell 身份拿不到。代价是<b>银行/DRM 类 App(FLAG_SECURE)在投屏里是黑的</b>,
     * 这是系统保护,screenrecord 也一样,不是我们能修的。
     */
    private static IBinder createDisplay(String name) throws Exception {
        Class<?> sc = Class.forName("android.view.SurfaceControl");
        Method m = sc.getMethod("createDisplay", String.class, boolean.class);
        return (IBinder) m.invoke(null, name, false);
    }

    /**
     * 把虚拟屏的输出接到编码器输入 Surface,并把主屏内容投影进去。
     *
     * <p>【版本分支就在这里,而且是这条路的核心价值】
     * <ul>
     *   <li>≤ Android 9:{@code SurfaceControl.openTransaction()} + 一堆静态方法 + {@code closeTransaction()}</li>
     *   <li>Android 10+:{@code SurfaceControl.Transaction} 对象 → 成员方法 → {@code apply()}</li>
     * </ul>
     * 用 try/catch(NoSuchMethodException) 区分,失败可降级。
     * 对比原生那条:同样的差异表现为"符号找不到",而一旦按错的约定去调就直接 SIGSEGV。
     */
    private static void attachDisplay(IBinder dpy, Surface surface,
                                      int screenW, int screenH, int encW, int encH) throws Exception {
        Class<?> sc = Class.forName("android.view.SurfaceControl");
        // 【两个矩形语义完全不同,搞混过一次:画面变成屏幕左上角的局部放大】
        //   layerStackRect = 从主屏抓哪块 → 必须是【设备真实尺寸】(整块屏)
        //   displayRect    = 投到虚拟屏哪块 → 编码框内按源比例居中,比例不符补黑边
        // AOSP screenrecord 的 setDisplayProjection 就是这么算的(等比塞进去 + letterbox,不拉伸)。
        Rect layerStackRect = new Rect(0, 0, screenW, screenH);
        Rect displayRect = fitCentered(screenW, screenH, encW, encH);

        Object txn = null;
        try {
            sc.getMethod("openTransaction").invoke(null); // ≤ 9
        } catch (NoSuchMethodException e) {
            txn = Class.forName("android.view.SurfaceControl$Transaction")
                    .getConstructor().newInstance();      // 10+
        }

        invokeDisplayApi(sc, txn, "setDisplaySurface",
                new Class[]{IBinder.class, Surface.class}, dpy, surface);
        invokeDisplayApi(sc, txn, "setDisplayProjection",
                new Class[]{IBinder.class, int.class, Rect.class, Rect.class},
                dpy, 0 /* ROTATION_0 */, layerStackRect, displayRect);
        // layerStack 0 = 主屏那一层。投影它 = 镜像主屏。
        invokeDisplayApi(sc, txn, "setDisplayLayerStack",
                new Class[]{IBinder.class, int.class}, dpy, 0);

        if (txn == null) sc.getMethod("closeTransaction").invoke(null);
        else txn.getClass().getMethod("apply").invoke(txn);
    }

    /**
     * 把 srcW×srcH 的画面等比塞进 dstW×dstH 的框里并居中,返回它在框里占的矩形。
     *
     * <p>剩下的边就是黑边(letterbox)。**不拉伸** —— 拉伸的后果是人脸变胖、
     * 而且我们的坐标换算(归一化点击)会跟着错位,那种 bug 极难发现。
     * 对齐 16 造成的那点比例误差也由这里吸收。
     */
    private static Rect fitCentered(int srcW, int srcH, int dstW, int dstH) {
        // 用 long 防溢出:1440*2560 这种量级乘起来会超 int
        long a = (long) srcW * dstH;
        long b = (long) dstW * srcH;
        int w, h;
        if (a > b) {         // 源更"宽" → 宽占满,上下留黑边
            w = dstW;
            h = (int) ((long) dstW * srcH / srcW);
        } else {             // 源更"高" → 高占满,左右留黑边
            h = dstH;
            w = (int) ((long) dstH * srcW / srcH);
        }
        w = Math.max(2, Math.min(w, dstW));
        h = Math.max(2, Math.min(h, dstH));
        int x = (dstW - w) / 2, y = (dstH - h) / 2;
        return new Rect(x, y, x + w, y + h);
    }

    /** 同名方法在 ≤9 是 SurfaceControl 静态、在 10+ 是 Transaction 成员,这里统一入口。 */
    private static void invokeDisplayApi(Class<?> sc, Object txn, String name,
                                         Class<?>[] sig, Object... args) throws Exception {
        if (txn == null) sc.getMethod(name, sig).invoke(null, args);
        else txn.getClass().getMethod(name, sig).invoke(txn, args);
    }

    private static void destroyDisplay(IBinder dpy) {
        try {
            Class<?> sc = Class.forName("android.view.SurfaceControl");
            sc.getMethod("destroyDisplay", IBinder.class).invoke(null, dpy);
        } catch (Throwable ignored) {
        }
    }

    // ---------------------------------------------------------------- 编码器选择

    /** 软件 AVC 编码器判定:Google 参考实现(OMX.google.* / c2.android.*),非厂商硬编。 */
    private static boolean isSoftwareEncoder(String name) {
        return name.startsWith("OMX.google.") || name.startsWith("c2.android.");
    }

    /**
     * 选编码器:优先硬件,没有硬件再退而用软件。
     *
     * <p>【为什么软件编码器不再一律拒绝】原来只挑硬编、软编一律返回 null 让 Go 侧回退
     * screenrecord。但回退 screenrecord 在【没有硬编】的设备上并不省 CPU —— screenrecord
     * 内部同样只能用这颗软件编码器({@code OMX.google.*} / {@code c2.android.*}),CPU 一样烧,
     * 却白白丢掉了桥独有的三件事:<b>按需关键帧、在线改码率、每个 IDR 自带 SPS/PPS</b>。
     * 而"没有硬编"在现实里几乎只等于"模拟器"(真机自 2013 年起普遍带硬件 AVC 编码器),
     * 模拟器又跑在 PC 的胖 CPU 上,软编那点开销根本不是问题。
     * 所以:有硬编用硬编;没硬编就用软编把桥跑起来,把按需关键帧要回来 ——
     * 这正是"当前视频源不支持按需关键帧 / 静止黑屏"那两条的根因(模拟器被踢去 screenrecord)。
     *
     * <p>真机(有硬编)走第一趟就返回,永远到不了第二趟 —— 对真机零行为变化。
     *
     * <p>实测:小米 5X(高通)是 {@code OMX.qcom.video.encoder.avc}(第一趟命中);
     * 雷电/夜神等模拟器只有 {@code OMX.google.h264.encoder} / {@code c2.android.avc.encoder}
     * (第一趟落空、第二趟命中)。
     *
     * @return 编码器名;或 null(连软件 AVC 编码器都没有,才让 Go 侧回退 screenrecord)。
     */
    private static String pickEncoder() {
        MediaCodecList list = new MediaCodecList(MediaCodecList.ALL_CODECS);
        // 第一趟:只要硬件编码器。
        for (MediaCodecInfo info : list.getCodecInfos()) {
            if (!info.isEncoder()) continue;
            for (String t : info.getSupportedTypes()) {
                if (!MediaFormat.MIMETYPE_VIDEO_AVC.equalsIgnoreCase(t)) continue;
                if (isSoftwareEncoder(info.getName())) continue;
                return info.getName();
            }
        }
        // 第二趟:退而求其次,软件 AVC 编码器(模拟器/无硬编设备)。
        for (MediaCodecInfo info : list.getCodecInfos()) {
            if (!info.isEncoder()) continue;
            for (String t : info.getSupportedTypes()) {
                if (!MediaFormat.MIMETYPE_VIDEO_AVC.equalsIgnoreCase(t)) continue;
                return info.getName();
            }
        }
        return null;
    }

    // ---------------------------------------------------------------- 清理

    /**
     * 起流【失败路径】上的清理。调用方必须持 VideoEncoder.class 锁。
     *
     * <p>【只在 pump 线程还没起来时用】。一旦 pump 线程起了,codec/Surface/虚拟屏就归它,
     * 由它在退出时 releaseOwned —— 这里再碰一次就是并发 release,可能 native crash。
     *
     * <p>client 和 server 都不动:accept 线程长期活着,连接归它管(见 ensureAcceptor)。
     */
    private static void cleanupLocked() {
        running = false;
        if (pumpThread != null && pumpThread.isAlive()) return;
        pumpAlive = false;
        try { if (codec != null) { codec.stop(); codec.release(); } } catch (Throwable ignored) {}
        codec = null;
        try { if (inputSurface != null) inputSurface.release(); } catch (Throwable ignored) {}
        inputSurface = null;
        if (display != null) { destroyDisplay(display); display = null; }
        pumpThread = null;
    }

    private static void sleep(long ms) {
        try { Thread.sleep(ms); } catch (InterruptedException ignored) {}
    }
}
