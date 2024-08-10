package book

import (
	"context"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) BookDownloadChapterDel(ctx context.Context, req *v1.BookDownloadChapterDelReq) (res *v1.BookDownloadChapterDelRes, err error) {
	err = service.BookChapter().DelBookChapterContent(ctx, model.DelBookChapterContentInput{
		BookId: req.BookId,
		Index:  req.Index,
	})

	return nil, gerror.Cause(err)
}
