package collect_web

import (
	"github.com/gogf/gf/v2/errors/gerror"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/const/collect_web"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
)

func init() {
	service.RegisterCollectWeb(New())
}

type sCollectWeb struct {
}

func New() service.ICollectWeb {
	return &sCollectWeb{}
}

// DetailWithDomain 根据域名获取详情
func (s *sCollectWeb) DetailWithDomain(ctx context.Context, input model.CollectWebDetailInput) (*model.CollectWebDetailOutput, error) {
	var collectWeb entity.CollectWeb
	err := dao.CollectWeb.Ctx(ctx).Where("domain = ?", input.Domain).Scan(&collectWeb)

	if err != nil {
		return nil, gerror.Cause(err)
	}

	if collectWeb.Status == collect_web.StatusFalse {
		return nil, gerror.New("current source is disable")
	}

	return &model.CollectWebDetailOutput{
		Rules:      collectWeb.Rule,
		CustomRule: collectWeb.CustomRules,
	}, gerror.Cause(err)
}

func (s *sCollectWeb) DetailWithId(ctx context.Context, input model.CollectWebDetailInput) (*model.CollectWebDetailOutput, error) {
	var collectWeb entity.CollectWeb

	err := dao.CollectWeb.Ctx(ctx).Where("id=?", input.Id).Scan(&collectWeb)
	if err != nil {

	}

	return nil, nil
}

func (s *sCollectWeb) FirstCache(ctx context.Context, id int, data *entity.CollectWeb) error {

	return nil
}
