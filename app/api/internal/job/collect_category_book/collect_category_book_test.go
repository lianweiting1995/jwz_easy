package collect_category_book_test

import (
	"context"
	"encoding/json"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/hibiken/asynq"
	"jwz_easy/app/api/internal/job/collect_category_book"
	_ "jwz_easy/app/api/internal/logic"
	"testing"
)

func TestCollectCategoryBookJob_Handle(t *testing.T) {
	payload := collect_category_book.CollectCategoryBookPayload{
		CategorySourceId: 40,
		Page:             4,
	}
	data, _ := json.Marshal(payload)
	task := asynq.NewTask(collect_category_book.CollectCategoryBookName, data)
	j := collect_category_book.NewICollectCategoryBookJob()
	err := j.Handle(context.TODO(), task)
	if err != nil {
		panic(err)
	}
}
