package collect_book_analysis

import (
	"fmt"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/service"
	"net/url"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"
)

// 收集书籍的请求更新记录
// 通过触发事件，将请求记录缓存起来
// 再通过定时任务，将缓存的数据收集到数据库中
// 目前，半个小时收集一次

type sCollectBookAnalysis struct {
}

func init() {
	service.RegisterCollectBookAnalysis(New())
}

func New() service.ICollectBookAnalysis {
	return &sCollectBookAnalysis{}
}

func (s *sCollectBookAnalysis) AnalysisWithCache(ctx context.Context, input model.CollectBookAnalysisInput) error {
	domain := ""
	urlParse, err := url.Parse(input.Url)
	if err == nil {
		domain = urlParse.Hostname()
	}

	key := s.cacheKey(domain, input.Date)
	_, err = g.Redis().Incr(ctx, key)
	if err == nil {
		_, err = g.Redis().Expire(ctx, key, 3600*24*2)
	}

	return gerror.Cause(err)
}

func (s *sCollectBookAnalysis) cacheKey(domain string, date string) string {
	return fmt.Sprintf("collect_book_analysis:%s:%s", domain, date)
}

func (s *sCollectBookAnalysis) SaveBookAnalysis(ctx context.Context, input model.SaveCollectBookAnalysisInput) error {
	key := s.cacheKey(input.Domain, input.Date)
	result, err := g.Redis().Get(ctx, key)
	if err != nil {
		return gerror.Cause(err)
	}

	v, err := dao.CollectBookAnalysis.Ctx(ctx).
		Where("date = ? and collect_web_id = ?", input.Date, input.CollectWebId).Value("id")
	if err != nil {
		return gerror.Cause(err)
	}

	if v.IsEmpty() {
		_, err = dao.CollectBookAnalysis.Ctx(ctx).
			Insert(do.CollectBookAnalysis{
				CollectWebId: input.CollectWebId,
				Count:        result.Int(),
				Date:         input.Date,
			})
	} else {
		_, err = dao.CollectBookAnalysis.Ctx(ctx).
			Where("date = ? and collect_web_id = ?", input.Date, input.CollectWebId).
			Update(do.CollectBookAnalysis{
				CollectWebId: input.CollectWebId,
				Count:        result.Int(),
				Date:         input.Date,
			})
	}

	return gerror.Cause(err)
}

func (s *sCollectBookAnalysis) UpdateBookAnalysisWithDate(ctx context.Context, input model.UpdateBookAnalysisWithDateInput) (*model.UpdateBookAnalysisWithDateOutput, error) {
	var result []model.UpdateBookAnalysis
	err := dao.CollectBookAnalysis.Ctx(ctx).Where("date = ?", input.Date).
		Fields("date, sum(count) as count").
		Group("date").
		Scan(&result)

	return &model.UpdateBookAnalysisWithDateOutput{
		Analysis: result,
	}, gerror.Cause(err)
}

func (s *sCollectBookAnalysis) UpdateBookAnalysisWithDay(ctx context.Context, input model.UpdateBookAnalysisWithDayInput) (*model.UpdateBookAnalysisWithDayOutput, error) {
	dates := helper.GetLastDay(input.Day)

	var result []model.UpdateBookAnalysis
	err := dao.CollectBookAnalysis.Ctx(ctx).WhereIn("date", dates).
		Fields("date, sum(count) as count").
		Group("date").
		Scan(&result)

	return &model.UpdateBookAnalysisWithDayOutput{
		Analysis: result,
	}, gerror.Cause(err)
}
