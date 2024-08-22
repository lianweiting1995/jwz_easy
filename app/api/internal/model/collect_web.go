package model

import (
	"jwz_easy/app/api/internal/model/entity"
	"time"
)

type CollectWebDetailInput struct {
	Domain string
	Id     int
}

type CollectWebDetailOutput struct {
	Rules      string
	CustomRule string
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
		Rule string `json:"rule"`
		Page struct {
			Element string `json:"element"` // 节点
		} `json:"page"` // 是否开启章节分页
		Parent struct {
			Element string `json:"element"` // 父节点
			Index   int    `json:"index"`   // 父节点所在的位置
		} `json:"parent"` // 章节父节点
		Element string `json:"element"` // 采集的节点
		Index   int    `json:"index"`   //采集的第几个节点
		Replace string `json:"replace"`
	} `json:"chapter"` // 章节的正则规则
	Index struct {
		Url   int `json:"url"`
		Title int `json:"title"`
	} `json:"index"` // 正则匹配后得到的数据的下标
	IsFlar      bool          `json:"is_flar"`       // 是否启用`flaresolverr`请求代理
	IsAllPrefix bool          `json:"is_all_prefix"` // 是否补齐请求路径
	Timeout     time.Duration `json:"timeout"`       // 请求超时时间
	ChapterPath string        `json:"chapter_path"`  // 保存图片的相对路径
	Content     struct {
		Rule    string `json:"rule"` // 获取正文的正则
		Replace []struct {
			Rule    string `json:"rule"`    // 替换的正则
			Content string `json:"content"` // 替换的内容
		} `json:"replace"` // 替换
		Page struct {
			Element string `json:"element"` // 下一页的节点
			Value   string `json:"value"`   // 匹配的文本
			Index   int    `json:"index"`   // 所处的位置
		} `json:"page"` // 是否开启章节分页
	} `json:"content"` // 正文的章节规则
	Info struct {
		Update      CustomRuleInfo `json:"update"`       // 更新日期
		LastChapter CustomRuleInfo `json:"last_chapter"` // 最后章节
		Cover       CustomRuleInfo `json:"cover"`        // 封面
	} `json:"info"` // 书籍内容
	Meta struct {
		UpdateFormat string `json:"update_format"`
	} `json:"meta"`
}

type CustomRuleInfo struct {
	Index      int    `json:"index"`
	Element    string `json:"element"`
	Split      string `json:"split"`
	SplitIndex int    `json:"split_index"`
}

type MetaStruct struct {
	Index int
}

type FormatRequestInput struct {
	Url          string
	CollectWebId int
	CollectWeb   *entity.CollectWeb
}

type CleanCacheInput struct {
	ID     uint
	Domain string
}
