// Package crypto reúne as primitivas de segurança da API: Argon2id para senhas,
// AES-256-GCM para segredos guardados no banco (TOTP) e tokens aleatórios.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
)

// KeySize é o tamanho da chave do AES-256.
const KeySize = 32

// AEAD cifra e decifra segredos com AES-256-GCM. O nonce (aleatório) vai antes do texto cifrado.
type AEAD struct {
	gcm cipher.AEAD
}

// ParseKey lê uma chave de 32 bytes escrita em hexadecimal (64 caracteres), como a gerada por `openssl rand -hex 32`.
func ParseKey(hexKey string) ([]byte, error) {
	key, err := hex.DecodeString(hexKey)
	if err != nil {
		return nil, errors.New("deve estar em hexadecimal")
	}
	if len(key) != KeySize {
		return nil, fmt.Errorf("deve ter %d bytes (%d caracteres hexadecimais)", KeySize, KeySize*2)
	}
	return key, nil
}

// NewAEAD cria o cifrador a partir de uma chave de 32 bytes.
func NewAEAD(key []byte) (*AEAD, error) {
	if len(key) != KeySize {
		return nil, fmt.Errorf("crypto: chave deve ter %d bytes", KeySize)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("crypto: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("crypto: %w", err)
	}
	return &AEAD{gcm: gcm}, nil
}

// Seal cifra plaintext. aad (dados adicionais autenticados, ex.: o id do usuário)
// amarra o texto cifrado ao contexto: copiá-lo para outra linha o invalida.
func (a *AEAD) Seal(plaintext, aad []byte) ([]byte, error) {
	nonce := make([]byte, a.gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("crypto: nonce: %w", err)
	}
	return a.gcm.Seal(nonce, nonce, plaintext, aad), nil
}

// Open decifra o resultado de Seal. Falha se o texto, a chave ou o aad não baterem.
func (a *AEAD) Open(data, aad []byte) ([]byte, error) {
	size := a.gcm.NonceSize()
	if len(data) < size+a.gcm.Overhead() {
		return nil, errors.New("crypto: texto cifrado curto demais")
	}
	plaintext, err := a.gcm.Open(nil, data[:size], data[size:], aad)
	if err != nil {
		return nil, errors.New("crypto: não foi possível decifrar")
	}
	return plaintext, nil
}
