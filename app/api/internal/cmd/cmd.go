package cmd

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gcmd"
	"jwz_easy/app/api/internal/controller/book"
)

var (
	Main = gcmd.Command{
		Name:  "main",
		Usage: "main",
		Brief: "jwz_easy http server start",
		Func: func(ctx context.Context, parser *gcmd.Parser) (err error) {
			s := g.Server("jwz_e_server")
			s.Group("/", func(group *ghttp.RouterGroup) {
				group.Middleware(ghttp.MiddlewareHandlerResponse)
				group.Bind(book.NewV1())
			})
			s.Run()
			return nil
		},
	}
)
