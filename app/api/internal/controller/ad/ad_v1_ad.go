package ad

import (
	"context"

	"jwz_easy/app/api/api/ad/v1"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) Ad(ctx context.Context, req *v1.AdReq) (res *v1.AdRes, err error) {
	ads, err := service.Ad().List(ctx, model.AdInput{
		Type:  req.Type,
		Limit: req.Limit,
	})
	if err != nil {
		return
	}

	var re []v1.Ad
	for _, val := range ads.Items {
		re = append(re, v1.Ad{
			Title:  val.Title,
			Desc:   val.Desc,
			Image:  val.Img,
			Url:    val.Url,
			Target: val.Target,
		})
	}

	return &v1.AdRes{
		Ads: re,
	}, nil
}
