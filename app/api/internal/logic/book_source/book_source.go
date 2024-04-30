package book_source

import (
	"errors"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/service"
)

type sBookSource struct {
}

func init() {
	service.RegisterBookSource(New())
}

func New() service.IBookSource {
	return &sBookSource{}
}

// UpdateWithId update content with id
func (s *sBookSource) UpdateWithId(ctx context.Context, input model.BookSourceUpdateWithIdInput) error {
	if input.Id == 0 {
		return gerror.Cause(errors.New("id is empty"))
	}

	var (
		bookSource do.BookSource
		update     bool
	)
	if input.Content != nil {
		bookSource.Content = input.Content
		update = true
	}
	if input.LastCollectAt.Unix() != 0 {
		bookSource.LastCollectAt = gtime.New(input.LastCollectAt)
	}

	if update {
		_, err := dao.BookSource.Ctx(ctx).Where("id = ?", input.Id).Update(bookSource)
		if err != nil {
			return gerror.Cause(err)
		}
	}

	return nil
}
