package main

import (
	"github.com/gogf/gf/v2/os/gctx"
	"jwz_easy/app/api/internal/cmd"
	_ "jwz_easy/app/api/internal/logic"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "jwz_easy/app/api/internal/packed"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
)

func main() {
	m := cmd.Main
	err := m.AddCommand(&cmd.GoFundInitCmd)
	if err != nil {
		panic(err)
	}
	m.Run(gctx.GetInitCtx())
}
