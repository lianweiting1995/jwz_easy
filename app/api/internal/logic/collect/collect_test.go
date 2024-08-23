package collect_test

import (
	"fmt"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/composer/event"
	"jwz_easy/app/api/internal/conf"
	global2 "jwz_easy/app/api/internal/global"
	_ "jwz_easy/app/api/internal/logic"
	"jwz_easy/app/api/internal/logic/collect"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/register"
	"net/http"
	"sync"
	"testing"
	"time"
)

func TestSCollect_GetContent(t *testing.T) {
	s := collect.New()
	ctx := context.TODO()
	result, err := s.GetContent(ctx, model.CollectContentInput{
		BookName: "诡异入侵，我反杀不过分吧？",
		Rules:    `{"encoded": "utf-8"}`,
		CustomRules: `{
  "info": {
    "cover": {
      "index": -1,
      "split": "",
      "element": "div.imgbox img",
      "split_index": -1
    },
    "update": {
      "index": 4,
      "split": "：",
      "element": "div.fix p",
      "split_index": 1
    },
    "last_chapter": {
      "index": 1,
      "split": ":",
      "element": "",
      "split_index": 1
    }
  },
  "index": {
    "url": 1,
    "title": 2
  },
  "chapter": {
	"parent": {
		"element": ".section-list",
		"index": 1
	},
	"element": "li a",
	"index": 1,
    "replace": "",
	"page": {
		"element": "select#indexselect option"
	}
  },
  "content": {
    "rule": "#content",
    "replace": [
      {
        "rule": "</p>\n",
        "content": "\n"
      }
    ],
	"page": {
		"element": "#next_url",
		"value": "下一页"
	}
  },
  "is_flar": false,
  "timeout": 7,
  "is_all_prefix": false
}`,
		IsProxy:      true,
		Index:        18,
		BookSourceId: 2762406,
		Url:          "https://www.qushucheng.com/book_94913565/357346838.html",
		ChapterName:  "119.第119章 朋友",
		ForceRefresh: true,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(string(result))
}

func TestSCollect_Chapters(t *testing.T) {
	s := collect.New()
	ctx := context.TODO()
	result, err := s.AnalysisBookData(ctx, model.AnalysisBookInput{
		Rules: `{"encoded": "utf-8"}`,
		CustomRules: `{
  "info": {
    "cover": {
      "index": -1,
      "split": "",
      "element": "div.imgbox img",
      "split_index": -1
    },
    "update": {
      "index": 4,
      "split": "：",
      "element": "div.fix p",
      "split_index": 1
    },
    "last_chapter": {
      "index": 1,
      "split": ":",
      "element": "",
      "split_index": 1
    }
  },
  "index": {
    "url": 1,
    "title": 2
  },
  "chapter": {
	"parent": {
		"element": ".section-list",
		"index": 1
	},
	"element": "li a",
	"index": 1,
    "replace": "",
	"page": {
		"element": "select#indexselect option"
	}
  },
  "content": {
    "rule": "#content",
    "replace": [
      {
        "rule": " "
      },
      {
        "rule": "<br/>\n",
        "content": "\n"
      }
    ]
  },
  "is_flar": false,
  "timeout": 7,
  "is_all_prefix": false
}`,
		IsProxy:       true,
		Url:           "https://www.qushucheng.com/book_94913565/",
		LastPageIndex: 0,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(result.Chapters)
}

func TestSCollect_ClientRequest(t *testing.T) {
	s := collect.New()
	ctx := context.TODO()
	start := 80031
	wg := sync.WaitGroup{}

	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer func() {
				wg.Done()
			}()
			uri := fmt.Sprintf("https://www.qishuta.org/du/70/%d/", start+i)
			_, code, err := s.ClientRequest(ctx, uri, http.MethodGet)
			fmt.Printf("[%s] request is %v, code is %d, err is %v \n", uri, err == nil, code, err)
		}(i)
	}

	wg.Wait()
}

func TestSCollect_ClientRequest2(t *testing.T) {
	s := collect.New()
	ctx := context.Background()
	result, code, err := s.ClientRequest(ctx, "https://www.qushucheng.com/book_94913565/354510354.html", http.MethodGet)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(result), code)
}

func TestSCollect_ContentWithSourceId(t *testing.T) {
	s := collect.New()
	ctx := context.TODO()

	result, err := s.ContentWithSourceId(ctx, model.CollectContentWithSourceInput{
		SourceId: 47528,
		Index:    1002,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
}

func TestSCollect_BookData(t *testing.T) {
	s := collect.New()
	ctx := context.TODO()
	redisCache := gcache.NewAdapterRedis(g.Redis())
	g.DB().GetCache().SetAdapter(redisCache)

	result, err := s.BookInfoWithId(ctx, model.BookDataInput{
		BookId: 1098424,
		//CollectWebId: 3,
	})

	if err != nil {
		panic(err)
	}
	fmt.Println(result.Cover, result.UpdateAt, result.LastChapter)
}

func TestSCollect_SaveBookSource(t *testing.T) {
	global2.Event = &event.Event{}
	global2.Event.Init(conf.Listeners)
	ctx := context.TODO()
	register.GofundInit(ctx)
	time.Sleep(2 * time.Second)

	s := collect.New()
	var sourceId uint = 1460454

	resp, err := s.GetBookSource(ctx, model.GetBookSourceInput{
		BookSourceId: sourceId,
	})
	if err != nil {
		panic(err)
	}
	if resp.Status != http.StatusOK {
		panic("request failed")
	}

	err = s.SaveBookSource(ctx, model.SaveBookSourceInput{
		Data:         resp.Data,
		BookSourceId: sourceId,
	})
	if err != nil {
		panic(err)
	}

	time.Sleep(3 * time.Second)
}
