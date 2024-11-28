package collect_web_book

import (
	"encoding/json"
	"errors"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/const/collect_web"
	err2 "jwz_easy/app/api/internal/err"
	"jwz_easy/app/api/internal/job"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
)

var CollectWebBookJobName = "job:collect_web_book"

type CollectWebBookJob struct {
}

func (c CollectWebBookJob) Exec(ctx context.Context, data []byte) error {
	var payload CollectWebBookPayload
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return err
	}
	var collectWeb entity.CollectWeb
	err = service.CollectWeb().FirstCache(ctx, payload.CollectWebId, &collectWeb)
	if err != nil {
		return err
	}
	ct := model.CollectType(collectWeb.CollectType)

	var requestUrl, descUrl, chapterUrl string
	if payload.Url != "" {
		requestUrl, err = service.CollectWeb().FormatRequestUrl(ctx, model.FormatRequestInput{
			Url:          payload.Url,
			CollectWebId: payload.CollectWebId,
			CollectWeb:   &collectWeb,
		})
	}
	if payload.DescUrl != "" {
		descUrl, err = service.CollectWeb().FormatRequestUrl(ctx, model.FormatRequestInput{
			Url:          payload.DescUrl,
			CollectWebId: payload.CollectWebId,
			CollectWeb:   &collectWeb,
		})
	}
	if payload.ChapterUrl != "" {
		chapterUrl, err = service.CollectWeb().FormatRequestUrl(ctx, model.FormatRequestInput{
			Url:          payload.ChapterUrl,
			CollectWebId: payload.CollectWebId,
			CollectWeb:   &collectWeb,
		})
	}

	output, err := service.Collect().AnalysisBookData(ctx, model.AnalysisBookInput{
		CustomRules:   collectWeb.CustomRules,
		Rules:         collectWeb.Rule,
		Url:           requestUrl,
		DescUrl:       descUrl,
		ChapterUrl:    chapterUrl,
		IsProxy:       collectWeb.IsUseProxy == collect_web.IsUseProxyTrue,
		LastPageIndex: payload.LastPageIndex,
		CollectType:   ct,
	})
	if err != nil {
		if errors.Is(err, err2.CollectNotExistsErr) {
			return nil
		}
		return err
	}
	var categories []string
	for _, val := range output.Category {
		categories = append(categories, val.Name)
	}
	// 保存信息
	err = service.Book().Save(ctx, model.BookSaveInput{
		CollectWebId:  payload.CollectWebId,
		CollectUrl:    output.LastRequestUri,
		DescUrl:       descUrl,
		Name:          output.Title,
		Cover:         output.Cover,
		Body:          output.Content,
		Category:      categories,
		Author:        output.Author,
		LastUpdated:   output.LastUpdate,
		LastPageIndex: output.LastPageIndex,
		Description:   output.Desc,
		Chapters:      output.Chapters,
		Status:        &output.Status,
		FontSize:      output.FontSize,
	})

	return err
}

type CollectWebBookPayload struct {
	CollectWebId  int               `json:"collect_web_id"`
	Url           string            `json:"url"`
	LastPageIndex int               `json:"last_page_index"`
	CollectType   model.CollectType `json:"collect_type"`
	DescUrl       string            `json:"desc_url"`
	ChapterUrl    string            `json:"chapter_url"`
}

func NewICollectWebBookJob() job.IHandle {
	return CollectWebBookJob{}
}
