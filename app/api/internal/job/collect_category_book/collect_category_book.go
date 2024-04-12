package collect_category_book

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"jwz_easy/app/api/internal/composer/queue"
	"net/http"
	"net/url"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"

	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/job"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"

	"github.com/hibiken/asynq"
)

type CollectCategoryBookJob struct {
}

// collectResult 采集结果结构体
type collectResult struct {
	Msg  string        `json:"msg"`
	Code int           `json:"code"`
	Data []collectData `json:"data"`
}

type collectData struct {
	BookId       int     `json:"book_id"`
	BookFinish   int     `json:"book_finish"` // 是否完结
	BookPic      string  `json:"book_pic"`
	BookName     string  `json:"book_name"`
	BookScoreNum int     `json:"book_scoreNum"`
	BookAuthor   string  `json:"book_author"`
	BookScore    float64 `json:"book_score"`
	BookSize     int     `json:"book_size"`
	BookAddTime  string  `json:"book_addtime"`
	CategoryName string  `json:"categoryName"`
	BookDesc     string  `json:"book_desc"`
	BookSizes    float64 `json:"book_sizes"`
}

// collectCategoryBookUrl 采集分类书籍的链接
var collectCategoryBookUrl = "http://121.62.23.33:8898/api.php/Book/getList"

func (c CollectCategoryBookJob) Handle(ctx context.Context, task *asynq.Task) error {
	var payload CollectCategoryBookPayload
	err := json.Unmarshal(task.Payload(), &payload)
	if err != nil {
		return err
	}
	result, err := collectRequest(ctx, payload.CategorySourceId, payload.Page)
	if err != nil {
		return err
	}
	var insertBookCount int
	if len(result.Data) > 0 {
		insertBookCount, err = saveData(ctx, result.Data, payload.CategorySourceId)
	}

	// 定时任务的阻断以及下次采集的任务的投递
	var (
		nextPage        int
		nextCollectTime time.Duration
		cronWaitTime    time.Duration
	)
	if result.Code != 1 {
		nextCollectTime = time.Hour
		nextPage = payload.Page
		cronWaitTime = time.Hour + 30*time.Minute
	} else if insertBookCount == 0 {
		nextCollectTime = time.Hour
		nextPage = 0
		cronWaitTime = time.Hour + 30*time.Minute
	} else {
		nextCollectTime = 5 * time.Second
		nextPage = payload.Page + 1
		cronWaitTime = 10 * time.Minute
	}
	// 添加采集键值，限制阻断定时任务的投递
	key := fmt.Sprintf("collect_category_book:%d", payload.CategorySourceId)
	_, err = g.Redis().HSet(ctx, key, map[string]interface{}{
		"time": time.Now().Add(cronWaitTime).Unix(),
		"page": payload.Page,
	})
	if err != nil {
		return err
	}
	q := queue.NewQueue()
	// 6s后进行下一次采集
	err = q.SendDelayJob(ctx, CollectCategoryBookName, CollectCategoryBookPayload{
		CategorySourceId: payload.CategorySourceId,
		Page:             nextPage,
	}, nextCollectTime)
	if err != nil {
		return err
	}

	return err
}

// collectRequest 采集请求
func collectRequest(ctx context.Context, cid int, page int) (*collectResult, error) {
	proxy, err := g.Cfg().Get(ctx, "proxy.url")
	if err != nil {
		return nil, err
	}
	transport := &http.Transport{
		// 跳过 https 验证
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	if proxy.String() != "" {
		pUrl, err := url.Parse(proxy.String())
		if err != nil {
			return nil, err
		}
		transport.Proxy = http.ProxyURL(pUrl)
	}
	client := http.Client{
		Transport: transport,
		Timeout:   time.Second,
	}

	params := map[string]any{
		"action":    "category",
		"cid":       cid,
		"page":      page,
		"size":      30,
		"sort":      "allvisit",
		"status":    0,
		"page_size": 1,
	}
	paramsData, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", collectCategoryBookUrl, bytes.NewBuffer(paramsData))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	result, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var cr collectResult
	err = json.Unmarshal(result, &cr)

	return &cr, err
}

// saveData 数据保存
func saveData(ctx context.Context, collects []collectData, cid int) (int, error) {
	record, err := dao.Category.Ctx(ctx).Where("source_id = ?", cid).One()
	if err != nil {
		return 0, err
	}
	var cate entity.Category
	err = record.Struct(&cate)
	if err != nil {
		return 0, err
	}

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
		return 0, err
	}

	bookIds := []uint{}
	for _, bookVal := range bookMap {
		bookIds = append(bookIds, bookVal.bookId)
	}

	// 获取已有的书籍分类
	bookCategoryRelationRecords, err := dao.BookCategoryRelation.Ctx(ctx).WhereIn("book_id", bookIds).Where("category_id = ?", cate.Id).All()
	if err != nil {
		return 0, err
	}
	var bookCateRelation []entity.BookCategoryRelation
	err = bookCategoryRelationRecords.Structs(&bookCateRelation)
	if err != nil {
		return 0, err
	}

	bookCateIdMap := map[uint]uint{}
	for _, bookCateVal := range bookCateRelation {
		bookCateIdMap[bookCateVal.BookId] = bookCateVal.CategoryId
	}

	var insertAuthor []model.AuthorInput
	waitInsertBook := map[string]collectData{}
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

	return len(waitInsertBook), err
}

// CollectCategoryBookName 采集不同分类下的书籍
var CollectCategoryBookName = "collect_category_book"

// NewICollectCategoryBookJob schedule collect category book job
func NewICollectCategoryBookJob() job.Job {
	return CollectCategoryBookJob{}
}

type CollectCategoryBookPayload struct {
	CategorySourceId int
	CategoryId       int
	Page             int
}
