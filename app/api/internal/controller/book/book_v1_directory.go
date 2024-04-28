package book

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/api/book/v1"
)

func (c *ControllerV1) Directory(ctx context.Context, req *v1.DirectoryReq) (res *v1.DirectoryRes, err error) {
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
