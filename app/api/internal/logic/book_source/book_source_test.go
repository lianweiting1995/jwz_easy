package book_source

import (
	"fmt"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/model"
	"testing"
)

func TestSBookSource_GetCollectSources(t *testing.T) {
	n := New()
	result, err := n.GetCollectSources(context.TODO(), model.GetCollectSourcesInput{
		BookId: 1,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
}
