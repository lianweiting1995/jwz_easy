package collect_web_test

import (
	"fmt"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
	"testing"
)

func TestSCollectWeb_FormatRequestUrl(t *testing.T) {
	ctx := context.Background()
	s, err := service.CollectWeb().FormatRequestUrl(ctx, model.FormatRequestInput{
		Url:          "https://www.kanshula.vip/40/40564/",
		CollectWebId: 14,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(s)
}
