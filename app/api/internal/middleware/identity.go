package middleware

import (
	"github.com/gogf/gf/v2/net/ghttp"
	"jwz_easy/app/api/internal/const/ctx"

	"jwz_easy/app/api/internal/composer/jwt"
)

func MiddlewareIdentity(r *ghttp.Request) {
	token := r.GetHeader("token")

	var uid int64
	if token != "" {
		claim := jwt.NewUserClaim()
		uid, _ = claim.GetUid(r.GetCtx(), token)
	}
	r.SetCtxVar(ctx.UID, uid)

	// 获取当前的用户IP
	clientIp := r.GetClientIp()
	if clientIp == "127.0.0.1" || clientIp == "localhost" {
		clientIp = r.GetHeader("X-Forwarded-For")
	}
	r.SetCtxVar(ctx.ClientIp, clientIp)

	r.Middleware.Next()
}
