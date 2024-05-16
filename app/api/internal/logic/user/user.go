package user

import (
	"context"

	"github.com/gogf/gf/v2/errors/gerror"
	"golang.org/x/crypto/bcrypt"

	"jwz_easy/app/api/internal/dao"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/service"
)

type sUser struct {
}

func init() {
	service.RegisterUser(New())
}

func New() service.IUser {
	return &sUser{}
}

func (s *sUser) Register(ctx context.Context, input model.RegisterInput) (*model.RegisterOutput, error) {
	v := helper.NewVerify()
	err := v.Check(ctx, input.Email, input.Code)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	bytes, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	id, err := dao.User.Ctx(ctx).InsertAndGetId(do.User{Email: input.Email, Password: string(bytes)})
	if err != nil {
		return nil, gerror.Cause(err)
	}

	return &model.RegisterOutput{
		Id: id,
	}, nil
}
