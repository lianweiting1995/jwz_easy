package collect_category_book

import (
	"context"
	"jwz_easy/app/api/internal/job"

	"github.com/hibiken/asynq"
)

type CollectCategoryBookJob struct {
}

// collectCategoryBookUrl 采集分类书籍的链接
var collectCategoryBookUrl = ""

func (c CollectCategoryBookJob) Handle(ctx context.Context, task *asynq.Task) error {
	// TODO implement me
	panic("implement me")
}

func requestDetail() {

}

// CollectCategoryBookName 采集不同分类下的书籍
var CollectCategoryBookName = "collect_category_book"

// NewICollectCategoryBookJob schedule collect category book job
func NewICollectCategoryBookJob() job.Job {
	return CollectCategoryBookJob{}
}

type CollectCategoryBookPayload struct {
	CategorySourceId int
	CategoryId       int
	Page             int
}
