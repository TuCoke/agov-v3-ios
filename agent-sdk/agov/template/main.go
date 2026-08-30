package main

import (
	"autogov.dev/sdk/app"
	"autogov.dev/sdk/motion"
)

func main() {
	motion.Init()
	app.Launch("com.android.settings")
	motion.Tap(0.5, 0.5)
}
