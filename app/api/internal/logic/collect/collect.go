package collect

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	model2 "github.com/sea-team/gofound/searcher/model"
	"jwz_easy/app/api/internal/composer/queue"
	book2 "jwz_easy/app/api/internal/const/book"
	"jwz_easy/app/api/internal/const/book_log"
	"jwz_easy/app/api/internal/dao"
	err2 "jwz_easy/app/api/internal/err"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/job/download_pic"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"net/url"
	"slices"
	"strings"
	"time"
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
	resp, code, err := requestData(ctx, "POST", collectSourceUrl, paramsData)
	if err != nil {
		return nil, err
	}

	return &model.GetBookSourceOutput{
		Status: code,
		Data:   resp,
	}, nil
}

// SaveBookSource 保存书籍源数据
func (s *sCollect) SaveBookSource(ctx context.Context, input model.SaveBookSourceInput) error {
	data := input.Data
	var bookrespTmp BookRespTmp
	err := json.Unmarshal(data, &bookrespTmp)
	if err != nil {
		return err
	}

	if bookrespTmp.Code == -1 {
		return err2.CollectNotExistsErr
	}
	var bookresp *BookResp
	err = json.Unmarshal(data, &bookresp)
	if err != nil {
		return err
	}
	respBookInfo := bookresp.Data.Info
	respResources := bookresp.Data.Resources

	domains := []string{}
	domainRules := map[string]struct {
		Name string
		Rule map[string]interface{}
	}{}
	// 提取多个源站数据
	for _, resourceVal := range respResources {
		urlParse, err := url.Parse(resourceVal.ChapterPageUrl)
		if err != nil {
			return err
		}
		domain := urlParse.Hostname()
		domains = append(domains, domain)
		domainRules[domain] = struct {
			Name string
			Rule map[string]interface{}
		}{
			Name: resourceVal.SourceDesc,
			Rule: map[string]interface{}{
				"chapter_page":      resourceVal.ChapterPage,
				"chapter_page_beat": resourceVal.ChapterPageBeat,
				"chapter_url":       resourceVal.ChapterUrl,
				"chapter_name":      resourceVal.ChapterName,
				"chapter_text":      resourceVal.ChapterText,
				"chapter_vip":       resourceVal.ChapterVip,
				"encoded":           resourceVal.Encoded,
			}}
	}

	// 获取图片存放路径
	picCfgVar, err := g.Cfg().Get(ctx, "server.coverPath")
	if err != nil {
		return err
	}
	saveCoverPath := picCfgVar.String()
	bookPicU, err := url.Parse(respBookInfo.BookPic)
	if err != nil {
		return err
	}
	path := bookPicU.EscapedPath()
	saveCover := saveCoverPath + path
	if index := strings.Index(saveCover, "noCover"); index != -1 {
		saveCover = ""
	}

	// 获取分类信息
	var category entity.Category
	categoryRecord, err := dao.Category.Ctx(ctx).Where("source_id", respBookInfo.BookCID).One()
	if err == nil {
		if categoryRecord.IsEmpty() {
			return errors.New("category is empty")
		}
		err = categoryRecord.Struct(&category)
	}
	if err != nil {
		return err
	}

	// 获取作者信息
	var author entity.Author
	authorRecord, err := dao.Author.Ctx(ctx).Where("name", respBookInfo.BookAuthor).One()
	if err == nil && !authorRecord.IsEmpty() {
		err = authorRecord.Struct(&author)
	}
	if err != nil {
		return err
	}

	// 获取书籍信息
	var book entity.Book
	if author.Id != 0 {
		bookRecord, err := dao.Book.Ctx(ctx).
			Where("title", respBookInfo.BookName).
			Where("author_id", author.Id).
			One()
		if err == nil && !bookRecord.IsEmpty() {
			err = bookRecord.Struct(&book)
		}
		if err != nil {
			return err
		}
	}

	// 获取源站ID
	collectWebRecord, err := dao.CollectWeb.Ctx(ctx).WhereIn("domain", domains).Fields("id", "domain").All()
	var collectWebs []entity.CollectWeb

	if err == nil && !collectWebRecord.IsEmpty() {
		err = collectWebRecord.Structs(&collectWebs)
	}
	if err != nil {
		return err
	}
	collectWebMap := map[string]uint{}
	var webSourceIds []uint
	for _, collectWebVal := range collectWebs {
		collectWebMap[collectWebVal.Domain] = collectWebVal.Id
		webSourceIds = append(webSourceIds, collectWebVal.Id)
	}

	// 获取书籍日志
	var bookLog entity.BookLog
	if book.Id != 0 {
		logRecord, err := dao.BookLog.Ctx(ctx).Where("book_id = ?", book.Id).
			Where("source = ?", book_log.SourceForeign).
			Where("analysis_url = ?", collectSourceUrl).
			One()
		if err == nil && !logRecord.IsEmpty() {
			err = logRecord.Struct(&bookLog)
		}
		if err != nil {
			return err
		}
	}

	// 书籍的标签
	keywords := []string{}
	if respBookInfo.BookKeywords != "" {
		if strings.Index(respBookInfo.BookKeywords, ",") != -1 {
			keywords = strings.Split(respBookInfo.BookKeywords, ",")
		} else {
			keywords = strings.Split(respBookInfo.BookKeywords, " ")
		}
	}

	// 获取书籍的状态
	var bookIsFinish int
	if respBookInfo.BookFinish == 1 {
		bookIsFinish = book2.FinishEnd
	} else {
		if book.Id == 0 {
			bookIsFinish = book2.FinishLoading
		} else {
			bookIsFinish = book.IsFinsh
		}
		if respBookInfo.BookFinish == 0 && bookIsFinish != book2.FinishEnd { // 判断是否断更
			for _, resource := range respResources {
				monthIndex := strings.Index(resource.SourceLastChapterUpdate, "月")
				yearIndex := strings.Index(resource.SourceLastChapterUpdate, "年")
				if monthIndex != -1 || yearIndex != -1 {
					bookIsFinish = book2.FinishBreakUpdate
				}
			}
		}
	}

	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var err error

		// 保存作者
		if author.Id == 0 {
			authorResult, err := tx.Model("author").Ctx(ctx).Data(do.Author{
				Name: respBookInfo.BookAuthor,
			}).Insert()
			var authorId int64
			if err == nil {
				authorId, err = authorResult.LastInsertId()
				author.Id = uint(authorId)
			}
			if err != nil {
				return err
			}
		}

		// 保存书籍
		if book.Id == 0 {
			var err error
			bookResult, err := tx.Model("book").Ctx(ctx).Data(do.Book{
				AuthorId:      author.Id,
				CollectBookId: input.BookSourceId,
				Title:         respBookInfo.BookName,
				Description:   respBookInfo.BookIntro,
				Cover:         saveCover,
				IsFinsh:       bookIsFinish,
				AddAt:         gtime.New(respBookInfo.BookAddTime),
				LastUpdateAt:  gtime.New(respBookInfo.BookUptime),
			}).Insert()
			if err == nil {
				bookId, err := bookResult.LastInsertId()
				if err == nil {
					book.Id = uint(bookId)
					book.IsFinsh = bookIsFinish
				}
			}
			// 添加分类关联
			if err == nil {
				_, err = tx.Model("book_category_relation").Ctx(ctx).Data(do.BookCategoryRelation{
					BookId:     book.Id,
					CategoryId: category.Id,
				}).Insert()
			}
			if err != nil {
				return err
			}
		} else {
			_, err = tx.Model("book").Ctx(ctx).Where("id", book.Id).Update(do.Book{
				LastUpdateAt: gtime.New(respBookInfo.BookUptime),
				IsFinsh:      bookIsFinish,
			})
			if err != nil {
				return err
			}
		}

		// 判断加入源站
		var insertDomain []do.CollectWeb
		for _, domain := range domains {
			if _, ok := collectWebMap[domain]; !ok {
				insertDomain = append(insertDomain, do.CollectWeb{
					Domain: domain,
					Rule:   domainRules[domain].Rule,
					Name:   domainRules[domain].Name,
				})
			}
		}
		if len(insertDomain) > 0 {
			_, err = tx.Model("collect_web").Ctx(ctx).Data(insertDomain).Insert()
			if err != nil {
				return err
			}
			collectWebRecords, err := tx.Model("collect_web").Ctx(ctx).WhereIn("domain", domains).Fields("id", "domain").All()
			if err == nil && !collectWebRecords.IsEmpty() {
				err = collectWebRecords.Structs(&collectWebs)
			}
			if err != nil {
				return err
			}
			webSourceIds = nil
			for _, collectWebVal := range collectWebs {
				collectWebMap[collectWebVal.Domain] = collectWebVal.Id
				webSourceIds = append(webSourceIds, collectWebVal.Id)
			}
		}

		// 判断加入书籍浏览日志
		if bookLog.Id != 0 {
			_, err = tx.Model("book_log").Ctx(ctx).Where("id = ?", bookLog.Id).Update(do.BookLog{
				Pv: respBookInfo.BookAllVisit,
			})
		} else {
			_, err = tx.Model("book_log").Ctx(ctx).Save(do.BookLog{
				BookId:      book.Id,
				Pv:          respBookInfo.BookAllVisit,
				Source:      book_log.SourceForeign,
				AnalysisUrl: collectSourceUrl,
			})
		}
		if err != nil {
			return err
		}

		// 新增标签
		if len(keywords) > 0 {
			tagsDo := []do.BookTag{}
			for _, tag := range keywords {
				tagsDo = append(tagsDo, do.BookTag{
					Name: tag,
				})
			}
			_, err = tx.Model("book_tag").Ctx(ctx).Save(tagsDo)
			if err != nil {
				return err
			}
			tagRecord, err := tx.Model("book_tag").Ctx(ctx).WhereIn("name", keywords).All()
			if err != nil {
				return err
			}
			var tags []entity.BookTag
			err = tagRecord.Structs(&tags)
			if err != nil {
				return err
			}
			tagsMap := map[string]uint{}
			tagIds := []uint{}
			for _, tag := range tags {
				tagsMap[tag.Name] = tag.Id
				tagIds = append(tagIds, tag.Id)
			}

			var tagsRelations []entity.BookTagRelation
			bookTagRelationRecord, err := dao.BookTagRelation.Ctx(ctx).Where("book_id = ?", book.Id).WhereIn("tag_id", tagIds).All()
			if err != nil {
				return err
			}
			err = bookTagRelationRecord.Structs(&tagsRelations)
			if err != nil {
				return err
			}
			tagRelationMap := map[uint]uint{}
			for _, tagRelationVal := range tagsRelations {
				tagRelationMap[tagRelationVal.TagId] = tagRelationVal.Id
			}

			// 添加标签关联
			var insertTagRelation []interface{}
			for _, keyword := range keywords {
				if tagId, ok := tagsMap[keyword]; ok {
					// 判断是否已经存在关联
					if _, ok := tagRelationMap[tagId]; !ok {
						insertTagRelation = append(insertTagRelation, do.BookTagRelation{
							BookId: book.Id,
							TagId:  tagId,
						})
					}
				}
			}
			if len(insertTagRelation) > 0 {
				_, err = tx.Model("book_tag_relation").Ctx(ctx).Data(insertTagRelation).Save()
				if err != nil {
					return err
				}
			}
		}

		// 判断书籍源是否存在
		bookSourceRecords, err := tx.Model("book_source").Ctx(ctx).
			Where("book_id = ?", book.Id).
			WhereIn("collect_web_id", webSourceIds).All()
		if err == nil {
			var bookSources []entity.BookSource
			err = bookSourceRecords.Structs(&bookSources)
			if err != nil {
				return err
			}
			var bookSourceUrls []string
			for _, bookSourceVal := range bookSources {
				bookSourceUrls = append(bookSourceUrls, bookSourceVal.Url)
			}
			var insertBookSource []interface{}
			// 排序
			slices.Sort[[]string, string](bookSourceUrls)
			for _, resource := range respResources {
				// 当前源不存在的话
				if _, ok := slices.BinarySearch[[]string, string](bookSourceUrls, resource.ChapterPageUrl); !ok {
					u, err := url.Parse(resource.ChapterPageUrl)
					if err != nil {
						continue
					}
					var cwId uint = 0
					if collectWebId, ok := collectWebMap[u.Hostname()]; ok {
						cwId = collectWebId
					}
					if err != nil {
						return err
					}
					insertBookSource = append(insertBookSource, do.BookSource{
						BookId:          book.Id,
						CollectWebId:    cwId,
						Url:             resource.ChapterPageUrl,
						ChapterNumber:   resource.SourceChapterNum,
						LastChapterName: resource.SourceLastChapter,
						LastCollectAt:   gtime.New(time.Now()),
					})
				}
			}
			if len(insertBookSource) > 0 {
				_, err = tx.Model("book_source").Ctx(ctx).Data(insertBookSource).Insert()
			}
		}

		return err
	})

	// 投递书籍封面采集
	if saveCover != "" && err == nil {
		q := queue.NewQueue()
		err = q.SendJob(ctx, download_pic.DownloadPicJobName, download_pic.DownloadPicPayload{
			SourcePic: respBookInfo.BookPic,
			SavePic:   saveCover,
		})
		if err != nil {
			return err
		}
	}

	// 添加到goFund检索中
	err = global.ComposerGoFund.AddIndex(ctx, "book", &model2.IndexDoc{
		Id:   uint32(book.Id),
		Text: fmt.Sprintf("%s+%s+%s", respBookInfo.BookAuthor, respBookInfo.BookName, respBookInfo.BookIntro),
		Document: map[string]interface{}{
			"cover":     saveCover,
			"tag":       keywords,
			"author_id": author.Id,
		},
	})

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
