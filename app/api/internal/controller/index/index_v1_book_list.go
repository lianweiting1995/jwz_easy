package index

import (
	"context"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/api/index/v1"
)

func (c *ControllerV1) BookList(ctx context.Context, req *v1.BookListReq) (res *v1.BookListRes, err error) {
	switch req.Type {
	case "recommend":

	case "new":
		// TODO
	case "finish":
		// TODO
	}
	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
