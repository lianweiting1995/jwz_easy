package gofund_test

import (
	"fmt"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/sea-team/gofound/global"
	"github.com/sea-team/gofound/searcher/model"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/composer/gofund"
	"strconv"
	"testing"
	"time"
)

var cfg global.Config

func init() {
	c, err := g.Cfg().Get(context.TODO(), "gofund")

	var goFundCfg global.Config
	if err == nil {
		err = c.Scan(&goFundCfg)
	}
	if err != nil {
		panic(err)
	}
	cfg = goFundCfg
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
	fmt.Println("等待 3s goFund 初始化")
	time.Sleep(time.Second * 3)
	result, err := goFund.Query(ctx, "book", gofund.SearchInput{
		Order: "desc",
		Query: "六月观主",
		Page:  1,
		Limit: 3,
		Highlight: &model.Highlight{
			PreTag:  "<pre class='high_light'>",
			PostTag: "</pre>",
		},
	})
	if err != nil {
		panic(err)
	}
	for _, val := range result.Documents {
		fmt.Printf("id: %+v \n Text: %+v \n Documents: %+v \n keys: %+v \n ----------------------------- \n", val.Id, val.Text, val.Document, val.Keys)
	}
}
