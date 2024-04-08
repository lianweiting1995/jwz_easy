// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package ad

import (
	"context"

	"jwz_easy/app/api/api/ad/v1"
)

type IAdV1 interface {
	Ad(ctx context.Context, req *v1.AdReq) (res *v1.AdRes, err error)
}
