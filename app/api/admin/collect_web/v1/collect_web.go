package v1

import (
	"jwz_easy/app/api/internal/model"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

type CollectWebReq struct {
	g.Meta      `path:"/collect-web" method:"get" tags:"Admin,CollectWeb" summary:"获取站点列表"`
	Name        string            `p:"name"`
	Scheme      string            `p:"scheme"`
	Status      int               `p:"status"`
	Domain      string            `p:"domain"`
	IsUseProxy  int               `p:"is_use_proxy"`
	Page        int               `p:"page" v:"required"`
	PageSize    int               `p:"page_size" v:"required|max:100"`
	CollectType model.CollectType `p:"collect_type" v:"in:1,2"`
}

type CollectWebCustomRuleReq struct {
	g.Meta `path:"/collect-web/custom-rule" method:"get" tags:"Admin,CollectWeb" summary:"获取站点规则"`
}

type CollectWebCustomRuleRes model.CollectWebCustomRule

type CollectWebRes struct {
	g.Meta `mime:"application/json"`
	List   []CollectWeb `json:"list"`
	Count  int          `json:"count"`
}

type CollectWeb struct {
	Id          uint                       `json:"id"`
	Name        string                     `json:"name" description:"名称"`
	Domain      string                     `json:"domain" description:"采集域名"`
	Rule        model.CollectWebRule       `json:"rule" description:"规则"`
	CustomRules model.CollectWebCustomRule `json:"custom_rules" description:"自定义规则"`
	Status      int                        `json:"status" description:"站点状态：1=正常使用,2=已停用"`
	IsUseProxy  int                        `json:"is_use_proxy" description:"是否使用代理：1=使用,2=不使用"`
	Scheme      string                     `json:"scheme" description:"协议类型"`
	Weight      int                        `json:"weight" description:"分配的权重"`
	CreatedAt   string                     `json:"created_at"`
	UpdatedAt   string                     `json:"updated_at"`
	CollectType model.CollectType          `json:"collect_type" description:"采集类型"`
}

type CollectWebCreateReq struct {
	g.Meta      `path:"/collect-web" method:"post" tags:"Admin,CollectWeb" summary:"新增站点"`
	Name        string                     `p:"name" v:"required" description:"名称"`
	Domain      string                     `p:"domain" v:"required" description:"采集域名"`
	Rule        model.CollectWebRule       `p:"rule" description:"规则"`
	CustomRules model.CollectWebCustomRule `p:"custom_rules" description:"自定义规则"`
	Status      int                        `p:"status" v:"required|in:1,2" description:"站点状态：1=正常使用,2=已停用"`
	IsUseProxy  int                        `p:"is_use_proxy" v:"required|in:1,2" description:"是否使用代理：1=使用,2=不使用"`
	Scheme      string                     `p:"scheme" v:"required|in:http,https" description:"协议类型"`
	Weight      int                        `p:"weight" description:"分配的权重"`
	CollectType model.CollectType          `p:"collect_type" v:"required|in:1,2"`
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
	Rule       model.CollectWebRule       `json:"rule"`
	CustomRule model.CollectWebCustomRule `json:"custom_rule"`
}

type CollectWebSaveReq struct {
	g.Meta      `path:"/collect-web/:id" method:"put" tags:"Admin,CollectWeb" summary:"更新站点信息"`
	ID          int                        `p:"id" v:"required"`
	Name        string                     `p:"name" v:"required" description:"名称"`
	Domain      string                     `p:"domain" v:"required" description:"采集域名"`
	Rule        model.CollectWebRule       `p:"rule" description:"规则"`
	CustomRules model.CollectWebCustomRule `p:"custom_rules" description:"自定义规则"`
	Status      int                        `p:"status" v:"required|in:1,2" description:"站点状态：1=正常使用,2=已停用"`
	IsUseProxy  int                        `p:"is_use_proxy" v:"required|in:1,2" description:"是否使用代理：1=使用,2=不使用"`
	Scheme      string                     `p:"scheme" v:"required|in:http,https" description:"协议类型"`
	Weight      int                        `p:"weight" description:"分配的权重"`
	CollectType model.CollectType          `p:"collect_type" v:"required|in:1,2" description:"采集类型"`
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
	g.Meta `path:"/collect-web/switch/:id" method:"put" tags:"Admin,CollectWeb" summary:"开关控制"`
	ID     int    `p:"id" v:"required"`
	Field  string `p:"field" v:"required|in:status,is_use_proxy,scheme,weight"`
	Value  int    `p:"value" v:"required|in:1,2"`
}

type CollectWebSwitchRes struct {
	g.Meta `mime:"application/json"`
}

type TestRuleReq struct {
	g.Meta      `path:"/collect-web/test-rule" method:"post" tags:"Admin,CollectWeb" description:"测试详情链接"`
	CustomRules model.CollectWebCustomRule `p:"custom_rules" v:"required" description:"定制化规则"`
	Rule        model.CollectWebRule       `p:"rule" v:"required" description:"规则"`
	Proxy       string                     `p:"proxy" description:"代理地址"`
	IsProxy     bool                       `p:"is_proxy" v:"required" description:"是否代理"`
	Scheme      string                     `p:"scheme" v:"required" description:"请求协议"`
	Uri         string                     `p:"uri" v:"required" description:"请求链接"`
}

type TestRuleRes struct {
	Chapters      []model.Chapter  `json:"chapters"`
	LastPageIndex int              `json:"last_page_index"` // 最后检索的章节的位置
	Content       string           `json:"content" description:"原网页内容"`
	LastUpdate    time.Time        `json:"last_update"`
	Cover         string           `json:"cover"`
	Title         string           `json:"title"`
	Category      []model.Category `json:"category"`
	Author        string           `json:"author" description:"作者"`
	Desc          string           `json:"desc" description:"简介"`
}

type TestContentRuleReq struct {
	g.Meta      `path:"/collect-web/test-rule-content" method:"post" tags:"Admin,CollectWeb" summary:"测试内容链接"`
	CustomRules model.CollectWebCustomRule `p:"custom_rules" v:"required" description:"定制化规则"`
	Rule        model.CollectWebRule       `p:"rule" v:"required" description:"规则"`
	Proxy       string                     `p:"proxy" description:"代理地址"`
	IsProxy     bool                       `p:"is_proxy" v:"required" description:"是否代理"`
	Uri         string                     `p:"uri" v:"required" description:"请求链接"`
}

type TestContentRuleRes string

type CollectWebImportBookReq struct {
	g.Meta       `path:"/collect-web/import-book" method:"post" tags:"Admin,CollectWeb" summary:"导入数据"`
	Urls         []CollectWebUrls  `p:"urls" v:"required" description:"导入的链接"`
	CollectWebId int               `p:"collect_web_id" v:"required" description:"采集的站点ID"`
	CollectType  model.CollectType `p:"collect_type" v:"required|in:1,2" descriptioin:"采集的类型"`
}

type CollectWebUrls struct {
	Url     string `p:"url" v:"required" description:""`
	DescUrl string `p:"desc_url"`
}

type CollectWebImportBookRes struct {
}
