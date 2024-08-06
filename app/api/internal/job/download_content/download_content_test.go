package download_content_test

import (
	"encoding/json"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/hibiken/asynq"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/job/download_content"
	_ "jwz_easy/app/api/internal/logic"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
	"testing"
)

func TestDownloadContentJob_Handle(t *testing.T) {
	ctx := context.Background()
	job := download_content.NewIDownloadContentJob()
	data, _ := json.Marshal(download_content.DownloadContentPayload{
		BookId:       1,
		Index:        0,
		Url:          "https://www.imuka.org/read/49000/1.html",
		BookTitle:    "女主们对反派的我满好感度？",
		CollectWebId: 3,
		ChapterName:  "第 1 章",
	})
	ts := asynq.NewTask(download_content.DownloadContentName, data)
	err := job.Handle(ctx, ts)
	if err != nil {
		panic(err)
	}
}

func TestDownloadContentJob_Handle2(t *testing.T) {
	ctx := context.Background()
	bookId := 1
	bookTitle := "女主们对反派的我满好感度？"

	bookInfo, err := service.Collect().BookInfoWithId(ctx, model.BookDataInput{
		BookId: uint32(bookId),
	})
	if err != nil {
		panic(err)
	}
	job := download_content.NewIDownloadContentJob()
	for index, bVal := range bookInfo.Chapters {
		data, _ := json.Marshal(download_content.DownloadContentPayload{
			BookId:       bookId,
			Index:        uint(index),
			Url:          bVal.Url,
			BookTitle:    bookTitle,
			CollectWebId: int(bookInfo.CollectWeb.Id),
			ChapterName:  bVal.Name,
		})
		ts := asynq.NewTask(download_content.DownloadContentName, data)
		err := job.Handle(ctx, ts)
		if err != nil {
			panic(err)
		}

		if index == 3 {
			return
		}
	}
}
