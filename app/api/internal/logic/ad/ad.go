package ad

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
)

func init() {
	service.RegisterAd(New())
}

func New() service.IAd {
	return &sAd{}
}

type sAd struct {
}

func (s *sAd) List(ctx context.Context, input model.AdInput) (*model.AdOutput, error) {
	var ads []entity.Ad
	err := dao.Ad.Ctx(ctx).Where("type", input.Type).
		Where("expire_at > ?", time.Now().Format(time.DateTime)).
		Limit(input.Limit).
		Scan(&ads)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Cause(err)
	}
	var reAds []model.Ad
	for _, val := range ads {
		reAds = append(reAds, model.Ad{
			Title:  val.Title,
			Desc:   val.Desc,
			Url:    val.Link,
			Img:    val.Cover,
			Target: val.Target,
		})
	}

	return &model.AdOutput{
		Items: reAds,
	}, nil
}
