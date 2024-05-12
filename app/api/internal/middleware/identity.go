package middleware

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"jwz_easy/app/api/internal/composer/jwt"
)

func MiddlewareIdentity(r *ghttp.Request) {
	token := r.GetHeader("token")

	var uid int64
	if token != "" {
		claim := jwt.NewUserClaim()
		uid, _ = claim.GetUid(r.GetCtx(), token)
	}
	r.SetCtxVar("uid", uid)

	r.Middleware.Next()
}
