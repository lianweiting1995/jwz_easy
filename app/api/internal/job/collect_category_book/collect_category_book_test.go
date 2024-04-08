package collect_category_book_test

import (
	"context"
	"encoding/json"
	"github.com/hibiken/asynq"
	"jwz_easy/app/api/internal/job/collect_category_book"
	"testing"
)

func TestCollectCategoryBookJob_Handle(t *testing.T) {
	payload := collect_category_book.CollectCategoryBookPayload{
		CategorySourceId: 4,
		Page:             1,
	}
	data, _ := json.Marshal(payload)
	task := asynq.NewTask(collect_category_book.CollectCategoryBookName, data)
	j := collect_category_book.NewICollectCategoryBookJob()
	err := j.Handle(context.TODO(), task)
	if err != nil {
		panic(err)
	}
}
