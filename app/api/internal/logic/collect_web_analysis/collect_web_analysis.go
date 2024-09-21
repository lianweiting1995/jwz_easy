package collect_web_analysis

import (
	"fmt"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"net/http"
	"time"
)

type sCollectWebAnalysis struct {
}

func init() {
	service.RegisterCollectWebAnalysis(New())
}

func New() service.ICollectWebAnalysis {
	return &sCollectWebAnalysis{}
}

func (s *sCollectWebAnalysis) SaveRequestAnalysis(ctx context.Context, input model.SaveRequestAnalysisInput) error {
	var collectWeb entity.CollectWeb
	err := dao.CollectWeb.Ctx(ctx).Where("domain = ?", input.Domain).Scan(&collectWeb)
	if err != nil {
		return gerror.Cause(err)
	}

	cKey := s.cacheKey(input.Domain, input.Date)
	failedKey := s.cacheFailedKey(input.Domain, input.Date)
	countResult, err := g.Redis().Get(ctx, cKey)
	if err != nil {
		return gerror.Cause(err)
	}
	failedResult, err := g.Redis().Get(ctx, failedKey)
	if err != nil {
		return gerror.Cause(err)
	}

	count := countResult.Int()
	failedCount := failedResult.Int()

	value, err := dao.CollectWebAnalysis.Ctx(ctx).
		Where("collect_web_id = ? and date = ?", collectWeb.Id, input.Date).Value("id")
	if err != nil {
		return gerror.Cause(err)
	}

	if value.IsEmpty() {
		_, err = dao.CollectWebAnalysis.Ctx(ctx).
			Insert(do.CollectWebAnalysis{
				Date:         input.Date,
				Count:        count,
				FailedCount:  failedCount,
				CollectWebId: collectWeb.Id,
			})
	} else {
		_, err = dao.CollectWebAnalysis.Ctx(ctx).
			Where("collect_web_id = ? and date = ?", collectWeb.Id, input.Date).
			Update(do.CollectWebAnalysis{
				Date:         input.Date,
				Count:        count,
				FailedCount:  failedCount,
				CollectWebId: collectWeb.Id,
			})
	}

	return gerror.Cause(err)
}

func (s *sCollectWebAnalysis) AnalysisRequestResultWithCache(ctx context.Context, input model.AnalysisRequestResultInput) error {
	cKey := s.cacheKey(input.Domain, input.Date)
	if input.Code != http.StatusOK {
		failedKey := s.cacheFailedKey(input.Domain, input.Date)
		_, err := g.Redis().Incr(ctx, failedKey)
		if err == nil {
			_, err = g.Redis().ExpireAt(ctx, failedKey, time.Now().Add(48*time.Hour))
		}
		if err != nil {
			return gerror.Cause(err)
		}
	}
	_, err := g.Redis().Incr(ctx, cKey)
	if err == nil {
		_, err = g.Redis().ExpireAt(ctx, cKey, time.Now().Add(48*time.Hour))
	}

	return gerror.Cause(err)
}

func (s *sCollectWebAnalysis) cacheKey(domain string, date string) string {
	return fmt.Sprintf("collect_web_request:%s:%s", domain, date)
}

func (s *sCollectWebAnalysis) cacheFailedKey(domain string, date string) string {
	return fmt.Sprintf("collect_web_request:%s:%s:failed", domain, date)
}

func (s *sCollectWebAnalysis) AnalysisCollectWebWithDay(ctx context.Context, input *model.AnalysisCollectWebWithDayInput) (*model.AnalysisCollectWebWithDayOutput, error) {
	dates := helper.GetLastDay(input.Day)
	var result []model.AnalysisCollectWeb
	err := dao.CollectWebAnalysis.Ctx(ctx).
		WhereIn("date", dates).
		Group("date, collect_web_id").
		Fields("date, collect_web_id, sum(count) as count, sum(failed_count) as failed_count").
		Scan(&result)

	res := make(map[int]map[string]model.CollectWebCount)
	for _, val := range result {
		if _, ok := res[val.CollectWebId]; !ok {
			res[val.CollectWebId] = make(map[string]model.CollectWebCount)
		}
		res[val.CollectWebId][val.Date] = model.CollectWebCount{
			Count:  val.Count,
			Failed: val.FailedCount,
		}
	}

	for cwId, val := range res {
		for _, d := range dates {
			if _, ok := val[d]; !ok {
				res[cwId][d] = model.CollectWebCount{Count: 0, Failed: 0}
			}
		}
	}

	return &model.AnalysisCollectWebWithDayOutput{
		Analysis: res,
	}, gerror.Cause(err)
}
