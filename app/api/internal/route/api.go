package route

import (
	"github.com/gogf/gf/v2/net/ghttp"
	"jwz_easy/app/api/internal/controller/demo"
	"jwz_easy/app/api/internal/controller/login"

	"jwz_easy/app/api/internal/controller/system"

	"jwz_easy/app/api/internal/controller/ad"
	"jwz_easy/app/api/internal/controller/book"
	"jwz_easy/app/api/internal/controller/category"
	"jwz_easy/app/api/internal/controller/user"
	"jwz_easy/app/api/internal/controller/verify"
	"jwz_easy/app/api/internal/middleware"
)

func ApiGroup(s *ghttp.Server) {

	s.Group("/api/v1", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.MiddlewareCors,
			middleware.MiddlewareIdentity,
			middleware.MiddlewareHandlerResponse,
		).Bind(book.NewV1(), ad.NewV1(), category.NewV1(), verify.NewV1(), system.NewV1(), login.NewV1())
	})

	s.Group("/api/v1", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.MiddlewareCors,
			middleware.MiddlewareIdentity,
			middleware.MiddlewareAuth,
			middleware.MiddlewareHandlerResponse).Bind(user.NewV1())
	})

	s.Group("/test", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.MiddlewareIdentity).Bind(demo.NewV1())
	})
}
