package ad

import (
	"context"
	"jwz_easy/app/api/internal/model"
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

func (s *sAd) List(ctx context.Context, input model.AdInput) (model.AdOutput, error) {
	return model.AdOutput{}, nil
}
