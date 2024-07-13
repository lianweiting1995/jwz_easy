package update_book

import (
	"encoding/json"
	"errors"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/hibiken/asynq"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/const/book"
	"jwz_easy/app/api/internal/dao"
	err2 "jwz_easy/app/api/internal/err"
	"jwz_easy/app/api/internal/event"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/job"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/service"
	"time"
)

var UpdateBookJobName = "job:update_book"

type UpdateBookJob struct {
}

func (u UpdateBookJob) Handle(ctx context.Context, task *asynq.Task) error {
	var payload UpdateBookPayload
	err := json.Unmarshal(task.Payload(), &payload)
	if err != nil {
		return gerror.Cause(err)
	}

	g.Log("cron").Infof(ctx, "start [update book] id is  [%d]", payload.BookId)
	result, err := service.Collect().BookInfoWithId(ctx, model.BookDataInput{
		BookId: uint32(payload.BookId),
	})
	if err != nil {
		if errors.Is(err, err2.SourceEmptyErr) {
			return nil
		}
		return gerror.Cause(err)
	}
	isStop := book.FinishLoading
	// 判断是否停更，不再检索
	if time.Now().Sub(result.UpdateAt) > 15*24*time.Hour {
		isStop = book.FinishEnd
	}
	// 更新书籍数据
	_, err = dao.Book.Ctx(ctx).Where("id = ?", payload.BookId).Update(do.Book{
		IsFinsh:          isStop,
		LastBookSourceId: result.SourceId,
		LastUpdateAt:     gtime.New(result.UpdateAt),
		Cover:            result.Cover,
	})
	if err != nil {
		return gerror.Cause(err)
	}
	_, err = dao.BookSource.Ctx(ctx).Where("id = ?", result.SourceId).Update(do.BookSource{
		Content:       result.Body,
		LastCollectAt: gtime.Now(),
		LastUpdateAt:  gtime.New(result.UpdateAt),
	})

	if err != nil {
		return gerror.Cause(err)
	}

	// 更新goFund缓存信息
	err = global.Event.Process(context.Background(), event.BookSaveEvent, event.BookSavePayload{
		BookId: int(payload.BookId),
	}, false)

	return gerror.Cause(err)
}

func NewIUpdateBookJob() job.Job {
	return UpdateBookJob{}
}

type UpdateBookPayload struct {
	BookId uint `json:"book_id"`
}
