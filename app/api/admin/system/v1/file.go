package v1

import "github.com/gogf/gf/v2/frame/g"

type FileReq struct {
	g.Meta `path:"/file/upload" method:"post" tags:"Admin,System" summary:"文件上传"`
	Data   []byte `p:"data" v:"required"`
	Type   int    `p:"type" description:"文件类型：1=封面"`
}

type FileRes struct {
	g.Meta `mime:"application/json"`
	Path   string `json:"path" description:"文件路径"`
}
