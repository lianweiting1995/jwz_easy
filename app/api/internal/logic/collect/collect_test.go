package collect_test

import (
	"fmt"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcache"
	"github.com/gogf/gf/v2/os/gctx"
	"golang.org/x/net/context"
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

	input := model.CollectContentInput{
		Rules:       `{"encoded": "utf-8"}`,
		CustomRules: `{"info":{"desc":{"index":19,"split":"","element":"div#content td","reg_replace":[{"reg":"(?s)^.*?简介：","value":""}],"split_index":-1},"cover":{"index":4,"split":"","element":"div#content td img","split_index":-1},"title":{"element":"div#content h1"},"author":{"index":4,"split":"：","element":"div#content td","split_index":1},"status":{"enums":[{"status":2,"content":"连载中"},{"status":1,"content":"已完成"}],"index":8,"split":"：","element":"div#content td","split_index":1},"update":{"index":7,"split":"：","element":"div#content td","split_index":1},"category":{"index":3,"split":"：","element":"div#content td","split_index":1},"font_size":{"index":6,"split":"：","element":"div#content td","replace":"字","split_index":1}},"meta":{"description":{"replace":[]},"update_format":""},"index":{"url":1,"title":2},"browser":{"status":true,"element":"html"},"chapter":{"rule":"","element":".centent li a, .centent div.list","replace":""},"content":{"rule":"(?s)</table>([\\n|\\t|\\s]*?)<br\\s*>(.*?)</div>","replace":[{"rule":"<br><br>","content":"\n"},{"rule":"<br>\n<br>"},{"rule":"&nbsp;"},{"rule":"</div>"},{"rule":"本書轉載文學網"}]},"is_flar":false,"timeout":30,"is_all_prefix":true}`,
		IsProxy:     true,
		Url:         "https://www.piaotia.com/html/6/6998/4004910.html",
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
		IsProxy:       true,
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
		CustomRules:   `{"browser":{"status":true,"element":"html"},"info":{"desc":{"index":19,"split":"","element":"div#content td","reg_replace":[{"reg":"(?s)^.*?简介：","value":""}],"split_index":-1},"cover":{"index":4,"split":"","element":"div#content td img","split_index":-1},"title":{"element":"div#content h1"},"author":{"index":4,"split":"：","element":"div#content td","split_index":1},"status":{"enums":[{"status":2,"content":"连载中"},{"status":1,"content":"已完成"}],"index":8,"split":"：","element":"div#content td","split_index":1},"update":{"index":7,"split":"：","element":"div#content td","split_index":1},"category":{"index":3,"split":"：","element":"div#content td","split_index":1},"font_size":{"index":6,"split":"：","element":"div#content td","replace":"字","split_index":1}},"meta":{"description":{"replace":[]},"update_format":""},"index":{"url":1,"title":2},"chapter":{"rule":"","element":".centent li a, .centent div.list","replace":""},"content":{"rule":"(?s)<br\\s*/><br\\s*/>(.*?)</div>","replace":[{"rule":"<br /><br />","content":"\n"},{"rule":"&nbsp;"},{"rule":"</div>"}]},"is_flar":false,"timeout":30,"is_all_prefix":true}`,
		IsProxy:       true,
		DescUrl:       "https://www.piaotia.com/bookinfo/0/135.html",
		ChapterUrl:    "https://www.piaotia.com/html/0/135/",
		LastPageIndex: 0,
		Proxy:         "http://192.168.0.1:7890",
		CollectType:   model.CollectSeparation,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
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
