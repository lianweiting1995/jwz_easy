package user

import (
	"context"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"

	"jwz_easy/app/api/api/user/v1"
)

func (c *ControllerV1) User(ctx context.Context, req *v1.UserReq) (res *v1.UserRes, err error) {
	result, err := service.User().GetUserWithId(ctx, model.UserInput{
		Id: ctx.Value("uid").(int64),
	})
	if err != nil {
		return
	}

	return &v1.UserRes{
		Nickname: result.Nickname,
		Avatar:   result.Avatar,
		Email:    result.Email,
		Id:       result.Id,
	}, nil
}
