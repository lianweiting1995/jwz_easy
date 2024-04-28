package book_source

import "jwz_easy/app/api/internal/service"

func init() {
	service.RegisterBookSource(New())
}

type sBookSource struct {
}

func New() service.IBookSource {
	return &sBookSource{}
}
