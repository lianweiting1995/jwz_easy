package book_test

import (
	"fmt"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/logic/book"
	"jwz_easy/app/api/internal/model"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	_ "jwz_easy/app/api/internal/logic"
)

func TestSBookChapter_CreateBookChapterContent(t *testing.T) {
	b := book.NewBookChapter()
	ctx := context.Background()

	_, err := b.CreateBookChapterContent(ctx, model.CreateBookChapterContentInput{
		Id:          10086,
		ChapterName: "章节3",
		Index:       3,
		Title:       "陆大神他太撩人",
		Data: []byte(`helloworld
ccccc`),
	})
	if err != nil {
		panic(err)
	}
}

func TestSBookChapter_SaveBookChapterContent(t *testing.T) {
	b := book.NewBookChapter()
	ctx := context.Background()
	_, err := b.SaveBookChapterContent(ctx, model.SaveBookChapterContentInput{
		BookId:      10086,
		Index:       1,
		ChapterName: "章节1",
		Data:        []byte("刺激不"),
	})
	if err != nil {
		panic(err)
	}
}

func TestSBookChapter_GetBookChapterContent(t *testing.T) {
	b := book.NewBookChapter()
	ctx := context.Background()
	data, err := b.GetBookChapterContent(ctx, model.GetBookChapterContentInput{
		BookId: 10086,
		Index:  1,
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(string(data))
}

func TestSBookChapter_DelBookChapterContent(t *testing.T) {
	b := book.NewBookChapter()
	ctx := context.Background()
	err := b.DelBookChapterContent(ctx, model.DelBookChapterContentInput{
		BookId: 1098724,
		Index:  []int{1},
	})
	if err != nil {
		panic(err)
	}
}

func TestSBookChapter_CleanBookChapterContent(t *testing.T) {
	b := book.NewBookChapter()
	ctx := context.Background()

	err := b.CleanBookChapterContent(ctx, model.CleanBookChapterContentInput{
		BookId: 10086,
	})
	if err != nil {
		panic(err)
	}
}
