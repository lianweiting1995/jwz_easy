package collect_web_analysis_test

import (
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/logic/collect_web_analysis"
	"jwz_easy/app/api/internal/model"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
)

func TestSCollectWebAnalysis_SaveRequestAnalysis(t *testing.T) {
	s := collect_web_analysis.New()
	ctx := context.Background()
	err := s.SaveRequestAnalysis(ctx, model.SaveRequestAnalysisInput{
		Date:   "2024-09-12",
		Domain: "www.rmtxt.com",
	})
	if err != nil {
		panic(err)
	}
}

func TestSCollectWebAnalysis_AnalysisRequestResultWithCache(t *testing.T) {
	s := collect_web_analysis.New()
	ctx := context.Background()
	err := s.AnalysisRequestResultWithCache(ctx, model.AnalysisRequestResultInput{
		Date:   "2024-09-12",
		Domain: "www.rmtxt.com",
		Code:   404,
		Failed: "demo",
	})
	if err != nil {
		panic(err)
	}
}
