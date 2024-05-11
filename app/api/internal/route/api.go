package route

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"jwz_easy/app/api/internal/controller/ad"
	"jwz_easy/app/api/internal/controller/book"
	"jwz_easy/app/api/internal/controller/category"
	"jwz_easy/app/api/internal/controller/user"
	"jwz_easy/app/api/internal/middleware"
)

func ApiGroup(s *ghttp.Server) {
	// 添加跨域
	s.BindMiddlewareDefault(middleware.MiddlewareCors)

	s.Group("/api/v1", func(group *ghttp.RouterGroup) {
		g := group.Middleware(middleware.MiddlewareHandlerResponse, middleware.MiddlewareIdentity)
		g = g.Bind(book.NewV1(), ad.NewV1(), category.NewV1())
		g.Middleware(middleware.MiddlewareAuth).Bind(user.NewV1())
	})
}
