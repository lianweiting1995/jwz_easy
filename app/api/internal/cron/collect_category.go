package cron

import (
	"context"
	"fmt"

	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model/entity"

	"github.com/gogf/gf/v2/frame/g"
)

type CollectCategoryCron struct {
}

type cateList struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Image string `json:"image"`
	List  []cate `json:"list"`
}

type cate struct {
	ID    uint   `json:"id"`
	Name  string `json:"name"`
	Image string `json:"image"`
}

func (c CollectCategoryCron) Handle(ctx context.Context) {
	// 获取多个父类数据
	sourceCates := []cateList{
		{
			Name: "男频",
			ID:   1,
		},
		{
			Name: "女频",
			ID:   2,
		},
		{
			Name: "二次元",
			ID:   3,
		},
		{
			Name: "劲松",
			ID:   4,
		},
	}

	parentRelation, err := saveParentCategory(ctx, sourceCates)
	if err != nil {
		g.Log().Error(ctx, err)
		return
	}
	fmt.Println(parentRelation)

	// TODO:: 保存子类

	// result, err := service.Category().Save(ctx, model.CategoryCreateInput{
	//	Name: "男生",
	// })
	// if err != nil {
	//	g.Log().Errorf(ctx, "%+v", err)
	// }
	// g.Log().Infof(ctx, "%+v", result)
}

// saveParentCategory 保存父类数据，存储新的分类
func saveParentCategory(ctx context.Context, sourceCates []cateList) (map[uint]uint, error) {
	sourceCatesId := map[string]uint{}
	sourceNames := []string{}
	for _, val := range sourceCates {
		sourceNames = append(sourceNames, val.Name)
		sourceCatesId[val.Name] = val.ID
	}

	// 获取已有的分类ID
	parentResult, err := dao.Category.Ctx(ctx).
		WhereIn("name", sourceNames).
		Fields("id", "name").
		All("pid = 0")
	if err != nil {
		return nil, err
	}

	// 获取已有的父类
	var categorys []entity.Category
	err = parentResult.Structs(&categorys)
	if err != nil {
		return nil, err
	}
	parentCatesMap := map[string]uint{}
	for _, cateVal := range categorys {
		parentCatesMap[cateVal.Name] = cateVal.Id
	}

	// 新增父类
	parentCreate := []entity.Category{}
	for _, sourceCateVal := range sourceCates {
		if _, ok := parentCatesMap[sourceCateVal.Name]; !ok {
			parentCreate = append(parentCreate, entity.Category{
				Name: sourceCateVal.Name,
				Icon: sourceCateVal.Image,
				Pid:  0,
			})
		}
	}
	if len(parentCreate) > 0 {
		_, err = dao.Category.Ctx(ctx).Insert(parentCreate)
		if err != nil {
			return nil, err
		}
	}

	// 获取新增后的的父类
	parentResult, err = dao.Category.Ctx(ctx).
		WhereIn("name", sourceNames).
		Fields("id", "name").
		All("pid = 0")
	if err != nil {
		return nil, err
	}
	err = parentResult.Structs(&categorys)

	relation := map[uint]uint{}
	for _, val := range categorys {
		if _, ok := sourceCatesId[val.Name]; ok {
			relation[sourceCatesId[val.Name]] = val.Id
		}
	}

	return relation, err
}

func NewICollectCategoryCron() ICron {
	return CollectCategoryCron{}
}
