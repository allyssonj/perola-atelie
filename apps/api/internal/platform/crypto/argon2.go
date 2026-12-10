package crypto

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Argon2Params são os parâmetros do Argon2id.
type Argon2Params struct {
	MemoryKiB   uint32
	Time        uint32
	Parallelism uint8
}

const (
	saltLength = 16
	keyLength  = 32

	// Limites ao LER um hash do banco: um valor adulterado não pode pedir
	// gigabytes de memória nem horas de CPU.
	maxMemoryKiB   = 1 << 20 // 1 GiB
	maxTime        = 20
	maxParallelism = 16
	minSaltLength  = 8
	maxSaltLength  = 64
	minKeyLength   = 16
	maxKeyLength   = 128
)

// Hasher calcula e confere hashes Argon2id. Como cada verificação gasta dezenas
// de MiB, um semáforo limita quantas rodam ao mesmo tempo: o excedente espera
// (ou desiste quando o contexto termina) em vez de esgotar a memória.
type Hasher struct {
	params Argon2Params
	sem    chan struct{}
}

// NewHasher cria o Hasher. maxConcurrent < 1 vale 1.
func NewHasher(params Argon2Params, maxConcurrent int) *Hasher {
	if maxConcurrent < 1 {
		maxConcurrent = 1
	}
	return &Hasher{params: params, sem: make(chan struct{}, maxConcurrent)}
}

func (h *Hasher) acquire(ctx context.Context) error {
	select {
	case h.sem <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (h *Hasher) release() { <-h.sem }

// Hash devolve o hash no formato PHC: $argon2id$v=19$m=65536,t=3,p=1$<sal>$<hash>.
func (h *Hasher) Hash(ctx context.Context, password string) (string, error) {
	if err := h.acquire(ctx); err != nil {
		return "", err
	}
	defer h.release()

	salt := make([]byte, saltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("crypto: sal: %w", err)
	}
	key := argon2.IDKey([]byte(password), salt, h.params.Time, h.params.MemoryKiB, h.params.Parallelism, keyLength)
	return encodePHC(h.params, salt, key), nil
}

// Verify confere a senha contra o hash. needsRehash é true quando o hash foi
// feito com parâmetros diferentes dos atuais (refaça no próximo login).
// Hash malformado devolve erro, nunca pânico.
func (h *Hasher) Verify(ctx context.Context, password, encoded string) (ok, needsRehash bool, err error) {
	params, salt, want, err := decodePHC(encoded)
	if err != nil {
		return false, false, err
	}

	if err := h.acquire(ctx); err != nil {
		return false, false, err
	}
	defer h.release()

	got := argon2.IDKey([]byte(password), salt, params.Time, params.MemoryKiB, params.Parallelism, uint32(len(want))) //nolint:gosec // len(want) validado em decodePHC (16..128)
	if subtle.ConstantTimeCompare(got, want) != 1 {
		return false, false, nil
	}
	return true, params != h.params || len(want) != keyLength || len(salt) != saltLength, nil
}

// Dummy gasta o mesmo tempo de uma verificação real. Usado quando o e-mail não
// existe, para que o tempo de resposta não revele se a conta existe.
func (h *Hasher) Dummy(ctx context.Context, password string) error {
	if err := h.acquire(ctx); err != nil {
		return err
	}
	defer h.release()

	salt := make([]byte, saltLength)
	_ = argon2.IDKey([]byte(password), salt, h.params.Time, h.params.MemoryKiB, h.params.Parallelism, keyLength)
	return nil
}

func encodePHC(p Argon2Params, salt, key []byte) string {
	enc := base64.RawStdEncoding
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, p.MemoryKiB, p.Time, p.Parallelism, enc.EncodeToString(salt), enc.EncodeToString(key))
}

var errInvalidHash = errors.New("crypto: hash de senha em formato inválido")

func decodePHC(encoded string) (Argon2Params, []byte, []byte, error) {
	parts := strings.Split(encoded, "$")
	// "", "argon2id", "v=19", "m=..,t=..,p=..", salt, hash
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return Argon2Params{}, nil, nil, errInvalidHash
	}

	if parts[2] != "v="+strconv.Itoa(argon2.Version) {
		return Argon2Params{}, nil, nil, errInvalidHash
	}

	var p Argon2Params
	fields := strings.Split(parts[3], ",")
	if len(fields) != 3 {
		return Argon2Params{}, nil, nil, errInvalidHash
	}
	values := make([]uint64, 3)
	for i, prefix := range []string{"m=", "t=", "p="} {
		raw, found := strings.CutPrefix(fields[i], prefix)
		if !found {
			return Argon2Params{}, nil, nil, errInvalidHash
		}
		v, err := strconv.ParseUint(raw, 10, 32)
		if err != nil {
			return Argon2Params{}, nil, nil, errInvalidHash
		}
		values[i] = v
	}
	if values[0] < 8 || values[0] > maxMemoryKiB ||
		values[1] < 1 || values[1] > maxTime ||
		values[2] < 1 || values[2] > maxParallelism {
		return Argon2Params{}, nil, nil, errInvalidHash
	}
	p = Argon2Params{MemoryKiB: uint32(values[0]), Time: uint32(values[1]), Parallelism: uint8(values[2])} //nolint:gosec // limites conferidos acima

	enc := base64.RawStdEncoding.Strict()
	salt, err := enc.DecodeString(parts[4])
	if err != nil || len(salt) < minSaltLength || len(salt) > maxSaltLength {
		return Argon2Params{}, nil, nil, errInvalidHash
	}
	key, err := enc.DecodeString(parts[5])
	if err != nil || len(key) < minKeyLength || len(key) > maxKeyLength {
		return Argon2Params{}, nil, nil, errInvalidHash
	}
	return p, salt, key, nil
}
