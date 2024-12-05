package book_test

import (
	"fmt"
	"github.com/gogf/gf/v2/os/gctx"
	v1 "jwz_easy/app/api/admin/book/v1"
	"jwz_easy/app/api/internal/controller/admin/book"
	"testing"
)
func TestControllerV1_RequestSource(t *testing.T) {
	c := book.ControllerV1{}
	result, err := c.RequestSource(gctx.GetInitCtx(), &v1.RequestSourceReq{
		ID: 202,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
}
