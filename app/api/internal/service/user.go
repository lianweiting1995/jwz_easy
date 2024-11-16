// ================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// You can delete these comments if you wish manually maintain this interface file.
// ================================================================================

package service

import (
	"context"
	"jwz_easy/app/api/internal/model"
)

type (
	IUser interface {
		CreateWithEmail(ctx context.Context, input model.CreateInput) (*model.CreateOutput, error)
		// LoginWithEmail 通过Uid 登录
		LoginWithEmail(ctx context.Context, input model.LoginInput) (*model.LoginOutput, error)
		GetUserWithId(ctx context.Context, input model.UserInput) (*model.UserOutput, error)
	}
)

var (
	localUser IUser
)

func User() IUser {
	if localUser == nil {
		panic("implement not found for interface IUser, forgot register?")
	}
	return localUser
}

func RegisterUser(i IUser) {
	localUser = i
}
