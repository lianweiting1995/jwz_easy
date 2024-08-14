package category

import (
	"context"
	"database/sql"
	"errors"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"strconv"
	"time"

	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
)

func init() {
	service.RegisterCategory(New())
}

func New() service.ICategory {
	return &sCategory{}
}

type sCategory struct {
}

// List 获取分类列表
func (s *sCategory) List(ctx context.Context, input model.CategoryListInput) (map[uint]model.CategoryListOutput, error) {
	var categories []entity.Category
	err := dao.Category.Ctx(ctx).Where("pid = ?", input.Pid).Scan(&categories)
	outputs := map[uint]model.CategoryListOutput{}

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return outputs, gerror.Cause(err)
	}

	for _, cVal := range categories {
		if cVal.Pid > 0 {
			var parent model.CategoryListOutput
			if val, ok := outputs[uint(cVal.Pid)]; ok {
				parent = val
			} else {
				parent = model.CategoryListOutput{}
			}
			children := parent.Children
			parent.Children = append(children, model.Category{
				ID:     cVal.Id,
				Name:   cVal.Name,
				Icon:   cVal.Icon,
				Number: cVal.Number,
			})
			outputs[uint(cVal.Pid)] = parent
		} else {
			var children []model.Category
			if val, ok := outputs[cVal.Id]; ok {
				children = val.Children
			}
			outputs[cVal.Id] = model.CategoryListOutput{
				ID:       cVal.Id,
				Name:     cVal.Name,
				Icon:     cVal.Icon,
				Number:   cVal.Number,
				Children: children,
			}

		}
	}

	return outputs, nil
}

func (s *sCategory) Save(ctx context.Context, input model.CategoryCreateInput) (*model.CategoryCreateOutput, error) {
	var category entity.Category
	err := dao.Category.Ctx(ctx).Scan(&category, do.Category{
		Name: input.Name,
	})

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if category.Id == 0 {
		id, err := dao.Category.Ctx(ctx).InsertAndGetId(do.Category{
			Name: input.Name,
		})
		if err != nil {
			return nil, err
		}
		category.Id = uint(id)
		category.Name = input.Name
	}

	return &model.CategoryCreateOutput{
		ID:   category.Id,
		Name: category.Name,
	}, nil
}

func (s *sCategory) BatchSave(ctx context.Context, inputs []model.CategoryCreateInput) error {
	panic("wait")
}

// GetSexCateWithCache 获取分类且进行缓存
func (s *sCategory) GetSexCateWithCache(ctx context.Context, input model.GetCateInput) ([]entity.Category, error) {
	var category entity.Category
	err := dao.Category.Ctx(ctx).Where("sex = ? and pid = 0", input.Sex).Scan(&category)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	var categories []entity.Category
	err = dao.Category.Ctx(ctx).Cache(gdb.CacheOption{
		Name:     "categories:" + strconv.Itoa(int(input.Sex)),
		Duration: time.Minute * 20,
		Force:    true,
	}).Where("pid = ?", category.Id).Scan(&categories)

	return categories, gerror.Cause(err)
}
