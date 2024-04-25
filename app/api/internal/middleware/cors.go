package middleware

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"golang.org/x/net/context"
)

// MiddlewareCors 跨域中间件
func MiddlewareCors(r *ghttp.Request) {
	c, _ := g.Cfg().Get(context.TODO(), "server.cros_domain")
	var crosDomains []string
	_ = c.Scan(&crosDomains)
	if len(crosDomains) > 0 {
		corsOptions := r.Response.DefaultCORSOptions()
		corsOptions.AllowDomain = crosDomains
		r.Response.CORS(corsOptions)
	}
	r.Middleware.Next()
}
