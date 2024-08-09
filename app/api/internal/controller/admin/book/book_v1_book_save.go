package book

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) BookSave(ctx context.Context, req *v1.BookSaveReq) (res *v1.BookSaveRes, err error) {

	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
