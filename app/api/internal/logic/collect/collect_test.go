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

func TestSCollect_Content(t *testing.T) {
	s := collect.New()
	ctx := context.TODO()
	result, err := s.Content(ctx, model.CollectContentInput{
		BookName:     "陈东王楠楠小说",
		Rules:        `{"encoded": "utf-8", "chapter_url": {"rule": "<dd><a style href=\"(.+?)\">.+?</a></dd>", "replace": ""}, "chapter_vip": {"rule": ""}, "chapter_name": {"rule": "<dd><a style href=\".+?\">(.+?)</a></dd>", "replace": ""}, "chapter_page": {"rule": "", "replace": ""}, "chapter_text": {"rule": "<div id=\"content\" deep=\"3\">(.*)无尽的昏迷过后，时宇猛地从床上起身。想要看最新章节内容", "replace": ""}, "chapter_page_beat": {"rule": "》正文</dt>((.|\\n)+?)</dl>", "replace": ""}}`,
		CustomRules:  `{"info": {"element": "div#info p", "update_index": 2, "last_chapter_index": 3}, "index": {"url": 1, "title": 2}, "chapter": {"rule": "<dd><a.*?href[\\s\\S]*?=\"(.*?)\"[\\s\\S]*?>(.*?)</a></dd>", "replace": ""}, "content": {"rule": "#content", "replace": [{"rule": " "}, {"rule": "<script>.*?</script>"}, {"rule": "<br/><br/>", "content": "\n"}, {"rule": "无尽的昏迷过后，时宇猛[\\s\\S]*"}]}, "is_flar": false, "timeout": 9, "is_all_prefix": false}`,
		IsProxy:      true,
		Index:        21,
		BookSourceId: 1002096,
		Url:          "https://www.kanshula.vip/144/144308/9090385.html",
		ChapterName:  "第21章 美人如玉",
		ForceRefresh: true,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(string(result.Content))
	time.Sleep(3 * time.Second)
}

func TestSCollect_Chapters(t *testing.T) {
	s := collect.New()
	ctx := context.TODO()
	result, err := s.AnalysisBookData(ctx, model.AnalysisBookInput{
		Rules:       `{"encoded": "utf-8", "chapter_url": {"rule": "<dd><a style href=\"(.+?)\">.+?</a></dd>", "replace": ""}, "chapter_vip": {"rule": ""}, "chapter_name": {"rule": "<dd><a style href=\".+?\">(.+?)</a></dd>", "replace": ""}, "chapter_page": {"rule": "", "replace": ""}, "chapter_text": {"rule": "<div id=\"content\" deep=\"3\">(.*)无尽的昏迷过后，时宇猛地从床上起身。想要看最新章节内容", "replace": ""}, "chapter_page_beat": {"rule": "》正文</dt>((.|\\n)+?)</dl>", "replace": ""}}`,
		CustomRules: `{"info": {"element": "div#info p", "update_index": 2, "last_chapter_index": 3}, "index": {"url": 1, "title": 2}, "chapter": {"rule": "<dd><a.*?href[\\s\\S]*?=\"(.*?)\"[\\s\\S]*?>(.*?)</a></dd>", "replace": ""}, "content": {"rule": "#content", "replace": [{"rule": " "}, {"rule": "\\(http.*?\\)"}, {"rule": "<script>.*?</script>"}, {"rule": "1秒记住笔趣阁.*"}, {"rule": "<br/><br/>", "content": "\n"}]}, "is_flar": false, "timeout": 9, "is_all_prefix": false}`,
		IsProxy:     true,
		Url:         "https://www.kanshula.vip/144/144308/",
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
	result, code, err := s.ClientRequest(ctx, "https://www.31xs.com/192/192866/", http.MethodGet)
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
		BookId:       527,
		CollectWebId: 3,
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
