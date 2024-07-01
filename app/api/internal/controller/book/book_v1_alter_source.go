package book

import (
	"context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/model/entity"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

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
	var maxWeight entity.BookSource
	err = dao.BookSource.Ctx(ctx).Where("book_id = ?", bookId).
		OrderDesc("weight").
		OrderDesc("updated_at").
		Fields("weight").
		Scan(&maxWeight)
	if err != nil {
		return
	}

	// 获取其他的源
	var sources []entity.BookSource
	err = dao.BookSource.Ctx(ctx).
		Where("book_id = ?", bookId).
		Where("collect_web_id <> ?", sourceId).
		Scan(&sources)

	return nil, gerror.NewCode(gcode.CodeNotImplemented)
}
