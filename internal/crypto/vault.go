package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
)

type Vault struct{ aead cipher.AEAD }

func NewVault(masterKey string) (*Vault, error) {
	key := sha256.Sum256([]byte(masterKey))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &Vault{aead: aead}, nil
}

func (v *Vault) Encrypt(plain []byte, context string) (string, error) {
	nonce := make([]byte, v.aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", fmt.Errorf("create encryption nonce: %w", err)
	}
	sealed := v.aead.Seal(nil, nonce, plain, []byte(context))
	data := append(nonce, sealed...)
	return "v1:" + base64.RawURLEncoding.EncodeToString(data), nil
}

func (v *Vault) Decrypt(encoded, context string) ([]byte, error) {
	if len(encoded) < 3 || encoded[:3] != "v1:" {
		return nil, errors.New("unsupported ciphertext version")
	}
	data, err := base64.RawURLEncoding.DecodeString(encoded[3:])
	if err != nil {
		return nil, errors.New("invalid ciphertext")
	}
	nonceSize := v.aead.NonceSize()
	if len(data) <= nonceSize {
		return nil, errors.New("invalid ciphertext length")
	}
	plain, err := v.aead.Open(nil, data[:nonceSize], data[nonceSize:], []byte(context))
	if err != nil {
		return nil, errors.New("ciphertext authentication failed")
	}
	return plain, nil
}
