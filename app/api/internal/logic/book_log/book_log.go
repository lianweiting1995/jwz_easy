package book_log

import (
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

type sBookLog struct {
}

func init() {
	service.RegisterBookLog(New())
}

func New() service.IBookLog {
	return &sBookLog{}
}

func (s *sBookLog) Save(ctx context.Context, input model.BookLogInput) error {

	return nil
}
