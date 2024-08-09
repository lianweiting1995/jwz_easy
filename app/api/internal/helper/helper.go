package helper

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
func Map[T any, I uint | int | string, D any](list []T, handle func(item T, result map[I]D)) map[I]D {
	result := map[I]D{}
	for _, val := range list {
		handle(val, result)
	}

	return result
}
