package collect

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/encoding/gcharset"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	model2 "github.com/sea-team/gofound/searcher/model"

	event2 "jwz_easy/app/api/internal/composer/event"
	book2 "jwz_easy/app/api/internal/const/book"
	"jwz_easy/app/api/internal/const/collect_web"
	"jwz_easy/app/api/internal/dao"
	err2 "jwz_easy/app/api/internal/err"
	"jwz_easy/app/api/internal/event"
	"jwz_easy/app/api/internal/global"
	"jwz_easy/app/api/internal/helper"
	collectWeb2 "jwz_easy/app/api/internal/logic/collect_web"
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

	return err
}

// PushGoFund 将数据填充到GoFund
func (s *sCollect) PushGoFund(ctx context.Context, input model.PushGofundInput) error {
	tagByte, err := json.Marshal(input.Tags)
	if err != nil {
		return err
	}
	cateByte, err := json.Marshal(input.Cates)
	if err != nil {
		return err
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
		return nil, errors.New("custom rule is not exists")
	}
	var customRule model.CollectWebCustomRule
	if cr, ok := input.CustomRules.(string); ok {
		err := json.Unmarshal([]byte(cr), &customRule)
		if err != nil {
			return nil, err
		}
	} else {
		customRule = input.CustomRules.(model.CollectWebCustomRule)
	}
	input.CustomRules = customRule

	var rule model.CollectWebRule
	if r, ok := input.Rules.(string); ok {
		err := json.Unmarshal([]byte(r), &rule)
		if err != nil {
			return nil, err
		}
	} else {
		rule = input.Rules.(model.CollectWebRule)
	}
	input.Rules = rule

	if input.CollectType == model.CollectSeparation {
		return collectSeparation(ctx, input)
	} else { // 默认统一采集
		return collectAll(ctx, input)
	}
}

// collectAll 单一页面采集
func collectAll(ctx context.Context, input model.AnalysisBookInput) (output *model.AnalysisBookOutput, err error) {
	customRule := input.CustomRules.(model.CollectWebCustomRule)
	rule := input.Rules.(model.CollectWebRule)

	var body []byte
	if input.Body == nil {
		body, err = getDetail(ctx, detailInput{
			CustomRules: customRule,
			Rules:       rule,
			IsProxy:     input.IsProxy,
			Url:         input.Url,
			Proxy:       input.Proxy,
		})
		if err != nil {
			return nil, err
		}
	} else {
		body = input.Body
	}

	m, err := getChapters(ctx, getChaptersInput{
		Body:       body,
		Url:        input.Url,
		CustomRule: customRule,
		Rule:       rule,
		Analysis:   model.AnalysisBookOutput{},
		IsProxy:    input.IsProxy,
		Proxy:      input.Proxy,
	})
	if err != nil {
		return nil, err
	}
	analysisResult, err := getDesc(ctx, getDescInput{
		CustomRule: customRule,
		Url:        input.Url,
		Body:       body,
		Analysis:   m,
	})
	if err != nil {
		return nil, err
	}

	return &analysisResult, err
}

// collectSeparation 简介、章节拆分页面采集
func collectSeparation(ctx context.Context, input model.AnalysisBookInput) (output *model.AnalysisBookOutput, err error) {
	customRule := input.CustomRules.(model.CollectWebCustomRule)
	rule := input.Rules.(model.CollectWebRule)

	// 获取书籍信息
	descBody, err := getDetail(ctx, detailInput{
		CustomRules: customRule,
		Rules:       rule,
		IsProxy:     input.IsProxy,
		Url:         input.DescUrl,
		Proxy:       input.Proxy,
	})
	if err != nil {
		return nil, err
	}
	m, err := getDesc(ctx, getDescInput{
		CustomRule: customRule,
		Body:       descBody,
		Url:        input.DescUrl,
		Analysis:   model.AnalysisBookOutput{},
	})
	if err != nil {
		return nil, err
	}

	// 获取章节内容
	chapterBody, err := getDetail(ctx, detailInput{
		CustomRules: customRule,
		Rules:       rule,
		IsProxy:     input.IsProxy,
		Url:         input.ChapterUrl,
		Proxy:       input.Proxy,
	})
	if err != nil {
		return nil, err
	}

	if m.Author == "" || m.Title == "" {
		return nil, err2.CollectRuleException
	}

	m, err = getChapters(ctx, getChaptersInput{
		CustomRule:    customRule,
		Url:           input.ChapterUrl,
		Body:          chapterBody,
		Analysis:      m,
		Rule:          rule,
		LastPageIndex: input.LastPageIndex,
		IsProxy:       input.IsProxy,
		Proxy:         input.Proxy,
	})
	if err != nil {
		return nil, err
	}

	return &m, nil
}

// handelUrl 处理请求路径
func handelUrl(customRule model.CollectWebCustomRule, uriParse *url.URL, inputUrl, requestUri string) (string, error) {
	// 路径处理
	var urlStr string
	if customRule.IsAllPrefix {
		urlStr = fmt.Sprintf("%s/%s", strings.TrimRight(inputUrl, "/"), strings.TrimLeft(requestUri, "/"))
	} else {
		urlStr = requestUri
	}

	// 域名处理
	u1, err := url.Parse(urlStr)
	if err != nil {
		return "", err
	}
	urlStr = fmt.Sprintf("%s://%s/%s", uriParse.Scheme, uriParse.Hostname(), strings.TrimLeft(u1.RequestURI(), "/"))

	return urlStr, nil
}

type getDescInput struct {
	Url        string
	Body       []byte
	Analysis   model.AnalysisBookOutput
	CustomRule model.CollectWebCustomRule
}

// getDesc 获取简介信息
func getDesc(ctx context.Context, input getDescInput) (model.AnalysisBookOutput, error) {
	m := input.Analysis
	customRule := input.CustomRule
	uriParse, err := url.Parse(input.Url)
	if err != nil {
		return m, err
	}
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(input.Body))
	if err != nil {
		return m, err
	}

	// 获取更新时间
	update, err := getUpdate(customRule, doc)
	if err != nil {
		return m, err
	}
	m.LastUpdate = update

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
			if customRule.Meta.UpdateFormat != "" {
				m.LastUpdate, _ = time.Parse(customRule.Meta.UpdateFormat, content)
			}
		case "og:image":
			m.Cover = content
		case "og:description":
			// 开始处理替换的值
			if customRule.Meta.Description.Replace != nil && len(customRule.Meta.Description.Replace) > 0 {
				// 正则替换
				for _, rep := range customRule.Meta.Description.Replace {
					contentReg := regexp.MustCompile(rep.Reg)
					content = contentReg.ReplaceAllString(content, rep.Value)
				}
			}
			m.Desc = content
		}
	})

	// 封面
	coverDoc := doc.Find(customRule.Info.Cover.Element)
	if customRule.Info.Cover.Index >= 0 {
		coverDoc = coverDoc.Eq(customRule.Info.Cover.Index)
	}
	cover, ok := coverDoc.Attr("src")
	if ok {
		coverUriParse, err := url.Parse(cover)
		if err != nil {
			return m, err
		}
		m.Cover = fmt.Sprintf("%s://%s/%s", uriParse.Scheme, uriParse.Hostname(), strings.TrimLeft(coverUriParse.RequestURI(), "/"))
	}

	// 标题
	if m.Title == "" {
		title := findData(customRule.Info.Title, doc)
		if title != "" {
			m.Title = title
		}
	}

	// 作者
	if m.Author == "" {
		author := findData(customRule.Info.Author, doc)
		if author != "" {
			m.Author = author
		}
	}

	// 分类为空
	if m.Category == nil {
		category := findData(customRule.Info.Category, doc)
		if category != "" {
			m.Category = []model.Category{
				{
					Name: category,
				},
			}
		}
	}

	// 详情为空
	if m.Desc == "" {
		desc := findData(customRule.Info.Desc, doc)
		if desc != "" {
			m.Desc = desc
		}
	}

	// 获取书籍状态
	bookStatus := findData(customRule.Info.Status.CustomRuleInfo, doc)
	if bookStatus != "" {
		statusMap := map[string]model.CollectBookStatusType{}
		for _, val := range customRule.Info.Status.Enums {
			statusMap[val.Content] = val.Status
		}
		if s, ok := statusMap[bookStatus]; ok {
			m.Status = s
		}
	} else {
		m.Status = model.CollectBookStatusLoading
	}

	// 获取书籍的字数
	bookNum := findData(customRule.Info.FontSize, doc)
	if bookNum != "" {
		fontSize, err := strconv.Atoi(bookNum)
		if err != nil {
			return m, err
		}
		m.FontSize = fontSize
	}

	return m, nil
}

type getChaptersInput struct {
	Body          []byte
	Url           string
	CustomRule    model.CollectWebCustomRule
	Rule          model.CollectWebRule
	Analysis      model.AnalysisBookOutput
	LastPageIndex int
	IsProxy       bool
	Proxy         string
}

// getChapters 获取章节数据
func getChapters(ctx context.Context, input getChaptersInput) (model.AnalysisBookOutput, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(input.Body))
	if err != nil {
		return input.Analysis, err
	}
	uriParse, err := url.Parse(input.Url)
	if err != nil {
		return input.Analysis, err
	}
	customRule := input.CustomRule
	rule := input.Rule
	body := input.Body

	// 章节解析
	handleChapters := func(body []byte) ([]model.Chapter, error) {
		doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
		if err != nil {
			return nil, err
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

				urlStr, err := handelUrl(customRule, uriParse, input.Url, val[customRule.Index.Url])
				if err != nil {
					return nil, err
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
				content := selection.Text()
				if ok {
					if strings.Index(src, "encodeURIComponent") == -1 {
						src, err = handelUrl(customRule, uriParse, input.Url, src)
						if err != nil {
							return
						}
						chapters = append(chapters, model.Chapter{
							Url:   src,
							Name:  content,
							Index: uint(i),
							Type:  model.CollectChapterTypeContent,
						})
					}
				} else {
					chapters = append(chapters, model.Chapter{
						Name:  content,
						Index: uint(i),
						Type:  model.CollectChapterTypeTitle,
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
		return input.Analysis, err
	}
	// 是否开启章节分页，开始获取下一页的章节
	if customRule.Chapter.Parent.Element != "" {
		var chapterUrls []string
		// 获取节点
		doc.Find(customRule.Chapter.Page.Element).Each(func(i int, selection *goquery.Selection) {
			if val, ok := selection.Attr("value"); ok {
				if !slices.Contains(chapterUrls, val) {
					chapterUrls = append(chapterUrls, val)
				}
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
				requestUri, err := handelUrl(customRule, uriParse, input.Url, val)
				if err != nil {
					return input.Analysis, err
				}
				// 当前的内容
				curContent, err := getDetail(ctx, detailInput{
					CustomRules: customRule,
					Rules:       rule,
					IsProxy:     input.IsProxy,
					Url:         requestUri,
					Proxy:       input.Proxy,
				})
				if err != nil {
					return input.Analysis, err
				}
				// 解析章节
				curChapters, err := handleChapters(curContent)
				if err != nil {
					return input.Analysis, err
				}
				chapters = append(chapters, curChapters...)
				lastRequestUrl = requestUri
			}
		}
		lastChapterIndex = len(chapterUrls)
	}

	input.Analysis.LastPageIndex = lastChapterIndex
	input.Analysis.LastRequestUri = lastRequestUrl
	input.Analysis.Chapters = chapters

	return input.Analysis, nil
}

// getDetail 获取页面详情
type detailInput struct {
	CustomRules model.CollectWebCustomRule
	Rules       model.CollectWebRule
	IsProxy     bool
	Url         string
	Proxy       string
}

func getDetail(ctx context.Context, input detailInput) ([]byte, error) {
	var err error
	defer func() {
		if err != nil {
			g.Log("collect_url").Errorf(ctx, `[collect_chapters] {"uri": %s} collect failed!! \n %+v`, input.Url, err)
		} else {
			g.Log("collect_url").Infof(ctx, `[collect_chapters] {"uri": %s} collect success!!`, input.Url)
		}
	}()
	var (
		body []byte
		code int
	)
	body, code, err = toRequestWeb(ctx, reqParams{
		CR:         input.CustomRules,
		IsProxy:    input.IsProxy,
		requestUrl: input.Url,
		Proxy:      input.Proxy,
	})
	if code == http.StatusNotFound {
		return nil, err2.CollectNotExistsErr
	}
	if err != nil {
		return nil, err
	}

	var res string
	if strings.ToLower(input.Rules.Encoded) == "utf-8" {
		res = string(body)
	} else {
		res, err = gcharset.ToUTF8(input.Rules.Encoded, string(body))
		if err != nil {
			return nil, err
		}
	}

	return []byte(res), nil
}

// Content 获取章节内容
func (s *sCollect) Content(ctx context.Context, input model.CollectContentInput) (*model.CollectContentOutput, error) {
	// 获取保存章节的路径
	chapterPathVar, err := g.Cfg().Get(ctx, "book.chapter_path")
	if err != nil {
		return nil, err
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
			return nil, err
		}
		return &model.CollectContentOutput{
			Content: result,
		}, nil
	}

	result, err := s.GetContent(ctx, input)
	if err != nil {
		return nil, err
	}

	// 异步保存章节数据
	go func() {
		var err error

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
		return nil, errors.New("custom rule is not exists")
	}
	var customRule model.CollectWebCustomRule
	err := json.Unmarshal([]byte(input.CustomRules), &customRule)
	if err != nil {
		return nil, err
	}
	var rule model.CollectWebRule
	err = json.Unmarshal([]byte(input.Rules), &rule)
	if err != nil {
		return nil, err
	}

	body, err := getDetail(ctx, detailInput{
		CustomRules: customRule,
		Rules:       rule,
		IsProxy:     input.IsProxy,
		Proxy:       input.Proxy,
		Url:         input.Url,
	})
	if err != nil {
		return nil, err
	}

	// 使用goquery解析HTML内容
	doc, err := goquery.NewDocumentFromReader(bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}

	result, err := doc.Find(customRule.Content.Rule).Html()
	if err != nil {
		return nil, err
	}
	if result == "" {
		// 尝试使用正则匹配
		resultReg := regexp.MustCompile(customRule.Content.Rule)
		regResult := resultReg.Find(body)
		if len(regResult) == 0 {
			return nil, err2.CollectContentParseEmpty
		}
		err = nil
		result = string(regResult)
	}

	for _, replaceVal := range customRule.Content.Replace {
		reg, err := regexp.Compile(replaceVal.Rule)
		if err != nil {
			continue
		}
		result = reg.ReplaceAllString(result, replaceVal.Content)
	}

	// 转为文本
	docResult, err := goquery.NewDocumentFromReader(bytes.NewBufferString(result))
	if err != nil {
		return nil, err
	}
	result = docResult.Text()

	// 剔除文中存在的请求链接网址
	result = strings.ReplaceAll(result, input.Url, "")
	// 替换转义后的换行符
	result = strings.ReplaceAll(result, "\\n", "\n")
	// 去除左右空格
	resultArr := strings.Split(result, "\n")
	if len(resultArr) > 1 {
		resultArr = helper.Iterate(resultArr, func(t string) string { return strings.TrimSpace(t) })
		result = strings.Join(resultArr, "\n")
	}
	result = strings.Trim(result, "")
	result = strings.Trim(result, "\n")

	// 获取下一页内容数据，用于处理分页的数据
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
			return nil, err
		}
		nextParseUrl, err := url.Parse(nextUrl)
		if err != nil {
			return nil, err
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
		return nil, err
	}

	var book entity.Book
	err = dao.Book.Ctx(ctx).Cache(gdb.CacheOption{
		Name:     fmt.Sprintf("table:book:%d", bookSource.BookId),
		Duration: 10 * time.Minute,
	}).
		Where("id = ?", bookSource.BookId).
		Scan(&book)
	if err != nil {
		return nil, err
	}

	var collectWeb entity.CollectWeb
	err = collectWeb2.New().FirstCache(ctx, int(bookSource.CollectWebId), &collectWeb)
	if err != nil {
		return nil, err
	}

	// 获取章节列表
	var chapters []model.Chapter
	if bookSource.Chapters != "" {
		err = json.Unmarshal([]byte(bookSource.Chapters), &chapters)
		if err != nil {
			return nil, err
		}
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
			return nil, err
		}

		// 解析章节数据
		chaptersOutput, err := s.AnalysisBookData(ctx, model.AnalysisBookInput{
			Url:         bookSourceUrl,
			DescUrl:     bookSource.DescUrl,
			ChapterUrl:  bookSource.Url,
			Rules:       collectWeb.Rule,
			CustomRules: collectWeb.CustomRules,
			IsProxy:     collectWeb.IsUseProxy == collect_web.IsUseProxyTrue,
			CollectType: model.CollectType(collectWeb.CollectType),
		})

		if err != nil {
			return nil, err
		}

		chapters = service.BookSource().UniqueChapter(ctx, chapters, chaptersOutput.Chapters...)
		// 更新采集的数据
		_ = event2.NewEvent().Process(event.BookSourceEvent, event.BookSourcePayload{
			SourceId:      input.SourceId,
			Chapter:       chapters,
			LastPageIndex: chaptersOutput.LastPageIndex,
			Date:          time.Now(),
			BookId:        book.Id,
			Uri:           chaptersOutput.LastRequestUri,
			LastUpdateAt:  chaptersOutput.LastUpdate,
		}, false)
	}

	chapterLen := len(chapters)
	if chapterLen == 0 || input.Index > chapterLen || input.Index <= 0 {
		return nil, err2.BookChapterNotExists
	}

	chapter := chapters[input.Index-1]
	// 处理章节请求链接
	chapterUrl, err := s.handleRequestUrl(ctx, model.FormatRequestInput{
		Url:          chapter.Url,
		CollectWebId: int(bookSource.CollectWebId),
	})
	if err != nil {
		return nil, err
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
		return nil, err
	}

	var (
		lastChapter *model.Chapter
		NextChapter *model.Chapter
	)

	// 获取上一个章节
	lastIndex := input.Index - 1
	if chapterLen >= lastIndex && int(lastIndex)-1 >= 0 {
		lastChapter = &model.Chapter{
			Index: uint(lastIndex),
			Name:  chapters[lastIndex-1].Name,
			Url:   chapters[lastIndex-1].Url,
		}
	}
	// 获取下一个章节
	nextIndex := input.Index + 1
	if chapterLen >= nextIndex {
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
		return nil, err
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
	if input.BookSourceId != 0 {
		// 指定某个源
		bookSourceSql = fmt.Sprintf(`%s and id=%d`, bookSourceSql, input.BookSourceId)
	} else {
		// 按照指定的源进行排序
		bookSourceSql = fmt.Sprintf("%s order by %s", bookSourceSql, collectWebSort)
	}

	// 获取资源数据
	var sources []entity.BookSource
	bookSourceRecord, err := g.DB().GetAll(ctx, bookSourceSql)
	if err == nil {
		err = bookSourceRecord.Structs(&sources)
	}
	if err != nil {
		return nil, err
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

	var cw entity.CollectWeb
	err = collectWeb2.New().FirstCache(ctx, int(source.CollectWebId), &cw)
	if err != nil {
		return nil, err
	}

	// 提取自定义规则
	var customRule model.CollectWebCustomRule
	err = json.Unmarshal([]byte(cw.CustomRules), &customRule)
	if err != nil {
		return nil, err
	}
	var rule model.CollectWebRule
	err = json.Unmarshal([]byte(cw.Rule), &rule)
	if err != nil {
		return nil, err
	}

	// 获取已有的章节
	var chapters []model.Chapter
	if source.Chapters != "" {
		err = json.Unmarshal([]byte(source.Chapters), &chapters)
		if err != nil {
			return nil, err
		}
	}

	// 解析章节数据
	chaptersOutput, err := s.AnalysisBookData(ctx, model.AnalysisBookInput{
		Url:           source.Url,
		DescUrl:       source.DescUrl,
		ChapterUrl:    source.Url,
		Rules:         rule,
		CustomRules:   customRule,
		IsProxy:       cw.IsUseProxy == collect_web.IsUseProxyTrue,
		LastPageIndex: source.ChapterLastIndex,
		CollectType:   model.CollectType(cw.CollectType),
	})
	if err != nil {
		return nil, err
	}

	// 排重
	chapters = service.BookSource().UniqueChapter(ctx, chapters, chaptersOutput.Chapters...)

	err = event2.NewEvent().Process(event.BookSourceEvent, event.BookSourcePayload{
		SourceId:      int(source.Id),
		Chapter:       chapters,
		LastPageIndex: chaptersOutput.LastPageIndex,
		Date:          time.Now(),
		BookId:        source.BookId,
		Uri:           chaptersOutput.LastRequestUri,
		LastUpdateAt:  chaptersOutput.LastUpdate,
		Cover:         chaptersOutput.Cover,
	}, false)
	if err != nil {
		return nil, err
	}

	chapterLen := len(chapters)
	lastChapter := chapters[chapterLen-1].Name

	output = &model.BookDataOutput{
		LastChapter:   lastChapter,
		ChapterNumber: chapterLen,
		UpdateAt:      chaptersOutput.LastUpdate,
		SourceId:      int(source.Id),
		Cover:         chaptersOutput.Cover,
		Chapters:      chapters,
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
		// 优先进行时间格式的匹配
		timeLayouts := []string{
			time.DateTime,
			time.DateOnly,
			"2006-01-02 15:04:05 -0700 MST",
			"2006-01-02 15:04",
		}
		for _, timeLayout := range timeLayouts {
			t, err := time.Parse(timeLayout, updateDate)
			if err == nil {
				return t, nil
			}
		}

		// 检测时间格式
		tArr := strings.Split(updateDate, " ")
		tCount := len(strings.Split(tArr[1], ":"))
		if tCount == 2 {
			updateDate = fmt.Sprintf("%s %s:00", tArr[0], tArr[1])
		}
		t, err = time.Parse(time.DateTime, updateDate)
	}
	return t, err
}

func findData(info model.CustomRuleInfo, docResult *goquery.Document) string {
	if info.Element == "" {
		return ""
	}
	doc := docResult.Find(info.Element)
	if info.Index >= 0 {
		doc = doc.Eq(info.Index)
	}
	result, _ := doc.Html()
	if info.Split != "" && info.SplitIndex >= 0 {
		resultSplit := strings.Split(result, info.Split)
		if info.SplitIndex <= len(resultSplit)-1 {
			if info.Replace == "" { // 存在替换删除数据，就不对其他数据做拼接
				result = strings.Join(resultSplit[info.SplitIndex:], info.Split)
			} else {
				result = resultSplit[info.SplitIndex]
			}
		}
	}

	if info.Replace != "" {
		result = strings.ReplaceAll(result, info.Replace, "")
	}

	docResult, _ = goquery.NewDocumentFromReader(bytes.NewBufferString(result))
	result = docResult.Text()

	if len(info.RegReplace) > 0 {
		for _, regReplace := range info.RegReplace {
			if regReplace.Reg != "" {
				infoReg := regexp.MustCompile(regReplace.Reg)
				result = infoReg.ReplaceAllString(result, regReplace.Value)
			}
		}
	}

	return strings.TrimSpace(result)
}

// printHtmlNode 返回匹配的节点信息
func printHtmlNode(ctx context.Context, body []byte, element string) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	var result []string
	doc.Find(element).Each(func(i int, selection *goquery.Selection) {
		result = append(result, selection.Text())
	})

	return result, nil
}
