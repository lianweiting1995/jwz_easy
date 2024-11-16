// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package demo

import (
	"context"

	"jwz_easy/app/api/api/demo/v1"
)

type IDemoV1 interface {
	Demo(ctx context.Context, req *v1.DemoReq) (res *v1.DemoRes, err error)
}
