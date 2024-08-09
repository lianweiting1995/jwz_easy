package collect_web

import (
	"database/sql"
	"errors"
	"fmt"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/const/collect_web"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"net/url"
	"time"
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

func (s *sCollectWeb) FirstCache(ctx context.Context, id int, data *entity.CollectWeb) (err error) {
	var cwRecord gdb.Record
	// 获取资源数据
	cwRecord, err = dao.CollectWeb.Ctx(ctx).Cache(gdb.CacheOption{
		Name:     fmt.Sprintf("collect_web:%d", id),
		Duration: 10 * time.Minute,
		Force:    false,
	}).Where("status = ?", collect_web.StatusTrue).
		Where("id = ?", id).
		One()
	if err != nil {
		err = gerror.Cause(err)
		return
	}
	err = cwRecord.Struct(&data)

	return gerror.Cause(err)
}

// FirstCacheWithDomain 根据域名生成缓存
func (s *sCollectWeb) FirstCacheWithDomain(ctx context.Context, domain string, data *entity.CollectWeb) (err error) {
	var cwRecord gdb.Record
	// 获取资源数据
	cwRecord, err = dao.CollectWeb.Ctx(ctx).Cache(gdb.CacheOption{
		Name:     fmt.Sprintf("collect_web_domain:%s", domain),
		Duration: 10 * time.Minute,
		Force:    false,
	}).Where("status = ?", collect_web.StatusTrue).
		Where("domain = ?", domain).
		One()
	if err != nil {
		err = gerror.Cause(err)
		return
	}
	err = cwRecord.Struct(&data)

	return gerror.Cause(err)
}

// CleanCache 清理缓存
func (s *sCollectWeb) CleanCache(ctx context.Context, input model.CleanCacheInput) error {
	_, err := g.Redis().Del(ctx, fmt.Sprintf("SelectCache:collect_web_show_list"),
		fmt.Sprintf("SelectCache:collect_web_domain:%s", input.Domain),
		fmt.Sprintf("SelectCache:collect_web:%d", input.ID))

	return gerror.Cause(err)
}

// GetShowCollectWebIds 获取要展示的站点ID
func (s *sCollectWeb) GetShowCollectWebIds(ctx context.Context) ([]uint, error) {
	var collectWeb []entity.CollectWeb
	err := dao.CollectWeb.Ctx(ctx).Cache(gdb.CacheOption{
		Name:     "collect_web_show_list",
		Duration: 20 * time.Minute,
	}).Where("is_show_list = ?", collect_web.IsShowListTrue).
		Scan(&collectWeb)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Cause(err)
	}
	var ids []uint
	for _, val := range collectWeb {
		ids = append(ids, val.Id)
	}

	return ids, nil
}

func (s *sCollectWeb) FormatRequestUrl(ctx context.Context, input model.FormatRequestInput) (string, error) {
	var collectWeb entity.CollectWeb
	if input.CollectWeb == nil {
		err := s.FirstCache(ctx, input.CollectWebId, &collectWeb)
		if err != nil {
			return "", gerror.Cause(err)
		}
	} else {
		collectWeb = *input.CollectWeb
	}
	parseUrl, err := url.Parse(input.Url)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s://%s%s", collectWeb.Scheme, collectWeb.Domain, parseUrl.Path), nil
}
