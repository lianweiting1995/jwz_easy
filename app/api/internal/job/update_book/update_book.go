package update_book

import (
	"encoding/json"
	"errors"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"
	err2 "jwz_easy/app/api/internal/err"
	"jwz_easy/app/api/internal/job"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

var UpdateBookJobName = "job:update_book"

type UpdateBookJob struct {
}

func (u UpdateBookJob) Exec(ctx context.Context, data []byte) error {
	var payload UpdateBookPayload
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return gerror.Cause(err)
	}

	g.Log("job").Infof(ctx, "start [update book] id is  [%d]", payload.BookId)
	_, err = service.Collect().BookInfoWithId(ctx, model.BookDataInput{
		BookId:       uint32(payload.BookId),
		CollectWebId: uint64(payload.CollectWebId),
	})
	if err != nil {
		if errors.Is(err, err2.SourceEmptyErr) {
			return nil
		}
		return gerror.Cause(err)
	}

	return gerror.Cause(err)
}

func NewIUpdateBookJob() job.IHandle {
	return UpdateBookJob{}
}

type UpdateBookPayload struct {
	BookId       uint `json:"book_id"`
	CollectWebId uint `json:"collect_web_id"`
}
