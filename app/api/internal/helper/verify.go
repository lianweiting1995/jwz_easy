package helper

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/gogf/gf/v2/database/gredis"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

var (
	VerifyFailedErr   = errors.New("verify failed")
	VerifyOverTimeErr = errors.New("verify over time")
	VerifyNotExists   = errors.New("code is not exists")
)

type Verify struct {
	rdb *gredis.Redis
}

func NewVerify() Verify {
	return Verify{
		rdb: g.Redis("verify"),
	}
}

func (v Verify) GenerateCode(length int) string {
	chars := [61]string{
		"0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "a", "b", "c", "d", "e", "f", "g",
		"h", "i", "j", "k", "l", "m", "n", "o", "p", "q", "r", "s", "t", "u", "v", "w", "x",
		"y", "z", "A", "B", "C", "D", "E", "F", "G", "H", "J", "K", "L", "M", "N", "O", "P",
		"Q", "R", "S", "T", "U", "V", "W", "X", "Y", "Z",
	}
	re := make([]string, length)
	for i := 0; i < length; i++ {
		rand.New(rand.NewSource(time.Now().UnixNano()))
		index := rand.Intn(60)
		re[i] = chars[index]
	}

	return strings.Join(re, "")
}

func (v Verify) Put(ctx context.Context, key, code string) error {
	err := v.rdb.HMSet(ctx, v.key(key), v.data(code, 0))
	if err != nil {
		return gerror.Cause(err)
	}
	_, err = v.rdb.Expire(ctx, v.key(key), 5*60)

	return gerror.Cause(err)
}

func (v Verify) key(key string) string {
	return fmt.Sprintf("code:%s", key)
}

func (v Verify) data(code string, curTime int) map[string]interface{} {
	return map[string]interface{}{
		"code":     code,
		"cur_time": curTime,
		"max_time": 3,
	}
}

func (v Verify) Check(ctx context.Context, key, code string) error {
	verifyVar, err := v.rdb.HGetAll(ctx, v.key(key))
	if err != nil {
		return gerror.Cause(err)
	}
	result := verifyVar.Map()
	if _, ok := result["code"]; !ok {
		return gerror.Cause(VerifyNotExists)
	}

	if result["cur_time"] == result["max_time"] {
		return gerror.Cause(VerifyOverTimeErr)
	}
	if result["code"] != code {
		n, err := strconv.Atoi(result["cur_time"].(string))
		if err != nil {
			return gerror.Cause(err)
		}
		result["cur_time"] = n + 1
		err = v.rdb.HMSet(ctx, v.key(key), result)
		if err != nil {
			return gerror.Cause(err)
		}
		return gerror.Cause(VerifyFailedErr)
	}
	_, err = v.rdb.Del(ctx, v.key(key))

	return gerror.Cause(err)
}
