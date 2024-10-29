package feedback

import (
	"context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model/do"

	"jwz_easy/app/api/admin/feedback/v1"
)

func (c *ControllerV1) FeedbackSave(ctx context.Context, req *v1.FeedbackSaveReq) (res *v1.FeedbackSaveRes, err error) {
	_, err = dao.BookFeedback.Ctx(ctx).Where("id = ?", req.ID).Update(do.BookFeedback{
		HandleBack: req.HandleBack,
		Status:     req.Status,
	})

	return nil, err
}
