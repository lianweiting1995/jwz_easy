package book

import (
	"context"
	"database/sql"
	"errors"
	"sync"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/api/book/v1"
	ctx2 "jwz_easy/app/api/internal/const/ctx"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model/entity"
)

type keyWords struct {
	Number int
	Key    string
}

func (c *ControllerV1) SearchRecommend(ctx context.Context, req *v1.SearchRecommendReq) (res *v1.SearchRecommendRes, err error) {
	wg := sync.WaitGroup{}

	// 获取推荐的作者
	// TODO

	// 获取推荐的关键字
	wg.Add(1)
	var keyArr []string
	go func() {
		defer func() {
			wg.Done()
		}()
		var keys []keyWords
		err = dao.SearchHistory.Ctx(ctx).WhereNotIn("key", req.SearchKeyWords).
			Fields("count(id) as number", "key").
			Group("key").
			OrderDesc("number").
			Limit(20).
			Scan(&keys)
		if err == nil {
			for _, val := range keys {
				keyArr = append(keyArr, val.Key)
			}
		}
	}()

	// 获取推荐的标签
	var bookTagArr []v1.BookTag
	wg.Add(1)
	go func() {
		defer func() {
			wg.Done()
		}()
		var tags []entity.BookTag
		err = dao.BookTag.Ctx(ctx).OrderDesc("search_number").
			Limit(20).
			Scan(&tags)
		if err == nil {
			for _, val := range tags {
				bookTagArr = append(bookTagArr, v1.BookTag{
					ID:   val.Id,
					Name: val.Name,
				})
			}
		}
	}()

	// 获取检索记录
	var history []string
	wg.Add(1)
	go func() {
		defer func() {
			wg.Done()
		}()

		uid := ctx.Value(ctx2.UID).(int64)

		if uid != 0 {
			var userHistory []entity.SearchHistory
			err = dao.SearchHistory.Ctx(ctx).Where("uid = ?", uid).
				Fields("key").
				OrderDesc("desc").
				Limit(20).
				Scan(&userHistory)
			if err == nil {
				for _, val := range userHistory {
					history = append(history, val.Key)
				}
			}
		}

	}()

	wg.Wait()

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}

	return &v1.SearchRecommendRes{
		Keywords: keyArr,
		Tags:     bookTagArr,
		History:  history,
	}, nil
}
