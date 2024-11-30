package admin

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"jwz_easy/app/api/internal/composer/jwt"
)

func MiddlewareAuth(r *ghttp.Request) {
	if g.Cfg().MustGet(r.GetCtx(), "env").String() != "dev" {
		token := r.GetHeader("x-access-token")
		if token == "" {
			token = r.GetQuery("token").String()
		}
		if token != "" {
			claim := jwt.NewUserClaim()
			_, err := claim.GetUid(r.GetCtx(), token)
			if err != nil {
				r.Response.WriteJson(struct {
					Code int         `json:"code"`
					Msg  string      `json:"msg"`
					Data interface{} `json:"data"`
				}{
					Code: -1000,
					Msg:  err.Error(),
				})
				return
			}
		} else {
			r.Response.WriteJson(struct {
				Code int         `json:"code"`
				Msg  string      `json:"msg"`
				Data interface{} `json:"data"`
			}{
				Code: -1000,
				Msg:  "用户未登录",
			})
			return
		}
	}

	r.Middleware.Next()
}
