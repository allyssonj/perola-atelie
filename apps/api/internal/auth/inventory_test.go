package auth_test

// Fase 6 pela camada HTTP: entradas, saídas, ajustes, estornos, custo médio,
// concorrência e o razão batendo com o saldo.

import (
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

const movements = "/v1/admin/stock-movements"

type stockEnv struct {
	*env
	admin    *client
	product  string
	variants []string // P e G
	supplier string
}

func today() string { return time.Now().UTC().Format(time.DateOnly) }

func newStockEnv(t *testing.T) stockEnv {
	t.Helper()
	e := newEnv(t)
	admin, _ := e.superAdmin()
	size := admin.do(http.MethodPost, "/v1/admin/attributes",
		attributeBody("Tamanho", "select", true, option("P"), option("G"))).must(t, 201).JSON()
	ids := optionIDs(size)
	body := productBody("Sousplat Rosa")
	body["trackStock"] = true
	minimum := variant("ROSA-P", nil, ids["P"])
	minimum["minStock"] = 3
	body["variants"] = []any{minimum, variant("ROSA-G", nil, ids["G"])}
	product := admin.do(http.MethodPost, "/v1/admin/products", body).must(t, 201).JSON()
	s := stockEnv{env: e, admin: admin, product: product["id"].(string)}
	for _, v := range list(product["variants"]) {
		s.variants = append(s.variants, v["id"].(string))
	}
	admin.do(http.MethodPut, "/v1/admin/products/"+s.product+"/publication", obj{"published": true}).must(t, 200)
	s.supplier = admin.do(http.MethodPost, "/v1/admin/suppliers", supplierBody("Linhas S.A.", "")).must(t, 201).String("id")
	return s
}

func line(variantID string, quantity int, cost ...int) obj {
	item := obj{"variantId": variantID, "quantity": quantity}
	if len(cost) > 0 {
		item["unitCostCents"] = cost[0]
	}
	return item
}

func movementBody(reason string, items ...obj) obj {
	body := obj{"occurredOn": today(), "items": items}
	if reason != "" {
		body["reason"] = reason
	}
	return body
}

func (s stockEnv) post(t *testing.T, path string, body obj, status int) obj {
	t.Helper()
	return s.admin.do(http.MethodPost, movements+path, body).must(t, status).JSON()
}

// balances devolve o saldo e o custo médio de cada variação, conferindo o razão.
func (s stockEnv) balances(t *testing.T) (quantity []int, average []int) {
	t.Helper()
	for _, id := range s.variants {
		var q, avg, ledger int
		err := s.pool.QueryRow(t.Context(), `SELECT v.stock_quantity, COALESCE(v.avg_cost_cents, 0),
			(SELECT COALESCE(sum(delta), 0) FROM stock_movement_items WHERE variant_id = v.id)
			FROM product_variants v WHERE v.id = $1`, id).Scan(&q, &avg, &ledger)
		if err != nil {
			t.Fatal(err)
		}
		if q != ledger {
			t.Errorf("razão = %d, saldo = %d", ledger, q)
		}
		quantity, average = append(quantity, q), append(average, avg)
	}
	return quantity, average
}

func (s stockEnv) expect(t *testing.T, p, g int) {
	t.Helper()
	if got, _ := s.balances(t); got[0] != p || got[1] != g {
		t.Errorf("saldos = %v, esperado [%d %d]", got, p, g)
	}
}

func TestStockMovements(t *testing.T) {
	t.Parallel()
	s := newStockEnv(t)
	p, g := s.variants[0], s.variants[1]

	if len(s.public()) != 0 {
		t.Error("produto sem saldo não deveria aparecer no site")
	}

	// Compra exige fornecedor e custo.
	res := s.admin.do(http.MethodPost, movements+"/entries", movementBody("purchase", line(p, 10))).must(t, 422)
	for _, field := range []string{"supplierId", "items.0.unitCostCents"} {
		if !strings.Contains(string(res.Body), field) {
			t.Errorf("422 sem %s: %s", field, res.Body)
		}
	}
	tomorrow := movementBody("production", line(p, 1))
	tomorrow["occurredOn"] = time.Now().AddDate(0, 0, 2).Format(time.DateOnly)
	s.post(t, "/entries", tomorrow, 422)
	s.post(t, "/entries", movementBody("sale", line(p, 1)), 422)
	s.post(t, "/entries", movementBody("production", line(p, 1), line(p, 2)), 422)
	s.post(t, "/entries", movementBody("production", line(nobody, 1)), 422)

	buy := movementBody("purchase", line(p, 10, 500))
	buy["supplierId"], buy["documentNumber"] = s.supplier, "NF-77"
	purchase := s.post(t, "/entries", buy, 201)
	if len(s.public()) != 1 {
		t.Error("com saldo o produto deveria aparecer no site")
	}
	production := s.post(t, "/entries", movementBody("production", line(p, 30, 900), line(g, 2)), 201)
	if _, avg := s.balances(t); avg[0] != 800 || avg[1] != 0 {
		t.Errorf("custo médio = %v", avg)
	}

	// Falta de estoque derruba a movimentação inteira.
	s.post(t, "/exits", movementBody("sale", line(g, 1), line(p, 41)), 409)
	s.post(t, "/exits", movementBody("sale", line(p, 1, 100)), 422)
	s.expect(t, 40, 2)
	exit := s.post(t, "/exits", movementBody("sale", line(p, 5)), 201)

	s.post(t, "/adjustments", movementBody("", line(p, 35), line(g, 2)), 409)
	adjust := s.post(t, "/adjustments", movementBody("", line(p, 35), line(g, 0)), 201)
	if items := list(adjust["items"]); len(items) != 1 || items[0]["delta"].(float64) != -2 || adjust["reason"] != "inventory_count" {
		t.Errorf("ajuste = %v", adjust)
	}
	s.expect(t, 35, 0)

	// Estornos.
	reversal := s.post(t, "/"+exit["id"].(string)+"/reversal", nil, 201)
	if reversal["reverses"].(obj)["number"] != exit["number"] || list(reversal["items"])[0]["delta"].(float64) != 5 {
		t.Errorf("estorno = %v", reversal)
	}
	s.expect(t, 40, 0)
	s.post(t, "/"+exit["id"].(string)+"/reversal", nil, 409)
	s.post(t, "/"+reversal["id"].(string)+"/reversal", nil, 409)
	s.post(t, "/"+nobody+"/reversal", nil, 404)
	// As 2 do G que vieram na produção já saíram no ajuste.
	s.post(t, "/"+production["id"].(string)+"/reversal", nil, 409)
	s.expect(t, 40, 0)
	s.post(t, "/"+purchase["id"].(string)+"/reversal", nil, 201)
	s.expect(t, 30, 0)
	if _, avg := s.balances(t); avg[0] != 900 {
		t.Errorf("custo médio depois do estorno = %v", avg)
	}

	// Recusas não gastam número: os registrados são sequenciais.
	if latest := s.admin.do(http.MethodGet, movements, nil).must(t, 200).items(); latest[0]["number"].(float64) != 6 {
		t.Errorf("último número = %v", latest[0]["number"])
	}

	// Só as observações mudam.
	s.admin.do(http.MethodPatch, movements+"/"+exit["id"].(string), obj{"notes": "venda na feira"}).must(t, 200)
	s.admin.do(http.MethodPatch, movements+"/"+nobody, obj{"notes": "x"}).must(t, 404)

	for query, want := range map[string]int{
		"": 6, "?type=in": 3, "?type=out": 2, "?status=reversed": 2, "?reason=purchase": 2,
		"?supplierId=" + s.supplier: 2, "?productId=" + s.product: 6, "?q=feira": 1, "?q=rosa-g": 2,
		"?from=" + today() + "&to=" + today(): 6, "?to=2020-01-01": 0,
	} {
		if got := len(s.admin.do(http.MethodGet, movements+query, nil).must(t, 200).items()); got != want {
			t.Errorf("%q: %d, esperado %d", query, got, want)
		}
	}

	position := s.admin.do(http.MethodGet, "/v1/admin/stock", nil).must(t, 200).JSON()
	if position["totalValueCents"].(float64) != 30*900 {
		t.Errorf("valor em estoque = %v", position["totalValueCents"])
	}
	for query, want := range map[string]int{
		"": 2, "?outOfStock=true": 1, "?belowMin=true": 0, "?q=rosa-p": 1, "?productId=" + s.product: 2,
	} {
		if got := len(s.admin.do(http.MethodGet, "/v1/admin/stock"+query, nil).must(t, 200).items()); got != want {
			t.Errorf("posição %q: %d, esperado %d", query, got, want)
		}
	}
	statement := s.admin.do(http.MethodGet, "/v1/admin/stock/"+p, nil).must(t, 200).JSON()
	entries := list(statement["data"])
	// O ajuste não mexeu no P: compra, produção, saída e os dois estornos.
	if len(entries) != 5 || entries[0]["balanceAfter"].(float64) != 30 || entries[4]["balanceAfter"].(float64) != 10 {
		t.Errorf("extrato = %v", entries)
	}
	s.admin.do(http.MethodGet, "/v1/admin/stock/"+nobody, nil).must(t, 404)

	// O que tem movimentação ou saldo não some.
	s.admin.do(http.MethodDelete, "/v1/admin/suppliers/"+s.supplier, nil).must(t, 409)
	s.admin.do(http.MethodDelete, "/v1/admin/products/"+s.product, nil).must(t, 409)

	// O razão não se altera nem se apaga.
	if _, err := s.pool.Exec(t.Context(), "UPDATE stock_movement_items SET delta = delta"); err == nil {
		t.Error("o razão aceitou alteração")
	}
}

func TestStockConcurrentExits(t *testing.T) {
	t.Parallel()
	s := newStockEnv(t)
	p, g := s.variants[0], s.variants[1]
	s.post(t, "/entries", movementBody("production", line(p, 5), line(g, 100)), 201)

	var wg sync.WaitGroup
	statuses := make([]int, 24)
	for i := range statuses {
		wg.Add(1)
		go func() {
			defer wg.Done()
			// Metade pede os itens na ordem inversa: não pode haver deadlock.
			items := []obj{line(p, 1), line(g, 1)}
			if i%2 == 1 {
				items[0], items[1] = items[1], items[0]
			}
			statuses[i] = s.admin.do(http.MethodPost, movements+"/exits", movementBody("sale", items...)).Status
		}()
	}
	wg.Wait()

	count := map[int]int{}
	for _, status := range statuses {
		count[status]++
	}
	if count[201] != 5 || count[409] != 19 {
		t.Errorf("respostas = %v, esperado 5×201 e 19×409", count)
	}
	s.expect(t, 0, 95)
}

func TestStockPermissionsAreSeparate(t *testing.T) {
	t.Parallel()
	s := newStockEnv(t)
	p := s.variants[0]
	seller, _, _ := s.userWithRole(s.admin, "Só saídas", "stock-movements.list", "stock-movements.create-exit")
	seller.do(http.MethodGet, movements+"/options", nil).must(t, 200)
	seller.do(http.MethodPost, movements+"/entries", movementBody("production", line(p, 1))).must(t, 403)
	seller.do(http.MethodPost, movements+"/adjustments", movementBody("", line(p, 1))).must(t, 403)
	// Tem a permission: chega na regra de saldo.
	seller.do(http.MethodPost, movements+"/exits", movementBody("sale", line(p, 1))).must(t, 409)
	seller.do(http.MethodGet, "/v1/admin/stock", nil).must(t, 403)
}
