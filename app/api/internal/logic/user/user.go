package user

import (
	"context"
	"crypto/sha256"

	"github.com/gogf/gf/v2/errors/gerror"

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

	password := []byte(input.Password)
	hashes := sha256.New()
	hashPwd := hashes.Sum(password)
	encodePwd := string(hashPwd)

	id, err := dao.User.Ctx(ctx).InsertAndGetId(do.User{Email: input.Email, Password: encodePwd})
	if err != nil {
		return nil, gerror.Cause(err)
	}

	return &model.RegisterOutput{
		Id: id,
	}, nil
}
