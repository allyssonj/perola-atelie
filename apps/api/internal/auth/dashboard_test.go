package auth_test

import (
	"net/http"
	"testing"
)

const dashboardPath = "/v1/admin/dashboard"

func TestDashboard(t *testing.T) {
	t.Parallel()
	s := newStockEnv(t)
	p, g := s.variants[0], s.variants[1]
	s.post(t, "/entries", movementBody("production", line(p, 2), line(g, 10)), 201)
	s.post(t, "/exits", movementBody("sale", line(g, 4)), 201)
	// Estornada, estorno e ajuste não entram no gráfico.
	wrong := s.post(t, "/entries", movementBody("production", line(g, 50)), 201)
	s.admin.do(http.MethodPost, movements+"/"+wrong["id"].(string)+"/reversal", nil).must(t, 201)
	s.post(t, "/adjustments", movementBody("", line(g, 9)), 201)

	out := s.admin.do(http.MethodGet, dashboardPath+"?days=7", nil).must(t, 200).JSON()
	if got := out["products"].(map[string]any)["publishedCount"].(float64); got != 1 {
		t.Errorf("publicados = %v", got)
	}
	stock := out["stock"].(map[string]any)
	// P tem 2 com mínimo 3.
	if stock["belowMinCount"].(float64) != 1 || len(list(stock["belowMin"])) != 1 {
		t.Errorf("abaixo do mínimo = %v", stock)
	}
	flow := list(out["movements"].(map[string]any)["flow"])
	if len(flow) != 7 {
		t.Fatalf("dias = %d", len(flow))
	}
	if last := flow[6]; last["entered"].(float64) != 12 || last["left"].(float64) != 4 {
		t.Errorf("hoje = %v, esperado 12 entradas e 4 saídas", last)
	}

	s.admin.do(http.MethodGet, dashboardPath+"?days=8", nil).must(t, 422)

	// Cada bloco só vai para quem lista o módulo, mesmo vindo do cache.
	seller, _, _ := s.userWithRole(s.admin, "Só estoque", "dashboard.view", "stock.view")
	out = seller.do(http.MethodGet, dashboardPath+"?days=7", nil).must(t, 200).JSON()
	if out["stock"] == nil || out["messages"] != nil || out["products"] != nil || out["movements"] != nil {
		t.Errorf("blocos = %v", out)
	}
	other, _, _ := s.userWithRole(s.admin, "Sem dashboard", "stock.view")
	other.do(http.MethodGet, dashboardPath, nil).must(t, 403)
}
