package route

import (
	"encoding/json"
	"github.com/gogf/gf/v2/net/ghttp"
	"golang.org/x/net/context"
	v1 "jwz_easy/app/api/admin/asynq/v1"
	"jwz_easy/app/api/internal/controller/admin/asynq"
	"jwz_easy/app/api/internal/controller/admin/book"
	"jwz_easy/app/api/internal/controller/admin/collect_web"
	"jwz_easy/app/api/internal/controller/admin/dashboard"
	"jwz_easy/app/api/internal/controller/admin/feedback"
	"jwz_easy/app/api/internal/controller/admin/job"
	"jwz_easy/app/api/internal/controller/admin/login"
	"jwz_easy/app/api/internal/controller/admin/system"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/middleware"
	"jwz_easy/app/api/internal/middleware/admin"
	"jwz_easy/app/api/resource"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func AdminGroup(s *ghttp.Server) {
	s.Group("/admin_api/v1", func(group *ghttp.RouterGroup) {
		group.Middleware(
			middleware.MiddlewareCors,
			admin.MiddlewareAuth,
			admin.MiddlewareHandlerResponse,
		).Bind(book.NewV1(), collect_web.NewV1(), job.NewV1(), system.NewV1(), asynq.NewV1(), dashboard.NewV1(), feedback.NewV1())
		// sse 推送数据接口
		group.Middleware(
			middleware.MiddlewareCors,
			admin.MiddlewareAuth,
		).GET("/system/info_push", helper.SSE(func(ctx context.Context, r *ghttp.Request) (id int, msg string, err error) {
			result, err := system.NewV1().Info(ctx, nil)
			if err != nil {
				return
			}
			time.Sleep(time.Second)
			data, _ := json.Marshal(result)

			return int(time.Now().Unix()), string(data), nil
		})).GET("/queues_push", helper.SSE(func(ctx context.Context, r *ghttp.Request) (id int, msg string, err error) {
			result, err := asynq.NewV1().Queues(ctx, nil)
			if err != nil {
				return
			}
			time.Sleep(5 * time.Second)
			data, _ := json.Marshal(result)

			return int(time.Now().Unix()), string(data), nil
		})).GET("/task_push/:queue/:state", helper.SSE(func(ctx context.Context, r *ghttp.Request) (id int, msg string, err error) {
			var queue = r.Get("queue").String()
			var state = r.Get("state").Int()
			var page = r.GetQuery("page").Int()
			var pageSize = r.GetQuery("page_size").Int()
			result, err := asynq.NewV1().TaskList(ctx, &v1.TaskListReq{
				Page:     page,
				PageSize: pageSize,
				Queue:    queue,
				State:    state,
			})
			if err != nil {
				return
			}
			data, _ := json.Marshal(result)

			time.Sleep(5 * time.Second)
			return int(time.Now().Unix()), string(data), nil
		}))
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
