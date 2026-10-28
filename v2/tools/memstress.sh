#!/usr/bin/env sh
# ============================================================
# memstress.sh - Linux 内存压力测试(吃内存 + 读写校验 + 全程采样出报告)
#
# 用法:
#   sh memstress.sh                     # 默认:吃掉 70% 可用内存,压 60 秒,自动选后端
#   sh memstress.sh -s 4G -d 300        # 吃 4GiB,压 5 分钟
#   sh memstress.sh -s 90% -d 120 -f    # 逼近可用上限(危险,必须 -f)
#   sh memstress.sh -m memtester -s 2G  # 查内存条坏位(慢,逐位模式)
#   sh memstress.sh -d 600 -i 5 -c /tmp/mem.csv   # 长压,5 秒采样一次,指定 CSV
#
# 怎么停(三种都行,都会走清理:释放内存、卸 tmpfs、删临时文件):
#   Ctrl-C                        前台跑的时候按,最直接
#   sh memstress.sh --stop        任何终端里都能停(读 PID 文件,连子进程一起收)
#   kill <pid>                    脚本自己的 pid,也能干净退出(内部用 wait,信号即时生效)
#   注意:到了 -d 指定的时长会自己停,压测不会无限跑。机器卡到打不了字时,
#   要么等它自己到点,要么从另一个 ssh 会话跑 --stop。
#
# 参数:
#   -s SIZE   吃多少,默认 70%。不支持小数(写 1536M 别写 1.5G):
#               70%   当前【可用内存 MemAvailable】的 70% —— 安全语义,推荐
#               90%T  【物理内存总量】的 90%(带 T)。机器上已有进程占着内存时这个值会
#                     超过可用量,必须配 -f,可能触发回收/换页/OOM。想“把水位推到 X%”才用
#               4G / 512M / 1024(裸数字按 MiB)
#   -d SEC    持续秒数,默认 60。分配+校验之外的时间会“抱着内存”不放
#             -d 0(或 inf)= 一直跑,直到 --stop / Ctrl-C / kill
#   -w N      内存 worker 数(仅 stress-ng 后端有效),默认 CPU 核数,最多 8
#   -C N      【同时压 CPU】的 worker 数,默认 0=不压;-C auto = 按核数拉满
#             stress-ng 后端交给它的 --cpu(有真实的整数/浮点/位运算负载);
#             其它后端用纯 shell 死循环占满核(无依赖,但只是烧 user 态)
#   -L PCT    CPU 目标占用百分比,默认 100(拉满)。要 90% 就 -L 90
#             stress-ng 用它自己的 --cpu-load(精确);其它后端用占空比控制:
#             每 0.5s 周期里把 worker SIGCONT 跑一段、SIGSTOP 停一段,平均下来≈PCT%
#   -m METHOD 后端,默认 auto。auto 只在这两个里选,【不需要 python】:
#               stress-ng  装了就优先用(最成熟,多进程、能锁页)
#               tmpfs      零依赖兜底,只用 dd/cp/md5sum;非 root 时受 /dev/shm 上限(内存一半)
#             另外两个要显式指定:memtester(查内存条坏位,慢)、python3(有 python3 时的可选项)
#   -i SEC    采样间隔秒,默认 2
#   -c FILE   额外把每次采样写成 CSV 明细。【默认不给就不产生任何文件】——
#             统计量全程只在采样进程的变量里累计,结束时直接打印汇总
#   -n        跳过读写校验(只吃内存,更快)
#   -q        安静模式:不采样、不写 CSV、不出报告,一个字都不打(报错除外),
#             结论只看退出码(0=正常跑完,非 0=校验失败/被杀)。纯占内存时用这个
#   -y        不交互确认(cron/CI 里用)
#   -f        允许超过 90% 可用内存(默认拒绝,防止把正事进程 OOM 掉)
#   --stop    停掉正在跑的这一轮(PID 文件默认 /tmp/memstress.pid,可用 MEMSTRESS_PIDFILE 改)
#   -h        帮助
#
# 安全设计(这脚本会真把内存吃满,先看这段):
#   1) 尺寸基线是 MemAvailable 不是 MemTotal;容器/cgroup 有 limit 时取更小的那个。
#   2) 启动就把自己的 oom_score_adj 调到 1000 —— 内存真不够时内核优先杀这个压测脚本,
#      而不是杀你的 server/数据库(子进程继承该值)。
#   3) 退出/Ctrl-C/--stop 一律走 trap 清理:杀 worker 及其子进程、卸载 tmpfs、删临时文件。
#      压测负载跑在后台 + 主进程 wait —— shell 的 trap 在等前台命令时不会执行,
#      不这么写的话从别的会话 kill 会“杀不动”(得等负载自己跑完才响应)。
#   4) 超过 90% 可用内存必须显式 -f;交互终端下还要敲 y 确认(-y 可跳过)。
#
# 报告里看什么:
#   写入/校验吞吐(MB/s)、全程 MemAvailable 最低点、Swap 涨了多少、有没有 OOM 击杀。
#   Swap 明显上涨 = 已经压到换页了,吞吐数字不再代表内存速度。
# ============================================================
#
# 只开 set -u:这脚本大量用 `[ ... ] && ...` 做探测,判否是正常分支,
# 开 -e 会让这些探测直接把脚本带走。关键命令都单独判返回码。
set -u

SIZE_SPEC=70%
DURATION=60
WORKERS=auto
CPUW=0
CPULOAD=100
METHOD=auto
INTERVAL=2
CSV=""
VERIFY=1
ASSUME_YES=0
FORCE=0
QUIET=0
DO_STOP=0
PIDFILE=${MEMSTRESS_PIDFILE:-/tmp/memstress.pid}

die() { echo "[X] $*" >&2; exit 1; }          # 报错永远走 stderr,-q 也照打
info() { [ "$QUIET" -eq 1 ] || echo "[*] $*"; }
have() { command -v "$1" >/dev/null 2>&1; }
# 帮助 = 文件头注释(到第二条 ==== 分隔线为止),改注释就等于改帮助,不会对不上
usage() { awk 'NR==1{next} /^# ={10,}/{n++; if(n==2) exit} {sub(/^#[ ]?/,""); print}' "$0"; exit "${1:-0}"; }

# 连子孙一起杀:后端可能是 stress-ng(带一堆 worker)或函数子 shell(下面还挂着 python3/dd/sleep),
# 只杀直接子进程会留下真正占内存的那个。
kill_tree() {
  p=$1
  kids=$(pgrep -P "$p" 2>/dev/null || ps -o pid= --ppid "$p" 2>/dev/null)
  for k in $kids; do kill_tree "$k"; done
  kill -CONT "$p" 2>/dev/null    # 占空比控制可能把它 SIGSTOP 住了,停住的进程收不到 TERM
  kill "$p" 2>/dev/null
}

while [ $# -gt 0 ]; do
  case "$1" in
    -s|--size)     [ $# -ge 2 ] || die "-s 缺参数"; SIZE_SPEC=$2; shift 2 ;;
    -d|--duration) [ $# -ge 2 ] || die "-d 缺参数"; DURATION=$2; shift 2 ;;
    -w|--workers)  [ $# -ge 2 ] || die "-w 缺参数"; WORKERS=$2; shift 2 ;;
    -C|--cpu)      [ $# -ge 2 ] || die "-C 缺参数"; CPUW=$2; shift 2 ;;
    -L|--cpu-load) [ $# -ge 2 ] || die "-L 缺参数"; CPULOAD=$2; shift 2 ;;
    -m|--method)   [ $# -ge 2 ] || die "-m 缺参数"; METHOD=$2; shift 2 ;;
    -i|--interval) [ $# -ge 2 ] || die "-i 缺参数"; INTERVAL=$2; shift 2 ;;
    -c|--csv)      [ $# -ge 2 ] || die "-c 缺参数"; CSV=$2; shift 2 ;;
    -n|--no-verify) VERIFY=0; shift ;;
    -y|--yes)      ASSUME_YES=1; shift ;;
    -f|--force)    FORCE=1; shift ;;
    -q|--quiet)    QUIET=1; shift ;;
    --stop)        DO_STOP=1; shift ;;
    -h|--help)     usage 0 ;;
    *) echo "未知参数:$1" >&2; usage 1 ;;
  esac
done

# 清掉【没有活进程认领】的残留工作目录。目录名里带创建者 pid(memstress-<pid>.d),
# 进程还活着就跳过,只收死掉那些 —— 被 SIGKILL / 断电 / 老版本崩掉留下的 tmpfs
# 会一直占着内存不还,下次跑就会莫名其妙“可用内存怎么这么少”。
sweep_stale() {
  swept=0
  for d in /tmp/memstress-*.d /dev/shm/memstress-*.d; do
    [ -d "$d" ] || continue
    owner=${d##*/memstress-}; owner=${owner%.d}
    case "$owner" in ''|*[!0-9]*) continue ;; esac        # 名字不认识的不碰
    kill -0 "$owner" 2>/dev/null && continue              # 还有活进程在用
    mountpoint -q "$d" 2>/dev/null && umount "$d" 2>/dev/null
    rm -rf "$d" 2>/dev/null && swept=$((swept + 1))
  done
  for f in /tmp/memstress-*.py; do
    [ -f "$f" ] || continue
    owner=${f##*/memstress-}; owner=${owner%.py}
    case "$owner" in ''|*[!0-9]*) continue ;; esac
    kill -0 "$owner" 2>/dev/null || rm -f "$f" 2>/dev/null
  done
  [ "$swept" -gt 0 ] && info "顺手清掉 $swept 处无主残留(之前被强杀留下的,一直占着内存)"
  return 0
}

# ---------------------------------------------------------- --stop:停掉正在跑的那一轮
if [ "$DO_STOP" -eq 1 ]; then
  if [ -r "$PIDFILE" ]; then
    target=$(cat "$PIDFILE" 2>/dev/null)
    case "${target:-}" in
      ''|*[!0-9]*) die "PID 文件内容不对:$PIDFILE" ;;
    esac
    if kill -0 "$target" 2>/dev/null; then
      info "停止 memstress(pid=$target)及其子进程..."
      kill_tree "$target"
      n=0
      while kill -0 "$target" 2>/dev/null && [ "$n" -lt 10 ]; do sleep 1; n=$((n + 1)); done
      if kill -0 "$target" 2>/dev/null; then
        info "10 秒没退,补 SIGKILL(收不到 trap,残留由下面的清扫收尾)"
        kill -9 "$target" 2>/dev/null
        sleep 1
      fi
      rm -f "$PIDFILE"
      sweep_stale
      info "已停止,内存已释放"
      exit 0
    fi
    info "PID $target 已经不在了,清掉过期 PID 文件"
    rm -f "$PIDFILE"
  fi
  sweep_stale
  # 没 PID 文件(比如用别的 PIDFILE 跑的),兜底按命令行匹配。
  # 千万别直接 pkill -f memstress.sh:执行 --stop 的就是我们自己,命令行同样匹配 —— 会自杀。
  others=$(pgrep -f 'memstress\.sh' 2>/dev/null | grep -v -x -e "$$" -e "$PPID")
  if [ -n "${others:-}" ]; then
    info "没找到 PID 文件,按命令行匹配到:$(echo "$others" | tr '\n' ' ')"
    for p in $others; do kill_tree "$p"; done
    info "已停止"
    exit 0
  fi
  info "没有正在跑的 memstress(PID 文件:$PIDFILE);残留已清扫"
  exit 0
fi

[ -r /proc/meminfo ] || die "读不到 /proc/meminfo,这脚本只跑 Linux"
# -d 0 / inf / forever 都表示【一直跑到手动停】,内部统一用 0 表示
case "$DURATION" in inf|infinite|forever|0) DURATION=0 ;; esac
case "$DURATION$INTERVAL" in *[!0-9]*) die "-d 只能是整数秒或 0/inf,-i 只能是整数秒" ;; esac
[ "$INTERVAL" -ge 1 ] 2>/dev/null || INTERVAL=1

# CPU 参数要在算内存目标之前定好:-s 0(不压内存)要靠 CPUW 判断是不是纯 CPU 压测
[ "$CPUW" = auto ] && CPUW=$(nproc 2>/dev/null || echo 1)
case "$CPUW" in ''|*[!0-9]*) die "-C 只能是整数或 auto" ;; esac
case "$CPULOAD" in ''|*[!0-9]*) die "-L 只能是 1..100 的整数" ;; esac
{ [ "$CPULOAD" -ge 1 ] && [ "$CPULOAD" -le 100 ]; } || die "-L 只能是 1..100,给的是 $CPULOAD"

# ---------------------------------------------------------- 内存账本
meminfo_kb() { awk -v k="$1:" '$1==k {print $2; exit}' /proc/meminfo; }

# cgroup 内存上限(v2 memory.max / v1 limit_in_bytes);无限制或读不到则返回空。
cgroup_limit_kb() {
  v=""
  if [ -r /sys/fs/cgroup/memory.max ]; then v=$(cat /sys/fs/cgroup/memory.max 2>/dev/null)
  elif [ -r /sys/fs/cgroup/memory/memory.limit_in_bytes ]; then v=$(cat /sys/fs/cgroup/memory/memory.limit_in_bytes 2>/dev/null)
  fi
  case "$v" in ''|max|*[!0-9]*) return 0 ;; esac
  # v1 无限制是个 9.2e18 的哨兵值;超过 1TiB 一律当没限制
  if [ "$v" -gt 1099511627776 ]; then return 0; fi
  echo $((v / 1024))
}

MEM_TOTAL_KB=$(meminfo_kb MemTotal)
MEM_AVAIL_KB=$(meminfo_kb MemAvailable)
[ -n "${MEM_AVAIL_KB:-}" ] || MEM_AVAIL_KB=$(meminfo_kb MemFree)   # 老内核没有 MemAvailable
[ -n "${MEM_TOTAL_KB:-}" ] && [ -n "${MEM_AVAIL_KB:-}" ] || die "/proc/meminfo 解析失败"

CG_KB=$(cgroup_limit_kb)
BASE_KB=$MEM_AVAIL_KB
if [ -n "${CG_KB:-}" ] && [ "$CG_KB" -lt "$BASE_KB" ]; then
  info "检测到 cgroup 内存上限 $((CG_KB / 1024)) MiB,按它算(容器/systemd 限额)"
  BASE_KB=$CG_KB
fi

parse_size_kb() { # $1=尺寸串 $2=百分比基数(kB)
  spec=$1; base=$2
  case "$spec" in
    # 90%T = 物理内存总量的 90%(不是可用量的)。机器上已经有别的进程占着内存时,
    # 这个值会远超可用量,必须配 -f,而且很可能触发回收/OOM —— 想“把水位推到 X%”才用它。
    *%[Tt]) n=${spec%??};   case "$n" in ''|*[!0-9]*) die "尺寸写法不对:$spec" ;; esac; echo $((MEM_TOTAL_KB * n / 100)) ;;
    *%)      n=${spec%\%};  case "$n" in ''|*[!0-9]*) die "尺寸写法不对:$spec" ;; esac; echo $((base * n / 100)) ;;
    *[gG])   n=${spec%?};   case "$n" in ''|*[!0-9]*) die "尺寸写法不对:$spec(不支持小数)" ;; esac; echo $((n * 1024 * 1024)) ;;
    *[mM])   n=${spec%?};   case "$n" in ''|*[!0-9]*) die "尺寸写法不对:$spec" ;; esac; echo $((n * 1024)) ;;
    *[kK])   n=${spec%?};   case "$n" in ''|*[!0-9]*) die "尺寸写法不对:$spec" ;; esac; echo "$n" ;;
    *)       case "$spec" in ''|*[!0-9]*) die "尺寸写法不对:$spec" ;; esac; echo $((spec * 1024)) ;;
  esac
}

SIZE_KB=$(parse_size_kb "$SIZE_SPEC" "$BASE_KB") || exit 1
# -s 0 = 完全不压内存(只压 CPU)。其余情况太小没意义。
if [ "$SIZE_KB" -eq 0 ]; then
  [ "$CPUW" -gt 0 ] || die "-s 0 表示不压内存,那至少得压点 CPU:配上 -C N"
else
  [ "$SIZE_KB" -gt 8192 ] || die "目标太小(<8MiB),没意义"
fi

LIMIT_KB=$((BASE_KB * 90 / 100))
if [ "$SIZE_KB" -gt "$LIMIT_KB" ] && [ "$FORCE" -ne 1 ]; then
  die "目标 $((SIZE_KB/1024)) MiB 超过可用内存的 90%($((LIMIT_KB/1024)) MiB)。
    真要压到这么满就加 -f;不加是为了不让内核把你的 server/数据库先杀了。"
fi

# ---------------------------------------------------------- 选后端
if [ "$METHOD" = auto ]; then
  if [ "$SIZE_KB" -eq 0 ]; then
    # 纯 CPU 压测:有 stress-ng 就用它的 --cpu(真实计算负载),否则用 shell worker,主进程只负责计时
    if have stress-ng; then METHOD=stress-ng; else METHOD=none; fi
  # 只在 stress-ng(装了就用,最成熟)和 tmpfs(零依赖,只要 coreutils)之间选,不碰 python。
  elif have stress-ng; then METHOD=stress-ng; else METHOD=tmpfs; fi
  # 注意:auto 不会选 memtester —— 它按 loop 跑逐位模式,时长不可控(几 GiB 能跑几十分钟),
  # 要查内存条坏位请显式 -m memtester。
fi
case "$METHOD" in
  stress-ng|python3|tmpfs|memtester|none) ;;
  *) die "未知后端:$METHOD" ;;
esac
case "$METHOD" in
  tmpfs|none) ;;
  *) have "$METHOD" || die "后端 $METHOD 没装。装一个:apt-get install -y $METHOD" ;;
esac

if [ "$WORKERS" = auto ]; then
  WORKERS=$(nproc 2>/dev/null || echo 1)
  [ "$WORKERS" -gt 8 ] 2>/dev/null && WORKERS=8
fi
case "$WORKERS" in ''|*[!0-9]*) WORKERS=1 ;; esac
[ "$WORKERS" -ge 1 ] || WORKERS=1


CSVFILE=$CSV            # 默认空 = 不落任何文件;只有 -c 给了路径才写明细
MON_PID=""
LOAD_PID=""
CPU_PIDS=""
DUTY_PID=""
# 临时路径全在【父进程】里定好:后端跑在子 shell 里,子 shell 里的赋值父进程看不见,
# 由子 shell 决定路径的话,清理函数就不知道该删谁(残留的 tmpfs 会一直占着内存)。
PYF=/tmp/memstress-$$.py
USE_MOUNT=0
if [ "$(id -u)" = 0 ] && have mount; then USE_MOUNT=1; fi
if [ "$USE_MOUNT" -eq 1 ]; then TMPDIR_WORK=/tmp/memstress-$$.d; else TMPDIR_WORK=/dev/shm/memstress-$$.d; fi
[ "$METHOD" = tmpfs ] || TMPDIR_WORK=""

cleanup() {
  [ -n "$MON_PID" ] && kill "$MON_PID" 2>/dev/null
  [ -n "$DUTY_PID" ] && kill "$DUTY_PID" 2>/dev/null   # 先停占空比控制器,免得它又把 worker CONT 回来
  DUTY_PID=""
  # 被 SIGSTOP 停住的进程收不到 SIGTERM(信号会挂起不投递),必须先 CONT 再杀
  for p in $CPU_PIDS; do kill -CONT "$p" 2>/dev/null; kill "$p" 2>/dev/null; done
  CPU_PIDS=""
  [ -n "$LOAD_PID" ] && kill_tree "$LOAD_PID"
  # 兜底:kill_tree 靠 pgrep/ps 列子进程,万一它在这台机器上列不全,
  # 按“只有我们会用”的临时脚本路径再补一刀,别留下还攥着几百 MB 的孤儿。
  have pkill && pkill -f "$PYF" 2>/dev/null
  rm -f "$PYF" 2>/dev/null
  [ -f "$PIDFILE" ] && [ "$(cat "$PIDFILE" 2>/dev/null)" = "$$" ] && rm -f "$PIDFILE"
  if [ -n "$TMPDIR_WORK" ] && [ -d "$TMPDIR_WORK" ]; then
    mountpoint -q "$TMPDIR_WORK" 2>/dev/null && umount "$TMPDIR_WORK" 2>/dev/null
    rm -rf "$TMPDIR_WORK" 2>/dev/null
  fi
}
trap 'cleanup' EXIT
trap 'echo; info "收到停止信号,清理中(释放内存/卸 tmpfs)..."; exit 130' INT TERM

echo $$ > "$PIDFILE" 2>/dev/null || info "PID 文件写不了($PIDFILE),--stop 将退化成按命令行匹配"

# 内存真吃紧时让内核优先杀我们,而不是杀正经业务进程。子进程继承。
# 套子 shell:某些 sh 里“重定向失败”会直接终止脚本,隔离掉这个风险
( echo 1000 > /proc/self/oom_score_adj ) 2>/dev/null || info "调不动 oom_score_adj(无所谓,继续)"

PCT=$(awk -v s="$SIZE_KB" -v b="$BASE_KB" 'BEGIN{printf "%.1f", s*100/b}')
if [ "$DURATION" -eq 0 ]; then DLABEL="一直跑(手动停)"; else DLABEL="${DURATION}s"; fi
WLABEL=""
[ "$METHOD" = stress-ng ] && WLABEL="   worker=$WORKERS"   # 只有 stress-ng 后端是多进程的

if [ "$QUIET" -ne 1 ]; then
  if [ "$SIZE_KB" -eq 0 ]; then SCOPE="CPU 压测    "
  elif [ "$CPUW" -gt 0 ]; then  SCOPE="内存+CPU 压测"
  else                          SCOPE="内存压测    "
  fi
  echo "============================================================"
  echo " $SCOPE 后端=$METHOD  校验=$([ $VERIFY -eq 1 ] && echo on || echo off)$([ "$CPUW" -gt 0 ] && echo "  CPU worker=$CPUW 目标 ${CPULOAD}%")"
  echo " 物理内存   $((MEM_TOTAL_KB / 1024)) MiB   当前可用 $((MEM_AVAIL_KB / 1024)) MiB"
  if [ "$SIZE_KB" -eq 0 ]; then
    echo " 本次目标   不压内存(-s 0)   时长 ${DLABEL}"
  else
    echo " 本次目标   $((SIZE_KB / 1024)) MiB  (可用的 ${PCT}%)   时长 ${DLABEL}${WLABEL}"
  fi
  [ -n "$CSVFILE" ] && echo " 采样明细   $CSVFILE  (每 ${INTERVAL}s 一行)"
  echo "============================================================"
fi

if [ "$ASSUME_YES" -ne 1 ] && [ -t 0 ]; then
  printf "确认开始?这会真的吃满内存 [y/N] "
  read -r ans
  case "$ans" in y|Y|yes|YES) ;; *) info "已取消"; exit 0 ;; esac
fi

# ---------------------------------------------------------- 采样(内存 + CPU)
#
# 默认【不落任何文件】:采样边采边在变量里累计极值/均值,收到 TERM 就把汇总打到 stdout。
# 只有显式给了 -c FILE 才额外写一份 CSV 明细。
# 小数在 POSIX sh 里没法比大小,所以 CPU% 存成十倍整数、load 存成百倍整数,打印时再还原。
#
# /proc/stat 的 cpu 行是【累计节拍】,单次读没有意义,必须两次相减;第一次采样没有前值,
# 用 -10 标记“这条没有 CPU 数据”,汇总时跳过。
cpu_snapshot() {   # 输出 "idle total"
  awk '/^cpu /{idle=$5+$6; t=0; for(i=2;i<=NF;i++) t+=$i; print idle, t; exit}' /proc/stat
}

mon_summary() {
  [ "$N" -gt 0 ] || { echo " 采样为空(压测太短?把 -i 调小)"; return 0; }
  awk -v n="$N" -v el="$(( $(date +%s) - T0 ))" -v tot="$MEM_TOTAL_KB" \
      -v mina="$MINA" -v minf="$MINF" -v minsw="$MINSW" -v maxsw="$MAXSW" \
      -v bn="$BN" -v bsum="$BSUM" -v bmax="$BMAX" -v lmax="$LMAX" 'BEGIN{
    printf " 采样点     %d 个 / %d 秒\n", n, el
    printf " 可用内存   最低点 %d MiB(占总量 %.1f%%)\n", mina/1024, mina*100/tot
    printf " 空闲内存   最低点 %d MiB\n", minf/1024
    printf " Swap 用量  %d -> %d MiB(涨了 %d MiB)\n", minsw/1024, maxsw/1024, (maxsw-minsw)/1024
    if (bn > 0) printf " CPU 占用   平均 %.1f%%  峰值 %.1f%%(全核合计)\n", bsum/bn/10, bmax/10
    printf " 负载 load1 峰值 %.2f\n", lmax/100
    if ((maxsw - minsw) / 1024 > 16)
      print " [!] 已经压到换页(swap 上涨明显):吞吐数字不再代表内存速度,机器这时候会明显卡"
  }'
}

mon_take() {       # $1 = busy 的十倍整数,-10 表示本次没有 CPU 数据
  b10=$1
  set -- $(awk '/^MemFree:/{f=$2} /^MemAvailable:/{a=$2} /^SwapTotal:/{st=$2} /^SwapFree:/{sf=$2}
                # 老内核(<3.14)没有 MemAvailable,退回 MemFree,免得出现“可用 0 MiB”
                END{ if (a == 0) a = f; print f, a, st-sf }' /proc/meminfo)
  f=$1; a=$2; sw=$3
  l100=$(awk '{printf "%.0f", $1*100}' /proc/loadavg 2>/dev/null)
  case "${l100:-}" in ''|*[!0-9]*) l100=0 ;; esac

  N=$((N + 1))
  [ "$N" -eq 1 ] && { MINA=$a; MINF=$f; MINSW=$sw; MAXSW=$sw; }
  [ "$a"  -lt "$MINA"  ] && MINA=$a
  [ "$f"  -lt "$MINF"  ] && MINF=$f
  [ "$sw" -lt "$MINSW" ] && MINSW=$sw
  [ "$sw" -gt "$MAXSW" ] && MAXSW=$sw
  [ "$l100" -gt "$LMAX" ] && LMAX=$l100
  if [ "$b10" -ge 0 ]; then
    BN=$((BN + 1)); BSUM=$((BSUM + b10))
    [ "$b10" -gt "$BMAX" ] && BMAX=$b10
  fi
  [ -n "$CSVFILE" ] && echo "$(date +%s),$f,$a,$sw,$l100,$b10" >> "$CSVFILE"
  return 0
}

monitor_loop() {
  N=0; MINA=0; MINF=0; MINSW=0; MAXSW=0; BN=0; BSUM=0; BMAX=0; LMAX=0
  trap 'mon_summary; exit 0' TERM INT
  prev=$(cpu_snapshot)
  mon_take -10
  while :; do
    sleep "$INTERVAL" & wait $!          # 后台 sleep + wait:TERM 能立刻打断,不用等这一轮睡完
    cur=$(cpu_snapshot)
    b10=$(awk -v p="$prev" -v c="$cur" 'BEGIN{
      split(p,a," "); split(c,b," ")
      di=b[1]-a[1]; dt=b[2]-a[2]
      printf "%.0f", (dt<=0 ? -10 : 1000*(1-di/dt))
    }')
    prev=$cur
    mon_take "$b10"
  done
}

# CPU 压力:stress-ng 后端交给它自己的 --cpu(有真实计算负载,还会校验结果);
# 其它后端就用纯 builtin 死循环 —— 零依赖、无 syscall,一个进程稳稳吃满一个核。
start_cpu_burners() {
  [ "$CPUW" -gt 0 ] || return 0
  [ "$METHOD" = stress-ng ] && return 0        # 由 run_stress_ng 传 --cpu / --cpu-load
  i=0
  while [ "$i" -lt "$CPUW" ]; do
    ( while :; do :; done ) &
    CPU_PIDS="$CPU_PIDS $!"
    i=$((i + 1))
  done
  info "CPU 压力:$CPUW 个 worker 已起(shell 死循环)"

  [ "$CPULOAD" -ge 100 ] && return 0
  # 要 90% 而不是 100%:不去标定“循环多少次算一秒”(机器一忙标定就不准),
  # 改用信号控占空比 —— 每 0.5s 周期里 SIGCONT 跑一段、SIGSTOP 停一段,平均即目标值。
  if ! sleep 0.05 2>/dev/null; then
    info "[!] 这台机器的 sleep 不支持小数,做不了占空比,CPU 只能按 100% 跑"
    return 0
  fi
  on=$(awk -v d="$CPULOAD" 'BEGIN{printf "%.3f", 0.5 * d / 100}')
  off=$(awk -v d="$CPULOAD" 'BEGIN{printf "%.3f", 0.5 * (100 - d) / 100}')
  (
    while :; do
      for p in $CPU_PIDS; do kill -CONT "$p" 2>/dev/null; done
      sleep "$on"
      for p in $CPU_PIDS; do kill -STOP "$p" 2>/dev/null; done
      sleep "$off"
    done
  ) &
  DUTY_PID=$!
  info "CPU 目标 ${CPULOAD}%:每 0.5s 周期 跑 ${on}s / 停 ${off}s"
}

# OOM 击杀基线(dmesg 可能被 kernel.dmesg_restrict 挡住,拿不到就跳过这项)
# grep -c 没命中时既打印 0 又返回 1,别用 `|| echo 0` 兜——会打印出两行 0。
oom_count() {
  c=$(dmesg 2>/dev/null | grep -ci -e 'out of memory' -e 'oom-kill' 2>/dev/null)
  case "${c:-}" in ''|*[!0-9]*) c=0 ;; esac
  echo "$c"
}

T0=$(date +%s)          # 必须在起采样进程之前定好:子进程要用它算时长

# -q:纯吃内存,不采样、不出报告(采样进程本身也省了)
OOM_BEFORE=0
if [ "$QUIET" -ne 1 ]; then
  if [ -n "$CSVFILE" ]; then
    echo "ts,mem_free_kb,mem_available_kb,swap_used_kb,load1x100,cpu_busy_pctx10" > "$CSVFILE" \
      || die "CSV 写不了:$CSVFILE"
  fi
  monitor_loop &
  MON_PID=$!
  OOM_BEFORE=$(oom_count)
fi

start_cpu_burners

# ---------------------------------------------------------- 后端实现
run_stress_ng() {
  # --vm-keep:保持映射不反复 remap,才是“抱着内存”而不是刷分配器
  # --verify :写完读回校验(-n 关掉)
  # DURATION=0 时【不传 --timeout】—— stress-ng 不带 timeout 就是一直跑,直到被停
  set -- --metrics-brief
  if [ "$SIZE_KB" -gt 0 ]; then                     # -s 0 时只压 CPU,不给 --vm
    per_kb=$((SIZE_KB / WORKERS))
    set -- "$@" --vm "$WORKERS" --vm-bytes "${per_kb}k" --vm-keep
  fi
  if [ "$CPUW" -gt 0 ]; then                        # 同一个进程里一起压 CPU
    set -- "$@" --cpu "$CPUW"
    [ "$CPULOAD" -lt 100 ] && set -- "$@" --cpu-load "$CPULOAD"   # stress-ng 自带精确限载
  fi
  [ "$DURATION" -gt 0 ] && set -- "$@" --timeout "${DURATION}s"
  [ "$VERIFY" -eq 1 ] && [ "$SIZE_KB" -gt 0 ] && set -- "$@" --verify --vm-method all
  info "stress-ng $*"
  stress-ng "$@"
}

run_memtester() {
  # memtester 逐位跑十几种图案,时间由 loop 数定而不是 -d:
  # -d 0 时不传 loop 数(memtester 的语义就是无限轮),否则固定 1 轮。
  have memtester || die "没装 memtester:apt-get install -y memtester"
  if [ "$DURATION" -eq 0 ]; then
    info "memtester $((SIZE_KB / 1024))M  (逐位模式,无限轮,直到你停)"
    memtester "$((SIZE_KB / 1024))M"
  else
    info "memtester $((SIZE_KB / 1024))M 1  (逐位模式,慢;-d 秒数对它无效,跑完 1 轮就结束)"
    memtester "$((SIZE_KB / 1024))M" 1
  fi
}

run_python3() {
  # 可选后端(auto 不会选它):机器上正好有 python3 时可用,分配的是匿名内存,
  # 不受 /dev/shm 上限约束,而且能每秒轻触保持页驻留。没 python3 就用 tmpfs 后端。
  cat > "$PYF" <<'PY'
import sys, time
total_mb = int(sys.argv[1]); dur = float(sys.argv[2]); verify = sys.argv[3] == '1'
MB = 1 << 20
pat = bytes(((i * 7 + 13) & 0xFF) for i in range(MB))   # 1MiB 图案,非全零(全零会被某些分配器/虚拟化偷懒共享页)
blocks, done, t0 = [], 0, time.time()
while done < total_mb:
    n = min(64, total_mb - done)
    b = bytearray(n * MB)
    for i in range(n):                                   # 逐 MiB 填,避免 pat*n 造出等大临时对象把峰值翻倍
        b[i * MB:(i + 1) * MB] = pat
    blocks.append(b); done += n
    if done % 512 == 0:
        print("    已分配 %d MiB" % done, flush=True)
w = max(time.time() - t0, 1e-6)
print("    写入 %d MiB / %.1fs = %.0f MB/s" % (total_mb, w, total_mb / w), flush=True)
if verify:
    t1 = time.time(); bad = 0
    for b in blocks:
        for i in range(len(b) // MB):
            if b[i * MB:(i + 1) * MB] != pat:
                bad += 1
    v = max(time.time() - t1, 1e-6)
    print("    校验 %d MiB / %.1fs = %.0f MB/s,坏块 %d" % (total_mb, v, total_mb / v, bad), flush=True)
    if bad:
        print("!!! 读回内容与写入不一致,内存/ECC 有问题", flush=True); sys.exit(2)
forever = dur <= 0                                       # dur=0 → 一直抱着,直到被停
left = float('inf') if forever else dur - (time.time() - t0)
if left > 0:
    print("    抱住 %d MiB %s..." % (total_mb, "一直到你停" if forever else "再撑 %.0fs" % left), flush=True)
    end = float('inf') if forever else time.time() + left
    while time.time() < end:                             # 每秒轻触一遍,别让页被换出去(换出去就不是在测内存了)
        for b in blocks:
            for off in range(0, len(b), 4096):
                b[off] = b[off]
        time.sleep(1)
PY
  python3 "$PYF" "$((SIZE_KB / 1024))" "$DURATION" "$VERIFY"
}

run_tmpfs() {
  # 零依赖后端(只用 dd/cp/md5sum 这些 coreutils):tmpfs 就是内存盘,写满它 = 吃内存。
  # 注意两点:
  #   1) tmpfs 页可以被换到 swap,所以有 swap 的机器上这个后端测的是“内存+swap”;
  #      要纯内存请关 swap(swapoff -a)或用 stress-ng --vm-locked。
  #   2) 非 root 只能用 /dev/shm,它默认上限是物理内存的一半 —— 想吃超过一半必须 root
  #      (root 时脚本会自己挂一个够大的专用 tmpfs)。
  need_mb=$((SIZE_KB / 1024))
  CHUNK_MB=64
  [ "$need_mb" -lt "$CHUNK_MB" ] && CHUNK_MB=$need_mb
  # 盘要装下【目标 + 那块参考 chunk + 一点余量】。
  # 踩过:只按目标+16 挂,chunk 自己也占 64MiB,写到尾块正好 ENOSPC(报“写尾块失败”)。
  # chunk 在数据写完、参考校验和算完之后就删掉,所以驻留量最终还是等于目标值。
  pool_mb=$((need_mb + CHUNK_MB + 16))
  if [ "$USE_MOUNT" -eq 1 ]; then
    mkdir -p "$TMPDIR_WORK" || die "建目录失败:$TMPDIR_WORK"
    mount -t tmpfs -o "size=${pool_mb}m" tmpfs "$TMPDIR_WORK" || die "挂 tmpfs 失败"
    info "专用 tmpfs:$TMPDIR_WORK (${pool_mb} MiB,含 ${CHUNK_MB} MiB 参考块的临时占用)"
  else
    [ -d /dev/shm ] || die "没有 /dev/shm,又不是 root 挂不了 tmpfs。用 sudo 跑,或装 stress-ng"
    shm_free_mb=$(df -Pm /dev/shm 2>/dev/null | awk 'NR==2{print $4}')
    if [ -n "${shm_free_mb:-}" ] && [ "$shm_free_mb" -lt "$pool_mb" ]; then
      die "/dev/shm 只剩 ${shm_free_mb} MiB,装不下 ${pool_mb} MiB(默认上限=物理内存一半)。
    用 sudo 跑(自动挂够大的 tmpfs),或 mount -o remount,size=XG /dev/shm,或装 stress-ng"
    fi
    mkdir -p "$TMPDIR_WORK" || die "/dev/shm 建不了目录(权限?)。用 sudo 跑,或装 stress-ng"
    info "用 /dev/shm:$TMPDIR_WORK"
  fi

  info "生成 ${CHUNK_MB} MiB 随机块(全零会被虚拟化/去重偷懒共享,必须随机)..."
  dd if=/dev/urandom of="$TMPDIR_WORK/chunk" bs=1M count="$CHUNK_MB" 2>/dev/null || die "生成随机块失败"

  sum_cmd=""
  for c in md5sum sha1sum cksum; do
    if have "$c"; then sum_cmd=$c; break; fi
  done
  if [ -z "$sum_cmd" ]; then
    info "没有 md5sum/sha1sum/cksum,本轮跳过校验"
    VERIFY=0
  fi
  n=$((need_mb / CHUNK_MB))
  rem_mb=$((need_mb - n * CHUNK_MB))     # 不够一整块的尾巴也要写,不然 -s 100M 只吃到 64M
  # 参考校验和在删 chunk 之前算好(整块一个、尾块一个),校验阶段就不再需要 chunk 本身
  if [ "$VERIFY" -eq 1 ]; then
    REF=$($sum_cmd < "$TMPDIR_WORK/chunk" | awk '{print $1}')
    if [ "$rem_mb" -gt 0 ]; then
      REF_REM=$(dd if="$TMPDIR_WORK/chunk" bs=1M count="$rem_mb" 2>/dev/null | $sum_cmd | awk '{print $1}')
    fi
  fi

  tw0=$(date +%s)
  i=0
  while [ "$i" -lt "$n" ]; do
    cp "$TMPDIR_WORK/chunk" "$TMPDIR_WORK/b$i" || die "写到第 $i 块就满了(tmpfs 只有 ${pool_mb} MiB)"
    i=$((i + 1))
    [ $((i % 8)) -eq 0 ] && info "    已写 $((i * CHUNK_MB)) MiB"
  done
  if [ "$rem_mb" -gt 0 ]; then
    dd if="$TMPDIR_WORK/chunk" of="$TMPDIR_WORK/brem" bs=1M count="$rem_mb" 2>/dev/null \
      || die "写尾块(${rem_mb} MiB)失败,tmpfs 空间不够:$(df -Pm "$TMPDIR_WORK" | awk 'NR==2{print "已用 "$3" / 共 "$2" MiB"}')"
  fi
  rm -f "$TMPDIR_WORK/chunk"             # 参考块使命完成,删掉,驻留量正好等于目标值
  wrote_mb=$((n * CHUNK_MB + rem_mb))
  tw=$(( $(date +%s) - tw0 )); [ "$tw" -ge 1 ] || tw=1
  info "    写入 ${wrote_mb} MiB / ${tw}s = $((wrote_mb / tw)) MB/s"

  if [ "$VERIFY" -eq 1 ]; then
    tv0=$(date +%s); bad=0; i=0
    while [ "$i" -lt "$n" ]; do
      got=$($sum_cmd < "$TMPDIR_WORK/b$i" | awk '{print $1}')
      [ "$got" = "$REF" ] || bad=$((bad + 1))
      i=$((i + 1))
    done
    if [ "$rem_mb" -gt 0 ]; then
      got=$($sum_cmd < "$TMPDIR_WORK/brem" | awk '{print $1}')
      [ "$got" = "$REF_REM" ] || bad=$((bad + 1))
    fi
    tv=$(( $(date +%s) - tv0 )); [ "$tv" -ge 1 ] || tv=1
    info "    校验 ${wrote_mb} MiB / ${tv}s = $((wrote_mb / tv)) MB/s,坏块 $bad"
    [ "$bad" -eq 0 ] || { echo "!!! 读回内容与写入不一致,内存有问题" >&2; return 2; }
  fi

  if [ "$DURATION" -eq 0 ]; then
    info "    抱住 ${wrote_mb} MiB,一直到你停(--stop / Ctrl-C)"
    while :; do sleep 60; done          # 内存在 tmpfs 里,停的时候 cleanup 一 rm 就还回去了
  fi
  left=$(( DURATION - ($(date +%s) - T0) ))
  if [ "$left" -gt 0 ]; then
    info "    抱住 ${wrote_mb} MiB 再撑 ${left}s..."
    sleep "$left"
  fi
}

# 负载放【后台】跑,主进程 wait —— 这是能被 Ctrl-C / kill 立刻停下来的关键:
# POSIX shell 在等【前台】命令时收到信号不会马上跑 trap,要等那条命令自己结束,
# 表现就是从别的会话 kill 半天没反应。wait 则会被信号立即打断,trap 随即清理。
# -s 0 且没有 stress-ng:内存这一路什么都不做,CPU worker 已经在跑了,这里只负责计时
run_none() {
  if [ "$DURATION" -eq 0 ]; then
    info "只压 CPU,一直到你停(--stop / Ctrl-C)"
    while :; do sleep 60; done
  fi
  info "只压 CPU,${DURATION}s..."
  sleep "$DURATION"
}

RC=0
run_backend() {
  case "$METHOD" in
    stress-ng) run_stress_ng ;;
    memtester) run_memtester ;;
    python3)   run_python3 ;;
    tmpfs)     run_tmpfs ;;
    none)      run_none ;;
  esac
}
# -q 下把后端的正常输出也丢掉(stress-ng/memtester 自己会打一堆);stderr 留着,报错还是要看见的
if [ "$QUIET" -eq 1 ]; then run_backend >/dev/null & else run_backend & fi
LOAD_PID=$!
wait "$LOAD_PID"; RC=$?
LOAD_PID=""

# -q:一个字都不打,退出码就是全部结论(0=正常跑完,非 0=校验失败/被杀)
if [ "$QUIET" -eq 1 ]; then
  cleanup
  trap - EXIT
  exit "$RC"
fi

OOM_AFTER=$(oom_count)

# ---------------------------------------------------------- 报告
# 统计量一直在采样子进程的变量里,不在任何文件里。给它 TERM,它自己把汇总打出来。
echo
echo "==================== 结果 ===================="
if [ -n "$MON_PID" ]; then
  kill -TERM "$MON_PID" 2>/dev/null
  wait "$MON_PID" 2>/dev/null
  MON_PID=""
fi

if [ "$OOM_AFTER" -gt "$OOM_BEFORE" ]; then
  echo " [!] 期间发生 OOM 击杀($((OOM_AFTER - OOM_BEFORE)) 条),最近几条:"
  dmesg 2>/dev/null | grep -i -e 'out of memory' -e 'oom-kill' | tail -n 3 | sed 's/^/     /'
else
  echo " OOM 击杀   无(或 dmesg 不可读)"
fi

if [ "$RC" -eq 0 ]; then
  echo " 结论       通过:目标内存吃满$([ $VERIFY -eq 1 ] && echo "、读回校验一致" || echo "(未校验)")、进程存活"
else
  echo " 结论       后端返回 $RC —— 校验失败或被杀,看上面输出"
fi
[ -n "$CSVFILE" ] && echo " 明细 CSV   $CSVFILE"
echo "=============================================="
exit "$RC"
