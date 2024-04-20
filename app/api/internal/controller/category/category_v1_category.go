package category

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/api/category/v1"
)

func (c *ControllerV1) Category(ctx context.Context, req *v1.CategoryReq) (res *v1.CategoryRes, err error) {
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
