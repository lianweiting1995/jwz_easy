package book_test

import (
	"fmt"
	"golang.org/x/net/context"
	v1 "jwz_easy/app/api/admin/book/v1"
	"jwz_easy/app/api/internal/controller/admin/book"
	"testing"
)

func TestControllerV1_BookSourceChapterDetail(t *testing.T) {
	b := book.NewV1()
	ctx := context.Background()
	resp, err := b.BookSourceChapterDetail(ctx, &v1.BookSourceChapterDetailReq{
		SourceId: 2765846,
		Index:    1,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(resp.Title, resp.Content)
}
