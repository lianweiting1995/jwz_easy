package collect_category_book

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"io"
	"jwz_easy/app/api/internal/job"
	"net/http"
	"net/url"
	"time"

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
	BookId       int    `json:"book_id"`
	BookFinish   int    `json:"book_finish"` // 是否完结
	BookPic      string `json:"book_pic"`
	BookName     string `json:"book_name"`
	BookScoreNum int    `json:"book_scoreNum"`
	BookAuthor   string `json:"book_author"`
	BookScore    int    `json:"book_score"`
	BookSize     int    `json:"book_size"`
	BookAddTime  string `json:"book_addtime"`
	CategoryName string `json:"categoryName"`
	BookDesc     string `json:"book_desc"`
	BookSizes    int    `json:"book_sizes"`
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
	fmt.Printf("%+v", result)

	return nil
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

	params := fmt.Sprintf(`{
  "action": "category",
  "cid": %d,
  "page": %d,
  "size": 30,
  "sort": "allvisit",
  "status": 0,
  "page_size": 1
}`, cid, page)
	paramsByte := bytes.NewBufferString(params)
	req, err := http.NewRequestWithContext(ctx, "POST", collectCategoryBookUrl, paramsByte)
	if err != nil {
		return nil, err
	}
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
