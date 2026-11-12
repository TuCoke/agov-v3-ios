// iosremote 是电脑本地联调入口；手机仍运行 AgovHost，不能用于生产云控接入。
package main

import (
	"autogov1/v2/adapters/iosremote"
	"context"
	"flag"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	server := flag.String("server", "ws://127.0.0.1:9092/agent", "本地服务端回环地址")
	phone := flag.String("phone", "", "手机 FRP SDK 地址，不含口令")
	data := flag.String("data", "", "执行日志私有目录")
	lockAddr := flag.String("lock", "127.0.0.1:19091", "本地单实例锁端口")
	flag.Parse()
	// 口令只从环境取得，不出现在命令行或浏览器 URL。
	client, err := iosremote.New(*phone, os.Getenv("IOS_REMOTE_TOKEN"))
	if err != nil {
		log.Fatal(err)
	}
	lock, err := net.Listen("tcp", *lockAddr)
	if err != nil {
		log.Fatal("本地 iOS 适配已运行或锁端口不可用: ", err)
	}
	defer lock.Close()
	session, err := iosremote.NewSession(client, iosremote.Config{Server: *server, DataDir: *data})
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	for ctx.Err() == nil {
		if err = session.Run(ctx); err != nil && ctx.Err() == nil {
			log.Printf("iOS 本地连接退出: %v；3 秒后重新探测", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(3 * time.Second):
		}
	}
}
