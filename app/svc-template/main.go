package main

import (
	_ "jwz_easy/app/svc-template/internal/packed"

	"github.com/gogf/gf/v2/os/gctx"

	"jwz_easy/app/svc-template/internal/cmd"
)

func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
