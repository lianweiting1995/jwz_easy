package model

type CreateInput struct {
	Email    string
	Password string
}

type CreateOutput struct {
	Id int64
}

type LoginInput struct {
	Email    string
	Password string
}

type LoginOutput struct {
	Uid uint
}
