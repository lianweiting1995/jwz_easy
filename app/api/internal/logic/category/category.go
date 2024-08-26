package category

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"jwz_easy/app/api/internal/helper"
	"strconv"
	"time"

	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/model/entity"
	"jwz_easy/app/api/internal/service"
)

func init() {
	service.RegisterCategory(New())
}

func New() service.ICategory {
	return &sCategory{}
}

type sCategory struct {
}

// List 获取分类列表
func (s *sCategory) List(ctx context.Context, input model.CategoryListInput) (map[uint]model.CategoryListOutput, error) {
	var categories []entity.Category
	err := dao.Category.Ctx(ctx).Where("pid = ?", input.Pid).Scan(&categories)
	outputs := map[uint]model.CategoryListOutput{}

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return outputs, gerror.Cause(err)
	}

	for _, cVal := range categories {
		if cVal.Pid > 0 {
			var parent model.CategoryListOutput
			if val, ok := outputs[uint(cVal.Pid)]; ok {
				parent = val
			} else {
				parent = model.CategoryListOutput{}
			}
			children := parent.Children
			parent.Children = append(children, model.Category{
				ID:     cVal.Id,
				Name:   cVal.Name,
				Icon:   cVal.Icon,
				Number: cVal.Number,
			})
			outputs[uint(cVal.Pid)] = parent
		} else {
			var children []model.Category
			if val, ok := outputs[cVal.Id]; ok {
				children = val.Children
			}
			outputs[cVal.Id] = model.CategoryListOutput{
				ID:       cVal.Id,
				Name:     cVal.Name,
				Icon:     cVal.Icon,
				Number:   cVal.Number,
				Children: children,
			}

		}
	}

	return outputs, nil
}

func (s *sCategory) Save(ctx context.Context, input model.CategoryCreateInput) (*model.CategoryCreateOutput, error) {
	var category entity.Category
	err := dao.Category.Ctx(ctx).Scan(&category, do.Category{
		Name: input.Name,
	})

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if category.Id == 0 {
		id, err := dao.Category.Ctx(ctx).InsertAndGetId(do.Category{
			Name: input.Name,
		})
		if err != nil {
			return nil, err
		}
		category.Id = uint(id)
		category.Name = input.Name
	}

	return &model.CategoryCreateOutput{
		ID:   category.Id,
		Name: category.Name,
	}, nil
}

func (s *sCategory) BatchSave(ctx context.Context, inputs []model.CategoryCreateInput) error {
	panic("wait")
}

// GetSexCateWithCache 获取分类且进行缓存
func (s *sCategory) GetSexCateWithCache(ctx context.Context, input model.GetCateInput) ([]entity.Category, error) {
	// 获取性别对应的父级
	var category entity.Category
	err := dao.Category.Ctx(ctx).Where("sex = ? and pid = 0", input.Sex).Cache(gdb.CacheOption{
		Name:     "parent:categories:" + strconv.Itoa(int(input.Sex)),
		Duration: time.Minute * 20,
		Force:    true,
	}).Scan(&category)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	// 获取父级下的分类ID
	var categories []entity.Category
	err = dao.Category.Ctx(ctx).Cache(gdb.CacheOption{
		Name:     "categories:" + strconv.Itoa(int(input.Sex)),
		Duration: time.Minute * 20,
		Force:    true,
	}).Where("pid = ?", category.Id).Scan(&categories)

	return categories, gerror.Cause(err)
}

// CacheCategoryTags 缓存分类标签
func (s *sCategory) CacheCategoryTags(ctx context.Context, input model.CacheCategoryTagsInput) error {
	// 获取分类数据
	categories, err := s.GetSexCateWithCache(ctx, model.GetCateInput{
		Sex: input.Sex,
	})
	if err != nil {
		return gerror.Cause(err)
	}

	cacheData := map[string]interface{}{}
	for _, category := range categories {
		var tags []entity.BookTag
		err = dao.BookTag.Ctx(ctx).
			WhereIn("id",
				dao.BookTagRelation.Ctx(ctx).
					WhereIn("book_id",
						dao.BookCategoryRelation.Ctx(ctx).
							Fields("book_id").
							Where("category_id = ?", category.Id),
					).
					Fields("tag_id"),
			).Scan(&tags)
		if err != nil {
			return gerror.Cause(err)
		}
		cacheData[strconv.Itoa(int(category.Id))] = tags
	}
	key := s.cacheCategoryTagsKey(input.Sex)
	_, err = g.Redis().HSet(ctx, key, cacheData)

	return gerror.Cause(err)
}

func (s *sCategory) cacheCategoryTagsKey(sex int) string {
	return fmt.Sprintf("category_tag:%d", sex)
}

// getCategoryTags 获取指定分类下的标签
func (s *sCategory) getCategoryTags(ctx context.Context, input model.GetCategoryTagsInput) ([]entity.BookTag, error) {
	var tags []entity.BookTag
	err := dao.BookTag.Ctx(ctx).
		WhereIn("id",
			dao.BookTagRelation.Ctx(ctx).
				WhereIn("book_id", dao.BookCategoryRelation.Ctx(ctx).Where("category_id = ?", input.CategoryId)).
				Fields("tag_id"),
		).Scan(&tags)

	return tags, gerror.Cause(err)
}

// GetCategoryTagsWithCache 从缓存里捞出分类下的标签
func (s *sCategory) GetCategoryTagsWithCache(ctx context.Context, input model.GetCategoryTagsWithCacheInput) (*model.GetCategoryTagsWithCacheOutput, error) {
	key := s.cacheCategoryTagsKey(input.Sex)
	v, err := g.Redis().HGet(ctx, key, strconv.Itoa(int(input.CategoryId)))
	if err != nil {
		return nil, gerror.Cause(err)
	}

	var tags []entity.BookTag
	err = v.Scan(&tags)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	tagOutput, err := service.BookTag().GetTagWithCache(ctx, model.GetCacheTagInput{
		Sex: input.Sex,
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}
	countWithTag := helper.Map[model.Tag, uint, int](tagOutput.Tags, func(item model.Tag, result map[uint]int) {
		result[item.ID] = item.BookCount
	})

	var categoryTags []model.CategoryTag
	bookCount := 0
	tagCount := len(tags)

	for _, tag := range tags {
		tagBookCount := 0
		if c, ok := countWithTag[tag.Id]; ok {
			tagBookCount = c
		}
		categoryTags = append(categoryTags, model.CategoryTag{
			Id:        tag.Id,
			Name:      tag.Name,
			BookCount: tagBookCount,
		})
		bookCount += tagBookCount
	}

	return &model.GetCategoryTagsWithCacheOutput{
		Tags:      categoryTags,
		BookCount: bookCount,
		TagCount:  tagCount,
	}, nil
}
