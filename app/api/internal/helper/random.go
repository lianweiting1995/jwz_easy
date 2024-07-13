package helper

import (
	"math/rand"
	"time"
)

// RandNumber 生成范围内的随机数
func RandNumber(start, end int64) int64 {
	// 设置随机数种子
	rand.New(rand.NewSource(time.Now().Unix()))

	return rand.Int63n(end - start + 1)
}
