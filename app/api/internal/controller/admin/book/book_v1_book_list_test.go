package book_test

import (
	"fmt"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"golang.org/x/net/context"
	v1 "jwz_easy/app/api/admin/book/v1"
	"jwz_easy/app/api/internal/controller/admin/book"
	_ "jwz_easy/app/api/internal/logic"
	"testing"
)

func TestControllerV1_BookList(t *testing.T) {
	b := book.NewV1()
	ctx := context.Background()

	re, err := b.BookList(ctx, &v1.BookListReq{
		Page:     1,
		PageSize: 20,
		//Keyword:     "一叶",
		//KeywordType: "author",
		CollectWebId: 3,
	})

	if err != nil {
		panic(err)
	}
	fmt.Println(re)

}
