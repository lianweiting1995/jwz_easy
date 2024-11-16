package register

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/sea-team/gofound/global"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/composer/gofund"
	global2 "jwz_easy/app/api/internal/global"
)

func GofundInit(ctx context.Context, sourceCfg ...global.Config) {
	var (
		goFundCfg global.Config
	)

	if sourceCfg != nil {
		goFundCfg = sourceCfg[0]
	} else {
		// 初始化检索
		cfg, err := g.Cfg().Get(ctx, "gofund")
		if err == nil {
			err = cfg.Scan(&goFundCfg)
		}
		if err != nil {
			panic(err)
		}
	}

	g.Log().Info(ctx, "init go fund composer")

	goFund := gofund.NewGoFund()
	goFund.Init(ctx, goFundCfg)

	var dbs []string
	cfg2, err := g.Cfg().Get(ctx, "gofund.db")
	if err == nil {
		err = cfg2.Scan(&dbs)
	}
	if err != nil {
		panic(err)
	}
	for _, dbVal := range dbs {
		if result := goFund.DBHas(ctx, dbVal); !result {
			goFund.DBCreate(ctx, dbVal)
		}
	}
	global2.ComposerGoFund = goFund
}
