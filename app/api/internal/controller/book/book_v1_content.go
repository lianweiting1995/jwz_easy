package book

import (
	"context"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/api/book/v1"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) Content(ctx context.Context, req *v1.ContentReq) (res *v1.ContentRes, err error) {
	bookSourceId, err := global.IdConfuse.Decode(req.BookSourceId)
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}

	// 去获取数据
	result, err := service.Collect().ContentWithSourceId(ctx, model.CollectContentWithSourceInput{
		SourceId: int(bookSourceId),
		Index:    req.Index,
	})
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}

	var (
		last *v1.Chapter
		next *v1.Chapter
	)

	if result.LastChapter != nil {
		last = &v1.Chapter{
			Name:  result.LastChapter.Name,
			Url:   result.LastChapter.Url,
			Index: int(result.LastChapter.Index),
		}
	}

	if result.NextChapter != nil {
		next = &v1.Chapter{
			Name:  result.NextChapter.Name,
			Url:   result.NextChapter.Url,
			Index: int(result.NextChapter.Index),
		}
	}

	return &v1.ContentRes{
		Content:     string(result.Content),
		NextChapter: next,
		LastChapter: last,
		Name:        result.Name,
		Analysis: v1.Analysis{
			Count: uint(result.Count),
			Index: req.Index,
		},
	}, nil
}
