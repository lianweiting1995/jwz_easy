package dashboard

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/admin/dashboard/v1"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) ReadList(ctx context.Context, req *v1.ReadListReq) (res *v1.ReadListRes, err error) {
	output, err := service.BookLog().ReadRankListWithPv(ctx, model.ReadRankListWithPvInput{
		Day:   1,
		Limit: 10,
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}

	ids := helper.Iterate[*model.ReadLogRank, int](output.List, func(rank *model.ReadLogRank) int {
		return rank.BookId
	})
	var books []model.Book
	if len(ids) > 0 {
		output, err := service.Book().List(ctx, model.BookListInput{
			Ids: ids,
		})
		if err != nil {
			return nil, gerror.Cause(err)
		}
		books = output.Books
	}
	bookMap := helper.Map[model.Book, uint, model.Book](books, func(item model.Book, result map[uint]model.Book) {
		result[item.Id] = item
	})

	var result []v1.Book
	helper.Each[model.ReadLogRank](output.List, func(i *model.ReadLogRank) {
		if book, ok := bookMap[uint(i.BookId)]; ok {
			result = append(result, v1.Book{
				ID:    i.BookId,
				Name:  book.Title,
				Cover: book.Cover,
				Desc:  book.Description,
			})
		}
	})

	return (*v1.ReadListRes)(&result), nil
}
