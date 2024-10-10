package book

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/admin/book/v1"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) DownloadCover(ctx context.Context, req *v1.DownloadCoverReq) (res *v1.DownloadCoverRes, err error) {
	var books []entity.Book
	err = dao.Book.Ctx(ctx).WhereIn("id", req.BookId).
		Fields("cover", "id").
		Scan(&books)
	if err != nil {
		return
	}

	err = helper.MultiRun(books, 10, func(index int, t entity.Book) error {
		if t.Cover == "" {
			return gerror.New("cover is empty")
		}
		err = service.Book().DownloadBookCoverWithQueue(ctx, model.DownloadCoverInput{
			BookId: t.Id,
			Cover:  t.Cover,
		})
		return gerror.Cause(err)
	})

	return nil, gerror.Cause(err)
}
