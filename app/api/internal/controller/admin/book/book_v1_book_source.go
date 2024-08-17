package book

import (
	"context"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) BookSource(ctx context.Context, req *v1.BookSourceReq) (res *v1.BookSourceRes, err error) {
	//var sources []entity.BookSource

	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
