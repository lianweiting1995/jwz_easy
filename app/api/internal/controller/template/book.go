package template

import (
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gview"
	"golang.org/x/net/context"
)

type BookController struct {
}

func NewTBook() *BookController {
	return &BookController{}
}

func (c *BookController) BookDetail(ctx context.Context, req *ghttp.Request) error {
	return view(ctx, req, "book/detail.html", gview.Params{
		"detail": "this is a content",
	})
}
