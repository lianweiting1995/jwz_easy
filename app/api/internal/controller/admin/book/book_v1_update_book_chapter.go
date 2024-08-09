package book

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) UpdateBookChapter(ctx context.Context, req *v1.UpdateBookChapterReq) (res *v1.UpdateBookChapterRes, err error) {
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
