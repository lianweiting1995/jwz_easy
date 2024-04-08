package route

import (
	"github.com/gogf/gf/v2/net/ghttp"
)

func AdminGroup(s *ghttp.Server) {
	s.Group("/admin_api", func(group *ghttp.RouterGroup) {
		group.Middleware(ghttp.MiddlewareHandlerResponse)
	})
}
