package book

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/admin/book/v1"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
)

func (c *ControllerV1) Recommend(ctx context.Context, req *v1.RecommendReq) (res *v1.RecommendRes, err error) {
	d := dao.BookRecommend.Ctx(ctx)

	count, err := d.Count()
	if err != nil {
		return nil, gerror.Cause(err)
	}

	var recommends []entity.BookRecommend
	err = dao.BookRecommend.Ctx(ctx).OrderDesc("id").Scan(&recommends)
	if err != nil {
		return nil, err
	}

	bookIds := helper.Iterate[entity.BookRecommend, uint](recommends, func(recommend entity.BookRecommend) uint {
		return recommend.BookId
	})

	var books []entity.Book
	err = dao.Book.Ctx(ctx).WhereIn("id", bookIds).Scan(&books)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	list := helper.Iterate[entity.Book, *v1.Book](books, func(book entity.Book) *v1.Book {
		return &v1.Book{
			ID:           book.Id,
			Title:        book.Title,
			Desc:         book.Description,
			AuthorId:     book.AuthorId,
			Cover:        service.Book().GetCover(ctx, book),
			IsFinish:     book.IsFinish,
			LastUpdateAt: book.LastUpdateAt.String(),
			CreateAt:     book.CreatedAt.String(),
			UpdateAt:     book.UpdatedAt.String(),
		}
	})

	// 获取作者信息
	err = getAuthors(ctx, books, list)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	// 获取分类信息
	err = getCategory(ctx, books, list)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	// 获取标签信息
	err = getTags(ctx, books, list)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	// 获取源数据
	err = getSources(ctx, books, list)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	bookMap := helper.Map[*v1.Book, uint, *v1.Book](list, func(item *v1.Book, result map[uint]*v1.Book) {
		result[item.ID] = item
	})

	return &v1.RecommendRes{
		Count: count,
		List: helper.Iterate[entity.BookRecommend, v1.Recommend](recommends, func(recommend entity.BookRecommend) v1.Recommend {
			var book v1.Book
			if b, ok := bookMap[recommend.BookId]; ok {
				book = *b
			}
			return v1.Recommend{
				ID:     recommend.Id,
				Book:   book,
				Weight: recommend.Weight,
			}
		}),
	}, nil
}
