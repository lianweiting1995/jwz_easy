package helper

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
)

type Pem struct {
}

// Decode 解密
func (p Pem) Decode(data []byte, privateKeyPem []byte) ([]byte, error) {
	block, _ := pem.Decode(privateKeyPem)
	privateKey, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	return rsa.DecryptPKCS1v15(rand.Reader, privateKey, data)
}

// Encode 加密
func (p Pem) Encode(data []byte, publicKeyPem []byte) ([]byte, error) {
	block, _ := pem.Decode(publicKeyPem)
	publicKey, err := x509.ParsePKCS1PublicKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	return rsa.EncryptPKCS1v15(rand.Reader, publicKey, data)
}

// GeneratePri 生成私钥
// bits 长度
func (p Pem) GeneratePri(bits int, blockType string, headers map[string]string) ([]byte, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return nil, err
	}
	derStream := x509.MarshalPKCS1PrivateKey(privateKey)
	block := &pem.Block{
		Type:    blockType,
		Bytes:   derStream,
		Headers: headers,
	}
	var buf bytes.Buffer
	err = pem.Encode(&buf, block)
	return buf.Bytes(), err
}

// GeneratePub 生成公钥
func (p Pem) GeneratePub(privateKey string, blockType string, headers map[string]string) ([]byte, error) {
	pBlock, _ := pem.Decode([]byte(privateKey))
	privateKeyObj, err := x509.ParsePKCS1PrivateKey(pBlock.Bytes)
	if err != nil {
		return nil, err
	}
	publicKey := privateKeyObj.PublicKey
	pubBytes := x509.MarshalPKCS1PublicKey(&publicKey)
	block := pem.Block{
		Type:    blockType,
		Bytes:   pubBytes,
		Headers: headers,
	}
	var buf bytes.Buffer
	err = pem.Encode(&buf, &block)
	return buf.Bytes(), err
}
