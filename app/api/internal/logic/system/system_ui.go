package system

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/internal/const/system_ui"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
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
		Where("disable = ?", system_ui.DisableTrue).
		OrderDesc("weight").
		Scan(&uis)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Cause(err)
	}
	var IndexIcons []model.IndexIcon

	for _, val := range uis {
		switch val.Type {
		case system_ui.TypeIndexIcon:
			var icon model.IndexIcon
			err := json.Unmarshal([]byte(val.Config), &icon)
			if err != nil {
				return nil, gerror.Cause(err)
			}
			IndexIcons = append(IndexIcons, icon)
		}
	}

	return &model.GetConfigOutput{
		IndexIcons: IndexIcons,
	}, nil
}
