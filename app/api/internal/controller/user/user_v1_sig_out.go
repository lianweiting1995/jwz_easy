package user

import (
	"context"
	"jwz_easy/app/api/internal/composer/jwt"
	ctx2 "jwz_easy/app/api/internal/const/ctx"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/api/user/v1"
)

func (c *ControllerV1) SigOut(ctx context.Context, req *v1.SigOutReq) (res *v1.SigOutRes, err error) {
	claim := jwt.NewUserClaim()
	err = claim.Invalid(ctx, ctx.Value(ctx2.Token).(string))
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}

	return nil, nil
}
