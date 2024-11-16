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
"table": "book_source",
"sql": "select * from book_source where id >= 501 limit 500"
}`))
	if err != nil {
		panic(err)
	}
}

func TestMigrateJob_Exec2(t *testing.T) {
	ctx := context.Background()
	q := queue.NewQueue()

	size := 500
	//for i := 1; i <= 2762414; i += size {
	//	err := q.SendJob(ctx, migrate.DataMigrateJobName, migrate.MigratePayload{
	//		Table: "book_source",
	//		Sql:   fmt.Sprintf("select * from book_source where id between %d and %d", i, i+size-1),
	//	})
	//	if err != nil {
	//		panic(err)
	//	}
	//}
	//
	//for i := 1; i <= 1098427; i += size {
	//	err := q.SendJob(ctx, migrate.DataMigrateJobName, migrate.MigratePayload{
	//		Table: "book",
	//		Sql:   fmt.Sprintf("select * from book where id between %d and %d", i, i+size-1),
	//	})
	//	if err != nil {
	//		panic(err)
	//	}
	//}
	//
	//for i := 1; i <= 572720; i += size {
	//	err := q.SendJob(ctx, migrate.DataMigrateJobName, migrate.MigratePayload{
	//		Table: "author",
	//		Sql:   fmt.Sprintf("select * from author where id between %d and %d", i, i+size-1),
	//	})
	//	if err != nil {
	//		panic(err)
	//	}
	//}

	for i := 1; i <= 1161720; i += size {
		err := q.SendJob(ctx, migrate.DataMigrateJobName, migrate.MigratePayload{
			Table: "book_category_relation",
			Sql:   fmt.Sprintf("select * from book_category_relation where id between %d and %d", i, i+size-1),
		})
		if err != nil {
			panic(err)
		}
	}

	for i := 1; i <= 1074039; i += size {
		err := q.SendJob(ctx, migrate.DataMigrateJobName, migrate.MigratePayload{
			Table: "book_log",
			Sql:   fmt.Sprintf("select * from book_log where id between %d and %d", i, i+size-1),
		})
		if err != nil {
			panic(err)
		}
	}

	for i := 1; i <= 9454; i += size {
		err := q.SendJob(ctx, migrate.DataMigrateJobName, migrate.MigratePayload{
			Table: "book_tag",
			Sql:   fmt.Sprintf("select * from book_tag where id between %d and %d", i, i+size-1),
		})
		if err != nil {
			panic(err)
		}
	}

	for i := 1; i <= 4720; i += size {
		err := q.SendJob(ctx, migrate.DataMigrateJobName, migrate.MigratePayload{
			Table: "book_tag_relation",
			Sql:   fmt.Sprintf("select * from book_tag_relation where id between %d and %d", i, i+size-1),
		})
		if err != nil {
			panic(err)
		}
	}
}

func TestMigrateJob_Exec3(t *testing.T) {
	ctx := context.Background()
	q := queue.NewQueue()

	size := 500
	err := q.SendJob(ctx, migrate.DataMigrateJobName, migrate.MigratePayload{
		Table: "book_source",
		Sql:   fmt.Sprintf("select * from book_source where id >= %d limit %d", 1, size),
	})
	if err != nil {
		panic(err)
	}
}
