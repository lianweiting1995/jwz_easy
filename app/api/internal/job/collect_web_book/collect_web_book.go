package collect_web_book

import (
	"encoding/json"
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
	requestUrl, err := service.CollectWeb().FormatRequestUrl(ctx, model.FormatRequestInput{
		Url:          payload.Url,
		CollectWebId: payload.CollectWebId,
		CollectWeb:   &collectWeb,
	})
	output, err := service.Collect().AnalysisBookData(ctx, model.AnalysisBookInput{
		CustomRules: collectWeb.CustomRules,
		Rules:       collectWeb.Rule,
		Url:         requestUrl,
		IsProxy:     collectWeb.IsUseProxy == collect_web.IsUseProxyTrue,
	})
	if err != nil {
		return gerror.Cause(err)
	}
	var cates []string
	for _, val := range output.Category {
		cates = append(cates, val.Name)
	}
	// 保存信息
	err = service.Book().Save(ctx, model.BookSaveInput{
		CollectWebId: payload.CollectWebId,
		CollectUrl:   payload.Url,
		Name:         output.Title,
		Cover:        output.Cover,
		Body:         output.Content,
		Category:     cates,
		Author:       output.Author,
		LastUpdated:  output.LastUpdate,
		Description:  output.Desc,
		Chapters:     output.Chapters,
	})

	return gerror.Cause(err)
}

type CollectWebBookPayload struct {
	CollectWebId int    `json:"collect_web_id"`
	Url          string `json:"url"`
}

func NewICollectWebBookJob() job.Job {
	return CollectWebBookJob{}
}
