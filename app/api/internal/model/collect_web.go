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
	} `json:"index"` // 章节列表正则匹配后得到的数据的下标
	IsFlar      bool          `json:"is_flar"`       // 是否启用`flaresolverr`请求代理
	IsAllPrefix bool          `json:"is_all_prefix"` // 是否补齐请求路径
	Timeout     time.Duration `json:"timeout"`       // 请求超时时间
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
		Title       CustomRuleInfo `json:"title"`        // 标题
		Author      CustomRuleInfo `json:"author"`       // 作者
		Category    CustomRuleInfo `json:"category"`     // 分类
		Desc        CustomRuleInfo `json:"desc"`         // 简介
		Status      BookStatus     `json:"status"`       // 书籍状态（完本/连载/太监）
		FontSize    CustomRuleInfo `json:"font_size"`    // 字数
	} `json:"info"` // 书籍内容
	Meta struct {
		UpdateFormat string          `json:"update_format"` // 更新时间解析规则
		Description  MetaDescription `json:"description"`   // 详情解析
	} `json:"meta"` // 源数据处理
	Browser BrowserParams `json:"browser"`
}

type MetaDescription struct {
	Replace []RegReplace `json:"replace"`
}

type RegReplace struct {
	Reg   string `json:"reg"`   // 正则查找的值
	Value string `json:"value"` // 替换的值
}

type CustomRuleInfo struct {
	Index      int          `json:"index"`       // 节点索引
	Element    string       `json:"element"`     // 节点
	Split      string       `json:"split"`       // 切割标记
	SplitIndex int          `json:"split_index"` // 切割下标
	Replace    string       `json:"replace"`     // 替换为空的数据
	RegReplace []RegReplace `json:"reg_replace"` // 正则替换
	Attr       string       `json:"attr"`        // 要获取的属性
}

// BookStatus 书籍状态
type BookStatus struct {
	CustomRuleInfo
	Enums []BookStatusEnumStruct `json:"enums"`
}

type BookStatusEnumStruct struct {
	Content string                `json:"content"` // 状态名称
	Status  CollectBookStatusType `json:"status"`  // 状态值（完本/连载）
}

type BrowserParams struct {
	Status  bool   `json:"status"`  // 是否启用
	Element string `json:"element"` // 需要等待加载的节点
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
