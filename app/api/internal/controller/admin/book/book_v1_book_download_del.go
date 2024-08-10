package book

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/admin/book/v1"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) BookDownloadDel(ctx context.Context, req *v1.BookDownloadDelReq) (res *v1.BookDownloadDelRes, err error) {
	err = service.BookChapter().CleanBookChapterContent(ctx, model.CleanBookChapterContentInput{
		BookId: req.BookId,
	})

	return nil, gerror.Cause(err)
}
