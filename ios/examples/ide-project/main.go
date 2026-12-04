package main

import (
	"strings"

	"gomaton.dev/sdk/resource"
	"gomaton.dev/sdk/utils"
)

func main() {
	message, ok := resource.Text("welcome")
	if !ok {
		message = "找不到 resources/welcome.txt"
	}
	utils.Toast(strings.TrimSpace(message), 0, 0, 2000)
}
