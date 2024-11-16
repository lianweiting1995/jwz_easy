package register

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcron"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
)

// InitCollectAnalysisSave 定时将采集数据入库
func InitCollectAnalysisSave(ctx context.Context) {
	if g.Cfg().MustGet(ctx, "cron.switch").Bool() {
		_, err := gcron.AddSingleton(ctx, "*/30 * * * * *", func(ctx context.Context) {
			var (
				cws []entity.CollectWeb
				err error
			)
			defer func() {
				if err != nil {
					g.Log().Errorf(ctx, "Collect analysis save task failed!! err: %+v", err)
				}
			}()
			err = dao.CollectWeb.Ctx(ctx).Scan(&cws)
			if err != nil {
				return
			}
			// 获取最近两天的时间
			dates := helper.GetLastDay(2)
			for _, cw := range cws {
				for _, d := range dates {
					// 收集外部地址访问记录
					err = service.CollectWebAnalysis().SaveRequestAnalysis(ctx, model.SaveRequestAnalysisInput{
						Domain: cw.Domain,
						Date:   d,
					})
					if err != nil {
						return
					}

					// 收集更新书籍纪录
					err = service.CollectBookAnalysis().SaveBookAnalysis(ctx, model.SaveCollectBookAnalysisInput{
						Domain:       cw.Domain,
						Date:         d,
						CollectWebId: int(cw.Id),
					})
					if err != nil {
						return
					}
				}
			}
		})

		if err != nil {
			g.Log().Errorf(ctx, "Failed to start the collect analysis save task. err: %+v", err)
			return
		}
		g.Log().Infof(ctx, "Success to start the collect analysis save task.")
	}
}
