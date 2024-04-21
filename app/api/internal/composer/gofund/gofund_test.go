package gofund_test

import (
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/composer/gofund"
	"testing"
)

func TestGoFund_Add(t *testing.T) {
	ctx := context.TODO()
	goFund := gofund.NewGoFund("http://127.0.0.1:5678")
	err := goFund.Add(ctx, "default", gofund.Index{
		Id:   900000,
		Text: "这是一份 demo，测试中啊拉",
		Document: map[string]any{
			"title":       "标题中",
			"description": "详细",
		},
	})
	if err != nil {
		panic(err)
	}
}
