package main

import (
	_ "jwz_easy/app/api-template/internal/packed"

	"github.com/gogf/gf/v2/os/gctx"

	"jwz_easy/app/api-template/internal/cmd"
)

func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
