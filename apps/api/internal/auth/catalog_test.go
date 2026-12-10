package auth_test

// Fase 4 de ponta a ponta pela camada HTTP: atributos, produtos com variações,
// publicação, lista pública, fotos e limpeza de arquivos. Fica aqui para
// reaproveitar o ambiente.

import (
	"bytes"
	"image"
	"image/png"
	"math/rand/v2"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/riverqueue/river"

	"github.com/allyssonj/perola-atelie/apps/api/internal/catalog"
)

type obj = map[string]any

func list(v any) []obj {
	var out []obj
	for _, item := range v.([]any) {
		out = append(out, item.(obj))
	}
	return out
}

func attributeBody(name, kind string, variant bool, options ...any) obj {
	if options == nil {
		options = []any{}
	}
	return obj{"name": name, "inputType": kind, "isVariant": variant, "status": "active", "position": 0, "options": options}
}

func option(label string) obj { return obj{"label": label, "status": "active"} }

func variant(sku string, price any, ids ...string) obj {
	if ids == nil {
		ids = []string{}
	}
	return obj{"optionIds": ids, "sku": sku, "priceCents": price, "minStock": 0, "status": "active"}
}

func productBody(name string) obj {
	return obj{
		"name": name, "kind": "kit", "summary": "Sousplat com xícara.", "includes": []string{"1 sousplat", " ", "1 xícara"},
		"priceCents": 12990, "madeToOrder": false, "trackStock": false, "status": "active", "position": 0,
		"attributeValues": []any{}, "variants": []any{},
	}
}

// optionIDs mapeia o rótulo da opção ao id.
func optionIDs(attribute obj) map[string]string {
	out := map[string]string{}
	for _, o := range list(attribute["options"]) {
		out[o["label"].(string)] = o["id"].(string)
	}
	return out
}

func (e *env) public() []obj {
	e.t.Helper()
	return list(e.client().do(http.MethodGet, "/v1/products", nil).must(e.t, 200).JSON()["data"])
}

func (e *env) eventually(what string, ok func() bool) {
	e.t.Helper()
	for deadline := time.Now().Add(10 * time.Second); !ok(); time.Sleep(50 * time.Millisecond) {
		if time.Now().After(deadline) {
			e.t.Fatalf("não aconteceu: %s", what)
		}
	}
}

func (c *client) upload(path, alt string, file []byte) response {
	c.e.t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	_ = w.WriteField("alt", alt)
	part, err := w.CreateFormFile("file", "foto.png")
	if err != nil {
		c.e.t.Fatal(err)
	}
	_, _ = part.Write(file)
	_ = w.Close()
	req := httptest.NewRequest(http.MethodPost, path, &body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("X-Internal-Token", internalToken)
	req.Header.Set("X-Forwarded-For", c.ip)
	req.Header.Set("Authorization", "Bearer "+c.token)
	rec := httptest.NewRecorder()
	c.e.handler.ServeHTTP(rec, req)
	return response{Status: rec.Code, Header: rec.Header(), Body: rec.Body.Bytes()}
}

// noise gera um PNG que não comprime: com lado 700 passa de 1 MB.
func noise(t *testing.T, side int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, side, side))
	for i := range img.Pix {
		img.Pix[i] = byte(rand.IntN(256))
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestAttributes_rulesAndUse(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	admin, _ := e.superAdmin()
	const base = "/v1/admin/attributes"

	color := admin.do(http.MethodPost, base, attributeBody("Cor", "select", true, option("Rosa"), option("Azul"), option("Cru"))).must(t, 201).JSON()
	id := color["id"].(string)
	ids := optionIDs(color)

	admin.do(http.MethodPost, base, attributeBody("Cor", "text", false)).must(t, http.StatusConflict)
	admin.do(http.MethodPost, base, attributeBody("Material", "text", true)).must(t, 422)
	admin.do(http.MethodPost, base, attributeBody("Material", "text", false, option("x"))).must(t, 422)
	admin.do(http.MethodPost, base, attributeBody("Tom", "select", false, option("Claro"), option("claro"))).must(t, 422)

	// Em uso: não muda de tipo, não perde a opção usada, não é excluído.
	product := productBody("Kit")
	product["variants"] = []any{variant("", nil, ids["Rosa"])}
	pid := admin.do(http.MethodPost, "/v1/admin/products", product).must(t, 201).String("id")

	keep := func(labels ...string) obj {
		var options []any
		for _, label := range labels {
			options = append(options, obj{"id": ids[label], "label": label, "status": "active"})
		}
		return attributeBody("Cor", "select", true, options...)
	}
	changed := keep("Rosa", "Azul", "Cru")
	changed["isVariant"] = false
	admin.do(http.MethodPut, base+"/"+id, changed).must(t, http.StatusConflict)
	admin.do(http.MethodPut, base+"/"+id, keep("Azul", "Cru")).must(t, http.StatusConflict)
	admin.do(http.MethodDelete, base+"/"+id, nil).must(t, http.StatusConflict)
	// A que ninguém usa sai.
	got := admin.do(http.MethodPut, base+"/"+id, keep("Rosa", "Azul")).must(t, 200).JSON()
	if n := len(list(got["options"])); n != 2 || !list(got["options"])[0]["inUse"].(bool) {
		t.Fatalf("opções = %v", got["options"])
	}

	// Opção inativada continua valendo para quem já a usa, e para mais ninguém.
	body := keep("Rosa", "Azul")
	body["options"].([]any)[0].(obj)["status"] = "inactive"
	admin.do(http.MethodPut, base+"/"+id, body).must(t, 200)
	admin.do(http.MethodPut, "/v1/admin/products/"+pid, product).must(t, 200)
	other := productBody("Outro")
	other["variants"] = []any{variant("", nil, ids["Rosa"])}
	admin.do(http.MethodPost, "/v1/admin/products", other).must(t, 422)

	admin.do(http.MethodDelete, "/v1/admin/products/"+pid, nil).must(t, 204)
	admin.do(http.MethodDelete, base+"/"+id, nil).must(t, 204)
	admin.do(http.MethodGet, base+"/"+id, nil).must(t, 404)
}

func TestProducts_variantsPublicationAndPublicList(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	admin, _ := e.superAdmin()
	const base = "/v1/admin/products"

	color := admin.do(http.MethodPost, "/v1/admin/attributes", attributeBody("Cor", "select", true, option("Rosa"), option("Azul"))).must(t, 201).JSON()
	size := admin.do(http.MethodPost, "/v1/admin/attributes", attributeBody("Tamanho", "select", true, option("15 cm"), option("20 cm"))).must(t, 201).JSON()
	material := admin.do(http.MethodPost, "/v1/admin/attributes", attributeBody("Material", "text", false)).must(t, 201).String("id")
	c, s := optionIDs(color), optionIDs(size)

	// Sem variação: a padrão é criada sozinha.
	simple := admin.do(http.MethodPost, base, productBody("Sousplat Avulso")).must(t, 201).JSON()
	variants := list(simple["variants"])
	if len(variants) != 1 || variants[0]["isDefault"] != true || variants[0]["sku"] != "SOUSPLAT-AVULSO" || simple["published"] != false {
		t.Fatalf("variação padrão = %v", variants)
	}

	body := productBody("Kit Café")
	body["attributeValues"] = []any{obj{"attributeId": material, "value": "Algodão"}}
	body["variants"] = []any{
		variant("", nil, s["15 cm"], c["Rosa"]), // a ordem das opções não importa
		variant("kit-azul", 9900, c["Azul"], s["15 cm"]),
	}
	kit := admin.do(http.MethodPost, base, body).must(t, 201).JSON()
	id := kit["id"].(string)
	variants = list(kit["variants"])
	if variants[0]["sku"] != "KIT-CAFE-ROSA-15-CM" || variants[0]["name"] != "Rosa / 15 cm" || variants[1]["sku"] != "KIT-AZUL" {
		t.Fatalf("variações = %v", variants)
	}
	if kit["priceCents"] != float64(9900) || kit["basePriceCents"] != float64(12990) || len(kit["includes"].([]any)) != 2 {
		t.Fatalf("preço/itens = %v %v %v", kit["priceCents"], kit["basePriceCents"], kit["includes"])
	}

	for name, bad := range map[string][]any{
		"atributos diferentes": {variant("", nil, c["Rosa"]), variant("", nil, s["15 cm"])},
		"combinação repetida":  {variant("", nil, c["Rosa"]), variant("", nil, c["Rosa"])},
		"duas do mesmo":        {variant("", nil, c["Rosa"], c["Azul"])},
		"opção inexistente":    {variant("", nil, nobody)},
		"sku inválido":         {variant("com espaço", nil, c["Rosa"])},
	} {
		b := productBody("Ruim")
		b["variants"] = bad
		if res := admin.do(http.MethodPost, base, b); res.Status != 422 {
			t.Errorf("%s = %d %s", name, res.Status, res.Body)
		}
	}

	// SKU de outro produto: 409 apontando a linha.
	dup := productBody("Repetido")
	dup["variants"] = []any{variant("KIT-AZUL", nil, c["Azul"])}
	res := admin.do(http.MethodPost, base, dup).must(t, http.StatusConflict)
	if field := list(res.JSON()["errors"])[0]["field"]; field != "variants.0.sku" {
		t.Errorf("campo = %v", field)
	}
	admin.do(http.MethodPost, base, productBody("Kit Café")).must(t, http.StatusConflict)

	// Editar mantém quem permanece e remove o resto.
	body["variants"] = []any{
		variant("", 8900, c["Azul"], s["15 cm"]),
		variant("", nil, c["Azul"], s["20 cm"]),
	}
	edited := admin.do(http.MethodPut, base+"/"+id, body).must(t, 200).JSON()
	after := list(edited["variants"])
	if len(after) != 2 || after[0]["id"] != variants[1]["id"] || after[0]["sku"] != "KIT-AZUL" || edited["slug"] != "kit-cafe" {
		t.Fatalf("depois de editar = %v %v", edited["slug"], after)
	}

	// Publicar é outra permissão.
	editor, _, _ := e.userWithRole(admin, "Editor", "products.list", "products.view", "products.update")
	editor.do(http.MethodPut, base+"/"+id, body).must(t, 200)
	editor.do(http.MethodPut, base+"/"+id+"/publication", obj{"published": true}).must(t, 403)

	if got := e.public(); len(got) != 0 {
		t.Fatalf("lista pública antes de publicar = %v", got)
	}
	body["status"] = "draft"
	admin.do(http.MethodPut, base+"/"+id, body).must(t, 200)
	admin.do(http.MethodPut, base+"/"+id+"/publication", obj{"published": true}).must(t, http.StatusConflict)
	body["status"] = "active"
	admin.do(http.MethodPut, base+"/"+id, body).must(t, 200)
	before := e.site.Load()
	admin.do(http.MethodPut, base+"/"+id+"/publication", obj{"published": true}).must(t, 200)
	e.eventually("aviso ao site", func() bool { return e.site.Load() > before })

	got := e.public()
	if len(got) != 1 || got[0]["slug"] != "kit-cafe" || got[0]["priceCents"] != float64(8900) || got[0]["imageUrl"] != nil || got[0]["available"] != true {
		t.Fatalf("lista pública = %v", got)
	}
	// O cache é descartado junto com a mudança.
	body["priceCents"] = 7000
	admin.do(http.MethodPut, base+"/"+id, body).must(t, 200)
	if got := e.public(); got[0]["priceCents"] != float64(7000) {
		t.Errorf("preço no site = %v", got[0]["priceCents"])
	}

	// Controla estoque, sem saldo e sem encomenda: sai do site.
	body["trackStock"] = true
	admin.do(http.MethodPut, base+"/"+id, body).must(t, 200)
	if got := e.public(); len(got) != 0 {
		t.Errorf("sem saldo apareceu: %v", got)
	}
	body["madeToOrder"] = true
	admin.do(http.MethodPut, base+"/"+id, body).must(t, 200)
	if got := e.public(); len(got) != 1 {
		t.Errorf("sob encomenda sumiu: %v", got)
	}

	// Filtros da lista do painel.
	for query, want := range map[string]int{
		"?published=true": 1, "?published=false": 1, "?trackStock=true": 1, "?lowStock=true": 0,
		"?q=kit-azul": 1, "?q=caf%C3%A9": 1, "?kind=kit&status=active": 2,
	} {
		if n := len(admin.do(http.MethodGet, base+query, nil).must(t, 200).items()); n != want {
			t.Errorf("%s = %d, quero %d", query, n, want)
		}
	}

	admin.do(http.MethodDelete, base+"/"+id, nil).must(t, 204)
	admin.do(http.MethodGet, base+"/"+id, nil).must(t, 404)
	if got := e.public(); len(got) != 0 {
		t.Errorf("excluído no site: %v", got)
	}
	// O identificador e o SKU voltam a ficar livres.
	admin.do(http.MethodPost, base, body).must(t, 201)

	logs := admin.do(http.MethodGet, "/v1/admin/audit-logs?entityType=product&perPage=100", nil).must(t, 200).items()
	var seen []string
	for _, l := range logs {
		seen = append(seen, l["action"].(string))
	}
	actions := strings.Join(seen, " ")
	for _, want := range []string{"product.create", "product.update", "product.publish", "product.delete"} {
		if !strings.Contains(actions, want) {
			t.Errorf("auditoria sem %s: %s", want, actions)
		}
	}
}

func TestProductImages(t *testing.T) {
	t.Parallel()
	e := newEnv(t)
	admin, _ := e.superAdmin()
	id := admin.do(http.MethodPost, "/v1/admin/products", productBody("Kit")).must(t, 201).String("id")
	path := "/v1/admin/products/" + id + "/images"

	admin.upload(path, "Texto alternativo", []byte("<svg/>")).must(t, 422)
	admin.upload(path, "", noise(t, 10)).must(t, 422)
	admin.upload("/v1/admin/products/"+nobody+"/images", "Foto", noise(t, 10)).must(t, 404)

	// Maior que o limite das rotas JSON (1 MB): só esta rota aceita.
	big := noise(t, 700)
	if len(big) < 1<<20 {
		t.Fatalf("imagem de teste pequena: %d", len(big))
	}
	admin.upload(path, "Sousplat rosa", big).must(t, 201)
	detail := admin.upload(path, "Xícara branca", noise(t, 10)).must(t, 201).JSON()
	photos := list(detail["images"])
	if len(photos) != 2 || !strings.HasPrefix(photos[0]["url"].(string), mediaURL+"/produtos/"+id+"/") {
		t.Fatalf("fotos = %v", photos)
	}

	admin.do(http.MethodPut, path, obj{"images": []any{obj{"id": photos[0]["id"], "alt": "Só uma"}}}).must(t, 409)
	reordered := admin.do(http.MethodPut, path, obj{"images": []any{
		obj{"id": photos[1]["id"], "alt": "Xícara na capa"},
		obj{"id": photos[0]["id"], "alt": "Sousplat rosa"},
	}}).must(t, 200).JSON()
	if list(reordered["images"])[0]["id"] != photos[1]["id"] {
		t.Fatalf("ordem = %v", reordered["images"])
	}

	admin.do(http.MethodPut, "/v1/admin/products/"+id+"/publication", obj{"published": true}).must(t, 200)
	got := e.public()
	if got[0]["imageUrl"] != photos[1]["url"] || got[0]["imageAlt"] != "Xícara na capa" {
		t.Errorf("capa = %v %v", got[0]["imageUrl"], got[0]["imageAlt"])
	}

	admin.do(http.MethodDelete, path+"/"+photos[1]["id"].(string), nil).must(t, 200)
	admin.do(http.MethodDelete, path+"/"+photos[1]["id"].(string), nil).must(t, 404)
	key := strings.TrimPrefix(photos[1]["url"].(string), mediaURL+"/")
	e.eventually("arquivo apagado", func() bool {
		objects, err := e.files.List(t.Context(), "produtos/")
		if err != nil {
			t.Fatal(err)
		}
		for _, o := range objects {
			if o.Key == key {
				return false
			}
		}
		return len(objects) == 1
	})

	// Varredura: apaga o órfão antigo; poupa o recente e o que tem registro.
	for _, k := range []string{"produtos/x/antigo.jpg", "produtos/x/novo.jpg"} {
		if err := e.files.Put(t.Context(), k, "image/jpeg", []byte("x")); err != nil {
			t.Fatal(err)
		}
	}
	old := time.Now().Add(-48 * time.Hour)
	used := strings.TrimPrefix(photos[0]["url"].(string), mediaURL+"/")
	for _, k := range []string{"produtos/x/antigo.jpg", used} {
		if err := os.Chtimes(e.files.Path(k), old, old); err != nil {
			t.Fatal(err)
		}
	}
	sweep := &catalog.SweepWorker{Storage: e.files, DB: e.pool}
	if err := sweep.Work(t.Context(), &river.Job[catalog.SweepArgs]{}); err != nil {
		t.Fatal(err)
	}
	var left []string
	objects, _ := e.files.List(t.Context(), "produtos/")
	for _, o := range objects {
		left = append(left, o.Key)
	}
	if len(left) != 2 || !strings.Contains(strings.Join(left, " "), used) || !strings.Contains(strings.Join(left, " "), "novo.jpg") {
		t.Errorf("sobraram %v", left)
	}
}
