package book

import (
	"context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"

	"jwz_easy/app/api/api/book/v1"
)

func (c *ControllerV1) Sources(ctx context.Context, req *v1.SourcesReq) (res *v1.SourcesRes, err error) {
	bookId, err := global.IdConfuse.Decode(req.BookId)
	if err != nil {
		return
	}
	collectWebs, err := service.CollectWeb().GetShowCollectWebs(ctx)
	if err != nil {
		return
	}
	cwIds := helper.Iterate[entity.CollectWeb, uint](collectWebs, func(web entity.CollectWeb) uint {
		return web.Id
	})

	var sources []entity.BookSource
	err = dao.BookSource.Ctx(ctx).Where("book_id = ?", bookId).
		WhereIn("collect_web_id", cwIds).
		Fields("id").
		OrderDesc("id").
		Scan(&sources)
	if err != nil {
		return nil, err
	}

	result := helper.Iterate[entity.BookSource, v1.Source](sources, func(source entity.BookSource) v1.Source {
		sourceId, _ := global.IdConfuse.Encode(int64(source.Id))
		return v1.Source{
			Id: sourceId,
		}
	})

	return (*v1.SourcesRes)(&result), nil
}
