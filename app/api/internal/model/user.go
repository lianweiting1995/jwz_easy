package model

type RegisterInput struct {
	Email    string
	Password string
	Code     string
}

type RegisterOutput struct {
	Id int64
}
