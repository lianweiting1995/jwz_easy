package book_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"

	v1 "jwz_easy/app/api/api/book/v1"
	"jwz_easy/app/api/internal/controller/book"
	_ "jwz_easy/app/api/internal/logic"
)

func TestControllerV1_BookDetail(t *testing.T) {
	var uid int64 = 0
	ctx := context.Background()
	ctx = context.WithValue(ctx, "uid", uid)
	req := v1.BookDetailReq{
		ID: "Njg1NzU2KkEjQLw=",
	}
	n := book.NewV1()
	result, err := n.BookDetail(ctx, &req)
	if err != nil {
		panic(err)
	}
	fmt.Println(result.FirstChapterContent)
	time.Sleep(2 * time.Second)
}
