package middleware

import (
	"github.com/gogf/gf/v2/net/ghttp"

	"jwz_easy/app/api/internal/composer/jwt"
)

func MiddlewareAuth(r *ghttp.Request) {
	token := r.GetHeader("token")

	claim := jwt.NewUserClaim()
	uid, err := claim.GetUid(r.GetCtx(), token)
	if err != nil {
		r.Response.Write("uid is not exists")
		return
	}

	r.SetCtxVar("uid", uid)
	r.Middleware.Next()
}
