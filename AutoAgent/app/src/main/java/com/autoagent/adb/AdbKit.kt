package com.autoagent.adb

import android.net.ssl.SSLSockets
import kotlinx.coroutines.runBlocking
import java.io.Closeable
import java.security.KeyPair
import javax.net.ssl.SSLException

/**
 * 给 Java 侧用的门面：把 Mika 的 ADB 协议栈（core/adb，Apache-2.0）接到我们的 App 上。
 *
 * 【为什么不用 libadb-android】实测小米 12S Pro 上配对必失败：
 *
 *   SSLException: java.lang.NoSuchMethodException:
 *     com.android.org.conscrypt.Conscrypt.exportKeyingMaterial(
 *         class javax.net.ssl.SSLSocket, class java.lang.String, class [B, int)
 *
 * 它用反射去调 Conscrypt 内部一个方法，而这台 ROM 只有 SSLEngine 那个重载（SSLSocket 那个
 * 不是 public），反射直接找不到。上游最新版就是 3.1.1，没有修复版本。
 *
 * 【这套代码的关键区别】导出密钥材料走的是【系统公开入口】
 * `android.net.ssl.SSLSockets.exportKeyingMaterial(SSLSocket, String, byte[], int)`
 * （SDK 34 的 android.jar 里就有，编译期和运行期都稳），而不是某个 ROM 的 Conscrypt 私有方法。
 *
 * 来源：Mika（github.com/wangzan101/Mika，Apache-2.0）的 core/adb，包名已改为 com.autoagent.adb。
 */
object AdbKit {

    /**
     * TLS 1.3 的导出密钥（RFC 8446 §7.5）。
     *
     * 设备端导出时不带 context；TLS 1.3 里"空 context"与"不带 context"结果相同。
     */
    private val exporter = KeyingMaterialExporter { socket, label, length ->
        SSLSockets.exportKeyingMaterial(socket, label, ByteArray(0), length)
            ?: throw SSLException("keying material export failed")
    }

    private fun tls(keyPair: KeyPair, name: String): AdbTls =
        AdbTls(AdbIdentity(keyPair, name), exporter)

    /**
     * 新身份的两个产物：要落盘的 PKCS#8 私钥，和能直接用的 KeyPair。
     *
     * 【为什么单独定义这个类】Kotlin 的 Pair 到 Java 侧是 kotlin.Pair，要用 getFirst()/getSecond()，
     * 写起来别扭还容易错（我第一版就想当然了）；这里给一个明确字段的类，Java 直接读。
     */
    class IdentityBytes(@JvmField val pkcs8: ByteArray, @JvmField val keyPair: KeyPair)

    /** 重新生成一份身份（RSA-2048 + 自签名证书）。 */
    @JvmStatic
    fun generateIdentity(name: String): IdentityBytes {
        val identity = AdbIdentity.generate(name)
        return IdentityBytes(identity.keyPair.private.encoded, identity.keyPair)
    }

    /** 从存下的 PKCS#8 私钥恢复身份；解不出来返回 null。 */
    @JvmStatic
    fun loadIdentity(pkcs8: ByteArray?, name: String): KeyPair? {
        if (pkcs8 == null || pkcs8.isEmpty()) return null
        return try {
            AdbIdentity.fromPkcs8(pkcs8, name).keyPair
        } catch (t: Throwable) {
            null
        }
    }

    /** 配对：成功返回 null，失败返回原因（带异常类型，便于排查）。 */
    @JvmStatic
    fun pair(keyPair: KeyPair, name: String, host: String, port: Int, code: String, timeoutMs: Int): String? =
        try {
            AdbPairing(tls(keyPair, name)).pair(host, port, code, timeoutMs)
            null
        } catch (t: Throwable) {
            val m = t.message
            t.javaClass.simpleName + if (m.isNullOrEmpty()) "" else ": $m"
        }

    /**
     * 在已配对的设备上执行目标（`shell:命令` / `exec:命令` / `tcpip:5555` 等），返回输出。
     *
     * 每条命令开一条新连接：无线调试的连接本身很轻，而长期持有连接在"无线调试被系统关掉"
     * 时反而更难发现；每命令一连，失败立刻能看见。
     */
    @JvmStatic
    fun exec(keyPair: KeyPair, name: String, host: String, port: Int, destination: String, timeoutMs: Int): String {
        AdbConnection.open(host, port, tls(keyPair, name), timeoutMs).use { conn ->
            conn.open(destination).use { stream ->
                return stream.readText()
            }
        }
    }

    /** 便利方法：跑一条 shell 命令。 */
    @JvmStatic
    fun shell(keyPair: KeyPair, name: String, host: String, port: Int, cmd: String, timeoutMs: Int): String =
        exec(keyPair, name, host, port, "shell:$cmd", timeoutMs)

    /** 找到的无线调试端点（adbd 可能只绑在 Wi-Fi 地址上，所以 host 也要带回来）。 */
    class Endpoint(@JvmField val host: String, @JvmField val port: Int)

    /**
     * 找无线调试的 TLS 连接端口。
     *
     * 【为什么不能再用 mDNS】实测这台机器上 `_adb-tls-connect._tcp` 的发现 8 秒都等不到，
     * 老逻辑于是回退去连 5555（明文 adb 端口）—— adbd 在那条路上走老式 RSA 认证，直接回
     * "device asks for legacy RSA auth"。无线调试用的是 TLS 连接端口，两者不是一回事。
     *
     * 【为什么还要扫 Wi-Fi 地址】adbd 有时只绑在 WLAN 地址上、不监听 127.0.0.1，
     * 只扫回环会一个端口都找不到（真机上踩过：报"没有找到无线调试的连接端口"）。
     */
    @JvmStatic
    fun findConnectEndpoint(budgetMs: Long): Endpoint? {
        val hosts = ArrayList<String>()
        hosts.add("127.0.0.1")
        hosts.add("::1")
        try {
            for (nif in java.net.NetworkInterface.getNetworkInterfaces()) {
                if (!nif.isUp || nif.isLoopback) continue
                for (addr in nif.inetAddresses) {
                    if (addr.isLoopbackAddress) continue
                    val h = addr.hostAddress ?: continue
                    val plain = if (h.contains('%')) h.substringBefore('%') else h  // 去掉 IPv6 的 scope id
                    if (plain !in hosts) hosts.add(plain)
                }
            }
        } catch (t: Throwable) {
            // 拿不到网卡列表就只扫回环
        }
        val scan = LocalPortScan(
            scanner = NioPortScanner(),
            hosts = { hosts },
            budgetMs = budgetMs,
        )
        val result = try {
            runBlocking { scan.scan(emptySet()) }
        } catch (t: Throwable) {
            return null
        }
        val first = result.endpoints.firstOrNull() ?: return null
        return Endpoint(first.host, first.port)
    }

    /** 便利：找出连接端点并跑一条 shell 命令。 */
    @JvmStatic
    fun shellViaScannedPort(keyPair: KeyPair, name: String, cmd: String, timeoutMs: Int): String {
        val ep = findConnectEndpoint(12000) ?: throw IllegalStateException("没有找到无线调试的连接端口")
        return shell(keyPair, name, ep.host, ep.port, cmd, timeoutMs)
    }

    private fun Closeable.useQuietly(block: () -> Unit) {
        try { block() } finally { runCatching { close() } }
    }
}
