package feedback

import (
	"context"
	"jwz_easy/app/api/admin/feedback/v1"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model/entity"
)

func (c *ControllerV1) FeedbackList(ctx context.Context, req *v1.FeedbackListReq) (res *v1.FeedbackListRes, err error) {
	d := dao.BookFeedback.Ctx(ctx)

	if req.Status != 0 {
		d = d.Where("status= ?", req.Status)
	}

	count, err := d.Count()
	if err != nil {
		return nil, err
	}

	var data []entity.BookFeedback
	err = d.Page(req.Page, req.PageSize).OrderDesc("id").Scan(&data)
	if err != nil {
		return nil, err
	}

	return &v1.FeedbackListRes{
		List: helper.Iterate[entity.BookFeedback, v1.Feedback](data, func(feedback entity.BookFeedback) v1.Feedback {
			return v1.Feedback{
				ID:         feedback.Id,
				IP:         feedback.Ip,
				Content:    feedback.Content,
				HandleBack: feedback.HandleBack,
				Status:     feedback.Status,
				CreatedAt:  feedback.CreatedAt.String(),
				UpdatedAt:  feedback.UpdatedAt.String(),
			}
		}),
		Count: count,
	}, nil
}
