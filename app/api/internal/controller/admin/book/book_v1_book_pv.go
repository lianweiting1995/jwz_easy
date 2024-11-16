package book

import (
	"context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model/entity"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) BookPv(ctx context.Context, req *v1.BookPvReq) (res *v1.BookPvRes, err error) {
	var logs []entity.BookLog
	err = dao.BookLog.Ctx(ctx).WhereGTE("date", req.StartDate).
		WhereLTE("date", req.EndDate).
		Where("book_id = ?", req.BookId).
		Fields("id", "pv", "hour", "date").
		OrderDesc("date").
		OrderDesc("hour").
		Scan(&logs)
	if err != nil {
		return nil, err
	}

	pvs := helper.Iterate[entity.BookLog, v1.Pv](logs, func(log entity.BookLog) v1.Pv {
		return v1.Pv{
			Pv:   log.Pv,
			Hour: log.Hour,
			Date: log.Date,
		}
	})
	res = (*v1.BookPvRes)(&pvs)

	return res, nil
}
