package jwt

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"github.com/gogf/gf/v2/database/gredis"
	err2 "jwz_easy/app/api/internal/err"
	"strconv"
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
			ID:        strconv.Itoa(int(uid)),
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
	if err != nil {
		return 0, gerror.Cause(err)
	}

	return claim.Uid, nil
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
	// 判断是否拉黑
	key := c.key(tokenStr)
	blackVar, err := g.Redis().Get(ctx, key)
	if err != nil {
		return nil, gerror.Cause(err)
	}
	if !blackVar.IsEmpty() {
		return nil, err2.JwtBlackErr
	}
	claim, ok := token.Claims.(*UserClaims)
	if ok {
		return claim, nil
	}

	return nil, gerror.New("invalid token")
}

// Invalid token无效化
func (c UserClaims) Invalid(ctx context.Context, tokenStr string) error {
	key := c.key(tokenStr)

	// 获取有效期
	claim, err := c.Parse(ctx, tokenStr)
	if err != nil {
		return gerror.Cause(err)
	}

	expire := int64(claim.ExpiresAt.Sub(time.Now()).Seconds())
	_, err = g.Redis().Set(ctx, key, time.Now().Format(time.DateTime), gredis.SetOption{
		TTLOption: gredis.TTLOption{
			EX: &expire,
		},
	})

	return gerror.Cause(err)
}

func (c UserClaims) key(token string) string {
	hash := md5.New()
	hash.Write([]byte(token))
	return "jwt:black:" + hex.EncodeToString(hash.Sum(nil))
}

func NewUserClaim() UserClaims {
	return UserClaims{}
}
