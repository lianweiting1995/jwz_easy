package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type UiReq struct {
	g.Meta `path:"/system/ui" method:"get" tags:"system" summary:"get system config"`
}

type UiRes struct {
	IndexIcons []IndexIcon `json:"index_icons"`
}

type IndexIcon struct {
	Img string `json:"img"`
	Url string `json:"url"`
}
