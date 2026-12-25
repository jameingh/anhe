package main

import (
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"

	"anhe/internal/app"
)

func main() {
	nsgo.Run(
		app.Root,
		nsgo.Appearance(core.AppearanceDark),
		nsgo.WindowSize(1120, 680),
		nsgo.WindowTitleBar(core.TitleBarHidden, 38),
	)
}
