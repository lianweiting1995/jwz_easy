package book_test

import (
	"golang.org/x/net/context"
	v1 "jwz_easy/app/api/admin/book/v1"
	"jwz_easy/app/api/internal/controller/admin/book"
	"testing"
)

func TestControllerV1_DownloadChapter(t *testing.T) {
	c := book.ControllerV1{}
	ctx := context.TODO()
	_, err := c.DownloadChapter(ctx, &v1.DownloadChapterReq{
		BookId:   1098722,
		SourceId: 2765906,
	})
	if err != nil {
		panic(err)
	}
}
