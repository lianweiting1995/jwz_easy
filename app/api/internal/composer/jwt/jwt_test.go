package jwt_test

import (
	"context"
	"fmt"
	_ "github.com/gogf/gf/contrib/nosql/redis/v2"
	"jwz_easy/app/api/internal/composer/jwt"
	"testing"
)

func TestUserClaims_GetToken(t *testing.T) {
	ctx := context.TODO()
	claim := jwt.NewUserClaim()
	str, err := claim.GetToken(ctx, 19)
	if err != nil {
		panic(err)
	}

	fmt.Println(str)
}

func TestUserClaims_GetUid(t *testing.T) {
	token := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1aWQiOjEsImlzcyI6Imp3el9lYXN5Iiwic3ViIjoiYm9vay5saWFuLmRpZ2l0YWwiLCJleHAiOjE3MTgwNzQxMjcsIm5iZiI6MTcxNjc3ODEyNywiaWF0IjoxNzE2Nzc4MTI3LCJqdGkiOiIwIn0.ovAOsYjcKSxLe_WTo7_gf98xotvgXKkF_NFdTu9ac9U"
	ctx := context.TODO()
	claim := jwt.NewUserClaim()
	uid, err := claim.GetUid(ctx, token)
	if err != nil {
		panic(err)
	}

	fmt.Println(uid)
}

func TestUserClaims_Invalid(t *testing.T) {
	token := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1aWQiOjEsImlzcyI6Imp3el9lYXN5Iiwic3ViIjoiYm9vay5saWFuLmRpZ2l0YWwiLCJleHAiOjE3MTgwNzQxMjcsIm5iZiI6MTcxNjc3ODEyNywiaWF0IjoxNzE2Nzc4MTI3LCJqdGkiOiIwIn0.ovAOsYjcKSxLe_WTo7_gf98xotvgXKkF_NFdTu9ac9U"
	ctx := context.TODO()
	claim := jwt.NewUserClaim()
	err := claim.Invalid(ctx, token)
	if err != nil {
		panic(err)
	}
}
