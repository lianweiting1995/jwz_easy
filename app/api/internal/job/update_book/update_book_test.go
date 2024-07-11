package update_book_test

import (
	"encoding/json"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/hibiken/asynq"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/composer/event"
	"jwz_easy/app/api/internal/conf"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/job/update_book"
	_ "jwz_easy/app/api/internal/logic"
	_ "jwz_easy/app/api/internal/packed"
	"testing"
)

func TestUpdateBookJob_Handle(t *testing.T) {
	global.Event = &event.Event{}
	global.Event.Init(conf.Listeners)

	ctx := context.TODO()
	payload := update_book.UpdateBookPayload{
		BookId: 312277,
	}
	data, _ := json.Marshal(payload)
	job := update_book.NewIUpdateBookJob()
	task := asynq.NewTask("", data)
	err := job.Handle(ctx, task)
	if err != nil {
		panic(err)
	}
}
