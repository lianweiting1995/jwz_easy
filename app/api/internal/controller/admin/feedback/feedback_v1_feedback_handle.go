package feedback

import (
	"context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model/do"

	"jwz_easy/app/api/admin/feedback/v1"
)

func (c *ControllerV1) FeedbackHandle(ctx context.Context, req *v1.FeedbackHandleReq) (res *v1.FeedbackHandleRes, err error) {
	if req.Type == 1 {
		_, err = dao.BookFeedback.Ctx(ctx).WhereIn("id", req.Ids).Delete()
	} else {
		_, err = dao.BookFeedback.Ctx(ctx).WhereIn("id", req.Ids).Update(do.BookFeedback{
			Status: req.Status,
		})
	}

	return nil, err
}
