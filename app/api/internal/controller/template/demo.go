package template

import (
	"github.com/gogf/gf/v2/net/ghttp"
	"golang.org/x/net/context"
)

type DemoController struct{}

func NewDemo() *DemoController {
	return &DemoController{}
}

func (c *DemoController) Index(ctx context.Context, req *ghttp.Request) error {
	return view(ctx, req, "book/demo.html")
}
