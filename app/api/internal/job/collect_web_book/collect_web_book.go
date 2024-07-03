package collect_web_book

import (
	"encoding/json"
	"fmt"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/hibiken/asynq"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/const/collect_web"
	"jwz_easy/app/api/internal/job"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
)

var CollectWebBookJobName = "job:collect_web_book"

type CollectWebBookJob struct {
}

func (c CollectWebBookJob) Handle(ctx context.Context, task *asynq.Task) error {
	var payload CollectWebBookPayload
	err := json.Unmarshal(task.Payload(), &payload)
	if err != nil {
		return gerror.Cause(err)
	}
	var collectWeb entity.CollectWeb
	err = service.CollectWeb().FirstCache(ctx, payload.CollectWebId, &collectWeb)
	if err != nil {
		return gerror.Cause(err)
	}
	output, err := service.Collect().AnalysisBookData(ctx, model.AnalysisBookInput{
		CustomRules: collectWeb.CustomRules,
		Rules:       collectWeb.Rule,
		Url:         payload.Url,
		IsProxy:     collectWeb.IsUseProxy == collect_web.IsUseProxyTrue,
	})
	if err != nil {
		return gerror.Cause(err)
	}
	// 保存信息
	fmt.Println(output)
	return nil
}

type CollectWebBookPayload struct {
	CollectWebId int
	Url          string
}

func NewICollectWebJob() job.Job {
	return CollectWebBookJob{}
}
