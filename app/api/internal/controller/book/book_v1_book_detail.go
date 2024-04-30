package book

import (
	"context"
	"encoding/json"
	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/internal/const/book_log"
	"jwz_easy/app/api/internal/event"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
	"strings"
	"time"

	"jwz_easy/app/api/api/book/v1"
)

func (c *ControllerV1) BookDetail(ctx context.Context, req *v1.BookDetailReq) (res *v1.BookDetailRes, err error) {
	result, err := service.Book().Detail(ctx, model.BookDetailInput{
		ID: int(req.ID),
	})
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}
	sources := []v1.Source{}
	for _, val := range result.Sources {
		var rule v1.Rule
		if val.Rule != nil {
			_ = json.Unmarshal(val.Rule, &rule)
		}
		sources = append(sources, v1.Source{
			Url:         val.Url,
			Id:          val.Id,
			WebName:     val.WebName,
			LastChapter: val.LastChapterName,
			Rule:        rule,
		})
	}

	// 添加监听事件
	t := time.Now().Format(time.TimeOnly)
	tArr := strings.Split(t, ":")
	err = global.Event.Process(context.Background(), event.BookLogEvent, event.BookLogPayload{
		BookId:       req.ID,
		FromAnalysis: book_log.SourceLocal,
		Date:         time.Now().Format(time.DateOnly),
		Hour:         tArr[0],
	}, false)
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}

	return &v1.BookDetailRes{
		ID:      req.ID,
		Title:   result.Title,
		Desc:    result.Description,
		Icon:    result.Cover,
		Author:  result.Author,
		Sources: sources,
	}, nil
}
