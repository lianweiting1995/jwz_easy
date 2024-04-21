package gofund_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"golang.org/x/net/context"
	"io"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model/entity"
	"net/http"
	"testing"
	"time"
)

func TestAdd(t *testing.T) {
	ctx := context.TODO()

	var books []entity.Book
	err := dao.Book.Ctx(ctx).Limit(2300).Scan(&books)
	if err != nil {
		panic(err)
	}

	documents := []map[string]interface{}{}
	for _, book := range books {
		documents = append(documents, map[string]interface{}{
			"id":   uint32(book.Id),
			"text": book.Title + "," + book.Description + "," + "demo",
			"document": map[string]interface{}{
				"title":       book.Title,
				"description": book.Description,
				"cover":       book.Cover,
			},
		})
	}

	post(documents)
}

func post(data []map[string]interface{}) {
	ctx := context.TODO()
	client := http.Client{
		Timeout: time.Second,
	}

	var request *http.Request

	paramsData, _ := json.Marshal(data)
	request, _ = http.NewRequestWithContext(ctx, "POST", "http://127.0.0.1:5678/api/index/batch?database=default", bytes.NewBuffer(paramsData))
	request.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(request)

	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	result, _ := io.ReadAll(resp.Body)

	fmt.Println(string(result))
}
