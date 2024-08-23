package book_tag

import (
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"
	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
)

func init() {
	service.RegisterBookTag(new())
}

func new() service.IBookTag {
	return &sBookTag{}
}

type sBookTag struct {
}

type tagRelation struct {
	TagId uint `json:"tag_id"`
	Count int  `json:"c"`
}

func (s *sBookTag) GetTagWithCache(ctx context.Context, input model.GetCacheTagInput) (*model.GetCacheTagOutput, error) {
	var tags []entity.BookTag
	err := dao.BookTag.Ctx(ctx).Cache(gdb.CacheOption{
		Name:     "tag",
		Duration: input.CacheDuration,
		Force:    true,
	}).Scan(&tags)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	var relation []tagRelation
	err = dao.BookTagRelation.Ctx(ctx).Cache(gdb.CacheOption{
		Name:  "tag_book_count",
		Force: true,
	}).
		Fields("tag_id").
		FieldCount("book_id", "c").
		Group("tag_id").
		Scan(&relation)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	relationMap := helper.Map[tagRelation, uint, int](relation, func(item tagRelation, result map[uint]int) {
		result[item.TagId] = item.Count
	})

	return &model.GetCacheTagOutput{
		Tags: helper.Iterate[entity.BookTag, model.Tag](tags, func(tag entity.BookTag) model.Tag {
			var count int
			if c, ok := relationMap[tag.Id]; ok {
				count = c
			}
			return model.Tag{
				ID:        tag.Id,
				Name:      tag.Name,
				BookCount: count,
			}
		}),
	}, nil
}

func (s *sBookTag) CleanCache(ctx context.Context) error {
	_, err := g.Redis().Del(ctx, "SelectCache:tag", "SelectCache:tag_book_count")

	return gerror.Cause(err)
}
