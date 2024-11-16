package book_test

import (
	"golang.org/x/net/context"
	v1 "jwz_easy/app/api/admin/book/v1"
	"jwz_easy/app/api/internal/controller/admin/book"
	"testing"
)

func TestControllerV1_DownloadCover(t *testing.T) {
	b := book.NewV1()
	ctx := context.Background()
	_, err := b.DownloadCover(ctx, &v1.DownloadCoverReq{
		BookId: []int{
			1098725,
			1098724,
		},
	})
	if err != nil {
		panic(err)
	}
}
