package collect_test

import (
	"fmt"
	_ "jwz_easy/app/api/internal/logic"
	"jwz_easy/app/api/internal/logic/book_source"
	"jwz_easy/app/api/internal/logic/collect"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/register"
	"net/http"
	"sync"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	"github.com/gogf/gf/v2/os/gctx"
	"golang.org/x/net/context"
)

func TestSCollect_GetContent(t *testing.T) {
	s := collect.New()
	ctx := context.TODO()

	input := model.CollectContentInput{
		Rules:       `{"encoded": "utf-8"}`,
		CustomRules: `{"info":{"cover":{"index":4,"split":"：","element":"div#maininfo div#fmimg img","split_index":1},"title":{"index":-1,"split":"","element":"div#maininfo div#info h1","split_index":-1},"author":{"index":0,"split":"：","element":"div#maininfo div#info p","split_index":1},"status":{"enums":[{"status":2,"content":"连载"},{"status":1,"content":"完本"}],"index":3,"split":"|","element":"div#maininfo div#info p","split_index":1},"update":{"index":5,"split":"：","element":"div#maininfo div#info p","split_index":1},"last_Chapter":{"index":4,"split":"：","element":"div#maininfo div#info p","split_index":1}},"index":{"url":1,"title":2},"chapter":{"page":{"element":"select#indexselect option"},"index":1,"parent":{"index":0,"element":"div#content_1"},"element":"div#content_1 a","replace":""},"content":{"page":{"element":"div.bottem2 a","index":2,"value":"下一页"},"rule":"#booktxt","replace":[{"rule":"</p>","content":"\n"},{"rule":"<ins.*?></ins>"},{"rule":"(?i)(?s)<script.*?>.*?</script>"}]},"is_flar":false,"timeout":30,"is_all_prefix":false}`,
		IsProxy:     true,
		Url:         "https://xszj.org/b/15499/c/23753667",
		Proxy:       g.Cfg().MustGet(gctx.GetInitCtx(), "proxy.url").String(),
	}

	result, err := s.GetContent(ctx, input)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(result))
}

func TestSCollect_Chapters(t *testing.T) {
	s := collect.New()
	ctx := context.TODO()
	result, err := s.AnalysisBookData(ctx, model.AnalysisBookInput{
		Rules:         `{"encoded": "utf-8"}`,
		CustomRules:   `{"info": {"desc": {"index": 0, "split": "", "element": "", "replace": "", "split_index": 0}, "cover": {"index": -1, "split": ":", "element": "div#fmimg img", "replace": "", "split_index": -1}, "title": {"index": 0, "split": "", "element": "", "replace": "", "split_index": 0}, "author": {"index": 0, "split": "", "element": "", "replace": "", "split_index": 0}, "update": {"index": 1, "split": ":", "element": "div#info p", "replace": "", "split_index": 1}, "category": {"index": 0, "split": "", "element": "", "replace": "", "split_index": 0}, "last_chapter": {"index": 2, "split": ":", "element": "div#info p", "replace": "", "split_index": 1}}, "meta": {"update_format": "2006-01-02 15:04:05"}, "index": {"url": 1, "title": 2}, "chapter": {"page": {"element": ""}, "rule": "<dd><a href=\"(.*?)\" title=\".*?\">(.*?)</a></dd>", "index": 0, "parent": {"index": 0, "element": ""}, "element": "", "replace": ""}, "content": {"page": {"index": 0, "value": "", "element": ""}, "rule": "#content", "replace": [{"rule": "<p>.*?请把本站分享给你们的好友！</p>", "content": ""}, {"rule": "<p>.*?一秒记住、永不丢失！\\n</p>", "content": ""}, {"rule": "<p>.*?手机直接访问.*?</p>", "content": ""}]}, "is_flar": false, "timeout": 20, "is_all_prefix": false}`,
		IsProxy:       false,
		Url:           "https://www.43kanshu.com/book/94165540/",
		LastPageIndex: 0,
		Proxy:         g.Cfg().MustGet(gctx.GetInitCtx(), "proxy.url").String(),
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
}

func TestSCollect_Chapters2(t *testing.T) {
	s := collect.New()
	ctx := context.TODO()
	result, err := s.AnalysisBookData(ctx, model.AnalysisBookInput{
		Rules:         `{"encoded": "utf-8"}`,
		CustomRules:   `{"info": {"cover": {"attr": "data-original", "index": -1, "split": "", "element": "div#fmimg img", "split_index": -1}, "title": {"index": -1, "split": "", "element": "div#maininfo div#info h1", "split_index": -1}, "author": {"index": 0, "split": "：", "element": "div#maininfo div#info p", "split_index": 1}, "status": {"enums": [{"status": 2, "content": "连载"}, {"status": 1, "content": "完本"}], "index": 3, "split": "|", "element": "div#maininfo div#info p", "split_index": 1}, "update": {"index": 5, "split": "：", "element": "div#maininfo div#info p", "split_index": 1}, "last_Chapter": {"index": 4, "split": "：", "element": "div#maininfo div#info p", "split_index": 1}}, "index": {"url": 1, "title": 2}, "chapter": {"page": {"element": "select#indexselect option"}, "index": 1, "parent": {"index": 0, "element": "div#content_1"}, "element": "div#content_1 a", "replace": ""}, "content": {"page": {"index": 2, "value": "下一页", "element": "div.bottem2 a"}, "rule": "#booktxt", "replace": [{"rule": "</p>", "content": "\n"}, {"rule": "<ins.*?></ins>"}, {"rule": "(?i)(?s)<script.*?>.*?</script>"}, {"rule": "(?i)(?s)\\(看完记得收藏书签方便下.*"}, {"rule": "(?i)(?s)\\小说之家为广大.*"}]}, "is_flar": false, "timeout": 30, "is_all_prefix": false}`,
		IsProxy:       false,
		DescUrl:       "https://www.xszj.org/b/92153",
		ChapterUrl:    "https://www.xszj.org/b/92153/cs/1",
		LastPageIndex: 0,
		CollectType:   model.CollectSeparation,
	})
	if err != nil {
		panic(err)
	}
	s_chapter := book_source.New()
	chapters := s_chapter.UniqueChapter(ctx, result.Chapters)
	fmt.Println(chapters)
}

func TestSCollect_ClientRequest(t *testing.T) {
	s := collect.New()
	ctx := context.TODO()
	start := 80031
	wg := sync.WaitGroup{}
	ch := make(chan int, 50)

	for i := 6032; i < 7033; i++ {
		wg.Add(1)
		ch <- 1
		go func(i int) {
			defer func() {
				<-ch
				wg.Done()
			}()
			uri := fmt.Sprintf("https://xszj.org/b/%d", start+i)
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
		SourceId: 204,
		Index:    11,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(string(result.Content))
}

func TestSCollect_BookData(t *testing.T) {
	s := collect.New()
	ctx := context.TODO()
	redisCache := gcache.NewAdapterRedis(g.Redis())
	g.DB().GetCache().SetAdapter(redisCache)

	result, err := s.BookInfoWithId(ctx, model.BookDataInput{
		BookId: 1098428,
		//CollectWebId: 3,
	})

	if err != nil {
		panic(err)
	}
	fmt.Println(result.Cover, result.UpdateAt, result.LastChapter)
}

func TestSCollect_SaveBookSource(t *testing.T) {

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
