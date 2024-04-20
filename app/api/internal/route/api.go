package route

import (
	"github.com/gogf/gf/v2/net/ghttp"
	"jwz_easy/app/api/internal/controller/ad"
	"jwz_easy/app/api/internal/controller/book"
	"jwz_easy/app/api/internal/controller/category"
	"jwz_easy/app/api/internal/controller/user"
)

func ApiGroup(s *ghttp.Server) {
	s.Group("/api/v1", func(group *ghttp.RouterGroup) {
		group.Middleware(ghttp.MiddlewareHandlerResponse)
		group.Bind(book.NewV1(), ad.NewV1(), user.NewV1(), category.NewV1())
	})
}
