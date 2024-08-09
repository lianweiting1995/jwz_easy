package collect_web_test

import (
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/logic/collect_web"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"testing"
)

func TestSCollectWeb_FormatRequestUrl(t *testing.T) {
	ctx := context.Background()
	s := collect_web.New()
	_, err := s.FormatRequestUrl(ctx, model.FormatRequestInput{
		Url:          "https://www.kanshula.vip/40/40564/",
		CollectWebId: 14,
	})
	if err != nil {
		panic(err)
	}
}

func TestSCollectWeb_FirstCache(t *testing.T) {
	ctx := context.Background()
	s := collect_web.New()
	redisCache := gcache.NewAdapterRedis(g.Redis())
	g.DB().GetCache().SetAdapter(redisCache)
	var cw entity.CollectWeb
	err := s.FirstCache(ctx, 72, &cw)
	if err != nil {
		panic(err)
	}
}
