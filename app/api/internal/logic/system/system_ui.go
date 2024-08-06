package system

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/internal/const/system_ui"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
	"time"
)

func init() {
	service.RegisterSystemUi(New())
}

func New() service.ISystemUi {
	return &sSystemUi{}
}

type sSystemUi struct {
}

// GetConfig 获取配置数据
func (s *sSystemUi) GetConfig(ctx context.Context, input model.GetConfigInput) (*model.GetConfigOutput, error) {
	var uis []entity.SystemUi
	err := dao.SystemUi.Ctx(ctx).
		Cache(gdb.CacheOption{
			Name:     "system_ui",
			Duration: 5 * time.Minute,
			Force:    true,
		}).
		Where("disable = ?", system_ui.DisableTrue).
		OrderDesc("weight").
		Scan(&uis)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Cause(err)
	}
	var (
		indexIcons []model.IndexIcon
		links      []model.Link
		scripts    []model.Script
	)

	for _, val := range uis {
		switch val.Type {
		case system_ui.TypeIndexIcon:
			var icon model.IndexIcon
			err := json.Unmarshal([]byte(val.Config), &icon)
			if err != nil {
				return nil, gerror.Cause(err)
			}
			indexIcons = append(indexIcons, icon)
		case system_ui.TypeLink:
			var link model.Link
			err := json.Unmarshal([]byte(val.Config), &link)
			if err != nil {
				return nil, gerror.Cause(err)
			}
			links = append(links, link)
		case system_ui.TypeScript:
			var script model.Script
			err := json.Unmarshal([]byte(val.Config), &script)
			if err != nil {
				return nil, gerror.Cause(err)
			}
			scripts = append(scripts, script)
		}
	}

	return &model.GetConfigOutput{
		IndexIcons: indexIcons,
		Scripts:    scripts,
		Links:      links,
	}, nil
}
