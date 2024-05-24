package user

import (
	"context"
	"database/sql"
	"errors"

	"github.com/gogf/gf/v2/errors/gerror"
	"golang.org/x/crypto/bcrypt"

	"jwz_easy/app/api/internal/dao"
	err2 "jwz_easy/app/api/internal/err"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/model/do"
	"jwz_easy/app/api/internal/model/entity"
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

func (s *sUser) CreateWithEmail(ctx context.Context, input model.CreateInput) (*model.CreateOutput, error) {
	// 判断账号是否存在
	userRecord, err := dao.User.Ctx(ctx).Where("email = ?", input.Email).Fields("id").One()
	if err != nil {
		return nil, gerror.Cause(err)
	}
	if !userRecord.IsEmpty() {
		return nil, gerror.Cause(errors.New("email is register"))
	}
	bytes, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	id, err := dao.User.Ctx(ctx).InsertAndGetId(do.User{Email: input.Email, Password: string(bytes)})
	if err != nil {
		return nil, gerror.Cause(err)
	}

	return &model.CreateOutput{
		Id: id,
	}, nil
}

// LoginWithEmail 通过Uid 登录
func (s *sUser) LoginWithEmail(ctx context.Context, input model.LoginInput) (*model.LoginOutput, error) {
	userRecode, err := dao.User.Ctx(ctx).Where("email = ?", input.Email).One()
	if err != nil {
		return nil, gerror.Cause(err)
	}
	if userRecode.IsEmpty() {
		return nil, err2.UserNotFoundErr
	}
	var user entity.User
	err = userRecode.Struct(&user)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password))

	return &model.LoginOutput{
		Uid: user.Id,
	}, gerror.Cause(err)
}

func (s *sUser) GetUserWithId(ctx context.Context, input model.UserInput) (*model.UserOutput, error) {
	var user entity.User
	err := dao.User.Ctx(ctx).Where("id = ?", input.Id).Scan(&user)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("用户不存在")
		}
		return nil, gerror.Cause(err)
	}

	return &model.UserOutput{
		Nickname: user.Nickname,
		Id:       user.Id,
		Avatar:   user.Avatar,
		Email:    user.Email,
	}, nil
}
