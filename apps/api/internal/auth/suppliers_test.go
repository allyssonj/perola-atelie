package auth_test

// Fase 5 pela camada HTTP: fornecedores (validação, busca, filtros, permissions).

import (
	"net/http"
	"strings"
	"testing"
)

func supplierBody(name, document string) obj {
	return obj{
		"legalName": name, "tradeName": "", "document": document, "contactName": "", "phone": "", "email": "",
		"zip": "", "street": "", "number": "", "complement": "", "district": "", "city": "Santarém",
		"state": "pa", "notes": "", "status": "active",
	}
}

func TestSuppliers(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	admin, _ := e.superAdmin()
	const path = "/v1/admin/suppliers"

	bad := supplierBody("A", "11.222.333/0001-80")
	bad["phone"], bad["email"], bad["zip"], bad["state"] = "123", "x@", "12", "XX"
	body := string(admin.do(http.MethodPost, path, bad).must(t, 422).Body)
	for _, field := range []string{"legalName", "document", "phone", "email", "zip", "state"} {
		if !strings.Contains(body, `"field":"`+field+`"`) {
			t.Errorf("422 sem o campo %s: %s", field, body)
		}
	}

	company := admin.do(http.MethodPost, path, supplierBody("Barbantes do Norte", "11.222.333/0001-81")).must(t, 201)
	if got := company.JSON(); got["document"] != "11222333000181" || got["documentType"] != "cnpj" || got["state"] != "PA" {
		t.Errorf("fornecedor = %v", got)
	}
	person := admin.do(http.MethodPost, path, supplierBody("Maria da Louça", "529.982.247-25")).must(t, 201).String("id")
	// Documento é opcional, e vários podem ficar sem.
	admin.do(http.MethodPost, path, supplierBody("Sem documento", "")).must(t, 201)
	admin.do(http.MethodPost, path, supplierBody("Outro sem", "")).must(t, 201)
	admin.do(http.MethodPost, path, supplierBody("Repetido", "11222333000181")).must(t, 409)

	for query, want := range map[string]int{
		"": 4, "?q=louca": 1, "?q=11.222.333": 1, "?q=santarem": 4, "?documentType=cpf": 1,
		"?documentType=cnpj": 1, "?state=PA": 4, "?state=SP": 0, "?status=inactive": 0, "?sort=-createdAt": 4,
	} {
		if got := len(admin.do(http.MethodGet, path+query, nil).must(t, 200).items()); got != want {
			t.Errorf("%q: %d fornecedores, esperado %d", query, got, want)
		}
	}
	admin.do(http.MethodGet, path+"?sort=document", nil).must(t, 422)

	// A auditoria não guarda o CPF inteiro.
	var changes string
	if err := e.pool.QueryRow(t.Context(), "SELECT changes::text FROM audit_logs WHERE entity_id = $1", person).Scan(&changes); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(changes, "52998224725") || !strings.Contains(changes, "***.982.247-**") {
		t.Errorf("auditoria = %s", changes)
	}

	// Sem suppliers.create: lê, mas não cria (nem exclui).
	reader, _, _ := e.userWithRole(admin, "Só lê fornecedor", "suppliers.list", "suppliers.view")
	reader.do(http.MethodGet, path, nil).must(t, 200)
	reader.do(http.MethodPost, path, supplierBody("Novo", "")).must(t, 403)
	reader.do(http.MethodDelete, path+"/"+person, nil).must(t, 403)

	update := supplierBody("Maria das Louças", "")
	update["status"] = "inactive"
	if got := admin.do(http.MethodPut, path+"/"+person, update).must(t, 200).JSON(); got["document"] != "" || got["documentType"] != nil {
		t.Errorf("documento não foi limpo: %v", got)
	}
	admin.do(http.MethodDelete, path+"/"+person, nil).must(t, 204)
	admin.do(http.MethodGet, path+"/"+person, nil).must(t, 404)
	admin.do(http.MethodDelete, path+"/"+person, nil).must(t, 404)
}
