package book

import (
	"context"
	"github.com/gogf/gf/v2/database/gdb"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model/entity"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/admin/book/v1"
)

func (c *ControllerV1) Tags(ctx context.Context, req *v1.TagsReq) (res *v1.TagsRes, err error) {
	var tags []entity.BookTag
	err = dao.BookTag.Ctx(ctx).Cache(gdb.CacheOption{
		Name:     "admin:tags",
		Duration: 10 * time.Minute,
		Force:    true,
	}).Scan(&tags)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	result := helper.Iterate[entity.BookTag, v1.Tag](tags, func(tag entity.BookTag) v1.Tag {
		return v1.Tag{
			Name: tag.Name,
			ID:   tag.Id,
		}
	})

	return (*v1.TagsRes)(&result), nil
}
