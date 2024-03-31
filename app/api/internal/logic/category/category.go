package category

import (
	"context"

	"jwz_easy/app/api/internal/model"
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
	return nil, nil
}
