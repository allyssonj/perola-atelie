package validate

import "testing"

func TestDocument(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"529.982.247-25":     "cpf",
		"52998224725":        "cpf",
		"11.222.333/0001-81": "cnpj",
		"12.ABC.345/01DE-35": "cnpj",
		"12abc34501de35":     "cnpj",
		"529.982.247-24":     "",
		"111.111.111-11":     "",
		"00000000000000":     "",
		"11.222.333/0001-80": "",
		"12.ABC.345/01DE-3A": "",
		"5299822472A":        "",
		"529982247-25x":      "",
		"123":                "",
		"":                   "",
	} {
		value, kind, ok := Document(in)
		if kind != want || ok != (want != "") || (!ok && value != "") {
			t.Errorf("Document(%q) = %q, %q, %v; esperado %q", in, value, kind, ok, want)
		}
	}
}

func FuzzDocument(f *testing.F) {
	f.Add("529.982.247-25")
	f.Add("12.ABC.345/01DE-35")
	f.Add("çãé//--")
	f.Fuzz(func(t *testing.T, s string) {
		value, kind, ok := Document(s)
		if !ok {
			return
		}
		again, kind2, ok2 := Document(value)
		if !ok2 || again != value || kind2 != kind {
			t.Fatalf("normalizar não é estável: %q -> %q (%s)", s, value, kind)
		}
	})
}
