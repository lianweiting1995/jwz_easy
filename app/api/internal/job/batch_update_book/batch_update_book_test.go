package batch_update_book_test

import (
	"encoding/json"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/job/batch_update_book"
	_ "jwz_easy/app/api/internal/logic"
	"testing"
)

func TestBatchUpdateBookJob_Exec(t *testing.T) {
	ctx := context.Background()
	j := batch_update_book.NewIBatchUpdateBookJob()
	data, _ := json.Marshal(batch_update_book.BatchUpdateBookPayload{
		StartId: 1098738,
		EndId:   1098739,
	})
	err := j.Exec(ctx, data)
	if err != nil {
		panic(err)
	}
}
