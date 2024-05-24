package v1

import (
	"github.com/gogf/gf/v2/frame/g"
)

type EmailSendReq struct {
	g.Meta `path:"/email/send" method:"get" tags:"Verify" summary:"send email"`
	Email  string `v:"required|email"`
}

type EmailSendRes struct {
	g.Meta `mime:"application/json"`
}
