package collect_test

import (
	"fmt"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/logic/collect"
	"jwz_easy/app/api/internal/model"
	"testing"
)

func TestSCollect_Content(t *testing.T) {
	input := model.CollectContentInput{
		Url:   "https://www.huanxiangji.com/book/2750/",
		Rules: `{"encoded": "gbk", "chapter_url": {"rule": "<li><a href=\"(.+?)\">", "replace": ""}, "chapter_vip": {"rule": ""}, "chapter_name": {"rule": "<li><a href=\".+?\">([\\s\\S]*?)</a></li>", "replace": ""}, "chapter_page": {"rule": "", "replace": ""}, "chapter_text": {"rule": "<div class=\"content\" id=\"content\">(.*?)</div>", "replace": ""}, "chapter_page_beat": {"rule": "》最新章节</h2>(.*?)<div class=\"listpage\">", "replace": ""}}`,
	}
	s := collect.New()
	result, err := s.Content(context.TODO(), input)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%+v\n", result)
}
