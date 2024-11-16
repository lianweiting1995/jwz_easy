package category_test

import (
	"fmt"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/logic/category"
	"jwz_easy/app/api/internal/model"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	_ "jwz_easy/app/api/internal/logic"
)

func TestSCategory_GetCategoryTagsWithCache(t *testing.T) {
	ctx := context.Background()

	s := category.New()
	o, err := s.GetCategoryTagsWithCache(ctx, model.GetCategoryTagsWithCacheInput{
		Sex:        1,
		CategoryId: 69,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(o.Tags)
}
