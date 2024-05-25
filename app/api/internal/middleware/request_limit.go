package middleware

import (
	"github.com/gogf/gf/v2/net/ghttp"
)

/**
请求限制中间件
*/

type Limit struct {
}

var requestLimit = map[string]Limit{}

func MiddlewareRequestLimit(r *ghttp.Request) {

}
