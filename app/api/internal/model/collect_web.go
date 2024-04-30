package model

import "time"

type CollectWebDetailInput struct {
	Domain string
}

type CollectWebDetailOutput struct {
	Rules string
}

// CollectWebRule 数据库解析的结构体
type CollectWebRule struct {
	Encoded    string `json:"encoded"`
	ChapterUrl struct {
		Rule    string `json:"rule"`
		Replace string `json:"replace"`
	} `json:"chapter_url"`
	ChapterVip struct {
		Rule string `json:"rule"`
	} `json:"chapter_vip"`
	ChapterName struct {
		Rule    string `json:"rule"`
		Replace string `json:"replace"`
	} `json:"chapter_name"`
	ChapterPage struct {
		Rule    string `json:"rule"`
		Replace string `json:"replace"`
	} `json:"chapter_page"`
	ChapterText struct {
		Rule    string `json:"rule"`
		Replace string `json:"replace"`
	} `json:"chapter_text"`
	ChapterPageBeat struct {
		Rule    string `json:"rule"`
		Replace string `json:"replace"`
	} `json:"chapter_page_beat"`
}

type CollectWebCustomRule struct {
	Chapter struct {
		Rule    string `json:"rule"`
		Replace string `json:"replace"`
	} `json:"chapter"`
	Index struct {
		Url   int `json:"url"`
		Title int `json:"title"`
	} `json:"index"`
	IsFlar      bool          `json:"is_flar"`
	IsAllPrefix bool          `json:"is_all_prefix"`
	Timeout     time.Duration `json:"timeout"`
}
