package migrate

import (
	"encoding/json"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/job"
)

var DataMigrateJobName = "job:migrate"

type MigrateJob struct {
}

type MigratePayload struct {
	Table string `json:"table"`
	Sql   string `json:"sql"`
}

func (m MigrateJob) Exec(ctx context.Context, bytes []byte) error {
	var payload MigratePayload
	err := json.Unmarshal(bytes, &payload)
	if err != nil {
		return gerror.Cause(err)
	}

	result, err := g.DB().Ctx(ctx).Query(ctx, payload.Sql)
	if err != nil {
		return gerror.Cause(err)
	}
	if result.Len() == 0 {
		return nil
	}

	_, err = g.DB("migrate").Ctx(ctx).Insert(ctx, payload.Table, result.List(), result.Len())

	return gerror.Cause(err)
}

func NewIMigrateJob() job.IHandle {
	return MigrateJob{}
}
