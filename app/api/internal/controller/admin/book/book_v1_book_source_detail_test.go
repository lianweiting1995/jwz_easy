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

func TestControllerV1_BookSourceDetail(t *testing.T) {
	con := book.NewV1()
	ctx := context.Background()
	res, err := con.BookSourceDetail(ctx, &v1.BookSourceDetailReq{
		ID: 21,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(res)
}
