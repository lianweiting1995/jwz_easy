package book

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/model/entity"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) BookSave(ctx context.Context, req *v1.BookSaveReq) (res *v1.BookSaveRes, err error) {
	var book entity.Book
	err = dao.Book.Ctx(ctx).Where("id = ?", req.ID).Fields("id").Scan(book)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		record, err := dao.Author.Ctx(ctx).Where("name = ?", req.Author).One()
		if err != nil {
			return gerror.Cause(err)
		}
		var authorId uint
		if record.IsEmpty() {
			id, err := tx.Model("author").Data(do.Author{
				Name: req.Author,
			}).InsertAndGetId()
			if err != nil {
				return gerror.Cause(err)
			}
			authorId = uint(id)
		} else {
			var author entity.Author
			err = record.Struct(&author)
			if err != nil {
				return gerror.Cause(err)
			}
			authorId = author.Id
		}

		_, err = tx.Model("book").Ctx(ctx).Where("id = ?", req.ID).Data(do.Book{
			Title:       req.Title,
			Description: req.Description,
			IsFinish:    req.IsFinish,
			CoverPath:   req.Cover,
			AuthorId:    authorId,
		}).Update()

		return gerror.Cause(err)
	})

	return nil, gerror.Cause(err)
}
