package system

import (
	"context"
	"github.com/gogf/gf/v2/frame/g"
	"jwz_easy/app/api/internal/composer/jwt"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/system/v1"
)

func (c *ControllerV1) Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error) {

	username := g.Cfg().MustGet(ctx, "admin.username").String()
	pwd := g.Cfg().MustGet(ctx, "admin.passwd").String()
	if username != req.UserName || req.Password != pwd {
		return nil, gerror.New("用户不存在/密码错误")
	}

	token, err := jwt.NewUserClaim().GetToken(ctx, 10096)

	if err != nil {
		return nil, gerror.Cause(err)
	}

	return &v1.LoginRes{Token: token}, nil
}
