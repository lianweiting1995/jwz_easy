package collect_test

import (
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	"net/http"
	"sync"
	"testing"
	"time"

	"golang.org/x/net/context"

	"jwz_easy/app/api/internal/logic/collect"
	"jwz_easy/app/api/internal/model"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"

	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
)

func TestSCollect_Content(t *testing.T) {
	s := collect.New()
	ctx := context.TODO()
	result, err := s.Content(ctx, model.CollectContentInput{
		BookName:     "demo_2",
		Rules:        `{"encoded": "utf-8", "chapter_url": {"rule": "<dd><a href=\"(.+?)\" title=", "replace": ""}, "chapter_vip": {"rule": ""}, "chapter_name": {"rule": "<dd><a href=\".+?\" title=\"(.+?)\">", "replace": ""}, "chapter_page": {"rule": "", "replace": ""}, "chapter_text": {"rule": "<div id=\"content\">(.*)<div id=\"link\">", "replace": "</div>=>=>\n<script.+?</script>=>=>"}, "chapter_page_beat": {"rule": "》章节列表</dt>(.*)<div class=\"listend\"></div>", "replace": ""}}`,
		CustomRules:  `{"index": {"url": 1, "title": 2}, "chapter": {"rule": "<dd>\\s*<a href=\"(.*?)\" title=\".*?\">\\s*(.*?)\\s*</a>\\s*</dd>", "replace": ""}, "content": {"rule": "#content"}, "is_flar": true, "is_all_prefix": false}`,
		IsProxy:      true,
		Index:        2,
		BookSourceId: 1515,
		Url:          "http://www.rmtxt.com/html/23/23813/11558890.html",
		ChapterName:  "第四章 我是他的弟弟！",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(string(result.Content))
	time.Sleep(2 * time.Second)
}

func TestSCollect_Chapters(t *testing.T) {
	s := collect.New()
	ctx := context.TODO()
	result, err := s.Chapters(ctx, model.CollectChapterInput{
		Rules:       `{"encoded": "utf-8", "chapter_url": {"rule": "<dd><a href =\"(.+?)\">", "replace": ""}, "chapter_vip": {"rule": ""}, "chapter_name": {"rule": "html\">(.+?)</a></dd>", "replace": ""}, "chapter_page": {"rule": "", "replace": ""}, "chapter_text": {"rule": "<div id=\"content\" class=\"showtxt\">(.*?)<br /><br />", "replace": ""}, "chapter_page_beat": {"rule": "》正文卷</dt>(.*?)</div>", "replace": ""}}`,
		CustomRules: `{"index": {"url": 1, "title": 2}, "chapter": {"rule": "<dd><a\\s*href\\s*=\"(.+?)\">(.+?)</a></dd>", "replace": ""}, "is_flar": false, "is_all_prefix": false}`,
		IsProxy:     false,
		Url:         "http://www.xtangsanshu.com/zhegewaiguaguoyuzhonger/",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(result.Chapters)
	time.Sleep(2 * time.Second)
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

func TestSCollect_ContentWithSourceId(t *testing.T) {
	s := collect.New()
	ctx := context.TODO()

	result, err := s.ContentWithSourceId(ctx, model.CollectContentWithSourceInput{
		SourceId: 1498,
		Index:    4,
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

	_, err := s.BookData(ctx, model.BookDataInput{
		BookId: 19,
	})

	if err != nil {
		panic(err)
	}
}
