package book

import (
	"context"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) BookDownloadChapterSave(ctx context.Context, req *v1.BookDownloadChapterSaveReq) (res *v1.BookDownloadChapterSaveRes, err error) {
	_, err = service.BookChapter().GetBookChapterContent(ctx, model.GetBookChapterContentInput{
		BookId: uint(req.BookId),
		Index:  req.Index,
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}

	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
