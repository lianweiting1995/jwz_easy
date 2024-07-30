package template

import (
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/os/gview"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/const/book"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
	"strings"
	"time"
)

type BookController struct {
}

func NewTBook() *BookController {
	return &BookController{}
}

func (c *BookController) BookDetail(ctx context.Context, req *ghttp.Request) error {
	// 获取站点名称
	serverVar, err := g.Cfg().Get(ctx, "server")
	if err != nil {
		return err
	}
	cfgMap := serverVar.Map()

	idStr := req.GetRouter("id").String()
	id, err := global.IdConfuse.Decode(idStr)
	if err != nil {
		return err
	}
	output, err := service.Book().DetailWithCache(ctx, model.BookDetailInput{
		ID: int(id),
	}, false)
	if err != nil {
		return err
	}

	var cates []string
	for _, val := range output.Cates {
		cates = append(cates, val.Name)
	}

	var bookStatus string
	if output.Status == book.FinishEnd {
		bookStatus = "已完结"
	} else {
		bookStatus = "连载中"
	}

	bookUrl := fmt.Sprintf("%s/book/detail/%s", cfgMap["domain"], idStr)

	return view(ctx, req, "book/detail.html", gview.Params{
		"detail":                "this is a content",
		"web_name":              cfgMap["name"],
		"book_title":            output.Title,
		"book_category":         strings.Join(cates, ","),
		"author":                output.Author,
		"url":                   bookUrl,
		"book_status":           bookStatus,
		"book_update_time":      output.LastUpdate.Format(time.DateTime),
		"book_last_chapter":     output.LastChapter,
		"book_last_chapter_url": bookUrl,
		"dump_url":              fmt.Sprintf("%s/#/book/%s", cfgMap["domain"], idStr),
	})
}
