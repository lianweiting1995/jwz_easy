package middleware

import (
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/composer/jwt"
	"jwz_easy/app/api/internal/const/ctx"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func MiddlewareIdentity(r *ghttp.Request) {
	// 获取当前的用户IP
	clientIp := r.GetClientIp()
	if clientIp == "127.0.0.1" || clientIp == "localhost" {
		clientIp = r.GetHeader("X-Forwarded-For")
	}
	r.SetCtxVar(ctx.ClientIp, clientIp)
	if service.BlackIp().CheckBlackList(r.GetCtx(), model.CheckBlackListInput{
		IP: clientIp,
	}) {
		r.Response.WriteJson(fmt.Sprintf(`{"code": -1, "msg": "current ip [%s] disable visit"}`, clientIp))
		return
	}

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

	// 插入访问IP
	go func() {
		host := r.GetHeader("X-Original-Host")
		if host == "" {
			host = r.Request.Host
		}
		if host == "" || clientIp == "" {
			return
		}
		_, err := service.RequestLog().RequestLogSave(context.Background(), model.RequestLogSaveInput{
			IP:   clientIp,
			Host: host,
		})
		if err != nil {
			g.Log().Errorf(context.Background(), "save request log failed !! +%v", err)
		}
	}()

	r.Middleware.Next()
}
