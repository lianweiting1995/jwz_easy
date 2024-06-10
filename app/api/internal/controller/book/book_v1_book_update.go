package book

import (
	"context"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/api/book/v1"
)

func (c *ControllerV1) BookUpdate(ctx context.Context, req *v1.BookUpdateReq) (res *v1.BookUpdateRes, err error) {
	bookId, err := global.IdConfuse.Decode(req.BookId)
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}
	bookSourceId, err := global.IdConfuse.Decode(req.BookSourceId)
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}

	err = service.Book().UpdateWithId(ctx, model.BookUpdateInput{
		Id:           bookId,
		BookSourceId: bookSourceId,
	})

	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}

	return nil, nil
}
