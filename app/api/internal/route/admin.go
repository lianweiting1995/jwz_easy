package route

import (
	"github.com/gogf/gf/v2/net/ghttp"
	"jwz_easy/app/api/internal/controller/admin/asynq"
	"jwz_easy/app/api/internal/controller/admin/book"
	"jwz_easy/app/api/internal/controller/admin/collect_web"
	"jwz_easy/app/api/internal/controller/admin/dashboard"
	"jwz_easy/app/api/internal/controller/admin/feedback"
	"jwz_easy/app/api/internal/controller/admin/job"
	"jwz_easy/app/api/internal/controller/admin/login"
	"jwz_easy/app/api/internal/controller/admin/system"
	"jwz_easy/app/api/internal/middleware"
	"jwz_easy/app/api/internal/middleware/admin"
	"jwz_easy/app/api/resource"
	"net/http"
	"net/url"
	"strings"
)

func AdminGroup(s *ghttp.Server) {
	s.Group("/admin_api/v1", func(group *ghttp.RouterGroup) {
		group.Middleware(
			middleware.MiddlewareCors,
			admin.MiddlewareAuth,
			admin.MiddlewareHandlerResponse,
		).Bind(book.NewV1(), collect_web.NewV1(), job.NewV1(), system.NewV1(), asynq.NewV1(), dashboard.NewV1(), feedback.NewV1())
	})

	s.Group("/admin_api/v1", func(group *ghttp.RouterGroup) {
		group.Middleware(
			middleware.MiddlewareCors,
			admin.MiddlewareHandlerResponse,
		).Bind(login.NewV1())
	})

	staticFn := func(r *ghttp.Request) {
		staticServer := http.FileServer(http.FS(resource.Admin))
		path := strings.Replace(r.Request.RequestURI, "/dashboard", "admin/build", 1)

		r.Request.URL = &url.URL{
			Path: path,
		}
		staticServer.ServeHTTP(r.Response.Writer, r.Request)
	}
	s.BindHandler("GET:/dashboard/*", staticFn)
}
