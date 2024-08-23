package tag

import (
	"context"
	"github.com/gogf/gf/v2/errors/gerror"
	"jwz_easy/app/api/api/tag/v1"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
	"time"
)

func (c *ControllerV1) Tags(ctx context.Context, req *v1.TagsReq) (res *v1.TagsRes, err error) {
	tagOutput, err := service.BookTag().GetTagWithCache(ctx, model.GetCacheTagInput{
		CacheDuration: time.Hour,
		Sex:           req.Sex,
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}
	rTags := helper.Iterate[model.Tag, v1.Tag](tagOutput.Tags, func(tag model.Tag) v1.Tag {
		return v1.Tag{
			Name:      tag.Name,
			ID:        tag.ID,
			BookCount: tag.BookCount,
		}
	})

	return (*v1.TagsRes)(&rTags), nil
}
