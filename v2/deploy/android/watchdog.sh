#!/system/bin/sh
# v2 独立看护：即使新版 ELF 在进入 Go main 前失败，也能从备份恢复。
# 仅管理安装时指定的独立目录，不删除或终止旧版内核。
ROOT=$1
shift || exit 2
case "$ROOT" in /data/local/tmp/*) ;; *) exit 2 ;; esac
SUFFIX=${ROOT#/data/local/tmp/}
case "$SUFFIX" in ''|*[!A-Za-z0-9_-]*) exit 2 ;; esac
[ -d "$ROOT" ] || exit 2
command -v flock >/dev/null 2>&1 || exit 2
exec 9>"$ROOT/watchdog.lock" || exit 2
flock -n 9 || exit 0
chmod 600 "$ROOT/watchdog.lock"
FAILURES=0
while :; do
  # 已有任何 agent.bin 时不另起实例，也不改动更新文件。
  # 用户暂停时保持看护，不计入更新失败。
  if [ -f "$ROOT/agent.paused" ] || [ -f /sdcard/Android/data/com.autoagent/files/agent.paused ]; then
    sleep 4
    continue
  fi
  if pidof agent.bin >/dev/null 2>&1; then
    sleep 4
    continue
  fi
  STARTED=$(date +%s)
  LD_LIBRARY_PATH="$ROOT" "$ROOT/agent.bin" "$@" >>"$ROOT/agent.log" 2>&1 &
  CHILD=$!
  wait "$CHILD"
  RESULT=$?
  ENDED=$(date +%s)
  ELAPSED=$((ENDED - STARTED))
  if [ "$RESULT" -ne 0 ] && [ "$ELAPSED" -lt 30 ] && [ -f "$ROOT/agent.bin.pending" ]; then
    FAILURES=$((FAILURES + 1))
  else
    FAILURES=0
  fi
  if [ "$FAILURES" -ge 3 ] && ! pidof agent.bin >/dev/null 2>&1; then
    # 状态损坏时不猜测旧版本，也不清除标记。
    FROM=$(head -n 1 "$ROOT/agent.bin.pending")
    TRIES=$(sed -n '2p' "$ROOT/agent.bin.pending")
    case "$FROM" in ''|[v0-9]*) ;; *) sleep 30; continue ;; esac
    case "$FROM" in *[!A-Za-z0-9.+-]*) sleep 30; continue ;; esac
    case "$TRIES" in ''|*[!0-9]*) sleep 30; continue ;; esac
    # 不消耗 .bak，状态写入失败时下次仍可重试恢复。
    if [ -s "$ROOT/agent.bin.bak" ] && cp "$ROOT/agent.bin.bak" "$ROOT/agent.bin.rollback" && chmod 700 "$ROOT/agent.bin.rollback" && mv -f "$ROOT/agent.bin.rollback" "$ROOT/agent.bin"; then
      if [ -n "$FROM" ]; then
        printf '%s' "$FROM" >"$ROOT/agent.bin.ver.tmp" && mv -f "$ROOT/agent.bin.ver.tmp" "$ROOT/agent.bin.ver" || { sleep 4; continue; }
      else
        rm -f "$ROOT/agent.bin.ver" || { sleep 4; continue; }
      fi
      sync
      rm -f "$ROOT/agent.bin.pending" || { sleep 4; continue; }
      sync
      printf '%s 原生启动连续失败，已恢复备份内核\n' "$(date)" >>"$ROOT/update-watchdog.log"
      FAILURES=0
    fi
  fi
  sleep 4
done
