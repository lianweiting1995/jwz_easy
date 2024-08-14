package search_history

import (
	"database/sql"
	"errors"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gmlock"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
)

type sSearchHistory struct {
}

func init() {
	service.RegisterSearchHistory(New())
}

func New() service.ISearchHistory {
	return &sSearchHistory{}
}

// Push 投递检索
func (s *sSearchHistory) Push(ctx context.Context, input model.SearchInput) error {
	// 加锁，避免并发写入数据重复
	gmlock.Lock(input.Keyword)
	defer gmlock.Unlock(input.Keyword)

	var search entity.SearchHistory
	err := dao.SearchHistory.Ctx(ctx).Where("keyword = ? and uid = ?", input.Keyword, input.Uid).Scan(&search)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			_, err = dao.SearchHistory.Ctx(ctx).Data(do.SearchHistory{
				Keyword: input.Keyword,
				Uid:     input.Uid,
				Number:  1,
			}).Insert()
			return gerror.Cause(err)
		} else {
			return gerror.Cause(err)
		}
	}

	_, err = dao.SearchHistory.Ctx(ctx).Where("id = ?", search.Id).Increment("number", 1)

	return gerror.Cause(err)
}
