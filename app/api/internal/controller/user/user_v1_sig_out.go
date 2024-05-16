package user

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/api/user/v1"
)

func (c *ControllerV1) SigOut(ctx context.Context, req *v1.SigOutReq) (res *v1.SigOutRes, err error) {
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
