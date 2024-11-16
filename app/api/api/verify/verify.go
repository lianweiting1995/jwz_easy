// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package verify

import (
	"context"

	"jwz_easy/app/api/api/verify/v1"
)

type IVerifyV1 interface {
	EmailSend(ctx context.Context, req *v1.EmailSendReq) (res *v1.EmailSendRes, err error)
}
