package collect_test

import (
	"fmt"
	"testing"
	"time"

	"golang.org/x/net/context"

	"jwz_easy/app/api/internal/logic/collect"
	"jwz_easy/app/api/internal/model"
)

func TestSCollect_Content(t *testing.T) {
	s := collect.New()
	ctx := context.TODO()
	result, err := s.Content(ctx, model.CollectContentInput{
		BookName: "demo_2",
		Rules:    `{"encoded": "utf-8", "chapter_url": {"rule": "<a href=\"(.+?)\" title=\"", "replace": ""}, "chapter_vip": {"rule": ""}, "chapter_name": {"rule": "title=\"(.+?)\">", "replace": ""}, "chapter_page": {"rule": "", "replace": ""}, "chapter_text": {"rule": "<div class=\"content\" id=\"content\">(.*?)</div>", "replace": ""}, "chapter_page_beat": {"rule": "》完整章节列表</dt>(.*?)</div></div>", "replace": ""}}`,
		CustomRules: `{"index": {"url": 1, "title": 2}, "chapter": {"rule": "<dd><a href=\"(.*?)\" title=\".*?\">(.*?)</a></dd>", "replace": ""}, "is_flar": false, "is_all_prefix": false,"content": {"rule": "#content", "replace": [
{"rule": "<\/p>"}, {"rule": "<p> "}
]}}`,
		IsProxy:      true,
		Index:        1,
		BookSourceId: 7223,
		Url:          "https://www.43kanshu.com/xiaoshuo/94037036/44385736.html",
		ChapterName:  "第一章 加油吧！打工者！",
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(result)
	time.Sleep(2 * time.Second)
}
