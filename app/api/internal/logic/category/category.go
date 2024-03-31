package category

import (
	"context"
	"database/sql"
	"errors"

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

func (s *sCategory) List(ctx context.Context, input model.CategoryListInput) ([]model.CategoryListOutput, error) {
	var categorys []entity.Category
	err := dao.Category.Ctx(ctx).Scan(&categorys, do.Category{
		Name: "3",
	})

	return nil, err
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
