package book

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/admin/book/v1"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) BookDownloadChapter(ctx context.Context, req *v1.BookDownloadChapterReq) (res *v1.BookDownloadChapterRes, err error) {
	data, err := service.BookChapter().GetBookChapterContent(ctx, model.GetBookChapterContentInput{
		BookId: req.BookId,
		Index:  req.Index,
	})

	return &v1.BookDownloadChapterRes{
		Content: string(data),
	}, gerror.Cause(err)
}
