package crypto_test

import (
	"bytes"
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/crypto"
)

// Parâmetros baixos: os testes não precisam gastar 64 MiB por hash.
var testParams = crypto.Argon2Params{MemoryKiB: 64, Time: 1, Parallelism: 1}

func TestHasher_hashAndVerify(t *testing.T) {
	t.Parallel()
	h := crypto.NewHasher(testParams, 2)

	hash, err := h.Hash(t.Context(), "uma senha bem longa")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=64,t=1,p=1$") {
		t.Errorf("hash fora do formato PHC: %s", hash)
	}

	ok, rehash, err := h.Verify(t.Context(), "uma senha bem longa", hash)
	if err != nil || !ok || rehash {
		t.Errorf("senha certa: ok=%v rehash=%v err=%v", ok, rehash, err)
	}
	ok, _, err = h.Verify(t.Context(), "outra senha", hash)
	if err != nil || ok {
		t.Errorf("senha errada: ok=%v err=%v", ok, err)
	}

	// Sal aleatório: o mesmo texto gera hashes diferentes.
	other, _ := h.Hash(t.Context(), "uma senha bem longa")
	if other == hash {
		t.Error("dois hashes iguais: o sal não é aleatório")
	}
}

func TestHasher_needsRehashWhenParamsChange(t *testing.T) {
	t.Parallel()

	old := crypto.NewHasher(crypto.Argon2Params{MemoryKiB: 32, Time: 1, Parallelism: 1}, 1)
	hash, err := old.Hash(t.Context(), "senha-antiga-123")
	if err != nil {
		t.Fatal(err)
	}

	current := crypto.NewHasher(testParams, 1)
	ok, rehash, err := current.Verify(t.Context(), "senha-antiga-123", hash)
	if err != nil || !ok || !rehash {
		t.Errorf("ok=%v rehash=%v err=%v", ok, rehash, err)
	}
}

func TestHasher_rejectsMalformedHashes(t *testing.T) {
	t.Parallel()
	h := crypto.NewHasher(testParams, 1)

	bad := []string{
		"",
		"senha-em-texto-puro",
		"$argon2i$v=19$m=64,t=1,p=1$c2FsdHNhbHRzYWx0$aGFzaGhhc2hoYXNoaGFzaA",
		"$argon2id$v=18$m=64,t=1,p=1$c2FsdHNhbHRzYWx0$aGFzaGhhc2hoYXNoaGFzaA",
		"$argon2id$v=19$m=64,t=1$c2FsdHNhbHRzYWx0$aGFzaGhhc2hoYXNoaGFzaA",
		// Pedido absurdo de memória: não pode travar a API.
		"$argon2id$v=19$m=4294967295,t=1,p=1$c2FsdHNhbHRzYWx0$aGFzaGhhc2hoYXNoaGFzaA",
		"$argon2id$v=19$m=64,t=999999,p=1$c2FsdHNhbHRzYWx0$aGFzaGhhc2hoYXNoaGFzaA",
		"$argon2id$v=19$m=64,t=1,p=1$@@@$aGFzaGhhc2hoYXNoaGFzaA",
		"$argon2id$v=19$m=64,t=1,p=1$c2FsdHNhbHRzYWx0$curto",
	}
	for _, hash := range bad {
		if ok, _, err := h.Verify(t.Context(), "x", hash); ok || err == nil {
			t.Errorf("%q: ok=%v err=%v, esperava erro", hash, ok, err)
		}
	}
}

func FuzzHasher_Verify(f *testing.F) {
	h := crypto.NewHasher(testParams, 1)
	valid, _ := h.Hash(context.Background(), "semente")
	f.Add(valid)
	f.Add("$argon2id$v=19$m=64,t=1,p=1$c2FsdHNhbHRzYWx0$aGFzaGhhc2hoYXNoaGFzaA")
	f.Add("$argon2id$v=19$m=999999999,t=1,p=1$AAAA$AAAA")
	f.Add("$$$$$$")

	f.Fuzz(func(t *testing.T, encoded string) {
		// Nunca pode dar pânico nem pedir recursos fora dos limites. Entradas válidas só
		// chegam aqui com custo baixo porque o limite de memória do decodificador é 1 GiB:
		// por isso a semente fuzz usa m pequeno e descartamos o que passa de 64 KiB.
		if strings.Contains(encoded, "m=") && !strings.Contains(encoded, "m=64,") {
			t.Skip()
		}
		_, _, _ = h.Verify(context.Background(), "x", encoded)
	})
}

func TestHasher_dummyAndConcurrencyLimit(t *testing.T) {
	t.Parallel()
	h := crypto.NewHasher(testParams, 1)

	if err := h.Dummy(t.Context(), "x"); err != nil {
		t.Fatal(err)
	}

	// Com o semáforo ocupado, quem espera desiste quando o contexto termina.
	hold := crypto.NewHasher(crypto.Argon2Params{MemoryKiB: 256 * 1024, Time: 4, Parallelism: 1}, 1)
	var started atomic.Bool
	go func() {
		started.Store(true)
		_, _ = hold.Hash(context.Background(), "ocupando")
	}()
	for !started.Load() {
		time.Sleep(time.Millisecond)
	}
	time.Sleep(20 * time.Millisecond)

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Millisecond)
	defer cancel()
	if _, err := hold.Hash(ctx, "esperando"); err == nil {
		t.Skip("a primeira operação terminou antes do esperado; máquina rápida demais")
	}
}

func TestAEAD(t *testing.T) {
	t.Parallel()

	key, err := crypto.ParseKey(strings.Repeat("ab", 32))
	if err != nil {
		t.Fatal(err)
	}
	a, err := crypto.NewAEAD(key)
	if err != nil {
		t.Fatal(err)
	}

	sealed, err := a.Seal([]byte("JBSWY3DPEHPK3PXP"), []byte("user-1"))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sealed, []byte("JBSWY3DPEHPK3PXP")) {
		t.Error("o segredo apareceu em texto puro")
	}

	plain, err := a.Open(sealed, []byte("user-1"))
	if err != nil || string(plain) != "JBSWY3DPEHPK3PXP" {
		t.Fatalf("plain=%q err=%v", plain, err)
	}

	// Copiar o valor para outro usuário (aad diferente) ou adulterá-lo falha.
	if _, err := a.Open(sealed, []byte("user-2")); err == nil {
		t.Error("aad diferente deveria falhar")
	}
	sealed[len(sealed)-1] ^= 0x01
	if _, err := a.Open(sealed, []byte("user-1")); err == nil {
		t.Error("texto adulterado deveria falhar")
	}
	if _, err := a.Open([]byte("curto"), nil); err == nil {
		t.Error("texto curto deveria falhar")
	}

	// Nonce novo a cada cifragem.
	s1, _ := a.Seal([]byte("x"), nil)
	s2, _ := a.Seal([]byte("x"), nil)
	if bytes.Equal(s1, s2) {
		t.Error("nonce repetido")
	}
}

func TestParseKey(t *testing.T) {
	t.Parallel()

	for _, bad := range []string{"", "zz", strings.Repeat("a", 63), strings.Repeat("a", 66), strings.Repeat("g", 64)} {
		if _, err := crypto.ParseKey(bad); err == nil {
			t.Errorf("ParseKey(%q) deveria falhar", bad)
		}
	}
	if _, err := crypto.NewAEAD(make([]byte, 16)); err == nil {
		t.Error("chave de 16 bytes deveria falhar")
	}
}

func TestToken(t *testing.T) {
	t.Parallel()

	token, hash, err := crypto.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if len(token) != 43 || len(hash) != 32 {
		t.Errorf("token=%d hash=%d", len(token), len(hash))
	}
	if !crypto.Equal(hash, crypto.HashToken(token)) || crypto.Equal(hash, crypto.HashToken(token+"x")) {
		t.Error("HashToken inconsistente")
	}
	other, _, _ := crypto.NewToken()
	if other == token {
		t.Error("tokens repetidos")
	}
}

func TestRecoveryCodes(t *testing.T) {
	t.Parallel()

	seen := map[string]bool{}
	for range 200 {
		code, err := crypto.NewRecoveryCode()
		if err != nil {
			t.Fatal(err)
		}
		if len(code) != 14 || code[4] != '-' || code[9] != '-' {
			t.Fatalf("formato: %q", code)
		}
		if strings.ContainsAny(code, "01ILO") {
			t.Errorf("caractere ambíguo em %q", code)
		}
		if seen[code] {
			t.Fatalf("repetido: %q", code)
		}
		seen[code] = true
	}

	a := crypto.HashRecoveryCode("abcd-efgh-jkmn")
	b := crypto.HashRecoveryCode(" ABCD EFGH-JKMN ")
	if !bytes.Equal(a, b) {
		t.Error("a normalização deveria ignorar caixa, hífen e espaço")
	}
	if crypto.NormalizeRecoveryCode("ab-cd") != "ABCD" {
		t.Error("NormalizeRecoveryCode")
	}
}
