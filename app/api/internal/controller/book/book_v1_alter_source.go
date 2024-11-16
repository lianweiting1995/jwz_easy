package book

import (
	"context"
	"jwz_easy/app/api/internal/const/collect_web"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/model/entity"

	"jwz_easy/app/api/api/book/v1"
)

func (c *ControllerV1) AlterSource(ctx context.Context, req *v1.AlterSourceReq) (res *v1.AlterSourceRes, err error) {
	// 解析出ID
	var (
		bookId   int64
		sourceId int64
	)
	bookId, err = global.IdConfuse.Decode(req.BookId)
	if err != nil {
		return
	}
	sourceId, err = global.IdConfuse.Decode(req.SourceId)
	if err != nil {
		return
	}

	// 获取当前源的最大权重
	var beforeSource entity.BookSource
	err = dao.BookSource.Ctx(ctx).Where("book_id = ?", bookId).
		OrderDesc("weight").
		OrderDesc("updated_at").
		Fields("weight").
		Scan(&beforeSource)
	if err != nil {
		return
	}

	// 获取其他的源
	var source entity.BookSource
	err = dao.BookSource.Ctx(ctx).
		Where("book_id = ?", bookId).
		Where("collect_web_id <> ?", sourceId).
		WhereIn("collect_web_id", dao.CollectWeb.Ctx(ctx).Where("id <> ? and status = ?", sourceId, collect_web.StatusTrue).Fields("id")).
		Order("weight").
		Scan(&source)
	if err != nil {
		return
	}

	// 更新权重
	_, err = dao.BookSource.Ctx(ctx).Where("id = ?", source.Id).Update(do.BookSource{
		Weight: beforeSource.Weight + 1,
	})
	if err != nil {
		return nil, err
	}
	var id string
	id, err = global.IdConfuse.Encode(int64(source.Id))

	return &v1.AlterSourceRes{
		SourceId: id,
	}, err
}
