package listener

import (
	"encoding/json"
	"fmt"
	"github.com/gogf/gf/v2/errors/gerror"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/event"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
)

type GoFundCacheListener struct{}

func (g GoFundCacheListener) Handle(ctx context.Context, e event.Event) error {
	var bookId uint

	switch e.Name {
	case event.BookSaveEvent:
		var payload event.BookSavePayload
		err := json.Unmarshal(e.Payload, &payload)
		if err != nil {
			return gerror.Cause(err)
		}
		bookId = uint(payload.BookId)
	case event.BookSourceEvent:
		var payload event.BookSourcePayload
		err := json.Unmarshal(e.Payload, &payload)
		if err != nil {
			return gerror.Cause(err)
		}
		bookId = payload.BookId
	}

	var book entity.Book
	err := dao.Book.Ctx(ctx).Where("id = ?", bookId).Scan(&book)
	if err != nil {
		return gerror.Cause(err)
	}
	books, err := service.Book().FormatBooks(ctx, []entity.Book{book})
	if err != nil {
		return gerror.Cause(err)
	}
	for _, val := range books {
		err = service.Collect().PushGoFund(ctx, model.PushGofundInput{
			BookId:   uint32(val.Id),
			BookName: val.Title,
			Author: struct {
				Id   uint
				Name string
			}{Id: val.AuthorId, Name: val.Author},
			Description: val.Description,
			Cover:       val.Cover,
			Tags:        val.Tags,
			Cates:       val.Cates,
		})
		if err != nil {
			break
		}
	}

	fmt.Println("")

	return gerror.Cause(err)
}

func (g GoFundCacheListener) Listener() []event.EventType {
	return []event.EventType{
		event.BookSaveEvent,
		//event.BookSourceEvent,
	}
}

func NewIGoFundCacheListener() IListener {
	return GoFundCacheListener{}
}
