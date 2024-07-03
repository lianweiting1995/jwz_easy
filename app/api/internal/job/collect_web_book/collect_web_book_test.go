package collect_web_book_test

import (
	"encoding/json"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/hibiken/asynq"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/job/collect_web_book"
	_ "jwz_easy/app/api/internal/logic"
	_ "jwz_easy/app/api/internal/packed"
	"testing"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
)

func TestCollectWebBookJob_Handle(t *testing.T) {
	payload := collect_web_book.CollectWebBookPayload{
		CollectWebId: 9,
		//Url:          "https://www.qishuta.org/du/141/141537/",
		Url: "https://www.shuhaiju.net/80_80678/",
	}
	data, _ := json.Marshal(payload)

	task := asynq.NewTask(collect_web_book.CollectWebBookJobName, data)
	ctx := context.Background()
	err := collect_web_book.NewICollectWebJob().Handle(ctx, task)
	if err != nil {
		panic(err)
	}
}
