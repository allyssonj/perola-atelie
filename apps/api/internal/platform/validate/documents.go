package validate

import "strings"

var documentPunctuation = strings.NewReplacer(".", "", "-", "", "/", "", " ", "")

// Document normaliza um CPF ou CNPJ (com ou sem máscara) e confere os dígitos
// verificadores. O CNPJ pode ser o alfanumérico (em vigor desde julho de 2026).
// Devolve o tipo ("cpf" ou "cnpj").
func Document(s string) (value, kind string, ok bool) {
	value = strings.ToUpper(documentPunctuation.Replace(s))
	switch {
	case len(value) == 11 && checkDigits(value, 9, 11, false):
		return value, "cpf", true
	case len(value) == 14 && checkDigits(value, 12, 9, true):
		return value, "cnpj", true
	}
	return "", "", false
}

// checkDigits confere os dois dígitos finais (módulo 11). maxWeight é o maior
// peso: no CNPJ os pesos voltam a 2 depois do 9; no CPF seguem até 11. O valor
// de cada caractere é o código ASCII menos o de '0', o que cobre as letras.
func checkDigits(s string, base, maxWeight int, letters bool) bool {
	same := true
	for i := range len(s) {
		c := s[i]
		digit := c >= '0' && c <= '9'
		if !digit && (!letters || i >= base || c < 'A' || c > 'Z') {
			return false
		}
		same = same && c == s[0]
	}
	if same {
		return false
	}
	for n := base; n < len(s); n++ {
		sum, weight := 0, 2
		for i := n - 1; i >= 0; i-- {
			sum += int(s[i]-'0') * weight
			if weight++; weight > maxWeight {
				weight = 2
			}
		}
		want := 0
		if r := sum % 11; r >= 2 {
			want = 11 - r
		}
		if int(s[n]-'0') != want {
			return false
		}
	}
	return true
}

var states = map[string]bool{
	"AC": true, "AL": true, "AP": true, "AM": true, "BA": true, "CE": true, "DF": true, "ES": true, "GO": true,
	"MA": true, "MT": true, "MS": true, "MG": true, "PA": true, "PB": true, "PR": true, "PE": true, "PI": true,
	"RJ": true, "RN": true, "RS": true, "RO": true, "RR": true, "SC": true, "SP": true, "SE": true, "TO": true,
}

// State diz se é uma sigla de unidade da federação (em maiúsculas).
func State(uf string) bool { return states[uf] }
