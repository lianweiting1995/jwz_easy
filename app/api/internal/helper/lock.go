package helper

import (
	"fmt"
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
	kl.mu[key] = &sync.Mutex{}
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
	defer kl.unlock(key)
	fn()
	fmt.Println("loading......")
}
