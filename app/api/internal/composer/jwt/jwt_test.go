package jwt_test

import (
	"context"
	"fmt"
	"testing"

	"jwz_easy/app/api/internal/composer/jwt"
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
	token := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJ1aWQiOjE5LCJpc3MiOiJqd3pfZWFzeSIsInN1YiI6ImJvb2subGlhbi5kaWdpdGFsIiwiZXhwIjoxNzE2NjUxMDg3LCJuYmYiOjE3MTUzNTUwODcsImlhdCI6MTcxNTM1NTA4NywianRpIjoiMCJ9.naTuAhb4LCL4LMtbqo1fl9lGWQKByfhddvn0_vkZGko"
	ctx := context.TODO()
	claim := jwt.NewUserClaim()
	uid, err := claim.GetUid(ctx, token)
	if err != nil {
		panic(err)
	}

	fmt.Println(uid)
}
