package storage_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/storage"
)

func TestDisk(t *testing.T) {
	t.Parallel()
	d, err := storage.NewDisk(t.TempDir(), "http://midia.test/media/")
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()

	if got := d.URL("produtos/a/b.jpg"); got != "http://midia.test/media/produtos/a/b.jpg" {
		t.Errorf("URL = %q", got)
	}
	if list, err := d.List(ctx, "produtos/"); err != nil || len(list) != 0 {
		t.Fatalf("vazio: %v %v", list, err)
	}
	if err := d.Put(ctx, "produtos/a/b.jpg", "image/jpeg", []byte("foto")); err != nil {
		t.Fatal(err)
	}
	if err := d.Put(ctx, "../fora.jpg", "image/jpeg", []byte("x")); err == nil {
		t.Error("gravou fora do diretório")
	}
	list, err := d.List(ctx, "produtos/")
	if err != nil || len(list) != 1 || list[0].Key != "produtos/a/b.jpg" {
		t.Fatalf("List = %v, %v", list, err)
	}

	h := d.Handler("/media/")
	for path, want := range map[string]int{
		"/media/produtos/a/b.jpg": 200,
		"/media/produtos/a/":      404, // sem listagem de pasta
		"/media/produtos":         404,
		"/media/nao-existe.jpg":   404,
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
		if w.Code != want {
			t.Errorf("%s: %d, quero %d", path, w.Code, want)
		}
	}

	if err := d.Delete(ctx, "produtos/a/b.jpg"); err != nil {
		t.Fatal(err)
	}
	if err := d.Delete(ctx, "produtos/a/b.jpg"); err != nil {
		t.Errorf("apagar de novo: %v", err)
	}
}

// Sem conta do R2 nos testes: confere o que sai na rede.
func TestR2_requests(t *testing.T) {
	t.Parallel()
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		seen = append(seen, r.Method+" "+r.URL.Path+" "+string(body))
		if !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-HMAC-SHA256 Credential=chave/") {
			t.Errorf("sem assinatura: %q", r.Header.Get("Authorization"))
		}
		if r.Header.Get("X-Amz-Checksum-Crc32") != "" {
			t.Error("mandou checksum que o R2 recusa")
		}
		if r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	t.Cleanup(srv.Close)

	r := storage.NewR2(storage.R2Options{
		Bucket: "perola-dev", AccessKeyID: "chave", SecretAccessKey: "segredo",
		PublicURL: "https://midia.test", Endpoint: srv.URL,
	})
	if err := r.Put(t.Context(), "produtos/a/b.jpg", "image/jpeg", []byte("foto")); err != nil {
		t.Fatal(err)
	}
	if err := r.Delete(t.Context(), "produtos/a/b.jpg"); err != nil {
		t.Fatal(err)
	}
	want := []string{"PUT /perola-dev/produtos/a/b.jpg foto", "DELETE /perola-dev/produtos/a/b.jpg "}
	if len(seen) != 2 || seen[0] != want[0] || seen[1] != want[1] {
		t.Errorf("requisições = %q", seen)
	}
}
