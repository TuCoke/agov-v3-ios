package com.gomaton.local.shizuku;

/**
 * 跑在 Shizuku 进程里的那个小服务(shell 身份 uid=2000)。
 *
 * 【事务码必须写死,而且 destroy 必须是 16777114】这是 Shizuku 服务端约定的销毁号,
 * 官方 demo 的 IUserService.aidl 里就是这个数。写错的话 Shizuku 杀不掉这个服务,
 * 它会一直挂在那儿,下次绑定还会撞上旧的。
 * (官方 README 正文里写的是 16777115 —— 那是错的,以 aidl 源码为准。)
 */
interface IShellService {

    void destroy() = 16777114;

    /** 用 shell 身份跑一条命令,返回合并后的 stdout+stderr。 */
    String exec(String cmd) = 1;

    /** 自报身份(uid/pid)—— 用来确认我们真的拿到了 shell,而不是自己的应用身份。 */
    String whoami() = 2;
}
