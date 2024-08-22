// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package tag

import (
	"context"

	"jwz_easy/app/api/api/tag/v1"
)

type ITagV1 interface {
	Tags(ctx context.Context, req *v1.TagsReq) (res *v1.TagsRes, err error)
}
