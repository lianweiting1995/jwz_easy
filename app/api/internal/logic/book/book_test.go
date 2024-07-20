package book_test

import (
	"fmt"
	"github.com/gogf/gf/v2/os/gcache"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/logic/collect"
	"jwz_easy/app/api/internal/model/entity"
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

	goFundCfg.EnableAdmin = false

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
	time.Sleep(10 * time.Second)
}

func TestSBook_List(t *testing.T) {
	//initGoFund()
	// 设置缓存
	redisCache := gcache.NewAdapterRedis(g.Redis())
	g.DB().GetCache().SetAdapter(redisCache)
	lb := book.New()
	ctx := context.TODO()
	result, err := lb.List(ctx, model.BookListInput{
		PageSize:     3,
		Page:         1,
		CategoryId:   0,
		TagId:        0,
		FilterType:   1,
		Keyword:      "",
		Type:         "update",
		AddAt:        "2024-07-10 12:00:11",
		LastUpdateAt: "2022-10-25 22:47:19",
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
		Page:     1,
		PageSize: 4,
		Type:     "rank:update",
	})

	if err != nil {
		panic(err)
	}
	for _, val := range result.Books {
		fmt.Println(val)
	}
	fmt.Printf("count is %d", result.Count)
}

func TestSBook_FormatBooks(t *testing.T) {
	initGoFund()

	ctx := context.Background()
	var books []entity.Book
	id := 141917
	err := dao.Book.Ctx(ctx).Where("id = ?", id).Scan(&books)
	if err != nil {
		panic(err)
	}
	b := book.New()
	result, err := b.FormatBooks(ctx, books)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%+v", result)

	c := collect.New()

	for _, val := range result {
		err := c.PushGoFund(ctx, model.PushGofundInput{
			BookId:   uint32(val.Id),
			BookName: val.Title,
			Author: struct {
				Id   uint
				Name string
			}{Id: val.AuthorId, Name: val.Author},
			Description: val.Description,
			Cover:       val.Cover,
			Tags:        val.Tags,
			Cates:       val.Cates,
		})
		if err != nil {
			panic(err)
		}
	}

	fmt.Println("wait insert data")
	time.Sleep(10 * time.Second)
}
