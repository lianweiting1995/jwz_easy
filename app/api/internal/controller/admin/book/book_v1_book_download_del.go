package book

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/admin/book/v1"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) BookDownloadDel(ctx context.Context, req *v1.BookDownloadDelReq) (res *v1.BookDownloadDelRes, err error) {
	if req.BookId != 0 {
		err = service.BookChapter().CleanBookChapterContent(ctx, model.CleanBookChapterContentInput{
			BookId: req.BookId,
		})
	} else if len(req.BookIds) > 0 {
		// 批量处理
		err = helper.MultiRun(req.BookIds, 20, func(index int, t uint) error {
			return service.BookChapter().CleanBookChapterContent(ctx, model.CleanBookChapterContentInput{
				BookId: req.BookId,
			})
		})
	}

	return nil, gerror.Cause(err)
}
