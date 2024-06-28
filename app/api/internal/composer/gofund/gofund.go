package gofund

import (
	"github.com/sea-team/gofound/core"
	"github.com/sea-team/gofound/global"
	"github.com/sea-team/gofound/searcher/model"
	"github.com/sea-team/gofound/web/controller"
	"github.com/sea-team/gofound/web/router"
	"github.com/sea-team/gofound/web/service"
	"golang.org/x/net/context"
	"log"
	"net/http"
)

type GoFund struct {
	Domain   string
	cfg      global.Config
	base     *service.Base
	index    *service.Index
	database *service.Database
	word     *service.Word
}

func (g *GoFund) Init(ctx context.Context, cfg global.Config) {
	global.CONFIG = &cfg

	//初始化分词器
	tokenizer := core.NewTokenizer(global.CONFIG.Dictionary)
	global.Container = core.NewContainer(tokenizer)

	g.base = service.NewBase()
	g.index = service.NewIndex()
	g.word = service.NewWord()
	g.database = service.NewDatabase()

	// 是否启用后台管理
	if cfg.EnableAdmin {
		go startAdmin()
	}
}

// 启动后台
func startAdmin() {
	// 初始化业务逻辑
	controller.NewServices()
	r := router.SetupRouter()
	// 启动服务
	srv := &http.Server{
		Addr:    global.CONFIG.Addr,
		Handler: r,
	}
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Println("listen:", err)
	}
}

type SearchInput struct {
	Order     string           // 排序类型
	Query     string           // 搜索关键词
	Page      int              // 页码
	Limit     int              // 每页大小，最大1000，超过报错
	Highlight *model.Highlight // 关键词高亮
}

// AddIndex 添加索引
func (g *GoFund) AddIndex(ctx context.Context, db string, doc *model.IndexDoc) error {
	return g.index.AddIndex(db, doc)
}

// BatchAddIndex 批量添加索引
func (g *GoFund) BatchAddIndex(ctx context.Context, db string, docs []*model.IndexDoc) error {
	return g.index.BatchAddIndex(db, docs)
}

// RemoveIndex 移除索引
func (g *GoFund) RemoveIndex(ctx context.Context, db string, data *model.RemoveIndexModel) error {
	return g.index.RemoveIndex(db, data)
}

// Query 检索索引下的数据
func (g *GoFund) Query(ctx context.Context, db string, input SearchInput) (*model.SearchResult, error) {
	search := &model.SearchRequest{
		Database:  db,
		Order:     input.Order,
		Page:      input.Page,
		Limit:     input.Limit,
		Highlight: input.Highlight,
		Query:     input.Query,
	}
	return g.base.Query(search)
}

func (g *GoFund) DBCreate(ctx context.Context, db string) {
	g.database.Create(db)
}

func (g *GoFund) DBHas(ctx context.Context, db string) bool {
	dbs := g.database.Show()
	for _, dbVal := range dbs {
		if dbVal.DatabaseName == db {
			return true
		}
	}

	return false
}

func (g *GoFund) DBClean(ctx context.Context) error {
	dbs := g.database.Show()
	for _, dbVal := range dbs {
		err := g.database.Drop(dbVal.DatabaseName)
		if err != nil {
			return err
		}
	}

	return nil
}

func NewGoFund() *GoFund {
	return &GoFund{}
}
