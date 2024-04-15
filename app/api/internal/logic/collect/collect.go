package collect

import (
	"context"
	"encoding/json"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
)

type sCollect struct {
}

func init() {
	service.RegisterCollect(New())
}

func New() service.ICollect {
	return &sCollect{}
}

var (
	collectSourceUrl       = "http://121.62.23.33:8898/api.php/Book/getResources"
	collectCategoryBookUrl = "http://121.62.23.33:8898/api.php/Book/getList"
)

// GetBookSource 获取书籍源数据
func (s *sCollect) GetBookSource(ctx context.Context, input model.GetBookSourceInput) (*model.GetBookSourceOutput, error) {
	params := map[string]any{
		"bookId": input.BookSourceId,
	}
	paramsData, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}
	resp, _, err := requestData(ctx, "POST", collectSourceUrl, paramsData)
	if err != nil {
		return nil, err
	}

	return &model.GetBookSourceOutput{
		Data: resp,
	}, nil
}

// SaveBookSource 保存书籍源数据
func (s *sCollect) SaveBookSource(ctx context.Context, input model.SaveBookSourceInput) error {
	data := input.Data
	var bookresp *BookResp
	err := json.Unmarshal(data, &bookresp)

	return err
}

// GetBooksWithCategoryId 根据书籍ID获取书籍列表
func (s *sCollect) GetBooksWithCategoryId(ctx context.Context, input model.GetBooksInput) (*model.GetBooksOutput, error) {
	params := map[string]any{
		"action":    "category",
		"cid":       input.CategoryId,
		"page":      input.Page,
		"size":      30,
		"sort":      "allvisit",
		"status":    0,
		"page_size": 1,
	}
	paramsData, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}
	resp, code, err := requestData(ctx, "GET", collectCategoryBookUrl, paramsData)
	if err != nil {
		return nil, err
	}
	return &model.GetBooksOutput{
		Data:     resp,
		HttpCode: code,
	}, nil
}

// SaveBooks 保存书籍数据
func (s *sCollect) SaveBooks(ctx context.Context, input model.SaveBooksInput) (*model.SaveBooksOutput, error) {
	data := input.Data
	cid := input.CategorySourceId

	record, err := dao.Category.Ctx(ctx).Where("source_id = ?", cid).One()
	if err != nil {
		return nil, err
	}
	var cate entity.Category
	err = record.Struct(&cate)
	if err != nil {
		return nil, err
	}

	var resp collectCateBooksResp
	err = json.Unmarshal(data, &resp)
	if err != nil {
		return nil, err
	}
	collects := resp.Data

	authorNames := []string{}
	bookNames := []string{}

	for _, val := range collects {
		authorNames = append(authorNames, val.BookAuthor)
		bookNames = append(bookNames, val.BookName)
	}

	type (
		authorIdMapType   map[string]uint
		authorNameMapType map[uint]string
		bookIdMapStruct   struct {
			authorId uint
			bookId   uint
		}
		bookMapType map[string]bookIdMapStruct
	)

	abFn := func(authorNames []string, bookNames []string) (authorIdMap authorIdMapType, bookMap bookMapType, authorNameMap authorNameMapType, err error) {
		var authors []entity.Author
		var books []entity.Book
		authorIdMap = authorIdMapType{}
		bookMap = bookMapType{}
		authorNameMap = authorNameMapType{}
		// 获取已有的作者
		authorRecord, err := dao.Author.Ctx(ctx).WhereIn("name", authorNames).Fields("id", "name").All()
		if err == nil {
			err = authorRecord.Structs(&authors)
		}
		if err != nil {
			return
		}
		for _, authorVal := range authors {
			authorIdMap[authorVal.Name] = authorVal.Id
			authorNameMap[authorVal.Id] = authorVal.Name
		}

		// 获取已有的书籍
		bookRecords, err := dao.Book.Ctx(ctx).WhereIn("title", bookNames).Fields("id", "title", "authorId").All()
		if err == nil {
			err = bookRecords.Structs(&books)
		}
		if err != nil {
			return
		}
		for _, bookVal := range books {
			bookMap[bookVal.Title] = bookIdMapStruct{
				bookId:   bookVal.Id,
				authorId: bookVal.AuthorId,
			}
		}

		return
	}

	authorIdMap, bookMap, _, err := abFn(authorNames, bookNames)
	if err != nil {
		return nil, err
	}

	bookIds := []uint{}
	for _, bookVal := range bookMap {
		bookIds = append(bookIds, bookVal.bookId)
	}

	// 获取已有的书籍分类
	bookCategoryRelationRecords, err := dao.BookCategoryRelation.Ctx(ctx).WhereIn("book_id", bookIds).Where("category_id = ?", cate.Id).All()
	if err != nil {
		return nil, err
	}
	var bookCateRelation []entity.BookCategoryRelation
	err = bookCategoryRelationRecords.Structs(&bookCateRelation)
	if err != nil {
		return nil, err
	}

	bookCateIdMap := map[uint]uint{}
	for _, bookCateVal := range bookCateRelation {
		bookCateIdMap[bookCateVal.BookId] = bookCateVal.CategoryId
	}

	var insertAuthor []model.AuthorInput
	waitInsertBook := map[string]cateBookData{}
	waitInsertBookCategory := map[string]uint{}

	// 获取要插入的书籍和作者
	for _, val := range collects {
		var (
			curAuthorId uint
			bookMapData bookIdMapStruct
			authorOk    bool
			bookOk      bool
			bookCateOk  bool
		)

		// 判断作者是否存在
		if curAuthorId, authorOk = authorIdMap[val.BookAuthor]; !authorOk {
			insertAuthor = append(insertAuthor, model.AuthorInput{
				Name: val.BookAuthor,
			})
		}

		if bookMapData, bookOk = bookMap[val.BookName]; !bookOk || !authorOk { // 书籍或者作者不存在时，进行新增
			waitInsertBook[val.BookName] = val
			waitInsertBookCategory[val.BookName] = cate.Id
		}

		if bookOk {
			if _, bookCateOk = bookCateIdMap[bookMapData.bookId]; !bookCateOk { // 判断书籍分类是否存在
				waitInsertBookCategory[val.BookName] = cate.Id
			}
			if bookMapData.authorId != curAuthorId { // 作者不一致时，进行新增
				waitInsertBook[val.BookName] = val
				waitInsertBookCategory[val.BookName] = cate.Id
			}
		}
	}

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var err error
		if len(insertAuthor) > 0 {
			_, err = tx.Model("author").Ctx(ctx).Insert(insertAuthor)
			if err != nil {
				return err
			}
		}
		authorRecords, err := dao.Author.Ctx(ctx).WhereIn("name", authorNames).All()
		if err != nil {
			return err
		}
		var authors []entity.Author
		err = authorRecords.Structs(&authors)
		if err != nil {
			return err
		}
		authorIdMap := map[string]uint{}
		for _, authorVal := range authors {
			authorIdMap[authorVal.Name] = authorVal.Id
		}

		if len(waitInsertBook) > 0 {
			var insertBook []model.BookInput
			for bookName, collectVal := range waitInsertBook {
				authorId := authorIdMap[collectVal.BookAuthor]
				insertBook = append(insertBook, model.BookInput{
					AuthorId:      authorId,
					Title:         bookName,
					Cover:         collectVal.BookPic,
					CollectBookId: collectVal.BookId,
				})
			}
			_, err = tx.Model("book").Ctx(ctx).Insert(insertBook)
			if err != nil {
				return err
			}
		}
		var books []entity.Book
		bookRecord, err := dao.Book.Ctx(ctx).WhereIn("title", bookNames).All()
		if err != nil {
			return err
		}
		err = bookRecord.Structs(&books)
		if err != nil {
			return err
		}
		bookIdMap := map[string]uint{}
		for _, bookVal := range books {
			bookIdMap[bookVal.Title] = bookVal.Id
		}

		if len(waitInsertBookCategory) > 0 {
			var insertBookCategory []model.BookCategoryRelationInput
			for bookName, cateId := range waitInsertBookCategory {
				bookId := bookIdMap[bookName]
				insertBookCategory = append(insertBookCategory, model.BookCategoryRelationInput{
					BookId:     bookId,
					CategoryId: cateId,
				})
			}
			_, err = tx.Model("book_category_relation").Ctx(ctx).Insert(insertBookCategory)
		}

		return err
	})

	return &model.SaveBooksOutput{
		CreateBooksNumber: len(waitInsertBook),
	}, err
}
