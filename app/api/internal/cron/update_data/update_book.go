package update_data

import (
	"encoding/json"
	"jwz_easy/app/api/internal/const/book"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/service"
	"time"

	"golang.org/x/net/context"

	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
)

// 更新书籍信息
type updateBookCron struct {
	cron.CronParams
}

func (u *updateBookCron) Exec(ctx context.Context) (err error) {
	var data model.UpdateBookCron
	err = json.Unmarshal([]byte(u.Params), &data)
	if err != nil {
		return
	}

	// 检索是否完结
	var books []entity.Book
	if data.Ids != nil {
		err = dao.Book.Ctx(ctx).
			Where("(cover = '' or last_chapter_name = '' or is_finish <> ? or last_update_at <= ?)",
				book.FinishEnd, time.Now().Add(-24*time.Hour).Format(time.DateTime)).
			WhereIn("id", data.Ids).
			Fields("id", "last_book_source_id").
			Scan(&books)
	} else {
		err = dao.Book.Ctx(ctx).
			Where("(cover = '' or last_chapter_name = '' or is_finish <> ? or last_update_at <= ?)",
				book.FinishEnd, time.Now().Add(-24*time.Hour).Format(time.DateTime)).
			WhereBetween("id", data.StartId, data.EndId).
			Fields("id", "last_book_source_id").
			Scan(&books)
	}
	if err != nil {
		return
	}

	// 投递刷新书籍队列
	err = service.Book().RefreshBookInfoWithQueue(ctx, books)

	return
}

func NewIUpdateBookCron() cron.IHandle {
	return &updateBookCron{}
}
