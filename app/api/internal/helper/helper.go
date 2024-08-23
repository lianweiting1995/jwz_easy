package helper

import (
	"cmp"
	"slices"
)

// Iterate 迭代器，用户返回列表中的数据
func Iterate[T any, R any](list []T, handle func(T) R) []R {
	var result []R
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

// ObjSort 对象排序
func ObjSort[T any, I cmp.Ordered](list []T, indexFn func(T) I) []T {
	listMap := make(map[I]T)
	var sortList []I
	for _, val := range list {
		k := indexFn(val)
		listMap[k] = val
		sortList = append(sortList, k)
	}
	slices.Sort[[]I, I](sortList)
	var result []T
	for _, val := range sortList {
		result = append(result, listMap[val])
	}

	return result
}

// ObjSortDesc 逆序
func ObjSortDesc[T any, I cmp.Ordered](list []T, indexFn func(T) I) []T {
	result := ObjSort[T, I](list, indexFn)
	slices.Reverse[[]T, T](result)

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
