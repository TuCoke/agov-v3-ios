#!/system/bin/sh
pkill -f com.activator.Main
cp -rf $(dirname "$0")/shell.dex /data/local/tmp/shell.dex
nohup app_process -Djava.class.path=/data/local/tmp/shell.dex / com.activator.Main > /dev/null 2>&1 &
sleep 0.5
