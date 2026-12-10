// Package listing reúne o que toda listagem do painel faz igual: paginação,
// ordenação por lista permitida, busca e intervalo de datas.
package listing

import (
	"slices"
	"strings"
	"time"

	openapi_types "github.com/oapi-codegen/runtime/types"

	apigen "github.com/allyssonj/perola-atelie/apps/api/api/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
)

const (
	defaultPerPage = 20
	// maxPage evita estourar o int32 do OFFSET.
	maxPage = 1_000_000
)

// Page é a página pedida, já validada.
type Page struct {
	Number, Size int
}

// NewPage valida `page` (a partir de 1) e `perPage` (10, 20, 50 ou 100).
func NewPage(number, size *int) (Page, error) {
	p := Page{Number: 1, Size: defaultPerPage}
	if number != nil {
		p.Number = *number
	}
	if size != nil {
		p.Size = *size
	}
	if p.Number < 1 || p.Number > maxPage {
		return p, httpx.Invalid("page", "invalid", "Página inválida.")
	}
	if !slices.Contains([]int{10, 20, 50, 100}, p.Size) {
		return p, httpx.Invalid("perPage", "invalid", "Use 10, 20, 50 ou 100 itens por página.")
	}
	return p, nil
}

// Collect roda a consulta da página e monta os metadados. O total vem na própria
// linha (`count(*) OVER ()`); numa página além do fim não há linhas, então ele é
// lido da primeira.
func Collect[R any](p Page, query func(limit, offset int32) ([]R, error), total func(R) int64) ([]R, apigen.PageMeta, error) {
	meta := apigen.PageMeta{Page: p.Number, PerPage: p.Size}

	rows, err := query(int32(p.Size), int32((p.Number-1)*p.Size)) //nolint:gosec // limitados em NewPage
	if err != nil {
		return nil, meta, err
	}
	switch {
	case len(rows) > 0:
		meta.Total = total(rows[0])
	case p.Number > 1:
		first, err := query(1, 0)
		if err != nil {
			return nil, meta, err
		}
		if len(first) > 0 {
			meta.Total = total(first[0])
		}
	}
	meta.TotalPages = (meta.Total + int64(p.Size) - 1) / int64(p.Size)
	return rows, meta, nil
}

// Sort valida a ordenação contra a lista permitida; `-campo` inverte.
func Sort(value *string, fallback string, allowed ...string) (string, error) {
	if value == nil || *value == "" {
		return fallback, nil
	}
	if !slices.Contains(allowed, strings.TrimPrefix(*value, "-")) || strings.HasPrefix(*value, "--") {
		return "", httpx.Invalid("sort", "invalid", "Ordenação não permitida.")
	}
	return *value, nil
}

var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// Pattern transforma a busca em um padrão do ILIKE (curingas digitados valem
// como texto). Vazia = sem filtro.
func Pattern(q *string) *string {
	if q == nil || strings.TrimSpace(*q) == "" {
		return nil
	}
	pattern := "%" + likeEscaper.Replace(strings.TrimSpace(*q)) + "%"
	return &pattern
}

// Optional devolve nil para filtro ausente ou vazio.
func Optional[S ~string](v *S) *string {
	if v == nil || *v == "" {
		return nil
	}
	s := string(*v)
	return &s
}

// Period converte datas locais do ateliê (inclusive nas duas pontas) no
// intervalo [início, fim) em instantes.
func Period(from, to *openapi_types.Date, loc *time.Location) (start, end *time.Time) {
	day := func(d openapi_types.Date, add int) *time.Time {
		t := time.Date(d.Year(), d.Month(), d.Day()+add, 0, 0, 0, 0, loc)
		return &t
	}
	if from != nil {
		start = day(*from, 0)
	}
	if to != nil {
		end = day(*to, 1)
	}
	return start, end
}
