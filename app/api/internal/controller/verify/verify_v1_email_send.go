package verify

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/api/verify/v1"
	"jwz_easy/app/api/internal/helper"
)

func (c *ControllerV1) EmailSend(ctx context.Context, req *v1.EmailSendReq) (res *v1.EmailSendRes, err error) {
	v := helper.NewVerify()
	code := v.GenerateCode(6)
	err = v.Put(ctx, req.Email, code)
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}

	return nil, nil
}
