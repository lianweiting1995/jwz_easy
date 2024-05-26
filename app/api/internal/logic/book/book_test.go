package book_test

import (
	"fmt"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/sea-team/gofound/global"
	"golang.org/x/net/context"

	"jwz_easy/app/api/internal/composer/gofund"
	global2 "jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/logic/book"
	"jwz_easy/app/api/internal/model"
)

func initGoFund() {
	ctx := context.TODO()
	cfg, err := g.Cfg().Get(ctx, "gofund")

	var goFundCfg global.Config
	if err == nil {
		err = cfg.Scan(&goFundCfg)
	}
	if err != nil {
		panic(err)
	}

	goFund := gofund.NewGoFund()
	goFund.Init(ctx, goFundCfg)

	var dbs []string
	cfg2, err := g.Cfg().Get(ctx, "gofund.db")
	if err == nil {
		err = cfg2.Scan(&dbs)
	}
	if err != nil {
		panic(err)
	}
	for _, dbVal := range dbs {
		if result := goFund.DBHas(ctx, dbVal); !result {
			goFund.DBCreate(ctx, dbVal)
		}
	}

	global2.ComposerGoFund = goFund
	fmt.Println("等待初始化")
	time.Sleep(3 * time.Second)
}

func TestSBook_List(t *testing.T) {
	initGoFund()
	lb := book.New()
	ctx := context.TODO()
	result, err := lb.List(ctx, model.BookListInput{
		PageSize:   3,
		Page:       1,
		CategoryId: 37,
		TagId:      30,
		Keyword:    "女孩",
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%+v\n", result)
}

func TestSBook_Detail(t *testing.T) {
	lb := book.New()
	ctx := context.TODO()
	result, err := lb.Detail(ctx, model.BookDetailInput{
		ID: 3,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%+v\n", result)
}

func TestSBook_CacheRankWithNew(t *testing.T) {
	b := book.New()
	ctx := context.Background()
	_, err := b.CacheRankWithNew(ctx, model.CacheRankInput{})
	if err != nil {
		panic(err)
	}
}

func TestSBook_CacheRankWithFinish(t *testing.T) {
	b := book.New()
	ctx := context.Background()
	_, err := b.CacheRankWithFinish(ctx, model.CacheRankInput{})
	if err != nil {
		panic(err)
	}
}

func TestSBook_CacheRankWithUpdate(t *testing.T) {
	b := book.New()
	ctx := context.Background()
	_, err := b.CacheRankWithUpdate(ctx, model.CacheRankInput{})
	if err != nil {
		panic(err)
	}
}

func TestSBook_CacheRankWithRecommend(t *testing.T) {
	b := book.New()
	ctx := context.Background()
	_, err := b.CacheRankWithRecommend(ctx, model.CacheRankInput{})
	if err != nil {
		panic(err)
	}
}

func TestSBook_RankList(t *testing.T) {
	b := book.New()
	ctx := context.Background()
	result, err := b.RankList(ctx, model.RankInput{
		Page:     2,
		PageSize: 3,
		Type:     "rank:finish",
	})

	if err != nil {
		panic(err)
	}
	for _, val := range result.Books {
		fmt.Println(val)
	}
	fmt.Printf("count is %d", result.Count)
}
