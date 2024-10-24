package book

import (
	"context"
	"database/sql"
	"errors"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"jwz_easy/app/api/admin/book/v1"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"slices"
)

func (c *ControllerV1) BookSave(ctx context.Context, req *v1.BookSaveReq) (res *v1.BookSaveRes, err error) {
	con := &bookCon{
		BookId:   req.ID,
		BookMeta: req.BookMeta,
	}
	err = con.InitConData(ctx)
	if err != nil {
		return
	}
	err = con.HandleData(ctx)

	return
}

type bookCon struct {
	BookId uint
	v1.BookMeta
	book *entity.Book // 书籍信息

	addTags         []string // 要新增的标签
	addTagRelation  []uint   // 要新增的标签关联
	rmTagRelationId []uint   // 要删除的关联标签

	addAuthor string // 要新增的作者
	authorId  uint   // 作者ID

	addBookSource    []do.BookSource // 新增的书籍源
	rmBookSourceId   []uint          // 删除的书籍源
	updateBookSource []do.BookSource // 更新书籍源

	updateCateRelation *do.BookCategoryRelation // 更新分类关联
	addCateRelation    *do.BookCategoryRelation // 创建分类关联

	newCover string // 新的封面

	addBook do.Book // 要处理的书籍数据
}

// getConTagData 初始化操作标签的数据
func (b *bookCon) initConTagData(ctx context.Context) error {
	// 获取已有的标签
	var bookTags []entity.BookTag
	err := dao.BookTag.Ctx(ctx).WhereIn("name", b.Tags).Scan(&bookTags)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	// 获取已关联的标签
	var bookTagRelation []entity.BookTagRelation
	if b.BookId != 0 {
		err = dao.BookTagRelation.Ctx(ctx).Where("book_id = ?", b.BookId).Scan(&bookTagRelation)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
	}
	bookTagRelationIds := helper.Iterate[entity.BookTagRelation, uint](bookTagRelation, func(relation entity.BookTagRelation) uint {
		return relation.TagId
	})

	var (
		addTagRelation []uint
		addTag         []string
		rmTagRelaton   []uint
	)

	// 已存在的标签ID
	var tagId []uint
	// 获取要创建的标签
	bookTagName := helper.Iterate[entity.BookTag, string](bookTags, func(tag entity.BookTag) string {
		tagId = append(tagId, tag.Id)
		if !slices.Contains(bookTagRelationIds, tag.Id) {
			addTagRelation = append(addTagRelation, tag.Id)
		}

		return tag.Name
	})
	for _, tag := range b.Tags {
		if !slices.Contains(bookTagName, tag) {
			addTag = append(addTag, tag)
		}
	}

	for _, val := range bookTagRelation {
		if !slices.Contains(tagId, val.TagId) {
			rmTagRelaton = append(rmTagRelaton, val.TagId)
		}
	}

	b.addTags = addTag
	b.rmTagRelationId = rmTagRelaton
	b.addTagRelation = addTagRelation

	return nil
}

// initConBookSourceData 初始化要操作的源信息
func (b *bookCon) initConBookSourceData(ctx context.Context) error {
	var bookSource []entity.BookSource
	if b.BookId != 0 {
		err := dao.BookSource.Ctx(ctx).Where("book_id = ?", b.BookId).
			Fields("id", "book_id", "collect_web_id", "url").
			Scan(&bookSource)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
	}
	var (
		ids              []int
		addBookSource    []do.BookSource
		updateBookSource []do.BookSource
	)
	for _, source := range b.Source {
		if source.Id == 0 {
			addBookSource = append(addBookSource, do.BookSource{
				BookId:       b.BookId,
				CollectWebId: source.CollectWebId,
				Url:          source.Url,
				Chapters:     "[]",
			})
		} else {
			updateBookSource = append(updateBookSource, do.BookSource{
				Id:           source.Id,
				BookId:       b.BookId,
				CollectWebId: source.CollectWebId,
				Url:          source.Url,
			})
			ids = append(ids, source.Id)
		}
	}

	var rmBookSourceId []uint
	for _, source := range bookSource {
		if !slices.Contains(ids, int(source.Id)) {
			rmBookSourceId = append(rmBookSourceId, source.Id)
		}
	}

	b.rmBookSourceId = rmBookSourceId
	b.updateBookSource = updateBookSource
	b.addBookSource = addBookSource

	return nil
}

// initConAuthorData 初始化要操作的作者信息
func (b *bookCon) initConAuthorData(ctx context.Context) error {
	var author entity.Author
	err := dao.Author.Ctx(ctx).Where("name = ?", b.Author).Scan(&author)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			b.addAuthor = b.Author
		} else {
			return err
		}
	} else {
		b.authorId = author.Id
	}

	return nil
}

// initConCateData 初始化要操作的分类信息
func (b *bookCon) initConCateData(ctx context.Context) error {
	if b.BookId == 0 {
		b.addCateRelation = &do.BookCategoryRelation{
			CategoryId: b.CategoryId,
			BookId:     b.BookId,
		}
	} else {
		var cateRelation entity.BookCategoryRelation
		err := dao.BookCategoryRelation.Ctx(ctx).Where("book_id = ?", b.BookId).Scan(&cateRelation)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				b.addCateRelation = &do.BookCategoryRelation{
					CategoryId: b.CategoryId,
					BookId:     b.BookId,
				}
			} else {
				return err
			}
		} else {
			b.updateCateRelation = &do.BookCategoryRelation{
				CategoryId: b.CategoryId,
				Id:         cateRelation.Id,
			}
		}
	}

	return nil
}

// 初始化书籍信息
func (b *bookCon) initConBookData(ctx context.Context) error {
	var book *entity.Book
	b.addBook = do.Book{
		Id:          b.BookId,
		Title:       b.Title,
		AuthorId:    b.authorId,
		Description: b.Description,
		IsFinish:    b.IsFinish,
		IsShow:      b.IsShow,
		IsRecommend: b.IsRecommend,
		Cover:       b.Cover,
	}
	if b.BookId > 0 {
		err := dao.Book.Ctx(ctx).Where("id = ?", b.BookId).
			Fields("id", "title", "description", "cover", "author_id", "cover_path").
			Scan(&book)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		b.book = book
		if book.Cover != b.Cover {
			b.newCover = b.Cover
			b.addBook.CoverPath = ""
		}
	} else {
		b.newCover = b.Cover
		b.addBook.DownloadChapters = "[]"
	}

	return nil
}

// InitConData 获取要操作的数据
func (b *bookCon) InitConData(ctx context.Context) (err error) {
	err = b.initConBookData(ctx)
	if err != nil {
		return
	}
	err = b.initConAuthorData(ctx)
	if err != nil {
		return
	}
	err = b.initConBookSourceData(ctx)
	if err != nil {
		return
	}
	err = b.initConTagData(ctx)
	if err != nil {
		return
	}
	err = b.initConCateData(ctx)

	return
}

// HandleData 处理数据
func (b *bookCon) HandleData(ctx context.Context) error {
	err := g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		// 处理作者信息
		err := b.handleAuthor(tx)
		if err != nil {
			return err
		}
		// 处理书籍
		err = b.handleBook(tx)
		if err != nil {
			return err
		}
		// 处理标签
		err = b.handleTag(tx)
		if err != nil {
			return err
		}
		// 处理分类
		err = b.handleCate(tx)
		if err != nil {
			return err
		}
		// 处理数据源
		err = b.handleBookSource(tx)

		return err
	})

	// 投递队列，保存新的封面
	if b.newCover != "" {
		err = service.Book().DownloadBookCoverWithQueue(ctx, model.DownloadCoverInput{
			BookId: b.BookId,
			Cover:  b.newCover,
		})
	}

	return err
}

func (b *bookCon) handleAuthor(tx gdb.TX) error {
	// 处理作者信息
	if b.authorId == 0 {
		authorId, err := tx.Model("author").InsertAndGetId(do.Author{
			Name: b.addAuthor,
		})
		if err != nil {
			return err
		}
		b.authorId = uint(authorId)
	}

	return nil
}

func (b *bookCon) handleBook(tx gdb.TX) error {
	b.addBook.AuthorId = b.authorId
	if b.BookId == 0 {
		bookId, err := tx.Model("book").InsertAndGetId(b.addBook)
		if err != nil {
			return err
		}
		b.BookId = uint(bookId)
	} else {
		_, err := tx.Model("book").Where("id = ?", b.BookId).Update(b.addBook)
		if err != nil {
			return err
		}
	}

	return nil
}

func (b *bookCon) handleTag(tx gdb.TX) error {
	if b.addTags != nil {
		for _, val := range b.addTags {
			tagId, err := tx.Model("book_tag").InsertAndGetId(do.BookTag{
				Name: val,
			})
			if err != nil {
				return err
			}
			b.addTagRelation = append(b.addTagRelation, uint(tagId))
		}
	}
	if b.rmTagRelationId != nil {
		_, err := tx.Model("book_tag_relation").WhereIn("id", b.rmTagRelationId).Delete()
		if err != nil {
			return err
		}
	}
	if b.addTagRelation != nil {
		var tagRelation []do.BookTagRelation
		for _, val := range b.addTagRelation {
			tagRelation = append(tagRelation, do.BookTagRelation{
				BookId: b.BookId,
				TagId:  val,
			})
		}
		_, err := tx.Model("book_tag_relation").Insert(tagRelation)
		if err != nil {
			return err
		}
	}

	return nil
}

func (b *bookCon) handleCate(tx gdb.TX) error {
	var err error
	if b.addCateRelation != nil {
		b.addCateRelation.BookId = b.BookId
		_, err = tx.Model("book_category_relation").Insert(b.addCateRelation)
	} else if b.updateCateRelation != nil {
		_, err = tx.Model("book_category_relation").
			Where("id = ?", b.updateCateRelation.Id).
			Update(b.updateCateRelation)
	}

	return err
}

func (b *bookCon) handleBookSource(tx gdb.TX) error {
	var err error
	if b.addBookSource != nil {
		var bookSource []do.BookSource
		for _, val := range b.addBookSource {
			val.BookId = b.BookId
			bookSource = append(bookSource, val)
		}
		_, err = tx.Model("book_source").Insert(bookSource)
	}
	if b.updateBookSource != nil && err == nil {
		for _, val := range b.updateBookSource {
			_, err = tx.Model("book_source").Where("id = ?", val.Id).Update(val)
			if err != nil {
				return err
			}
		}
	}
	if b.rmBookSourceId != nil && err == nil {
		_, err = tx.Model("book_source").WhereIn("id", b.rmBookSourceId).Delete()
	}

	return err
}
