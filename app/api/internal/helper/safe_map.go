package helper

import (
	"sync"
)

type SafeMap struct {
	kl *KeyLock
	m  *sync.Map
}

func NewSafeMap() *SafeMap {
	return &SafeMap{
		kl: NewKeyLock(),
		m:  &sync.Map{},
	}
}

func (sm *SafeMap) Set(key string, value any) {
	sm.m.Store(key, value)
}

func (sm *SafeMap) Get(key string) any {
	v, _ := sm.m.Load(key)

	return v
}
