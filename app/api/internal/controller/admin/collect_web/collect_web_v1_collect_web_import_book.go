package collect_web

import (
	"context"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/job/collect_web_book"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/collect_web/v1"
)

func (c *ControllerV1) CollectWebImportBook(ctx context.Context, req *v1.CollectWebImportBookReq) (res *v1.CollectWebImportBookRes, err error) {
	// 导入书籍
	q := queue.NewQueue()
	for index, url := range req.Urls {
		err = q.SendDelayJob(context.Background(),
			collect_web_book.CollectWebBookJobName,
			collect_web_book.CollectWebBookPayload{
				CollectWebId: req.CollectWebId,
				Url:          url,
			},
			time.Duration(index)*time.Second)
		if err != nil {
			err = gerror.Cause(err)
			return
		}
	}

	return nil, nil
}
