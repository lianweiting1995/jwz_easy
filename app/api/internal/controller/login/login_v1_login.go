package login

import (
	"context"
	"encoding/json"
	"errors"
	"golang.org/x/crypto/bcrypt"
	"jwz_easy/app/api/internal/composer/jwt"
	ctx2 "jwz_easy/app/api/internal/const/ctx"
	"jwz_easy/app/api/internal/helper"
	"jwz_easy/app/api/internal/model"
	"jwz_easy/app/api/internal/service"
	"time"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"

	"jwz_easy/app/api/api/login/v1"
)

var loginMap = helper.NewSafeMap()
var loginLock = helper.NewKeyLock()

type loginLimit struct {
	Time   time.Time
	Number int
}

func (c *ControllerV1) Login(ctx context.Context, req *v1.LoginReq) (res *v1.LoginRes, err error) {
	err = requestLimit(ctx, req.Account)
	if err != nil {
		return nil, gerror.Cause(err)
	}

	result, err := service.User().LoginWithEmail(ctx, model.LoginInput{
		Email:    req.Account,
		Password: req.Password,
	})
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return nil, gerror.NewCode(gcode.CodeOperationFailed, "密码错误")
		} else {
			return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
		}
	}
	claim := jwt.NewUserClaim()
	token, err := claim.GetToken(ctx, int64(result.Uid))
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}
	userClaim, err := claim.Parse(ctx, token)
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}
	expireTime, err := userClaim.GetExpirationTime()
	if err != nil {
		return nil, gerror.NewCode(gcode.CodeOperationFailed, err.Error())
	}

	return &v1.LoginRes{
		Token:  token,
		Expire: expireTime.Unix(),
	}, nil
}

func requestLimit(ctx context.Context, account string) error {
	ip := ctx.Value(ctx2.ClientIp).(string)
	loginLock.Lock(ip)
	// loginLock.Lock(account)
	defer func() {
		loginLock.Unlock(ip)
		// loginLock.Unlock(account)
	}()
	result := loginMap.Get(ip)
	var ll loginLimit
	if result != nil {
		err := json.Unmarshal(result.([]byte), &ll)
		if err != nil {
			return gerror.Cause(err)
		}
		if ll.Time.Sub(time.Now()) < time.Second {
			if ll.Number >= 3 {
				return errors.New("request busy")
			} else {
				ll.Number += 1
			}
		} else {
			ll.Number = 1
		}
		ll.Time = time.Now()
	} else {
		ll = loginLimit{
			Time:   time.Now(),
			Number: 1,
		}
	}
	data, err := json.Marshal(ll)
	if err != nil {
		return gerror.Cause(err)
	}
	loginMap.Set(ip, data)

	return nil
}
