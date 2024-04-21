package gofund

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"golang.org/x/net/context"
	"io"
	"net/http"
	"time"
)

type GoFund struct {
	Domain string
}

type Resp struct {
	State   bool   `json:"state"`
	Message string `json:"message"`
}

type SearchParam struct {
	Query     string `json:"query"`
	Page      int    `json:"page"`
	Limit     int    `json:"limit"`
	Highlight struct {
		PreTag  string `json:"preTag"`
		PostTag string `json:"postTag"`
	} `json:"highlight"`
	Order string `json:"order"` // 排序方式，取值asc和desc，默认为desc，按id排序，然后根据结果得分排序
}

type SearchResp struct {
	State   bool   `json:"state"`
	Message string `json:"message"`
	Data    struct {
		Time      float64 `json:"time"`
		Total     int     `json:"total"`
		PageCount int     `json:"pageCount"`
		Page      int     `json:"page"`
		Limit     int     `json:"limit"`
		Documents []struct {
			Id           int      `json:"id"`
			Text         string   `json:"text"`
			Document     any      `json:"document"`
			OriginalText string   `json:"originalText"`
			Score        int      `json:"score"`
			Keys         []string `json:"keys"`
		} `json:"documents"`
	} `json:"data"`
}

type Index struct {
	Id       int    `json:"id"`
	Text     string `json:"text"`
	Document any    `json:"document"`
}

// Search 检索数据
func (g GoFund) Search(ctx context.Context, db string, search SearchParam) (*SearchResp, error) {
	requestUrl := fmt.Sprintf("%s/api/query?database=%s", g.Domain, db)
	data, err := json.Marshal(search)
	if err != nil {
		return nil, err
	}
	resp, err := requestData(requestUrl, "POST", data)
	if err != nil {
		return nil, err
	}
	var searchResp *SearchResp
	err = json.Unmarshal(resp, &searchResp)
	if err != nil {
		return nil, err
	}
	if searchResp.State != true {
		err = errors.New("request failed")
	}

	return searchResp, err
}

// Remove 移除索引
func (g GoFund) Remove(ctx context.Context, db string, id int64) error {
	requestUrl := fmt.Sprintf("%s/api/index/remove?database=%s", g.Domain, db)
	data, err := json.Marshal(map[string]any{
		"id": id,
	})
	if err != nil {
		return err
	}
	resp, err := requestData(requestUrl, "POST", data)
	if err != nil {
		return err
	}
	var re Resp
	err = json.Unmarshal(resp, &re)
	if err != nil {
		return err
	}
	if re.State != true {
		err = errors.New("request failed")
	}

	return err
}

// Add 添加索引
func (g GoFund) Add(ctx context.Context, db string, index Index) error {
	requestUrl := fmt.Sprintf("%s/api/index?database=%s", g.Domain, db)
	data, err := json.Marshal(index)
	if err != nil {
		return err
	}
	resp, err := requestData(requestUrl, "POST", data)
	if err != nil {
		return err
	}
	var re Resp
	err = json.Unmarshal(resp, &re)
	if err != nil {
		return err
	}
	if re.State != true {
		err = errors.New("request failed")
	}

	return err
}

// BatchAdd 批量添加索引
func (g GoFund) BatchAdd(ctx context.Context, db string, indexs []Index) error {
	requestUrl := fmt.Sprintf("%s/api/index/batch?database=%s", g.Domain, db)
	data, err := json.Marshal(indexs)
	if err != nil {
		return err
	}
	resp, err := requestData(requestUrl, "POST", data)
	if err != nil {
		return err
	}
	var re Resp
	err = json.Unmarshal(resp, &re)
	if err != nil {
		return err
	}
	if re.State != true {
		err = errors.New("request failed")
	}

	return err
}

// requestData 请求数据
func requestData(requestUrl string, method string, params []byte) ([]byte, error) {
	ctx := context.TODO()
	client := http.Client{
		Timeout: time.Second,
	}

	var request *http.Request

	if method == "GET" {
		request, _ = http.NewRequestWithContext(ctx, "GET", requestUrl, nil)
	} else {
		request, _ = http.NewRequestWithContext(ctx, "POST", requestUrl, bytes.NewBuffer(params))
	}
	request.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(request)

	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

func NewGoFund(Domain string) GoFund {
	return GoFund{
		Domain: Domain,
	}
}
