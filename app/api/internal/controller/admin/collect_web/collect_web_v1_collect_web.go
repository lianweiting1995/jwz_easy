package collect_web

import (
	"context"
	"encoding/json"
	v1 "jwz_easy/app/api/admin/collect_web/v1"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"slices"
)

func (c *ControllerV1) CollectWeb(ctx context.Context, req *v1.CollectWebReq) (res *v1.CollectWebRes, err error) {
	var collectWebs []entity.CollectWeb
	d := dao.CollectWeb.Ctx(ctx)
	if req.Name != "" {
		d = d.WhereLike("name", "%"+req.Name+"%")
	}
	if req.Domain != "" {
		d = d.WhereLike("domain", "%"+req.Domain+"%")
	}
	if req.Status != 0 {
		d = d.Where("status = ?", req.Status)
	}
	if req.Scheme != "" {
		d = d.Where("scheme = ?", req.Scheme)
	}
	if req.IsUseProxy != 0 {
		d = d.Where("is_use_proxy = ?", req.IsUseProxy)
	}
	err = d.Page(req.Page, req.PageSize).OrderDesc("id").Scan(&collectWebs)
	if err != nil {
		return nil, err
	}

	count, err := d.Count()
	if err != nil {
		return nil, err
	}

	var fillStatusFn = func(cw model.CollectWebCustomRule) model.CollectWebCustomRule {
		alreadyStatus := helper.Iterate[model.BookStatusEnumStruct, model.CollectBookStatusType](cw.Info.Status.Enums, func(bses model.BookStatusEnumStruct) model.CollectBookStatusType {
			return bses.Status
		})
		for _, s := range []model.CollectBookStatusType{model.CollectBookStatusFinish, model.CollectBookStatusLoading} {
			if !slices.Contains(alreadyStatus, s) {
				cw.Info.Status.Enums = append(cw.Info.Status.Enums, model.BookStatusEnumStruct{
					Content: "",
					Status:  s,
				})
			}
		}

		return cw
	}

	return &v1.CollectWebRes{
		List: helper.Iterate[entity.CollectWeb, v1.CollectWeb](collectWebs, func(web entity.CollectWeb) v1.CollectWeb {
			var (
				rule       model.CollectWebRule
				customRule model.CollectWebCustomRule
			)
			_ = json.Unmarshal([]byte(web.Rule), &rule)
			_ = json.Unmarshal([]byte(web.CustomRules), &customRule)

			customRule = fillStatusFn(customRule)

			return v1.CollectWeb{
				Id:          web.Id,
				Name:        web.Name,
				Domain:      web.Domain,
				Rule:        rule,
				CustomRules: customRule,
				Status:      web.Status,
				IsUseProxy:  web.IsUseProxy,
				Scheme:      web.Scheme,
				Weight:      web.Weight,
				CreatedAt:   web.CreatedAt.String(),
				UpdatedAt:   web.UpdatedAt.String(),
				CollectType: model.CollectType(web.CollectType),
			}
		}),
		Count: count,
	}, nil
}
