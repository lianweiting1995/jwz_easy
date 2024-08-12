package route

import (
	"github.com/gogf/gf/v2/net/ghttp"
	"jwz_easy/app/api/internal/controller/admin/book"
	"jwz_easy/app/api/internal/controller/admin/collect_web"
	"jwz_easy/app/api/internal/controller/admin/job"
	"jwz_easy/app/api/internal/middleware"
)

func AdminGroup(s *ghttp.Server) {
	s.Group("/admin_api/v1", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.MiddlewareHandlerResponse, middleware.MiddlewareCors).
			Bind(book.NewV1(), collect_web.NewV1(), job.NewV1())
	})
}
