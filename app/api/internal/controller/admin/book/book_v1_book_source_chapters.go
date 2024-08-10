package book

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) BookSourceChapters(ctx context.Context, req *v1.BookSourceChaptersReq) (res *v1.BookSourceChaptersRes, err error) {
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
