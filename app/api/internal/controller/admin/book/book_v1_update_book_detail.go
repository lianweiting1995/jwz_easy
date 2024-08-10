package book

import (
	"context"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/job/update_book"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) UpdateBookDetail(ctx context.Context, req *v1.UpdateBookDetailReq) (res *v1.UpdateBookDetailRes, err error) {
	record, err := dao.Book.Ctx(ctx).Where("id = ?", req.ID).One()
	if err == nil {
		if record.IsEmpty() {
			err = gerror.New("书籍为空")
		}
	}
	if err != nil {
		return nil, gerror.Cause(err)
	}

	// 投递更新任务
	q := queue.NewQueue()
	err = q.SendJob(ctx, update_book.UpdateBookJobName, update_book.UpdateBookPayload{
		BookId: req.ID,
	})

	return nil, gerror.Cause(err)
}
