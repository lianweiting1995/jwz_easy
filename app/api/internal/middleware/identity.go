package middleware

import (
	"github.com/gogf/gf/v2/net/ghttp"
	"jwz_easy/app/api/internal/const/ctx"

	"jwz_easy/app/api/internal/composer/jwt"
)

func MiddlewareIdentity(r *ghttp.Request) {
	token := r.GetHeader("token")

	var (
		uid    int64
		jwtErr error
	)
	if token != "" {
		claim := jwt.NewUserClaim()
		uid, jwtErr = claim.GetUid(r.GetCtx(), token)
	}
	// 配置token
	r.SetCtxVar(ctx.Token, token)
	r.SetCtxVar(ctx.UID, uid)
	r.SetCtxVar(ctx.JwtErr, jwtErr)

	// 获取当前的用户IP
	clientIp := r.GetClientIp()
	if clientIp == "127.0.0.1" || clientIp == "localhost" {
		clientIp = r.GetHeader("X-Forwarded-For")
	}
	r.SetCtxVar(ctx.ClientIp, clientIp)

	r.Middleware.Next()
}
