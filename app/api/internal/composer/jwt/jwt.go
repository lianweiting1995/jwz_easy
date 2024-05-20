package jwt

import (
	"context"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/golang-jwt/jwt/v5"
)

type UserClaims struct {
	Uid int64 `json:"uid"`
	jwt.RegisteredClaims
}

type cfg struct {
	Expire time.Duration
	Key    string
	Sub    string
	Issuer string
}

func (c UserClaims) GetToken(ctx context.Context, uid int64) (string, error) {
	jwtCfg, err := getCfg(ctx)
	if err != nil {
		return "", gerror.Cause(err)
	}

	claims := UserClaims{
		uid,
		jwt.RegisteredClaims{
			// A usual scenario is to set the expiration time relative to the current time
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(jwtCfg.Expire * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    jwtCfg.Issuer,
			Subject:   jwtCfg.Sub,
			ID:        "0",
			Audience:  []string{},
		},
	}

	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(jwtCfg.Key))
}

func getCfg(ctx context.Context) (*cfg, error) {
	jwtCfg := cfg{}

	jwtVar, err := g.Cfg().Get(ctx, "jwt")
	if err != nil {
		return nil, gerror.Cause(err)
	}
	err = jwtVar.Scan(&jwtCfg)

	return &jwtCfg, gerror.Cause(err)
}

func (c UserClaims) GetUid(ctx context.Context, tokenStr string) (int64, error) {
	claim, err := c.Parse(ctx, tokenStr)

	return claim.Uid, gerror.Cause(err)
}

func (c UserClaims) Parse(ctx context.Context, tokenStr string) (*UserClaims, error) {
	jwtCfg, err := getCfg(ctx)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	token, err := jwt.ParseWithClaims(tokenStr, &UserClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(jwtCfg.Key), nil
	})
	if err != nil {
		return nil, gerror.Cause(err)
	}
	claim, ok := token.Claims.(*UserClaims)
	if ok {
		return claim, nil
	}

	return nil, gerror.New("invalid token")
}

func NewUserClaim() UserClaims {
	return UserClaims{}
}
