package helper

import (
	"sync"
)

type KeyLock struct {
	mu map[string]*sync.Mutex
	m  sync.Mutex
}

func NewKeyLock() *KeyLock {
	return &KeyLock{
		mu: make(map[string]*sync.Mutex),
	}
}

func (kl *KeyLock) Lock(key string) {
	kl.m.Lock()
	defer kl.m.Unlock()
	if _, ok := kl.mu[key]; !ok {
		kl.mu[key] = &sync.Mutex{}
	}
	kl.mu[key].Lock()
}

func (kl *KeyLock) Unlock(key string) {
	if mu, ok := kl.mu[key]; ok && mu != nil {
		mu.Unlock()
	}
}

func (kl *KeyLock) LockHandle(key string, fn func()) {
	kl.Lock(key)
	defer func() {
		kl.Unlock(key)
	}()
	fn()
}
