package book_source

import (
	"encoding/json"
	"errors"
	"fmt"
	"jwz_easy/app/api/internal/const/collect_web"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"regexp"
	"slices"
	"strconv"

	"github.com/gogf/gf/v2/os/gtime"
	"golang.org/x/net/context"
)

type sBookSource struct {
}

func init() {
	service.RegisterBookSource(New())
}

func New() service.IBookSource {
	return &sBookSource{}
}

func (s *sBookSource) BookSourceDetail(ctx context.Context, input model.BookSourceDetailInput) (*model.BookSourceDetailOutput, error) {
	var bookSource entity.BookSource
	err := dao.BookSource.Ctx(ctx).Where("id = ?", input.ID).
		Fields("id", "book_id", "collect_web_id", "chapters", "url", "last_collect_at",
			"created_at", "updated_at").
		Scan(&bookSource)
	if err != nil {
		return nil, err
	}

	var chapters []model.Chapter
	if bookSource.Chapters != "" {
		err = json.Unmarshal([]byte(bookSource.Chapters), &chapters)
		if err != nil {
			return nil, err
		}
	}

	var collectWeb entity.CollectWeb
	err = dao.CollectWeb.Ctx(ctx).Where("id = ?", bookSource.CollectWebId).Scan(&collectWeb)
	if err != nil {
		return nil, err
	}

	return &model.BookSourceDetailOutput{
		ID:             bookSource.Id,
		BookId:         bookSource.BookId,
		CollectWebId:   bookSource.CollectWebId,
		CollectWebName: collectWeb.Name,
		Url:            bookSource.Url,
		Weight:         bookSource.Weight,
		Chapters:       chapters,
		LastIndex:      bookSource.LastIndex,
		LastCollectAt:  bookSource.LastCollectAt,
		CreatedAt:      bookSource.CreatedAt,
		UpdatedAt:      bookSource.UpdatedAt,
	}, nil
}

// UpdateWithId update content with id
func (s *sBookSource) UpdateWithId(ctx context.Context, input model.BookSourceUpdateWithIdInput) error {
	if input.Id == 0 {
		return errors.New("id is empty")
	}

	var bookSource do.BookSource
	if input.LastCollectAt.Unix() != 0 {
		bookSource.LastCollectAt = gtime.New(input.LastCollectAt)
	}
	if len(input.Chapter) > 0 {
		chapterData, err := json.Marshal(input.Chapter)
		if err != nil {
			return err
		}
		bookSource.Chapters = string(chapterData)
	}
	if input.LastPageIndex > 0 {
		bookSource.ChapterLastIndex = input.LastPageIndex
	}
	if input.LastUrl != "" {
		bookSource.Url = input.LastUrl
	}
	chapterLen := len(input.Chapter)
	lastChapterName := ""
	lastIndex := 0
	if chapterLen > 0 {
		lastChapterName = input.Chapter[chapterLen-1].Name
		lastIndex = chapterLen - 1
	}

	bookSource.LastUpdateAt = gtime.New(input.LastUpdateAt)
	bookSource.ChapterNumber = chapterLen
	bookSource.LastIndex = lastIndex
	bookSource.LastChapterName = lastChapterName
	bookSource.Content = []byte{}

	_, err := dao.BookSource.Ctx(ctx).Where("id = ?", input.Id).Update(bookSource)
	if err != nil {
		return err
	}

	return nil
}

// GetCollectSources 获取采集资源的数据
func (s *sBookSource) GetCollectSources(ctx context.Context, input model.GetCollectSourcesInput) (*model.GetCollectSourcesOutput, error) {
	var (
		sources []entity.BookSource
	)
	records, err := dao.BookSource.Ctx(ctx).Where("book_id = ?", input.BookId).
		Where("collect_web_id in (?)", dao.CollectWeb.Ctx(ctx).Where("status = ?", collect_web.StatusTrue).Fields("id")).
		OrderDesc("weight").
		OrderDesc("updated_at").
		All()
	if err == nil {
		if records.IsEmpty() {
			return &model.GetCollectSourcesOutput{}, nil
		}
		err = records.Structs(&sources)
	}
	if err != nil {
		return nil, err
	}

	var collectWebIds []uint
	for _, val := range sources {
		collectWebIds = append(collectWebIds, val.CollectWebId)
	}
	// 获取采集站信息
	var collectWeb []entity.CollectWeb
	collectWebRecord, err := dao.CollectWeb.Ctx(ctx).WhereIn("id", collectWebIds).All()
	if err == nil {
		err = collectWebRecord.Structs(&collectWeb)
	}
	if err != nil {
		return nil, err
	}
	webMap := map[uint]entity.CollectWeb{}
	for _, val := range collectWeb {
		webMap[val.Id] = val
	}

	var reSources []model.CollectSource
	for _, val := range sources {
		var (
			webName    string
			rule       string
			customRule string
			isProxy    bool
		)
		if wm, ok := webMap[val.CollectWebId]; ok {
			webName = wm.Name
			rule = wm.Rule
			customRule = wm.CustomRules
			isProxy = wm.IsUseProxy == collect_web.IsUseProxyTrue
		}
		tmpSource := model.CollectSource{
			Id:              val.Id,
			Url:             val.Url,
			ChapterNumber:   val.ChapterNumber,
			WebName:         webName,
			Rule:            rule,
			CustomRule:      customRule,
			LastChapterName: val.LastChapterName,
			IsProxy:         isProxy,
			Content:         val.Content,
		}
		if val.LastUpdateAt != nil {
			tmpSource.LastUpdate = val.LastUpdateAt.Time
		}
		if val.LastCollectAt != nil {
			tmpSource.LastCollect = val.LastCollectAt.Time
		}

		reSources = append(reSources, tmpSource)
	}

	return &model.GetCollectSourcesOutput{
		Sources: reSources,
	}, nil
}

// UniqueChapter 章节排重
func (s *sBookSource) UniqueChapter(ctx context.Context, chapters []model.Chapter, appendChapter ...model.Chapter) []model.Chapter {
	allChapters := append(chapters, appendChapter...)
	slices.Reverse(allChapters)
	allChapters = helper.Unique[model.Chapter, string](allChapters, func(item model.Chapter) string {
		if item.Type == model.CollectChapterTypeContent {
			return item.Url
		} else {
			return item.Name
		}
	})
	slices.Reverse(allChapters)
	for index, val := range allChapters {
		reg := regexp.MustCompile(`(第(.*?)章\s*)+(.*)`)
		result := reg.FindStringSubmatch(val.Name)
		l := len(result)
		if l >= 4 {
			i, err := strconv.Atoi(result[2])
			if err == nil {
				val.Name = fmt.Sprintf("第%d章 %s", i, result[l-1])
			}
		}
		if index == 268 {
			fmt.Println(2222)
		}
		val.Index = index
		allChapters[index] = val
	}

	return allChapters
}
