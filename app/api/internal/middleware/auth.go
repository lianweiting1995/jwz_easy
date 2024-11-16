package middleware

import (
	"errors"
	"github.com/gogf/gf/v2/net/ghttp"
	"jwz_easy/app/api/internal/const/code"
	"jwz_easy/app/api/internal/const/ctx"
	err2 "jwz_easy/app/api/internal/err"
)

type response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

func MiddlewareAuth(r *ghttp.Request) {
	if r.GetHeader("token") == "" {
		r.Response.WriteJson(response{
			Code:    code.UserLogout,
			Message: "用户未登录",
		})
		return
	}
	errVar := r.GetCtxVar(ctx.JwtErr)

	if errVar.Interface() != nil {
		if errors.Is(errVar.Interface().(error), err2.JwtBlackErr) {
			r.Response.WriteJson(response{
				Code:    code.UserLogout,
				Message: "用户未登录",
			})
		} else {
			r.Response.WriteJson(response{
				Code:    code.UserNotLogin,
				Message: errVar.Interface().(error).Error(),
			})
		}
		return
	}

	r.Middleware.Next()
}
