package user

import (
	"context"
	"errors"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"golang.org/x/crypto/bcrypt"

	"jwz_easy/app/api/api/user/v1"
	"jwz_easy/app/api/internal/composer/jwt"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error) {
	result, err := service.User().LoginWithEmail(ctx, model.LoginInput{
		Email:    req.Account,
		Password: req.Password,
	})
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return nil, gerror.NewCode(gcode.CodeOperationFailed, "密码错误")
		} else {
			return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
		}
	}
	claim := jwt.NewUserClaim()
	token, err := claim.GetToken(ctx, int64(result.Uid))
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}
	userClaim, err := claim.Parse(ctx, token)
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}
	expireTime, err := userClaim.GetExpirationTime()
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}

	return &v1.LoginRes{
		Token:  token,
		Expire: expireTime.Unix(),
	}, nil
}
