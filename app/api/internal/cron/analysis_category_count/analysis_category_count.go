package analysis_category_count

import (
	"fmt"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/cron"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"strconv"
	"strings"
)

// 统计分类数据
type analysisCategoryCountCron struct {
	cron.CronParams
}

type categoryAnalysis struct {
	CategoryId int `json:"category_id"`
	Count      int `json:"c"`
}

func (a analysisCategoryCountCron) Exec(ctx context.Context) (err error) {
	var analysis []*categoryAnalysis
	err = dao.BookCategoryRelation.Ctx(ctx).
		Fields("category_id").
		FieldCount("book_id", "c").
		Group("category_id").
		Scan(&analysis)
	if err != nil {
		return gerror.Cause(err)
	}
	update := []string{"CASE"}
	var ids []string
	helper.Each[categoryAnalysis](analysis, func(t *categoryAnalysis) {
		update = append(update, fmt.Sprintf("WHEN id = %d THEN %d", t.CategoryId, t.Count))
		ids = append(ids, strconv.Itoa(t.CategoryId))
	})
	update = append(update, "END")

	_, err = g.DB().Exec(ctx, fmt.Sprintf("update category set number=%s where id in (%s)", strings.Join(update, " "), strings.Join(ids, ",")))

	return gerror.Cause(err)
}

func NewIAnalysisCategoryCountCron() cron.IHandle {
	return &analysisCategoryCountCron{}
}
