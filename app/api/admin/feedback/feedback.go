// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package feedback

import (
	"context"

	"jwz_easy/app/api/admin/feedback/v1"
)

type IFeedbackV1 interface {
	FeedbackList(ctx context.Context, req *v1.FeedbackListReq) (res *v1.FeedbackListRes, err error)
	FeedbackSave(ctx context.Context, req *v1.FeedbackSaveReq) (res *v1.FeedbackSaveRes, err error)
	FeedbackHandle(ctx context.Context, req *v1.FeedbackHandleReq) (res *v1.FeedbackHandleRes, err error)
}
