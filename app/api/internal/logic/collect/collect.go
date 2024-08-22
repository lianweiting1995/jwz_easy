package collect

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/PuerkitoBio/goquery"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/encoding/gcharset"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	model2 "github.com/sea-team/gofound/searcher/model"
	"jwz_easy/app/api/internal/const/collect_web"
	"jwz_easy/app/api/internal/event"
	"jwz_easy/app/api/internal/helper"
	collect_web2 "jwz_easy/app/api/internal/logic/collect_web"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"

	book2 "jwz_easy/app/api/internal/const/book"
	"jwz_easy/app/api/internal/dao"
	err2 "jwz_easy/app/api/internal/err"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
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
	collectSourceUrl = "http://121.62.23.33:8898/api.php/Book/getResources"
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
	resp, code, err := requestData(ctx, http.MethodPost, collectSourceUrl, &requestParams{
		Body:    paramsData,
		Headers: getUserHeaders(),
		IsProxy: true,
	})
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

	// 获取标签
	var tags []string
	if respBookInfo.BookKeywords != "" {
		if strings.Index(respBookInfo.BookKeywords, ",") != -1 {
			tags = strings.Split(respBookInfo.BookKeywords, ",")
		} else {
			tags = strings.Split(respBookInfo.BookKeywords, " ")
		}
	}

	_, err = service.Book().SaveBook(ctx, model.SaveBookInput{
		Category: category,
		Author:   respBookInfo.BookAuthor,
		BookName: respBookInfo.BookName,
		Sources: helper.Iterate[BookResource, model.BookSource](respResources, func(resource BookResource) model.BookSource {
			return model.BookSource{
				Url:           resource.ChapterPageUrl,
				ChapterNumber: resource.SourceChapterNum,
				LastChapter:   resource.SourceLastChapter,
			}
		}),
		Domains:          domains,
		BookIntro:        respBookInfo.BookIntro,
		CollectSourceUrl: collectSourceUrl,
		Tags:             tags,
		BookFinish:       respBookInfo.BookFinish,
		DomainRules:      domainRules,
		BookSourceId:     input.BookSourceId,
		Cover:            strings.Trim(respBookInfo.BookPic, " "),
		AddTime:          respBookInfo.BookAddTime,
		BookAllVisit:     respBookInfo.BookAllVisit,
	})

	return gerror.Cause(err)
}

// PushGoFund 将数据填充到GoFund
func (s *sCollect) PushGoFund(ctx context.Context, input model.PushGofundInput) error {
	tagByte, err := json.Marshal(input.Tags)
	if err != nil {
		return gerror.Cause(err)
	}
	cateByte, err := json.Marshal(input.Cates)
	if err != nil {
		return gerror.Cause(err)
	}
	// 添加到goFund检索中
	return global.ComposerGoFund.AddIndex(ctx, "book", &model2.IndexDoc{
		Id:   input.BookId,
		Text: fmt.Sprintf("%s", input.BookName),
		Document: map[string]interface{}{
			"cover":       input.Cover,
			"desc":        input.Description,
			"tag":         string(tagByte),
			"author_id":   input.Author.Id,
			"author_name": input.Author.Name,
			"cates":       string(cateByte),
		},
	})
}

// AnalysisBookData 解析网站信息
func (s *sCollect) AnalysisBookData(ctx context.Context, input model.AnalysisBookInput) (output *model.AnalysisBookOutput, err error) {
	// 提取自定义规则
	if input.CustomRules == "" {
		return nil, gerror.Cause(errors.New("custom rule is not exists"))
	}
	var customRule model.CollectWebCustomRule
	if cr, ok := input.CustomRules.(string); ok {
		err := json.Unmarshal([]byte(cr), &customRule)
		if err != nil {
			return nil, gerror.Cause(err)
		}
	} else {
		customRule = input.CustomRules.(model.CollectWebCustomRule)
	}

	var rule model.CollectWebRule
	if r, ok := input.Rules.(string); ok {
		err := json.Unmarshal([]byte(r), &rule)
		if err != nil {
			return nil, gerror.Cause(err)
		}
	} else {
		rule = input.Rules.(model.CollectWebRule)
	}

	// 请求数据
	requestFn := func(url string) ([]byte, error) {
		content, err := getDetail(ctx, struct {
			CustomRules model.CollectWebCustomRule
			Rules       model.CollectWebRule
			IsProxy     bool
			Url         string
		}{CustomRules: customRule, Rules: rule, IsProxy: input.IsProxy, Url: url})
		if err != nil {
			return nil, gerror.Cause(err)
		}
		return []byte(*content), nil
	}

	var body []byte
	if input.Data != nil {
		body = input.Data
	} else {
		body, err = requestFn(input.Url)
		if err != nil {
			return nil, gerror.Cause(err)
		}
	}
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return nil, gerror.Cause(err)
	}

	// 处理请求链接
	handelUrlFn := func(requestUri string) (string, error) {
		// 路径处理
		var urlStr string
		if customRule.IsAllPrefix {
			urlStr = fmt.Sprintf("%s/%s", strings.TrimRight(input.Url, "/"), strings.TrimLeft(requestUri, "/"))
		} else {
			urlStr = requestUri
		}

		// 域名处理
		u1, err := url.Parse(urlStr)
		if err != nil {
			return "", gerror.Cause(err)
		}
		u2, err := url.Parse(input.Url)
		if err != nil {
			return "", gerror.Cause(err)
		}
		urlStr = fmt.Sprintf("%s://%s/%s", u2.Scheme, u2.Hostname(), strings.TrimLeft(u1.RequestURI(), "/"))

		return urlStr, nil
	}

	// 章节解析
	handleChapters := func(body []byte) ([]model.Chapter, error) {
		doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
		if err != nil {
			return nil, gerror.Cause(err)
		}
		var chapters []model.Chapter
		if customRule.Chapter.Rule != "" {
			regChapters := regexp.MustCompile(customRule.Chapter.Rule)
			chapterUrls := regChapters.FindAllStringSubmatch(string(body), -1)
			for _, val := range chapterUrls {
				l := len(val)
				if l == 0 || l < customRule.Index.Title || l < customRule.Index.Url {
					continue
				}

				urlStr, err := handelUrlFn(val[customRule.Index.Url])
				if err != nil {
					return nil, gerror.Cause(err)
				}

				chapters = append(chapters, model.Chapter{
					Name: val[customRule.Index.Title],
					Url:  urlStr,
				})
			}
		} else {
			chapterDoc := doc.Find(customRule.Chapter.Element)
			if customRule.Chapter.Parent.Element != "" {
				chapterDoc = doc.Find(customRule.Chapter.Parent.Element).Eq(customRule.Chapter.Parent.Index).
					Find(customRule.Chapter.Element)
			}
			chapterDoc.Each(func(i int, selection *goquery.Selection) {
				src, ok := selection.Attr("href")
				if ok {
					src, err = handelUrlFn(src)
					if err != nil {
						return
					}
					content := selection.Text()
					chapters = append(chapters, model.Chapter{
						Url:   src,
						Name:  content,
						Index: uint(i),
					})
				}
			})
		}

		return chapters, nil
	}

	// 最后章节所在的位置
	lastChapterIndex := 0
	lastRequestUrl := input.Url
	// 获取当前页面的章节
	chapters, err := handleChapters(body)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	// 是否开启章节分页，开始获取下一页的章节
	if customRule.Chapter.Parent.Element != "" {
		var chapterUrls []string
		// 获取节点
		doc.Find(customRule.Chapter.Page.Element).Each(func(i int, selection *goquery.Selection) {
			if val, ok := selection.Attr("value"); ok {
				chapterUrls = append(chapterUrls, val)
			}
		})
		// 获取下一页的章节数据
		nextChapterIndex := 1
		// 判断最后获取的章节是否小于当前的章节
		if input.LastPageIndex >= nextChapterIndex {
			nextChapterIndex = input.LastPageIndex + 1
		}
		if nextChapterIndex < len(chapterUrls) {
			for _, val := range chapterUrls[nextChapterIndex:] {
				requestUri, err := handelUrlFn(val)
				if err != nil {
					return nil, gerror.Cause(err)
				}
				// 当前的内容
				curContent, err := requestFn(requestUri)
				if err != nil {
					return nil, gerror.Cause(err)
				}
				// 解析章节
				curChapters, err := handleChapters(curContent)
				if err != nil {
					return nil, gerror.Cause(err)
				}
				chapters = append(chapters, curChapters...)
				lastRequestUrl = requestUri
			}
		}
		lastChapterIndex = len(chapterUrls)
	}
	// 章节去重
	if len(chapters) > 0 {
		formChapters := map[string]int{}
		var rmIndex []int
		for index, val := range chapters {
			if rmi, ok := formChapters[val.Url]; ok {
				rmIndex = append(rmIndex, rmi)
			} else {
				formChapters[val.Url] = index
			}
		}
		if len(rmIndex) > 0 {
			for _, iVal := range rmIndex {
				chapters = append(chapters[0:iVal], chapters[iVal+1:]...)
			}
		}
	}

	update, err := getUpdate(customRule, doc)
	// 获取更新时间
	if err != nil {
		return nil, gerror.Cause(err)
	}

	m := &model.AnalysisBookOutput{
		Content:        body,
		Chapters:       chapters,
		LastUpdate:     update,
		LastPageIndex:  lastChapterIndex,
		LastRequestUri: lastRequestUrl,
	}

	doc.Find("head meta").Each(func(i int, selection *goquery.Selection) {
		val, ok := selection.Attr("property")
		if !ok {
			return
		}
		content, ok := selection.Attr("content")
		if !ok {
			return
		}
		switch strings.ToLower(val) {
		case "og:novel:book_name":
			m.Title = content
		case "og:novel:author":
			m.Author = content
		case "og:novel:category":
			categories := strings.Split(content, ",")
			for _, category := range categories {
				m.Category = append(m.Category, model.Category{
					Name: category,
				})
			}
		case "og:novel:update_time":
			m.LastUpdate, _ = time.Parse(customRule.Meta.UpdateFormat, content)
		case "og:image":
			m.Cover = content
		case "og:description":
			m.Desc = content
		}
	})

	updateTime, err := getUpdate(customRule, doc)
	if err == nil {
		m.LastUpdate = updateTime
	}

	return m, nil
}

// getDetail 获取页面详情
func getDetail(ctx context.Context, input struct {
	CustomRules model.CollectWebCustomRule
	Rules       model.CollectWebRule
	IsProxy     bool
	Url         string
}) (*string, error) {

	body, code, err := toRequestWeb(ctx, input.CustomRules, input.IsProxy, input.Url)
	if err != nil {
		g.Log("collect_detail").Errorf(ctx, "Request url [%s], code is [%d], err is [%+v]", input.Url, code, err)
		return nil, gerror.Cause(err)
	}

	var res string
	if strings.ToLower(input.Rules.Encoded) == "utf-8" {
		res = string(body)
	} else {
		res, err = gcharset.ToUTF8(input.Rules.Encoded, string(body))
		if err != nil {
			return nil, gerror.Cause(err)
		}
	}

	return &res, nil
}

// Content 获取章节内容
func (s *sCollect) Content(ctx context.Context, input model.CollectContentInput) (*model.CollectContentOutput, error) {
	// 获取保存章节的路径
	chapterPathVar, err := g.Cfg().Get(ctx, "book.chapter_path")
	if err != nil {
		return nil, gerror.Cause(err)
	}
	chapterPath := chapterPathVar.String()
	if chapterPath == "" {
		return nil, gerror.New("Save book path is not exists")
	}
	chapterPath = strings.TrimRight(chapterPath, "/")
	chapterDir := fmt.Sprintf("%s/%d_%s", chapterPath, input.BookSourceId, input.BookName)
	chapterFile := fmt.Sprintf("%s/%d_%s.txt", chapterDir, input.Index, input.ChapterName)
	if _, err = os.Stat(chapterFile); err == nil && !input.ForceRefresh {
		result, err := os.ReadFile(chapterFile)
		if err != nil {
			return nil, gerror.Cause(err)
		}
		return &model.CollectContentOutput{
			Content: result,
		}, nil
	}

	result, err := s.GetContent(ctx, input)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	// 异步保存章节数据
	go func() {
		var err error
		defer func() {
			if err != nil {
				g.Log("collect_detail").Errorf(context.TODO(), "collect book detail failed!! 【%+v】", err)
			}
		}()

		mutex := sync.Mutex{}
		mutex.Lock()
		defer mutex.Unlock()

		_, err = os.Stat(chapterDir)
		if os.IsNotExist(err) {
			err = os.MkdirAll(chapterDir, 0750)
			if err != nil {
				return
			}
		}

		err = os.WriteFile(chapterFile, result, 0644)
	}()

	return &model.CollectContentOutput{
		Content: result,
	}, nil
}

func (s *sCollect) GetContent(ctx context.Context, input model.CollectContentInput) ([]byte, error) {
	// 提取自定义规则
	if input.CustomRules == "" {
		return nil, gerror.Cause(errors.New("custom rule is not exists"))
	}
	var customRule model.CollectWebCustomRule
	err := json.Unmarshal([]byte(input.CustomRules), &customRule)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	body, _, err := toRequestWeb(ctx, customRule, input.IsProxy, input.Url)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	var rule model.CollectWebRule
	err = json.Unmarshal([]byte(input.Rules), &rule)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	var data string
	if strings.ToLower(input.Rules) == "utf-8" {
		data = string(body)
	} else {
		data, err = gcharset.ToUTF8(rule.Encoded, string(body))
		if err != nil {
			return nil, gerror.Cause(err)
		}
	}

	// 使用goquery解析HTML内容
	doc, err := goquery.NewDocumentFromReader(bytes.NewBufferString(data))
	if err != nil {
		return nil, gerror.Cause(err)
	}

	result, err := doc.Find(customRule.Content.Rule).Html()
	if err != nil {
		return nil, gerror.Cause(err)
	}
	if result == "" {
		return nil, gerror.New("Not found content!!")
	}

	for _, replaceVal := range customRule.Content.Replace {
		reg, err := regexp.Compile(replaceVal.Rule)
		if err != nil {
			g.Log("collect_detail").Errorf(context.TODO(), "replace data is failed!! [%+v]", err)
			continue
		}
		result = reg.ReplaceAllString(result, replaceVal.Content)
	}

	result = strings.TrimSpace(result)

	docResult, err := goquery.NewDocumentFromReader(bytes.NewBufferString(result))
	if err != nil {
		return nil, gerror.Cause(err)
	}
	result = docResult.Text()

	// 获取下一页内容数据
	if customRule.Content.Page.Element != "" {
		if input.Content != nil {
			input.Content = append(input.Content, []byte(result)...)
			result = string(input.Content)
		} else {
			input.Content = []byte(result)
		}
		// 获取下一页的链接，并且替换
		nextSelector := doc.Find(customRule.Content.Page.Element).Eq(customRule.Content.Page.Index)
		nextVal := strings.Trim(nextSelector.Text(), " ")
		// 没有下一页，返回数据
		if nextVal != customRule.Content.Page.Value {
			return input.Content, nil
		}
		nextUrl, ok := nextSelector.Attr("href")
		if !ok {
			return nil, gerror.New("next content url is empty")
		}
		sourceParseUrl, err := url.Parse(input.Url)
		if err != nil {
			return nil, gerror.Cause(err)
		}
		nextParseUrl, err := url.Parse(nextUrl)
		if err != nil {
			return nil, gerror.Cause(err)
		}
		input.Url = fmt.Sprintf("%s://%s/%s", sourceParseUrl.Scheme, sourceParseUrl.Host, strings.TrimLeft(nextParseUrl.RequestURI(), "/"))

		return s.GetContent(ctx, input)
	}

	return []byte(result), nil
}

// ContentWithSourceId 根据资源ID获取章节信息
func (s *sCollect) ContentWithSourceId(ctx context.Context, input model.CollectContentWithSourceInput) (*model.CollectContentWithSourceOutput, error) {
	var bookSource entity.BookSource
	err := dao.BookSource.Ctx(ctx).Where("id = ?", input.SourceId).Scan(&bookSource)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	var book entity.Book
	err = dao.Book.Ctx(ctx).Cache(gdb.CacheOption{
		Name:     fmt.Sprintf("table:book:%d", bookSource.BookId),
		Duration: 10 * time.Minute,
	}).
		Where("id = ?", bookSource.BookId).
		Scan(&book)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	var collectWeb entity.CollectWeb
	err = collect_web2.New().FirstCache(ctx, int(bookSource.CollectWebId), &collectWeb)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	// 获取章节列表
	var chapters []model.Chapter
	err = json.Unmarshal([]byte(bookSource.Chapters), &chapters)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	if len(chapters) == 0 ||
		(book.IsFinish == book2.FinishLoading && bookSource.LastCollectAt.Sub(gtime.Now()) > time.Hour*24) ||
		input.IsForceRefresh {
		// 处理请求链接
		bookSourceUrl, err := s.handleRequestUrl(ctx, model.FormatRequestInput{
			Url:          bookSource.Url,
			CollectWebId: int(bookSource.CollectWebId),
		})
		if err != nil {
			return nil, gerror.Cause(err)
		}

		// 解析章节数据
		chaptersOutput, err := s.AnalysisBookData(ctx, model.AnalysisBookInput{
			Url:         bookSourceUrl,
			Rules:       collectWeb.Rule,
			CustomRules: collectWeb.CustomRules,
			IsProxy:     collectWeb.IsUseProxy == collect_web.IsUseProxyTrue,
		})

		if err != nil {
			return nil, gerror.Cause(err)
		}
		// 更新采集的数据
		_ = global.Event.Process(event.BookSourceEvent, event.BookSourcePayload{
			SourceId:      input.SourceId,
			Chapter:       chaptersOutput.Chapters,
			LastPageIndex: chaptersOutput.LastPageIndex,
			Date:          time.Now(),
			BookId:        book.Id,
			LastUpdateAt:  chaptersOutput.LastUpdate,
		}, false)

		chapters = chaptersOutput.Chapters
	}

	chapterLen := len(chapters)
	if chapterLen == 0 || input.Index > chapterLen || input.Index <= 0 {
		return nil, gerror.Cause(err2.BookChapterNotExists)
	}

	chapter := chapters[input.Index-1]
	// 处理章节请求链接
	chapterUrl, err := s.handleRequestUrl(ctx, model.FormatRequestInput{
		Url:          chapter.Url,
		CollectWebId: int(bookSource.CollectWebId),
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}

	contentOutput, err := s.Content(ctx, model.CollectContentInput{
		BookName:     book.Title,
		Rules:        collectWeb.Rule,
		CustomRules:  collectWeb.CustomRules,
		IsProxy:      collectWeb.IsUseProxy == collect_web.IsUseProxyTrue,
		Index:        uint(input.Index),
		BookSourceId: bookSource.Id,
		Url:          chapterUrl,
		ChapterName:  chapter.Name,
		ForceRefresh: input.IsForceRefresh,
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}

	var (
		lastChapter *model.Chapter
		NextChapter *model.Chapter
	)

	// 获取上一个章节
	lastIndex := input.Index - 1
	if chapterLen >= int(lastIndex) && int(lastIndex)-1 >= 0 {
		lastChapter = &model.Chapter{
			Index: uint(lastIndex),
			Name:  chapters[lastIndex-1].Name,
			Url:   chapters[lastIndex-1].Url,
		}
	}
	// 获取下一个章节
	nextIndex := input.Index + 1
	if chapterLen >= int(nextIndex) {
		NextChapter = &model.Chapter{
			Index: uint(nextIndex),
			Name:  chapters[nextIndex-1].Name,
			Url:   chapters[nextIndex-1].Url,
		}
	}

	return &model.CollectContentWithSourceOutput{
		LastChapter: lastChapter,
		NextChapter: NextChapter,
		Content:     contentOutput.Content,
		Count:       chapterLen,
		Name:        chapter.Name,
		BookId:      book.Id,
	}, nil
}

// handleRequestUrl 处理请求链接
func (s *sCollect) handleRequestUrl(ctx context.Context, input model.FormatRequestInput) (string, error) {
	return service.CollectWeb().FormatRequestUrl(ctx, input)
}

func (s *sCollect) ClientRequest(ctx context.Context, uri string, method string) ([]byte, int, error) {
	parse, err := url.Parse(uri)
	if err != nil {
		return nil, 0, err
	}

	body, code, err := clientRequest(ctx, method, uri, &requestParams{
		Headers: map[string]string{
			"User-Agent": "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36",
			"Host":       parse.Host,
			"Accept":     "*/*",
		},
		TimeOut: 6 * time.Second,
		IsProxy: true,
	})

	return body, code, err
}

func (s *sCollect) BookInfoWithId(ctx context.Context, input model.BookDataInput) (*model.BookDataOutput, error) {
	// 获取采集站列表
	var cws []entity.CollectWeb
	err := dao.CollectWeb.Ctx(ctx).Cache(gdb.CacheOption{
		Name:     "collect_web",
		Force:    false,
		Duration: 30 * time.Second,
	}).OrderDesc("weight").Scan(&cws)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	collectWebSort := ""
	for index, val := range cws {
		collectWebSort += fmt.Sprintf("when %d then %d ", val.Id, index)
	}
	collectWebSort = fmt.Sprintf("case collect_web_id %send", collectWebSort)

	// 获取源数据
	bookSourceSql := fmt.Sprintf(`select * from book_source where book_id=%d`, input.BookId)
	if input.CollectWebId != 0 {
		bookSourceSql = fmt.Sprintf("%s and collect_web_id=%d", bookSourceSql, input.CollectWebId)
	}
	bookSourceSql = fmt.Sprintf("%s order by %s", bookSourceSql, collectWebSort)

	// 获取资源数据
	var sources []entity.BookSource
	bookSourceRecord, err := g.DB().GetAll(ctx, bookSourceSql)
	if err == nil {
		err = bookSourceRecord.Structs(&sources)
	}
	if err != nil {
		return nil, gerror.Cause(err)
	}

	for i := 0; i < len(sources); i++ {
		source := sources[i]
		var err error
		source.Url, err = service.CollectWeb().FormatRequestUrl(ctx, model.FormatRequestInput{
			CollectWebId: int(source.CollectWebId),
			Url:          source.Url,
		})
		if err != nil {
			continue
		}
		result, err := s.handle(ctx, source)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				continue
			}
			g.Log("analysis_book").Errorf(ctx, "Analysis book data failed !! book id is 【%d】, source url is 【%s】, exception info =>  \n %+v", input.BookId, sources[i].Url, err)
			continue
		}
		return result, nil
	}

	return nil, err2.SourceEmptyErr
}

func (s *sCollect) handle(ctx context.Context, source entity.BookSource) (output *model.BookDataOutput, err error) {
	defer func() {
		e := recover()
		if e != nil {
			err = fmt.Errorf("%+v", e)
		}
	}()

	collectUrl := source.Url
	sourceId := source.Id

	var cw entity.CollectWeb
	err = collect_web2.New().FirstCache(ctx, int(source.CollectWebId), &cw)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	var (
		customRule model.CollectWebCustomRule
		rule       model.CollectWebRule
		data       string
		isUpdate   bool
	)

	// 提取自定义规则
	err = json.Unmarshal([]byte(cw.CustomRules), &customRule)
	if err == nil {
		err = json.Unmarshal([]byte(cw.Rule), &rule)
	}
	if err != nil {
		return nil, gerror.Cause(err)
	}

	// 距离上次更新小于一天，不用更新处理
	if (source.Content != nil || len(source.Content) != 0) && gtime.Now().Sub(source.UpdatedAt) < 24*time.Hour {
		data = string(source.Content)
	} else {
		isUpdate = true
		// 修正采集的链接
		var c *string
		// 获取数据
		c, err = getDetail(ctx, struct {
			CustomRules model.CollectWebCustomRule
			Rules       model.CollectWebRule
			IsProxy     bool
			Url         string
		}{
			CustomRules: customRule,
			Rules:       rule,
			IsProxy:     cw.IsUseProxy == collect_web.IsUseProxyTrue,
			Url:         source.Url,
		})
		if err != nil {
			// 若是存在数据，则使用旧数据
			if source.Content == nil {
				err = gerror.Cause(err)
				return
			} else {
				data = string(source.Content)
				isUpdate = false
			}
		}
		data = *c
	}

	docResult, err := goquery.NewDocumentFromReader(bytes.NewBufferString(data))
	if err != nil {
		return nil, gerror.Cause(err)
	}

	// 更新时间
	var updateDateTime time.Time
	updateDateTime, err = getUpdate(customRule, docResult)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	// 封面
	cover, ok := docResult.Find(customRule.Info.Cover.Element).Attr("src")
	if ok {
		coverUriParse, err := url.Parse(cover)
		if err != nil {
			return nil, gerror.Cause(err)
		}
		uriParse, err := url.Parse(collectUrl)
		if err != nil {
			return nil, gerror.Cause(err)
		}
		cover = fmt.Sprintf("%s://%s%s", uriParse.Scheme, uriParse.Host, coverUriParse.Path)
	}

	// 解析章节数据
	chaptersOutput, err := s.AnalysisBookData(ctx, model.AnalysisBookInput{
		Url:         source.Url,
		Rules:       rule,
		CustomRules: customRule,
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}

	chapterCount := len(chaptersOutput.Chapters)
	lastChapter := ""
	if chapterCount > 0 {
		lastChapter = chaptersOutput.Chapters[chapterCount-1].Name
	}

	// 更新源数据
	if isUpdate {
		_, err = dao.BookSource.Ctx(ctx).Where("id = ?", sourceId).Update(do.BookSource{
			Content:          []byte(data),
			LastChapterName:  lastChapter,
			LastUpdateAt:     gtime.New(chaptersOutput.LastUpdate),
			LastCollectAt:    gtime.Now(),
			ChapterNumber:    chapterCount,
			Chapters:         chaptersOutput.Chapters,
			ChapterLastIndex: chaptersOutput.LastPageIndex,
		})
	}

	output = &model.BookDataOutput{
		Body:          []byte(data),
		LastChapter:   lastChapter,
		ChapterNumber: chapterCount,
		UpdateAt:      updateDateTime,
		SourceId:      int(sourceId),
		Cover:         cover,
		Chapters:      chaptersOutput.Chapters,
		CollectWeb: model.CollectWeb{
			Id:         cw.Id,
			Name:       cw.Name,
			Domain:     cw.Domain,
			CustomRule: cw.CustomRules,
			Rule:       cw.Rule,
		},
	}

	return
}

func getUpdate(customRule model.CollectWebCustomRule, docResult *goquery.Document) (time.Time, error) {
	updateDate := findData(customRule.Info.Update, docResult)
	var (
		err error
		t   time.Time
	)
	if updateDate != "" {
		// 检测时间格式
		tArr := strings.Split(updateDate, " ")
		tCount := len(strings.Split(tArr[1], ":"))
		if tCount == 2 {
			updateDate = fmt.Sprintf("%s %s:00", tArr[0], tArr[1])
		}
		t, err = time.Parse(time.DateTime, updateDate)
	}
	return t, gerror.Cause(err)
}

func findData(info model.CustomRuleInfo, docResult *goquery.Document) string {
	if info.Element == "" {
		return ""
	}
	doc := docResult.Find(info.Element)
	if info.Index >= 0 {
		doc = doc.Eq(info.Index)
	}
	result := ""
	result = doc.Text()
	if info.Split != "" && info.SplitIndex >= 0 {
		resultSplit := strings.Split(result, info.Split)
		if info.SplitIndex < len(resultSplit) {
			result = strings.Join(resultSplit[info.SplitIndex:], info.Split)
		}
	}

	return strings.TrimSpace(result)
}
