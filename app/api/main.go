package main

import (
	_ "jwz_easy/app/api/internal/logic"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/os/gctx"

	"jwz_easy/app/api/internal/cmd"
	_ "jwz_easy/app/api/internal/packed"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
)

func main() {
	cmd.Main.Run(gctx.GetInitCtx())
}
