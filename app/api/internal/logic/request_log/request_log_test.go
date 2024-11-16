package request_log_test

import (
	"fmt"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/logic/request_log"
	"jwz_easy/app/api/internal/model"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
)

func TestSRequestLog_AnalysisLastDayWithDomain(t *testing.T) {
	s := request_log.New()
	ctx := context.Background()
	result, err := s.AnalysisLastDayWithDomain(ctx, model.AnalysisLastDayInput{
		Day: 7,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%+v", result)
}

func TestSRequestLog_AnalysisLastDayWithIp(t *testing.T) {
	s := request_log.New()
	ctx := context.Background()
	result, err := s.AnalysisLastDayWithIp(ctx, model.AnalysisLastDayInput{
		Day: 7,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%+v", result)
}
