package middleware

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"golang.org/x/net/context"
)

// MiddlewareCors 跨域中间件
func MiddlewareCors(r *ghttp.Request) {
	c, _ := g.Cfg().Get(context.TODO(), "cors_domain")
	var corsDomains []string
	_ = c.Scan(&corsDomains)
	if len(corsDomains) > 0 {
		corsOptions := r.Response.DefaultCORSOptions()
		corsOptions.AllowDomain = corsDomains
		r.Response.CORS(corsOptions)
	}
	r.Middleware.Next()
}
