package user

import (
	"context"
	"jwz_easy/app/api/internal/composer/jwt"
	ctx2 "jwz_easy/app/api/internal/const/ctx"

	"jwz_easy/app/api/api/user/v1"
)

func (c *ControllerV1) SigOut(ctx context.Context, req *v1.SigOutReq) (res *v1.SigOutRes, err error) {
	claim := jwt.NewUserClaim()
	err = claim.Invalid(ctx, ctx.Value(ctx2.Token).(string))
	if err != nil {
		return
	}

	return nil, nil
}
