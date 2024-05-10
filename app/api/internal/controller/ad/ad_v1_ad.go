package ad

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/api/ad/v1"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model/entity"
)

func (c *ControllerV1) Ad(ctx context.Context, req *v1.AdReq) (res *v1.AdRes, err error) {
	t := req.Type
	record, err := dao.Ad.Ctx(ctx).Where("expire_at > ?", time.Now().Format(time.DateTime)).
		Where("type = ?", t).Limit(5).OrderDesc("id").All()
	var ads []entity.Ad
	if err == nil {
		err = record.Structs(&ads)
	}
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}

	var re []v1.Ad
	for _, val := range ads {
		re = append(re, v1.Ad{
			Title: val.Title,
			Image: val.Cover,
			Url:   val.Link,
		})
	}

	return &v1.AdRes{
		Ads: re,
	}, gerror.NewCode(gcode.CodeNotImplemented)
}
