package main

import (
	_ "jwz_easy/app/api/internal/logic"


	"github.com/gogf/gf/v2/os/gctx"
	"jwz_easy/app/api/internal/cmd"
	_ "jwz_easy/app/api/internal/packed"
)

func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
