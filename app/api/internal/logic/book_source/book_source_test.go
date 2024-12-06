package book_source_test

import (
	"fmt"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/logic/book_source"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/os/gctx"
	"golang.org/x/net/context"
)

func TestSBookSource_GetCollectSources(t *testing.T) {
	n := book_source.New()
	result, err := n.GetCollectSources(context.TODO(), model.GetCollectSourcesInput{
		BookId: 1,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
}

func TestSBookSource_UniqueChapter(t *testing.T) {
	n := book_source.New()
	ctx := gctx.GetInitCtx()
	var source entity.BookSource
	dao.BookSource.Ctx(ctx).Where("id")
	n.UniqueChapter(ctx)
}
