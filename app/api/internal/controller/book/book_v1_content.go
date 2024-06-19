package book

import (
	"context"
	"errors"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/api/book/v1"
	err2 "jwz_easy/app/api/internal/err"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
	"strings"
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
		if errors.Is(err, err2.ChapterNotExists) {
			return nil, gerror.NewCode(gcode.CodeNotFound)
		}
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}

	var (
		last *v1.Chapter
		next *v1.Chapter
	)

	if result.LastChapter != nil {
		last = &v1.Chapter{
			Name:  result.LastChapter.Name,
			Index: int(result.LastChapter.Index),
		}
	}

	if result.NextChapter != nil {
		next = &v1.Chapter{
			Name:  result.NextChapter.Name,
			Index: int(result.NextChapter.Index),
		}
	}

	bookId, err := global.IdConfuse.Encode(int64(result.BookId))
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}

	return &v1.ContentRes{
		Content:     strings.Split(string(result.Content), "\n"),
		NextChapter: next,
		LastChapter: last,
		Name:        result.Name,
		Analysis: v1.Analysis{
			Count: uint(result.Count),
			Index: req.Index,
		},
		BookId: bookId,
	}, nil
}
