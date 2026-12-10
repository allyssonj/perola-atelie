package auth_test

// Fase 3 de ponta a ponta pela camada HTTP: autorização, roles, usuários,
// mensagens e auditoria. Fica aqui para reaproveitar o ambiente completo.

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	apigen "github.com/allyssonj/perola-atelie/apps/api/api/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/auth"
	"github.com/allyssonj/perola-atelie/apps/api/internal/rbac"
)

const nobody = "0197f0a8-0000-7000-8000-000000000000"

func (r response) must(t *testing.T, status int) response {
	t.Helper()
	if r.Status != status {
		t.Fatalf("status = %d, esperado %d: %s", r.Status, status, r.Body)
	}
	return r
}

func (r response) items() []map[string]any {
	var out []map[string]any
	for _, v := range r.JSON()["data"].([]any) {
		out = append(out, v.(map[string]any))
	}
	return out
}

// superAdmin devolve um cliente logado como super admin, com o 2FA já ligado.
func (e *env) superAdmin() (*client, string) {
	e.t.Helper()
	email := "super-" + uuid.NewString()[:8] + "@exemplo.test"
	u := e.createUser(email, strongPass, true)
	c := e.client()
	res := c.login(email, strongPass).must(e.t, http.StatusOK)
	token := res.String("session", "token")
	c.enable2FA(token)
	return c.as(token), u.ID.String()
}

// permissionIDs traduz slugs nos ids do catálogo.
func permissionIDs(t *testing.T, admin *client, slugs ...string) []string {
	t.Helper()
	ids := []string{}
	for _, item := range admin.do(http.MethodGet, "/v1/admin/permissions?perPage=100", nil).must(t, 200).items() {
		if slices.Contains(slugs, item["slug"].(string)) {
			ids = append(ids, item["id"].(string))
		}
	}
	if len(ids) != len(slugs) {
		t.Fatalf("permissions não encontradas: %v", slugs)
	}
	return ids
}

func roleBody(label string, permissions []string) map[string]any {
	return map[string]any{"label": label, "status": "active", "require2fa": false, "permissionIds": permissions}
}

// userWithRole cria a role, o usuário dentro dela (direto no banco) e devolve a sessão.
func (e *env) userWithRole(admin *client, label string, slugs ...string) (*client, string, string) {
	e.t.Helper()
	role := admin.do(http.MethodPost, "/v1/admin/roles", roleBody(label, permissionIDs(e.t, admin, slugs...))).must(e.t, 201)
	email := "u-" + uuid.NewString()[:8] + "@exemplo.test"
	u := e.createUser(email, strongPass, false)
	if _, err := e.pool.Exec(e.t.Context(), "DELETE FROM user_roles WHERE user_id = $1", u.ID); err != nil {
		e.t.Fatal(err)
	}
	e.assignRole(u.ID, role.String("slug"))
	c := e.client()
	return c.as(c.session(email, strongPass)), u.ID.String(), role.String("id")
}

func (e *env) message(name string) string {
	e.t.Helper()
	var id string
	err := e.pool.QueryRow(e.t.Context(), `INSERT INTO contact_messages
		(name, phone, interest, message, consent_at, consent_text_version)
		VALUES ($1, '93999990000', 'kit', 'Quero um kit para presente.', now(), 'v1') RETURNING id`, name).Scan(&id)
	if err != nil {
		e.t.Fatal(err)
	}
	return id
}

// Gerado do contrato: toda operação com permission recusa quem não a tem e deixa
// o super admin passar. Rota nova entra aqui sozinha.
func TestAuthorizationMatrix(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	admin, _ := e.superAdmin()
	powerless, _, _ := e.userWithRole(admin, "Sem nada")

	spec, err := apigen.GetSpec()
	if err != nil {
		t.Fatal(err)
	}
	rules, err := auth.RulesFromSpec(spec)
	if err != nil {
		t.Fatal(err)
	}
	checked := 0
	for pattern, rule := range rules {
		if rule.Permission == "" {
			continue
		}
		checked++
		method, path, _ := strings.Cut(pattern, " ")
		path = strings.NewReplacer("{id}", nobody, "{imageId}", nobody).Replace(path)

		powerless.do(method, path, nil).must(t, http.StatusForbidden)
		if res := admin.do(method, path, nil); res.Status == 401 || res.Status == 403 || res.Status >= 500 {
			t.Errorf("%s como super admin = %d %s", pattern, res.Status, res.Body)
		}
	}
	if checked < 20 {
		t.Errorf("só %d operações com permission", checked)
	}
}

func TestEachActionNeedsItsOwnPermission(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	admin, _ := e.superAdmin()
	reader, _, roleID := e.userWithRole(admin, "Leitura", "contact-messages.list", "contact-messages.view")
	id := e.message("Joana")

	me := reader.do(http.MethodGet, "/v1/auth/me", nil).must(t, 200).JSON()
	if got := me["permissions"].([]any); len(got) != 2 {
		t.Errorf("permissions = %v", got)
	}
	reader.do(http.MethodGet, "/v1/admin/contact-messages", nil).must(t, 200)
	reader.do(http.MethodGet, "/v1/admin/contact-messages/"+id, nil).must(t, 200)
	reader.do(http.MethodDelete, "/v1/admin/contact-messages/"+id, nil).must(t, 403)
	reader.do(http.MethodPut, "/v1/admin/contact-messages/"+id, map[string]any{"status": "read"}).must(t, 403)

	// Tirar a permission vale na hora, sem novo login.
	admin.do(http.MethodPut, "/v1/admin/roles/"+roleID, roleBody("Leitura", []string{})).must(t, 200)
	reader.do(http.MethodGet, "/v1/admin/contact-messages", nil).must(t, 403)

	// Role inativa não concede nada: sem outra role, a sessão cai.
	body := roleBody("Leitura", []string{})
	body["status"] = "inactive"
	admin.do(http.MethodPut, "/v1/admin/roles/"+roleID, body).must(t, 200)
	reader.do(http.MethodGet, "/v1/auth/me", nil).must(t, 401)
}

func TestRoleRequiring2FARestrictsOpenSessions(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	admin, _ := e.superAdmin()
	user, _, roleID := e.userWithRole(admin, "Financeiro", "contact-messages.list")
	user.do(http.MethodGet, "/v1/admin/contact-messages", nil).must(t, 200)

	body := roleBody("Financeiro", permissionIDs(t, admin, "contact-messages.list"))
	body["require2fa"] = true
	admin.do(http.MethodPut, "/v1/admin/roles/"+roleID, body).must(t, 200)

	res := user.do(http.MethodGet, "/v1/admin/contact-messages", nil).must(t, 403)
	if !strings.Contains(string(res.Body), "two_factor_setup_required") {
		t.Errorf("corpo = %s", res.Body)
	}
	user.enable2FA(user.token)
	user.do(http.MethodGet, "/v1/admin/contact-messages", nil).must(t, 200)
}

func TestRoles_rules(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	admin, _ := e.superAdmin()

	roles := map[string]string{}
	for _, r := range admin.do(http.MethodGet, "/v1/admin/roles", nil).must(t, 200).items() {
		roles[r["slug"].(string)] = r["id"].(string)
	}

	// Super admin é intocável; admin não é excluída.
	admin.do(http.MethodPut, "/v1/admin/roles/"+roles[rbac.SuperAdmin], roleBody("X y", []string{})).must(t, 409)
	admin.do(http.MethodDelete, "/v1/admin/roles/"+roles[rbac.SuperAdmin], nil).must(t, 409)
	admin.do(http.MethodDelete, "/v1/admin/roles/"+roles[rbac.Admin], nil).must(t, 409)

	// A admin vem com as permissions comuns e só elas: mensagens (4), produtos (6), atributos (5)
	// fornecedores (5), estoque (1) e movimentações (7).
	detail := admin.do(http.MethodGet, "/v1/admin/roles/"+roles[rbac.Admin], nil).must(t, 200).JSON()
	for _, p := range detail["permissions"].([]any) {
		slug := p.(map[string]any)["slug"].(string)
		module, _, _ := strings.Cut(slug, ".")
		if !slices.Contains([]string{"contact-messages", "products", "attributes", "suppliers", "stock", "stock-movements", "dashboard"}, module) {
			t.Errorf("a role admin tem %s", slug)
		}
	}
	if len(detail["permissions"].([]any)) != 29 {
		t.Errorf("permissions da admin = %v", detail["permissions"])
	}

	// "Só o super admin vê": exclusivas não vão para outra role.
	res := admin.do(http.MethodPost, "/v1/admin/roles", roleBody("Esperta", permissionIDs(t, admin, "users.list"))).must(t, 422)
	if !strings.Contains(string(res.Body), "permissionIds") {
		t.Errorf("corpo = %s", res.Body)
	}

	created := admin.do(http.MethodPost, "/v1/admin/roles", roleBody("Atendimento à noite", []string{})).must(t, 201)
	if got := created.String("slug"); got != "atendimento-a-noite" {
		t.Errorf("slug = %q", got)
	}
	admin.do(http.MethodPost, "/v1/admin/roles", roleBody("Atendimento à Noite", []string{})).must(t, 409)

	// Em uso não é excluída.
	_, userID, usedID := e.userWithRole(admin, "Em uso")
	admin.do(http.MethodDelete, "/v1/admin/roles/"+usedID, nil).must(t, 409)
	admin.do(http.MethodDelete, "/v1/admin/users/"+userID, nil).must(t, 204)
	admin.do(http.MethodDelete, "/v1/admin/roles/"+usedID, nil).must(t, 204)
	admin.do(http.MethodGet, "/v1/admin/roles/"+usedID, nil).must(t, 404)

	// Parâmetros de listagem fora da lista.
	for _, q := range []string{"sort=slug%3Bdrop", "perPage=7", "page=0"} {
		admin.do(http.MethodGet, "/v1/admin/roles?"+q, nil).must(t, 422)
	}
	meta := admin.do(http.MethodGet, "/v1/admin/roles?page=9&perPage=10", nil).must(t, 200).JSON()["meta"].(map[string]any)
	if meta["total"].(float64) < 3 {
		t.Errorf("total além do fim = %v", meta)
	}
}

func TestUsers_inviteEditDeactivateDelete(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	admin, adminID := e.superAdmin()
	role := admin.do(http.MethodPost, "/v1/admin/roles", roleBody("Vendas", permissionIDs(t, admin, "contact-messages.list"))).must(t, 201)
	roleID := role.String("id")

	input := map[string]any{"name": "Rita Souza", "email": "Rita@Exemplo.test", "roleIds": []string{roleID}}
	admin.do(http.MethodPost, "/v1/admin/users", map[string]any{"name": "R", "email": "x", "roleIds": []string{}}).must(t, 422)
	created := admin.do(http.MethodPost, "/v1/admin/users", input).must(t, 201)
	id := created.String("id")
	if created.String("status") != "pending" || created.String("email") != "rita@exemplo.test" {
		t.Fatalf("%s", created.Body)
	}
	admin.do(http.MethodPost, "/v1/admin/users", input).must(t, 409)

	// O convite chega e define a senha.
	invite := tokenFrom(t, e.waitMail(1))
	admin.do(http.MethodPost, "/v1/admin/users/"+id+"/invite", nil).must(t, 204)
	second := tokenFrom(t, e.waitMail(2))
	guest := e.client()
	guest.do(http.MethodPost, "/v1/auth/invite/accept", map[string]string{"token": invite, "password": otherPass}).must(t, 422)
	guest.do(http.MethodPost, "/v1/auth/invite/accept", map[string]string{"token": second, "password": otherPass}).must(t, 204)
	admin.do(http.MethodPost, "/v1/admin/users/"+id+"/invite", nil).must(t, 409)
	token := guest.session("rita@exemplo.test", otherPass)

	// Busca sem acento e filtros.
	list := admin.do(http.MethodGet, "/v1/admin/users?q=RITA&status=active&twoFactor=false&roleId="+roleID, nil).must(t, 200)
	if items := list.items(); len(items) != 1 || items[0]["id"] != id {
		t.Errorf("lista = %s", list.Body)
	}

	// Desativar derruba a sessão e o login.
	update := map[string]any{"name": "Rita S.", "email": "rita@exemplo.test", "roleIds": []string{roleID}, "active": false}
	admin.do(http.MethodPut, "/v1/admin/users/"+id, update).must(t, 200)
	guest.as(token).do(http.MethodGet, "/v1/auth/me", nil).must(t, 401)
	guest.login("rita@exemplo.test", otherPass).must(t, 401)
	update["active"] = true
	if got := admin.do(http.MethodPut, "/v1/admin/users/"+id, update).must(t, 200).String("status"); got != "active" {
		t.Errorf("status = %s", got)
	}

	// A própria conta não é excluída nem desativada, e o único super admin fica.
	var superRole string
	for _, r := range admin.do(http.MethodGet, "/v1/admin/roles", nil).items() {
		if r["slug"] == rbac.SuperAdmin {
			superRole = r["id"].(string)
		}
	}
	me := admin.do(http.MethodGet, "/v1/admin/users/"+adminID, nil).must(t, 200)
	self := map[string]any{"name": "Outro Nome", "email": me.String("email"), "roleIds": []string{superRole}, "active": true}
	admin.do(http.MethodPut, "/v1/admin/users/"+adminID, self).must(t, 200)
	for field, value := range map[string]any{"active": false, "roleIds": []string{roleID}, "email": "novo@exemplo.test"} {
		body := map[string]any{"name": "Outro Nome", "email": me.String("email"), "roleIds": []string{superRole}, "active": true}
		body[field] = value
		admin.do(http.MethodPut, "/v1/admin/users/"+adminID, body).must(t, 409)
	}
	for _, path := range []string{"/invite", "/reset-2fa"} {
		admin.do(http.MethodPost, "/v1/admin/users/"+adminID+path, nil).must(t, 409)
	}
	admin.do(http.MethodDelete, "/v1/admin/users/"+adminID, nil).must(t, 409)

	// Excluir anonimiza o usuário e a auditoria, e libera o e-mail.
	admin.do(http.MethodDelete, "/v1/admin/users/"+id, nil).must(t, 204)
	admin.do(http.MethodGet, "/v1/admin/users/"+id, nil).must(t, 404)
	var leaked int
	if err := e.pool.QueryRow(t.Context(), `SELECT
		(SELECT count(*) FROM users WHERE email::text ILIKE '%rita%' OR name ILIKE '%rita%')
		+ (SELECT count(*) FROM audit_logs WHERE changes::text ILIKE '%rita%')`).Scan(&leaked); err != nil {
		t.Fatal(err)
	}
	if leaked != 0 {
		t.Errorf("%d registros ainda guardam nome ou e-mail", leaked)
	}
	admin.do(http.MethodPost, "/v1/admin/users", input).must(t, 201)
}

func TestUsers_lastSuperAdminAndReset2FA(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	first, firstID := e.superAdmin()
	second, secondID := e.superAdmin()

	first.do(http.MethodPost, "/v1/admin/users/"+secondID+"/reset-2fa", nil).must(t, 204)
	second.do(http.MethodGet, "/v1/auth/me", nil).must(t, 401)
	first.do(http.MethodPost, "/v1/admin/users/"+secondID+"/reset-2fa", nil).must(t, 409)
	first.do(http.MethodDelete, "/v1/admin/users/"+secondID+"/sessions", nil).must(t, 204)
	// Com dois super admins ativos, excluir o outro é permitido.
	first.do(http.MethodDelete, "/v1/admin/users/"+secondID, nil).must(t, 204)
	first.do(http.MethodDelete, "/v1/admin/users/"+firstID, nil).must(t, 409)
}

func TestContactMessagesAdmin(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	admin, _ := e.superAdmin()
	id := e.message("João da Conceição")
	e.message("Maria 100%")

	list := func(query string) []map[string]any {
		return admin.do(http.MethodGet, "/v1/admin/contact-messages?"+query, nil).must(t, 200).items()
	}
	if got := list("q=joao+conceicao"); len(got) != 0 {
		t.Errorf("busca por trecho: %v", got)
	}
	if got := list("q=conceicao"); len(got) != 1 {
		t.Errorf("sem acento: %v", got)
	}
	if got := list("q=100%25"); len(got) != 1 {
		t.Errorf("curinga como texto: %v", got)
	}
	if got := list("status=new&interest=kit&sort=name"); len(got) != 2 || got[0]["name"] != "João da Conceição" {
		t.Errorf("filtros: %v", got)
	}
	if got := list("from=2000-01-01&to=2000-01-02"); len(got) != 0 {
		t.Errorf("período: %v", got)
	}

	url := "/v1/admin/contact-messages/" + id
	res := admin.do(http.MethodPut, url, map[string]any{"status": "answered", "notes": "  telefone da vizinha  "}).must(t, 200)
	if res.String("notes") != "telefone da vizinha" || res.String("handledByName") == "" {
		t.Errorf("%s", res.Body)
	}
	if got := admin.do(http.MethodPut, url, map[string]any{"status": "archived"}).must(t, 200).String("notes"); got == "" {
		t.Error("anotação omitida deveria ser mantida")
	}
	admin.do(http.MethodPut, url, map[string]any{"status": "x"}).must(t, 422)
	admin.do(http.MethodDelete, url, nil).must(t, 204)
	admin.do(http.MethodGet, url, nil).must(t, 404)

	// A auditoria conta a história sem guardar o conteúdo.
	logs := admin.do(http.MethodGet, "/v1/admin/audit-logs?entityId="+id+"&sort=createdAt", nil).must(t, 200).items()
	if len(logs) != 3 || logs[2]["action"] != "contact_message.delete" || logs[0]["actorName"] == nil {
		t.Fatalf("auditoria = %v", logs)
	}
	detail := admin.do(http.MethodGet, "/v1/admin/audit-logs/"+logs[0]["id"].(string), nil).must(t, 200)
	if strings.Contains(string(detail.Body), "vizinha") || !strings.Contains(string(detail.Body), `"answered"`) {
		t.Errorf("detalhe = %s", detail.Body)
	}
	if got := admin.do(http.MethodGet, "/v1/admin/audit-logs?action=auth.2fa_enabled", nil).must(t, 200).items(); len(got) != 1 {
		t.Errorf("filtro por ação: %v", got)
	}
}

func TestSync_grantsOnlyNewPermissionsAndDeprecates(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	ctx := t.Context()

	count := func(slug string) (n int) {
		t.Helper()
		err := e.pool.QueryRow(ctx, `SELECT count(*) FROM role_permissions rp
			JOIN roles r ON r.id = rp.role_id AND r.slug = 'admin'
			JOIN permissions p ON p.id = rp.permission_id
			WHERE p.slug = $1 AND p.deprecated_at IS NULL`, slug).Scan(&n)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	spec, err := apigen.GetSpec()
	if err != nil {
		t.Fatal(err)
	}
	catalog, err := rbac.Catalog(spec)
	if err != nil {
		t.Fatal(err)
	}

	// Ajuste feito pelo super admin sobrevive à próxima partida.
	if _, err := e.pool.Exec(ctx, "DELETE FROM role_permissions"); err != nil {
		t.Fatal(err)
	}
	extra := append(slices.Clone(catalog), rbac.Permission{Slug: "novo.list", Label: "Novo", Module: "Novo"})
	if err := rbac.Sync(ctx, e.pool, extra); err != nil {
		t.Fatal(err)
	}
	if count("contact-messages.list") != 0 || count("novo.list") != 1 {
		t.Error("só a permission nova deveria ir para a admin")
	}
	if err := rbac.Sync(ctx, e.pool, catalog); err != nil {
		t.Fatal(err)
	}
	if count("novo.list") != 0 {
		t.Error("permission fora do catálogo continua valendo")
	}
}

// "Não existe rota sem permission por esquecimento": marca ausente, dupla ou
// desconhecida impede a API de subir.
func TestRulesFromSpec_rejectsBadMarks(t *testing.T) {
	t.Parallel()

	for name, mutate := range map[string]func(map[string]any){
		"sem marca":        func(x map[string]any) { delete(x, "x-permission") },
		"duas marcas":      func(x map[string]any) { x["x-authenticated"] = true },
		"fora do catálogo": func(x map[string]any) { x["x-permission"] = "nada.list" },
		"pública com sessão": func(x map[string]any) {
			delete(x, "x-permission")
			x["x-public"] = true
		},
	} {
		spec, err := apigen.GetSpec()
		if err != nil {
			t.Fatal(err)
		}
		mutate(spec.Paths.Value("/v1/admin/users").Get.Extensions)
		if _, err := auth.RulesFromSpec(spec); err == nil {
			t.Errorf("%s: aceitou", name)
		}
	}
}
