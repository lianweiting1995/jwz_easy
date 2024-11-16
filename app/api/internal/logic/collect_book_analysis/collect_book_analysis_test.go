package collect_book_analysis_test

import (
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/logic/collect_book_analysis"
	"jwz_easy/app/api/internal/model"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
)

func TestSCollectBookAnalysis_AnalysisWithCache(t *testing.T) {
	s := collect_book_analysis.New()
	ctx := context.Background()
	err := s.AnalysisWithCache(ctx, model.CollectBookAnalysisInput{
		Url:  "http://www.xbiquzw.com/98_98489/",
		Date: "2024-09-13",
	})
	if err != nil {
		panic(err)
	}
}

func TestSCollectBookAnalysis_SaveBookAnalysis(t *testing.T) {
	s := collect_book_analysis.New()
	ctx := context.Background()
	err := s.SaveBookAnalysis(ctx, model.SaveCollectBookAnalysisInput{
		Date:         "2024-09-13",
		Domain:       "www.xbiquzw.com",
		CollectWebId: 25,
	})
	if err != nil {
		panic(err)
	}
}
