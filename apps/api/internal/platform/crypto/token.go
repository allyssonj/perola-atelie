package crypto

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"
)

// TokenBytes é o tamanho dos tokens de sessão, convite e redefinição.
const TokenBytes = 32

// NewToken gera um token aleatório de 32 bytes (base64url, 43 caracteres) e o
// SHA-256 que vai para o banco. O token em si nunca é guardado.
func NewToken() (token string, hash []byte, err error) {
	b := make([]byte, TokenBytes)
	if _, err := rand.Read(b); err != nil {
		return "", nil, fmt.Errorf("crypto: token: %w", err)
	}
	token = base64.RawURLEncoding.EncodeToString(b)
	return token, HashToken(token), nil
}

// HashToken devolve o SHA-256 do token.
func HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// Equal compara em tempo constante.
func Equal(a, b []byte) bool { return subtle.ConstantTimeCompare(a, b) == 1 }

// Alfabeto dos códigos de recuperação: sem 0/O, 1/I/L para não confundir ao digitar.
const codeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"

// NewRecoveryCode gera um código de 12 caracteres no formato XXXX-XXXX-XXXX (cerca de 59 bits).
func NewRecoveryCode() (string, error) {
	const length = 12
	raw := make([]byte, length)
	// 31 símbolos: aceita só bytes abaixo de 248 (31*8) para não enviesar o sorteio.
	filled := 0
	buf := make([]byte, length*2)
	for filled < length {
		if _, err := rand.Read(buf); err != nil {
			return "", fmt.Errorf("crypto: código: %w", err)
		}
		for _, v := range buf {
			if v >= byte(len(codeAlphabet)*8) {
				continue
			}
			raw[filled] = codeAlphabet[int(v)%len(codeAlphabet)]
			filled++
			if filled == length {
				break
			}
		}
	}
	return string(raw[0:4]) + "-" + string(raw[4:8]) + "-" + string(raw[8:12]), nil
}

// NormalizeRecoveryCode deixa o código como foi gerado: maiúsculas, sem hífen nem espaço.
func NormalizeRecoveryCode(code string) string {
	code = strings.ToUpper(code)
	code = strings.NewReplacer("-", "", " ", "").Replace(code)
	return code
}

// HashRecoveryCode devolve o SHA-256 do código normalizado.
func HashRecoveryCode(code string) []byte {
	sum := sha256.Sum256([]byte(NormalizeRecoveryCode(code)))
	return sum[:]
}
