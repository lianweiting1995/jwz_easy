package template

import (
	"fmt"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gview"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

type BookController struct {
}

func NewTBook() *BookController {
	return &BookController{}
}

func (c *BookController) BookDetail(ctx context.Context, req *ghttp.Request) error {
	idStr := req.GetParam("id").String()
	id, err := global.IdConfuse.Decode(idStr)
	if err != nil {
		return err
	}
	output, err := service.Book().DetailWithCache(ctx, model.BookDetailInput{
		ID: int(id),
	}, false)
	fmt.Println(output)

	return view(ctx, req, "book/detail.html", gview.Params{
		"detail": "this is a content",
	})
}
