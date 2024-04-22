package gofund_test

import (
	"fmt"
	"github.com/sea-team/gofound/global"
	"github.com/sea-team/gofound/searcher/model"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/composer/gofund"
	"strconv"
	"testing"
	"time"
)

var cfg = global.Config{
	Addr:        "127.0.0.1:11221",
	Data:        "./data",
	Dictionary:  "./data/dictionary.txt",
	Gomaxprocs:  2,
	EnableAdmin: false,
	Shard:       2,
	EnableGzip:  true,
	Timeout:     600,
	BufferNum:   1000,
	Debug:       true,
}

func TestGoFund_AddIndex(t *testing.T) {
	goFund := gofund.NewGoFund()
	goFund.Init(context.TODO(), cfg)

	for i := 0; i < 30; i++ {
		err := goFund.AddIndex(context.TODO(), "default", &model.IndexDoc{
			Id:   uint32(i),
			Text: "你好，世界" + strconv.Itoa(i),
		})
		if err != nil {
			panic(err)
		}
		time.Sleep(time.Second * 500)
	}
	time.Sleep(time.Minute)
}

func TestGoFund_BatchAddIndex(t *testing.T) {
	goFund := gofund.NewGoFund()
	goFund.Init(context.TODO(), cfg)
	var docs []*model.IndexDoc
	time.Sleep(time.Second * 5)
	for i := 0; i < 30; i++ {
		docs = append(docs, &model.IndexDoc{
			Id:   uint32(i),
			Text: "女神+茅台+社畜+zhu rou+hello world+你的名字+猪肉+猪" + strconv.Itoa(i),
		})
	}
	err := goFund.BatchAddIndex(context.TODO(), "default", docs)
	if err != nil {
		panic(err)
	}
	time.Sleep(time.Second * 10)
}

func TestGoFund_Query(t *testing.T) {
	ctx := context.TODO()
	goFund := gofund.NewGoFund()
	goFund.Init(ctx, cfg)
	time.Sleep(time.Second * 5)
	result, err := goFund.Query(ctx, "default", gofund.SearchInput{
		Order: "desc",
		Query: "猪",
		Page:  1,
		Limit: 20,
	})
	if err != nil {
		panic(err)
	}
	fmt.Printf("%+v", result)
}
