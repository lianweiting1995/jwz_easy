package book_tag

import (
	"fmt"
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
	tagKey := "tag"
	tagDao := dao.BookTag.Ctx(ctx)
	if input.Sex != 0 {
		tagKey = fmt.Sprintf("%s:%d", tagKey, input.Sex)
	}
	var tags []entity.BookTag
	err := tagDao.Cache(gdb.CacheOption{
		Name:     tagKey,
		Duration: input.CacheDuration,
		Force:    true,
	}).Scan(&tags)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	relationKey := "tag_book_count"
	relationDao := dao.BookTagRelation.Ctx(ctx)
	if input.Sex != 0 {
		categories, err := service.Category().GetSexCateWithCache(ctx, model.GetCateInput{
			Sex: input.Sex,
		})
		if err != nil {
			return nil, gerror.Cause(err)
		}
		cateIds := helper.Iterate[entity.Category, uint](categories, func(category entity.Category) uint {
			return category.Id
		})
		relationKey = fmt.Sprintf("%s:%d", relationKey, input.Sex)
		relationDao = relationDao.WhereIn("book_id", dao.BookCategoryRelation.Ctx(ctx).
			WhereIn("category_id", cateIds).
			Fields("book_id"))
	}
	var relation []tagRelation
	err = relationDao.Cache(gdb.CacheOption{
		Name:  relationKey,
		Force: true,
	}).Fields("tag_id").FieldCount("book_id", "c").
		Group("tag_id").Scan(&relation)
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

func (s *sBookTag) CleanCache(ctx context.Context, input model.TagCleanCacheInput) error {
	tagKey := "SelectCache:tag"
	tagRelationKey := "SelectCache:tag_book_count"

	if input.Sex != 0 {
		tagRelationKey = fmt.Sprintf("%s:%d", tagRelationKey, input.Sex)
	}
	_, err := g.Redis().Del(ctx, tagKey, tagRelationKey)

	return gerror.Cause(err)
}

func (s *sBookTag) TagBookKey(tagId uint, sex int) string {
	return fmt.Sprintf("tag_book:%d:%d", sex, tagId)
}
