// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

type (
	IBookSource interface{}
)

var (
	localBookSource IBookSource
)

func BookSource() IBookSource {
	if localBookSource == nil {
		panic("implement not found for interface IBookSource, forgot register?")
	}
	return localBookSource
}

func RegisterBookSource(i IBookSource) {
	localBookSource = i
}
