package middleware

import (
	"github.com/gogf/gf/v2/net/ghttp"
)

func MiddlewareAuth(r *ghttp.Request) {

	uid := r.GetCtxVar("uid").Int64()
	if uid != 0 {
		r.Response.Write("uid is not exists")
		return
	}

	r.SetCtxVar("uid", uid)
	r.Middleware.Next()
}
