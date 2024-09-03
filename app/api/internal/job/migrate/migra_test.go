package migrate_test

import (
	"fmt"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/composer/queue"
	"jwz_easy/app/api/internal/job/migrate"
	"testing"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
)

func TestMigrateJob_Exec(t *testing.T) {
	job := migrate.NewIMigrateJob()
	ctx := context.Background()

	err := job.Exec(ctx, []byte(`{
"table": "book",
"sql": "select * from book where id between 1 and 1000"
}`))
	if err != nil {
		panic(err)
	}
}

func TestMigrateJob_Exec2(t *testing.T) {
	ctx := context.Background()
	q := queue.NewQueue()

	size := 500
	for i := 5001; i <= 1098427; i += size {
		err := q.SendJob(ctx, migrate.DataMigrateJobName, migrate.MigratePayload{
			Table: "book",
			Sql:   fmt.Sprintf("select * from book where id >= %d limit %d", i, size),
		})
		if err != nil {
			panic(err)
		}
	}

}
