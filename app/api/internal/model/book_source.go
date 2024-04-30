package model

import "time"

type BookSourceUpdateWithIdInput struct {
	Id            int
	Content       []byte
	LastCollectAt time.Time
}
