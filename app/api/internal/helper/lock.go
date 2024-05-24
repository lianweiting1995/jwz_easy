package helper

import (
	"sync"
)

type KeyLock struct {
	mu map[string]*sync.Mutex
}

func NewKeyLock() *KeyLock {
	return &KeyLock{
		mu: make(map[string]*sync.Mutex),
	}
}

func (kl *KeyLock) lock(key string) {
	if _, ok := kl.mu[key]; !ok {
		kl.mu[key] = &sync.Mutex{}
	}
	kl.mu[key].Lock()
}

func (kl *KeyLock) unlock(key string) {
	if mu, ok := kl.mu[key]; ok && mu != nil {
		mu.Unlock()
		delete(kl.mu, key)
	}
}

func (kl *KeyLock) Lock(key string, fn func()) {
	kl.lock(key)
	defer func() {
		kl.unlock(key)
	}()
	fn()
}
