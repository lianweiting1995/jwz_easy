package book_test

import (
	"golang.org/x/net/context"
	v1 "jwz_easy/app/api/admin/book/v1"
	"jwz_easy/app/api/internal/controller/admin/book"
	"testing"
)

func TestControllerV1_BookSave(t *testing.T) {
	c := book.NewV1()
	ctx := context.Background()
	_, err := c.BookSave(ctx, &v1.BookSaveReq{
		ID: 1098726,
		BookMeta: v1.BookMeta{
			Title:       "demo",
			Description: "demo test",
			Cover:       "https://www.qishuta.org/files/article/image/103/103052/103052s.jpg",
			Author:      "一念倾城",
			IsFinish:    1,
			Tags:        []string{"demo1", "demo2"},
			CategoryId:  39,
			Source: []v1.BookSource{
				{
					Id:           2765920,
					CollectWebId: 1,
					Url:          "http://www.huanxiangji.com/book/741/",
				},
				{
					CollectWebId: 3,
					Url:          "http://www.huanxiangji.com/book/742/",
				},
			},
		},
	})
	if err != nil {
		panic(err)
	}
}
