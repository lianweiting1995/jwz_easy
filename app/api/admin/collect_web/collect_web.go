// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package collect_web

import (
	"context"

	"jwz_easy/app/api/admin/collect_web/v1"
)

type ICollectWebV1 interface {
	CollectWeb(ctx context.Context, req *v1.CollectWebReq) (res *v1.CollectWebRes, err error)
	CollectWebCustomRule(ctx context.Context, req *v1.CollectWebCustomRuleReq) (res *v1.CollectWebCustomRuleRes, err error)
	CollectWebCreate(ctx context.Context, req *v1.CollectWebCreateReq) (res *v1.CollectWebCreateRes, err error)
	CollectWebDetail(ctx context.Context, req *v1.CollectWebDetailReq) (res *v1.CollectWebDetailRes, err error)
	CollectWebSave(ctx context.Context, req *v1.CollectWebSaveReq) (res *v1.CollectWebSaveRes, err error)
	CollectWebDel(ctx context.Context, req *v1.CollectWebDelReq) (res *v1.CollectWebDelRes, err error)
	CollectWebSwitch(ctx context.Context, req *v1.CollectWebSwitchReq) (res *v1.CollectWebSwitchRes, err error)
	TestRule(ctx context.Context, req *v1.TestRuleReq) (res *v1.TestRuleRes, err error)
	TestContentRule(ctx context.Context, req *v1.TestContentRuleReq) (res *v1.TestContentRuleRes, err error)
	CollectWebImportBook(ctx context.Context, req *v1.CollectWebImportBookReq) (res *v1.CollectWebImportBookRes, err error)
}
