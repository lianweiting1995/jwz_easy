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
		group.Middleware(middleware.MiddlewareHandlerResponse)
		group.Bind(book.NewV1(), ad.NewV1(), user.NewV1(), category.NewV1())
	})
}
