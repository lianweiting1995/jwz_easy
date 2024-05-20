package user

import (
	"context"
	"errors"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/api/user/v1"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) Register(ctx context.Context, req *v1.RegisterReq) (res *v1.RegisterRes, err error) {
	v := helper.NewVerify()
	err = v.Check(ctx, req.Account, req.Code)
	if err != nil {
		if errors.Is(err, helper.VerifyFailedErr) || errors.Is(err, helper.VerifyNotExists) {
			return nil, gerror.NewCode(gcode.CodeBusinessValidationFailed, "验证失败")
		} else if errors.Is(err, helper.VerifyOverTimeErr) {
			return nil, gerror.NewCode(gcode.CodeBusinessValidationFailed, "超过验证次数，请重新发送")
		} else {
			return nil, gerror.NewCode(gcode.CodeInvalidOperation, err.Error())
		}
	}
	_, err = service.User().CreateWithEmail(ctx, model.CreateInput{
		Email:    req.Account,
		Password: req.Password,
	})
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeInvalidOperation, err.Error())
	}

	return nil, nil
}
