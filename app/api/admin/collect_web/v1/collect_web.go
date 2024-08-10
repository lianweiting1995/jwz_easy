package v1

import (
	"github.com/gogf/gf/v2/frame/g"
	"jwz_easy/app/api/internal/model/entity"
	"time"
)

type CollectWebReq struct {
	g.Meta   `path:"/collect-web" method:"get" tags:"Admin,CollectWeb" summary:"获取站点列表"`
	Keyword  string `p:"keyword"`
	Page     int    `p:"page" v:"required"`
	PageSize int    `p:"page_size" v:"required|max:100"`
}

type CollectWebRes struct {
	g.Meta `mime:"application/json"`
	List   []CollectWeb
	Count  int
}

type CollectWeb struct {
	Id          uint       `json:"id"`
	Name        string     `json:"name" description:"名称"`
	Domain      string     `json:"domain" description:"采集域名"`
	Rule        Rule       `json:"rule" description:"规则"`
	CustomRules CustomRule `json:"custom_rules" description:"自定义规则"`
	Status      int        `json:"status" description:"站点状态：1=正常使用,2=已停用"`
	IsUseProxy  int        `json:"is_use_proxy" description:"是否使用代理：1=使用,2=不使用"`
	Scheme      string     `json:"scheme" description:"协议类型"`
	Weight      int        `json:"weight" description:"分配的权重"`
	CreatedAt   string     `json:"created_at"`
	UpdatedAt   string     `json:"updated_at"`
}

type Rule struct {
	Encoded string `json:"encoded"`
}

type CustomRule struct {
	Chapter struct {
		Rule    string `json:"rule"`
		Element string `json:"element"`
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
	} `json:"content"` // 正文的章节规则
	Info struct {
		Update      CustomRules `json:"update"`       // 更新日期
		LastChapter CustomRules `json:"last_chapter"` // 最后章节
		Cover       CustomRules `json:"cover"`        // 封面
	} `json:"info"` // 书籍内容
	Meta struct {
		UpdateFormat string `json:"update_format"` // 爬取的更新时间的格式
	} `json:"meta"`
}

type CustomRules struct {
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

type CollectWebCreateReq struct {
	g.Meta      `path:"/collect-web" method:"put" tags:"Admin,CollectWeb" summary:"新增站点"`
	Name        string     `p:"name" v:"required" description:"名称"`
	Domain      string     `p:"domain" v:"required" description:"采集域名"`
	Rule        Rule       `p:"rule" description:"规则"`
	CustomRules CustomRule `p:"custom_rules" description:"自定义规则"`
	Status      int        `p:"status" v:"required|in:1,2" description:"站点状态：1=正常使用,2=已停用"`
	IsUseProxy  int        `p:"is_use_proxy" v:"required|in:1,2" description:"是否使用代理：1=使用,2=不使用"`
	Scheme      string     `p:"scheme" v:"required|in:http,https" description:"协议类型"`
	Weight      int        `p:"weight" description:"分配的权重"`
}

type CollectWebCreateRes struct {
	g.Meta `mime:"application/json"`
}

type CollectWebDetailReq struct {
	g.Meta `path:"/collect-web/:id" method:"get" tags:"Admin,CollectWeb" summary:"站点信息"`
	ID     int `p:"id" v:"required"`
}

type CollectWebDetailRes struct {
	g.Meta     `mime:"application/json"`
	Rule       Rule        `json:"rule"`
	CustomRule CustomRules `json:"custom_rule"`
}

type CollectWebSaveReq struct {
	g.Meta      `path:"/collect-web/:id" method:"post" tags:"Admin,CollectWeb" summary:"更新站点信息"`
	ID          int        `p:"id" v:"required"`
	Name        string     `p:"name" v:"required" description:"名称"`
	Domain      string     `p:"domain" v:"required" description:"采集域名"`
	Rule        Rule       `p:"rule" description:"规则"`
	CustomRules CustomRule `p:"custom_rules" description:"自定义规则"`
	Status      int        `p:"status" v:"required|in:1,2" description:"站点状态：1=正常使用,2=已停用"`
	IsUseProxy  int        `p:"is_use_proxy" v:"required|in:1,2" description:"是否使用代理：1=使用,2=不使用"`
	Scheme      string     `p:"scheme" v:"required|in:http,https" description:"协议类型"`
	Weight      int        `p:"weight" description:"分配的权重"`
}

type CollectWebSaveRes struct {
	g.Meta `mime:"application/json"`
}

type CollectWebDelReq struct {
	g.Meta `path:"/collect-web/:id" method:"delete" tags:"Admin,CollectWeb" summary:"删除站点"`
	ID     int `p:"id" v:"required"`
}

type CollectWebDelRes struct {
	g.Meta `mime:"application/json"`
}

type CollectWebSwitchReq struct {
	g.Meta `path:"/collect-web/switch/:id" method:"post" tags:"Admin,CollectWeb" summary:"开关控制"`
	ID     int    `p:"id" v:"required"`
	Field  string `p:"field" v:"required|in:status,is_use_proxy"`
	Value  int    `p:"value" v:"required|in:1,2"`
}

type CollectWebSwitchRes struct {
	g.Meta `mime:"application/json"`
}
