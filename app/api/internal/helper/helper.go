package helper

import (
	"cmp"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"golang.org/x/net/context"
	"sync"
)

// Iterate 迭代器，用户返回列表中的数据
func Iterate[T any, R any](list []T, handle func(T) R) []R {
	var result []R

	if list == nil {
		return result
	}
	for _, val := range list {
		result = append(result, handle(val))
	}

	return result
}

// Each 遍历返回
func Each[T any](list []*T, handle func(*T)) {
	for _, val := range list {
		handle(val)
	}
}

// Map 提取列表其中的字段，建立字典
func Map[T any, I cmp.Ordered, D any](list []T, handle func(item T, result map[I]D)) map[I]D {
	result := map[I]D{}
	for _, val := range list {
		handle(val, result)
	}

	return result
}

// Search 查找数据
func Search[T any](list []T, checkFn func(T) bool) *T {
	for _, val := range list {
		if checkFn(val) {
			return &val
		}
	}

	return nil
}

// Unique 切片排重
func Unique[T any, I cmp.Ordered](list []T, fn func(item T) I) []T {
	seen := make(map[I]bool)
	var uniqueList []T

	for _, val := range list {
		index := fn(val)
		if _, exists := seen[index]; !exists {
			seen[index] = true
			uniqueList = append(uniqueList, val)
		}
	}

	return uniqueList
}

// Cache 缓存数据
// expire 几秒后过期
func Cache[T any](ctx context.Context, key string, fn func() (T, error), expire int64) (T, error) {
	var t T
	v, err := g.Redis().Get(ctx, key)
	if err != nil {
		return t, gerror.Cause(err)
	}
	if v.IsEmpty() {
		t, err = fn()
		if err == nil {
			err = g.Redis().SetEX(ctx, key, t, expire)
		}
	} else {
		err = v.Scan(&t)
	}

	return t, gerror.Cause(err)
}

// MultiRun 并发执行函数
func MultiRun[T any](list []T, count int, fn func(index int, t T) error) error {
	wg := sync.WaitGroup{}
	ch := make(chan int, count)
	var err error
	for index, val := range list {
		ch <- 1
		wg.Add(1)
		go func(index int, t T) {
			defer func() {
				wg.Done()
				<-ch
			}()
			if err == nil {
				e := fn(index, t)
				if e != nil {
					err = e
				}
			} else {
				return
			}
		}(index, val)
	}
	wg.Wait()

	return gerror.Cause(err)
}

// Filter 元素筛选
func Filter[T any, R any](list []T, checkFn func(index int, t T) bool, itemFn func(index int, t T) R) []R {
	var re []R
	for index, val := range list {
		if checkFn(index, val) {
			re = append(re, itemFn(index, val))
		}
	}

	return re
}
