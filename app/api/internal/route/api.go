package route

import (
	"jwz_easy/app/api/internal/controller/demo"
	"jwz_easy/app/api/internal/controller/login"
	"jwz_easy/app/api/internal/controller/tag"
	"jwz_easy/app/api/internal/controller/template"
	"jwz_easy/app/api/resource"
	"net/http"
	"net/url"
	"strings"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"golang.org/x/net/context"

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
		).Bind(book.NewV1(), ad.NewV1(), category.NewV1(), verify.NewV1(), system.NewV1(), login.NewV1(), tag.NewV1())
	})

	// 接口
	s.Group("/api/v1", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.MiddlewareCors,
			middleware.MiddlewareIdentity,
			middleware.MiddlewareAuth,
			middleware.MiddlewareHandlerResponse).Bind(user.NewV1())
	})

	// 添加测试文件
	s.Group("/test", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.MiddlewareIdentity).Bind(demo.NewV1())
	})

	// 绑定模板文件
	s.Group("", func(group *ghttp.RouterGroup) {
		group.Middleware(middleware.MiddlewareIdentity).
			GET("/book/detail/:id", templateHandle(template.NewTBook().BookDetail)).
			GET("/demo", templateHandle(template.NewDemo().Index))
	})

	// 添加静态文件访问
	staticFn := func(r *ghttp.Request) {
		staticServer := http.FileServer(http.FS(resource.Front))
		path := "front/build/" + strings.TrimLeft(r.Request.RequestURI, "/front")
		r.Request.URL = &url.URL{
			Path: path,
		}
		staticServer.ServeHTTP(r.Response.Writer, r.Request)
	}
	s.BindHandler("GET:/*", staticFn)

	// 封面文件路由
	CoverFn := func(r *ghttp.Request) {
		// 获取静态封面文件路径
		coverPathVar, err := g.Cfg().Get(context.Background(), "book.cover_path")
		if err != nil {
			panic(err)
		}
		coverPath := coverPathVar.String()
		path := strings.TrimLeft(r.Request.RequestURI, "/cover/")
		r.Request.URL = &url.URL{
			Path: path,
		}
		// 为响应设置适当的 Content-Type 和缓存头
		r.Response.Writer.Header().Set("Cache-Control", "public, max-age=3600") // 设置缓存时间为1小时
		r.Response.Writer.Header().Set("Content-Type", "png")                   // 根据文件扩展名设置 Content-Type

		staticServer := http.FileServer(http.Dir(coverPath))
		staticServer.ServeHTTP(r.Response.Writer, r.Request)
	}
	s.BindHandler("GET:/cover/*", CoverFn)

	// 封面文件路由
	FileFn := func(r *ghttp.Request) {
		// 获取静态封面文件路径
		coverPathVar, err := g.Cfg().Get(context.Background(), "file.path")
		if err != nil {
			panic(err)
		}
		coverPath := coverPathVar.String()
		path := strings.TrimLeft(r.Request.RequestURI, "/upload-file/")
		r.Request.URL = &url.URL{
			Path: path,
		}
		// 为响应设置适当的 Content-Type 和缓存头
		r.Response.Writer.Header().Set("Cache-Control", "public, max-age=3600") // 设置缓存时间为1小时
		r.Response.Writer.Header().Set("Content-Type", "png")                   // 根据文件扩展名设置 Content-Type

		staticServer := http.FileServer(http.Dir(coverPath))
		staticServer.ServeHTTP(r.Response.Writer, r.Request)
	}
	s.BindHandler("GET:/upload-file/*", FileFn)
}

func templateHandle(fn func(ctx context.Context, req *ghttp.Request) error) func(req *ghttp.Request) {
	return func(req *ghttp.Request) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		err := fn(ctx, req)
		if err != nil {
			req.Response.Write(err)
		}
	}
}
