package collect_category_book

import (
	"context"
	"encoding/json"
	"fmt"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/service"
	"time"

	"github.com/gogf/gf/v2/frame/g"

	"github.com/hibiken/asynq"
	"jwz_easy/app/api/internal/job"
	"jwz_easy/app/api/internal/model"
)

type CollectCategoryBookJob struct {
}

func (c CollectCategoryBookJob) Handle(ctx context.Context, task *asynq.Task) error {
	var payload CollectCategoryBookPayload
	err := json.Unmarshal(task.Payload(), &payload)
	if err != nil {
		return err
	}

	resp, err := service.Collect().GetBooksWithCategoryId(ctx, model.GetBooksInput{
		CategoryId: payload.CategorySourceId,
		Page:       payload.Page,
	})
	if err != nil {
		return err
	}
	var result *model.SaveBooksOutput
	if resp.Data != nil {
		result, err = service.Collect().SaveBooks(ctx, model.SaveBooksInput{
			Data:             resp.Data,
			CategoryId:       payload.CategoryId,
			CategorySourceId: payload.CategorySourceId,
		})
	}
	if err != nil {
		return err
	}

	// 定时任务的阻断以及下次采集的任务的投递
	var (
		nextPage        int
		nextCollectTime time.Duration
		cronWaitTime    time.Duration
	)
	if resp.HttpCode != 1 {
		nextCollectTime = time.Hour
		nextPage = payload.Page
		cronWaitTime = time.Hour + 30*time.Minute
	} else if result != nil && result.CreateBooksNumber == 0 {
		nextCollectTime = time.Hour
		nextPage = 0
		cronWaitTime = time.Hour + 30*time.Minute
	} else {
		nextCollectTime = 5 * time.Second
		nextPage = payload.Page + 1
		cronWaitTime = 10 * time.Minute
	}
	// 添加采集键值，限制阻断定时任务的投递
	key := fmt.Sprintf("collect_category_book:%d", payload.CategorySourceId)
	_, err = g.Redis().HSet(ctx, key, map[string]interface{}{
		"time": time.Now().Add(cronWaitTime).Unix(),
		"page": payload.Page,
	})
	if err != nil {
		return err
	}
	q := queue.NewQueue()
	// 6s后进行下一次采集
	err = q.SendDelayJob(ctx, CollectCategoryBookName, CollectCategoryBookPayload{
		CategorySourceId: payload.CategorySourceId,
		Page:             nextPage,
	}, nextCollectTime)
	if err != nil {
		return err
	}

	return err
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
