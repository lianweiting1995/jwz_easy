package ad

import (
	"context"
	"jwz_easy/app/api/internal/model"
)

func init() {

}

type sAd struct {
}

func (s *sAd) List(ctx context.Context, input model.AdInput) (model.AdOutput, error) {
	return model.AdOutput{}, nil
}
