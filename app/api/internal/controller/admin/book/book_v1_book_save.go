package book

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gfile"
	"jwz_easy/app/api/admin/book/v1"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/model/entity"
)

func (c *ControllerV1) BookSave(ctx context.Context, req *v1.BookSaveReq) (res *v1.BookSaveRes, err error) {
	var book entity.Book
	err = dao.Book.Ctx(ctx).Where("id = ?", req.ID).Fields("id").Scan(&book)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	var coverPath string
	if req.Cover != "" {
		// 获取要迁移的文件
		moveFile := g.Cfg().MustGet(ctx, "file.path").String() + "/" + req.Cover
		// 获取保存图片的路径
		ext := gfile.Ext(moveFile)
		coverPath = fmt.Sprintf("%s/%08d/cover%s", g.Cfg().MustGet(ctx, "book.cover_path").String(), req.ID, ext)
		err = gfile.Copy(moveFile, coverPath)
		if err != nil {
			return nil, gerror.Cause(err)
		}
	}

	// 获取已关联的标签
	var tagRelation []entity.BookTagRelation
	err = dao.BookTagRelation.Ctx(ctx).Where("book_id = ?", req.ID).Scan(tagRelation)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Cause(err)
	}
	//alreadyTagIds := helper.Iterate[entity.BookTagRelation, uint](tagRelation, func(relation entity.BookTagRelation) uint {
	//	return relation.TagId
	//})
	//
	//// 获取当前的分类
	//var categoryRelation entity.BookCategoryRelation
	//err = dao.BookCategoryRelation.Ctx(ctx).Where("book_id = ?", req.ID).Scan(&categoryRelation)
	//if err != nil && !errors.Is(err, sql.ErrNoRows) {
	//	return nil, gerror.Cause(err)
	//}
	//alreadyCateRelationId := categoryRelation.Id
	//
	//// 获取已有的标签
	//var tags []entity.BookTag
	//err = dao.BookTag.Ctx(ctx)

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

		// 更新书籍信息
		_, err = tx.Model("book").Ctx(ctx).Where("id = ?", req.ID).Data(do.Book{
			Title:       req.Title,
			Description: req.Description,
			IsFinish:    req.IsFinish,
			CoverPath:   coverPath,
			AuthorId:    authorId,
		}).Update()

		return gerror.Cause(err)
	})

	return nil, gerror.Cause(err)
}
