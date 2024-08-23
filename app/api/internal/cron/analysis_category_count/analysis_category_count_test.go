package analysis_category_count_test

import (
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/cron/analysis_category_count"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	_ "jwz_easy/app/api/internal/logic"
)

func TestAnalysisCategoryCountCron_Exec(t *testing.T) {
	ctx := context.Background()

	cron := analysis_category_count.NewIAnalysisCategoryCountCron()
	err := cron.Exec(ctx)
	if err != nil {
		panic(err)
	}
}
