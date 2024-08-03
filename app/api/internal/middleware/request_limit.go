package middleware

import (
	"github.com/gogf/gf/v2/net/ghttp"
)

/**
请求限制中间件
*/

type Limit struct {
}

var requestLimit = map[string]Limit{}

// MiddlewareRequestLimit 连接限制中间件
func MiddlewareRequestLimit(maxLink int) func(r *ghttp.Request) {
	return func(r *ghttp.Request) {
		// 获取当前的用户IP
		clientIp := r.GetClientIp()
		if clientIp == "127.0.0.1" || clientIp == "localhost" {
			clientIp = r.GetHeader("X-Forwarded-For")
		}

		r.Middleware.Next()
	}
}
