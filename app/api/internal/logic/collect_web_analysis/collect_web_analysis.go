package collect_web_analysis

import (
	"fmt"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/dao"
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

	_, err = dao.CollectWebAnalysis.Ctx(ctx).
		Where("collect_web_id = ? and date = ?", collectWeb.Id, input.Date).
		Save(do.CollectWebAnalysis{
			Date:         input.Date,
			Count:        count,
			FailedCount:  failedCount,
			CollectWebId: collectWeb.Id,
		})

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
