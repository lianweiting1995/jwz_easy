package helper

import (
	"fmt"
	"github.com/gogf/gf/v2/net/ghttp"
	"golang.org/x/net/context"
	"time"
)

func SSE(handle func(ctx context.Context, r *ghttp.Request) (id int, msg string, err error), expire time.Duration) func(r *ghttp.Request) {
	return func(r *ghttp.Request) {
		r.Response.Header().Set("Content-Type", "text/event-stream")
		r.Response.Header().Set("Cache-Control", "no-cache")
		r.Response.Header().Set("Connection", "keep-alive")
		ctx := r.Context()
		for {
			select {
			case <-ctx.Done():
				return
			default:
				i, m, e := handle(ctx, r)
				if e != nil {
					return
				}
				msg := fmt.Sprintf("id: %d\ndata: %s\n\n", i, m)
				r.Response.Write([]byte(msg))
				r.Response.Flush() // 立马推送消息
				time.Sleep(expire)
			}
		}

	}
}
