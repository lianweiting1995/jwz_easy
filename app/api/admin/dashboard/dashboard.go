// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package dashboard

import (
	"context"

	"jwz_easy/app/api/admin/dashboard/v1"
)

type IDashboardV1 interface {
	Dashboard(ctx context.Context, req *v1.DashboardReq) (res *v1.DashboardRes, err error)
	Visit(ctx context.Context, req *v1.VisitReq) (res *v1.VisitRes, err error)
	UpdateBook(ctx context.Context, req *v1.UpdateBookReq) (res *v1.UpdateBookRes, err error)
	CollectWebAnalysis(ctx context.Context, req *v1.CollectWebAnalysisReq) (res *v1.CollectWebAnalysisRes, err error)
	ReadList(ctx context.Context, req *v1.ReadListReq) (res *v1.ReadListRes, err error)
	ReadUv(ctx context.Context, req *v1.ReadUvReq) (res *v1.ReadUvRes, err error)
	IPVisitor(ctx context.Context, req *v1.IPVisitorReq) (res *v1.IPVisitorRes, err error)
	Search(ctx context.Context, req *v1.SearchReq) (res *v1.SearchRes, err error)
	Feedback(ctx context.Context, req *v1.FeedbackReq) (res *v1.FeedbackRes, err error)
}
