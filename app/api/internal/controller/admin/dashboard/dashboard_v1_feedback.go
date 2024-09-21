package dashboard

import (
	"context"
	"jwz_easy/app/api/internal/const/book_feedback"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model/entity"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/dashboard/v1"
)

func (c *ControllerV1) Feedback(ctx context.Context, req *v1.FeedbackReq) (res *v1.FeedbackRes, err error) {
	var feedback []entity.BookFeedback
	err = dao.BookFeedback.Ctx(ctx).Where("status = ?", book_feedback.StatusWait).
		OrderDesc("created_at").Limit(20).Scan(&feedback)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	result := helper.Iterate[entity.BookFeedback, v1.Feedback](feedback, func(feedback entity.BookFeedback) v1.Feedback {
		return v1.Feedback{
			ID:   int(feedback.Id),
			Desc: feedback.Content,
			Date: feedback.CreatedAt.Format(time.DateOnly),
		}
	})

	return (*v1.FeedbackRes)(&result), nil
}
