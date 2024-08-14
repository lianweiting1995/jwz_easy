package book_test

import (
	"fmt"
	"github.com/gogf/gf/v2/os/gcache"
	"jwz_easy/app/api/internal/composer/event"
	"jwz_easy/app/api/internal/conf"
	"jwz_easy/app/api/internal/const/sex"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/logic/collect"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/register"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"

	"jwz_easy/app/api/internal/logic/book"
	"jwz_easy/app/api/internal/model"
)

func TestSBook_List(t *testing.T) {
	//initGoFund()
	// 设置缓存
	redisCache := gcache.NewAdapterRedis(g.Redis())
	g.DB().GetCache().SetAdapter(redisCache)
	lb := book.New()
	ctx := context.TODO()
	result, err := lb.List(ctx, model.BookListInput{
		PageSize:     13,
		Page:         1,
		CategoryId:   0,
		TagId:        0,
		FilterType:   1,
		Keyword:      "",
		Type:         "finish",
		AddAt:        "",
		LastUpdateAt: "",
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
	_, err = b.CacheRankWithNew(ctx, model.CacheRankInput{
		Sex: sex.SexBoy,
	})
	if err != nil {
		panic(err)
	}
	_, err = b.CacheRankWithNew(ctx, model.CacheRankInput{
		Sex: sex.SexGirl,
	})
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
	_, err = b.CacheRankWithFinish(ctx, model.CacheRankInput{
		Sex: sex.SexBoy,
	})
	if err != nil {
		panic(err)
	}
	_, err = b.CacheRankWithFinish(ctx, model.CacheRankInput{
		Sex: sex.SexGirl,
	})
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
	_, err = b.CacheRankWithUpdate(ctx, model.CacheRankInput{
		Sex: sex.SexBoy,
	})
	if err != nil {
		panic(err)
	}
	_, err = b.CacheRankWithUpdate(ctx, model.CacheRankInput{
		Sex: sex.SexGirl,
	})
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
	_, err = b.CacheRankWithRecommend(ctx, model.CacheRankInput{
		Sex: sex.SexBoy,
	})
	if err != nil {
		panic(err)
	}
	_, err = b.CacheRankWithRecommend(ctx, model.CacheRankInput{
		Sex: sex.SexGirl,
	})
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
	ctx := context.Background()

	global.Event = &event.Event{}
	global.Event.Init(conf.Listeners)
	register.GofundInit(ctx)
	time.Sleep(9 * time.Second)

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
