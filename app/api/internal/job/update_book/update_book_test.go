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
	"jwz_easy/app/api/internal/register"
	"testing"
	"time"
)

func TestUpdateBookJob_Batch_Handle(t *testing.T) {
	ctx := context.TODO()
	global.Event = &event.Event{}
	global.Event.Init(conf.Listeners)

	register.GofundInit(ctx)
	time.Sleep(1 * time.Second)

	for i := 316350; i < 1000000; i++ {
		payload := update_book.UpdateBookPayload{
			BookId: uint(i),
		}
		data, _ := json.Marshal(payload)
		job := update_book.NewIUpdateBookJob()
		task := asynq.NewTask(update_book.UpdateBookJobName, data)
		err := job.Handle(ctx, task)
		if err != nil {
			panic(err)
		}
	}
	time.Sleep(2 * time.Second)
}

func TestUpdateBookJob_Handle(t *testing.T) {
	ctx := context.TODO()
	global.Event = &event.Event{}
	global.Event.Init(conf.Listeners)

	register.GofundInit(ctx)

	var bookId uint = 1089460

	payload := update_book.UpdateBookPayload{
		BookId: bookId,
	}
	data, _ := json.Marshal(payload)
	job := update_book.NewIUpdateBookJob()
	task := asynq.NewTask(update_book.UpdateBookJobName, data)
	err := job.Handle(ctx, task)
	if err != nil {
		panic(err)
	}
	time.Sleep(2 * time.Second)
}
