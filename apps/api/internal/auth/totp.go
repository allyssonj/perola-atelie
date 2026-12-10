package auth

import (
	"bytes"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"image/png"
	"strings"
	"time"

	"github.com/pquerna/otp"
	"github.com/pquerna/otp/hotp"
	"github.com/pquerna/otp/totp"
)

const (
	totpPeriod = 30 * time.Second
	totpSkew   = 1 // aceita a janela anterior e a seguinte (±30 s de relógio)
)

type totpSetup struct {
	Secret        string
	OTPAuthURL    string
	QRCodeDataURL string
}

// newTOTPKey gera um segredo novo para o usuário.
func newTOTPKey(issuer, account string) (*otp.Key, error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      issuer,
		AccountName: account,
		Period:      uint(totpPeriod / time.Second),
		Digits:      otp.DigitsSix,
		Algorithm:   otp.AlgorithmSHA1, // o padrão suportado por todos os aplicativos
	})
	if err != nil {
		return nil, fmt.Errorf("auth: gerar segredo TOTP: %w", err)
	}
	return key, nil
}

func describeKey(key *otp.Key) (totpSetup, error) {
	img, err := key.Image(256, 256)
	if err != nil {
		return totpSetup{}, fmt.Errorf("auth: QR Code: %w", err)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return totpSetup{}, fmt.Errorf("auth: QR Code: %w", err)
	}
	return totpSetup{
		Secret:        key.Secret(),
		OTPAuthURL:    key.URL(),
		QRCodeDataURL: "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()),
	}, nil
}

// totpStep devolve o passo (contador de 30 s) do código, se ele vale agora
// (±1 janela). O chamador precisa gravar o passo para que o mesmo código não valha duas vezes.
func totpStep(secret, code string, now time.Time) (int64, bool) {
	code = strings.TrimSpace(code)
	if len(code) != 6 {
		return 0, false
	}
	current := now.Unix() / int64(totpPeriod/time.Second)

	var matched int64
	found := false
	// Percorre todas as janelas sem sair cedo: o tempo não depende de qual acertou.
	for offset := -totpSkew; offset <= totpSkew; offset++ {
		step := current + int64(offset)
		if step < 0 {
			continue
		}
		want, err := hotp.GenerateCodeCustom(secret, uint64(step), hotp.ValidateOpts{
			Digits:    otp.DigitsSix,
			Algorithm: otp.AlgorithmSHA1,
		})
		if err != nil {
			return 0, false
		}
		if subtle.ConstantTimeCompare([]byte(want), []byte(code)) == 1 {
			matched, found = step, true
		}
	}
	return matched, found
}

// looksLikeTOTP diz se o texto tem o formato de um código do aplicativo (6 dígitos).
func looksLikeTOTP(code string) bool {
	if len(code) != 6 {
		return false
	}
	for _, r := range code {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
