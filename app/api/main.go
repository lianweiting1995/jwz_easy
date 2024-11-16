package main

import (
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/os/gctx"
	"jwz_easy/app/api/internal/cmd"
	_ "jwz_easy/app/api/internal/logic"
)

func main() {
	m := cmd.Main
	err := m.AddCommand(&cmd.GoFundInitCmd, &cmd.Chrome)
	if err != nil {
		panic(err)
	}
	m.Run(gctx.GetInitCtx())
}
