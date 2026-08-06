// biz —— 小红书发文流程(真发布=false:走到发布页即停,供复核)。
package main

func main() {
	设备 := Connect("phone")
	发小红书文字(设备, "", "测试:今天做了电饭煲蛋糕,松软香甜超好吃😋 #美食", false)
}
