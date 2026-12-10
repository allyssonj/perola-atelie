package catalog

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/audit"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/database"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/validate"
	"github.com/allyssonj/perola-atelie/apps/api/internal/rbac"
)

// Tipos de atributo.
const (
	typeSelect = "select"
	typeNumber = "number"
)

var colorPattern = regexp.MustCompile(`^#[0-9a-f]{6}$`)

// AttributeInput são os dados de um atributo, como chegam do painel.
type AttributeInput struct {
	Name, Slug, InputType, Status string
	IsVariant                     bool
	Position                      int
	Options                       []OptionInput
}

// OptionInput é uma opção; ID nulo cria.
type OptionInput struct {
	ID                            uuid.UUID
	Label, ColorHex, Status, slug string
}

func validStatus(s string) bool { return s == statusActive || s == statusInactive }

func validPosition(n int) bool { return n >= 0 && n <= 10_000 }

func (in AttributeInput) clean() (AttributeInput, error) {
	var errs validate.Errors

	in.Name = validate.CleanLine(in.Name)
	if n := utf8.RuneCountInString(in.Name); n < 2 || n > 60 {
		errs.Add("name", validate.CodeInvalid, "O nome precisa ter de 2 a 60 caracteres.")
	}
	if in.Slug != "" {
		in.Slug = rbac.Slugify(in.Slug)
	} else {
		in.Slug = rbac.Slugify(in.Name)
	}
	if in.Slug == "" {
		errs.Add("slug", validate.CodeRequired, "Informe um identificador com letras ou números.")
	}
	if !slices.Contains([]string{typeSelect, "text", typeNumber}, in.InputType) {
		errs.Add("inputType", validate.CodeInvalid, "Tipo inválido.")
	}
	if in.IsVariant && in.InputType != typeSelect {
		errs.Add("isVariant", validate.CodeNotAllow, "Só atributo de lista gera variação.")
	}
	if !validStatus(in.Status) {
		errs.Add("status", validate.CodeInvalid, "Situação inválida.")
	}
	if !validPosition(in.Position) {
		errs.Add("position", validate.CodeInvalid, "A ordem vai de 0 a 10000.")
	}
	if in.InputType != typeSelect && len(in.Options) > 0 {
		errs.Add("options", validate.CodeNotAllow, "Só atributo de lista tem opções.")
	}

	in.Options = slices.Clone(in.Options)
	seen := map[string]bool{}
	for i := range in.Options {
		o := &in.Options[i]
		field := "options." + strconv.Itoa(i) + "."
		o.Label = validate.CleanLine(o.Label)
		o.slug = rbac.Slugify(o.Label)
		switch {
		case utf8.RuneCountInString(o.Label) > 60 || o.slug == "":
			errs.Add(field+"label", validate.CodeInvalid, "Use de 1 a 60 caracteres, com letras ou números.")
		case seen[o.slug]:
			errs.Add(field+"label", validate.CodeInvalid, "Opção repetida.")
		}
		seen[o.slug] = true
		o.ColorHex = strings.ToLower(strings.TrimSpace(o.ColorHex))
		if o.ColorHex != "" && !colorPattern.MatchString(o.ColorHex) {
			errs.Add(field+"colorHex", validate.CodeInvalid, "Use uma cor no formato #rrggbb.")
		}
		if !validStatus(o.Status) {
			errs.Add(field+"status", validate.CodeInvalid, "Situação inválida.")
		}
	}

	if errs.Any() {
		return in, &httpx.Error{Status: 422, Fields: errs.List()}
	}
	return in, nil
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func attributeSnapshot(a dbgen.Attribute, options []dbgen.AttributeOption) map[string]any {
	labels := make([]string, 0, len(options))
	for _, o := range options {
		label := o.Label
		if o.Status == statusInactive {
			label += " (inativa)"
		}
		labels = append(labels, label)
	}
	return map[string]any{
		"name": a.Name, "slug": a.Slug, "inputType": a.InputType, "isVariant": a.IsVariant,
		"status": a.Status, "position": a.Position, "options": labels,
	}
}

func attributeError(err error) error {
	if database.IsUniqueViolation(err) {
		if database.ConstraintName(err) == "attributes_slug_active_key" {
			return httpx.Taken("slug", "Já existe um atributo com este identificador.")
		}
		return httpx.Conflict("Há opções com o mesmo nome. Troque os nomes em duas etapas.")
	}
	return fmt.Errorf("catalog: gravar atributo: %w", err)
}

// CreateAttribute cria um atributo com as opções.
func (s *Service) CreateAttribute(ctx context.Context, in AttributeInput) (uuid.UUID, error) {
	in, err := in.clean()
	if err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		a, err := q.CreateAttribute(ctx, dbgen.CreateAttributeParams{
			Name: in.Name, Slug: in.Slug, InputType: in.InputType, IsVariant: in.IsVariant,
			Status: in.Status, Position: int32(in.Position), //nolint:gosec // validada
		})
		if err != nil {
			return attributeError(err)
		}
		id = a.ID
		options, err := saveOptions(ctx, q, a.ID, in.Options, nil)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "attribute.create", EntityType: "attribute", EntityID: a.ID, Changes: audit.Diff(nil, attributeSnapshot(a, options))})
	})
	return id, err
}

// saveOptions aplica a lista enviada sobre as opções atuais e devolve o resultado.
func saveOptions(ctx context.Context, q *dbgen.Queries, attributeID uuid.UUID, in []OptionInput, current []dbgen.AttributeOption) ([]dbgen.AttributeOption, error) {
	existing := map[uuid.UUID]bool{}
	for _, o := range current {
		existing[o.ID] = true
	}
	kept := map[uuid.UUID]bool{}
	for i, o := range in {
		if o.ID == uuid.Nil {
			continue
		}
		if !existing[o.ID] || kept[o.ID] {
			return nil, httpx.Invalid("options."+strconv.Itoa(i)+".label", validate.CodeInvalid, "Opção desconhecida. Recarregue a página.")
		}
		kept[o.ID] = true
	}

	var removed []uuid.UUID
	for _, o := range current {
		if !kept[o.ID] {
			removed = append(removed, o.ID)
		}
	}
	if len(removed) > 0 {
		used, err := q.ListUsedOptionIDs(ctx, attributeID)
		if err != nil {
			return nil, fmt.Errorf("catalog: conferir uso das opções: %w", err)
		}
		for _, o := range current {
			if !kept[o.ID] && slices.Contains(used, o.ID) {
				return nil, httpx.Conflict(fmt.Sprintf("A opção %q está em uso por um produto. Desative-a em vez de excluir.", o.Label))
			}
		}
		if err := q.SoftDeleteOptions(ctx, removed); err != nil {
			return nil, fmt.Errorf("catalog: excluir opções: %w", err)
		}
	}

	for i, o := range in {
		var err error
		if o.ID == uuid.Nil {
			err = q.CreateOption(ctx, dbgen.CreateOptionParams{
				AttributeID: attributeID, Label: o.Label, Slug: o.slug, ColorHex: optional(o.ColorHex),
				Position: int32(i), Status: o.Status,
			})
		} else {
			err = q.UpdateOption(ctx, dbgen.UpdateOptionParams{
				ID: o.ID, Label: o.Label, Slug: o.slug, ColorHex: optional(o.ColorHex),
				Position: int32(i), Status: o.Status,
			})
		}
		if err != nil {
			return nil, attributeError(err)
		}
	}
	options, err := q.ListOptions(ctx, []uuid.UUID{attributeID})
	if err != nil {
		return nil, fmt.Errorf("catalog: listar opções: %w", err)
	}
	return options, nil
}

// lockAttribute trava o atributo e lê as opções.
func lockAttribute(ctx context.Context, q *dbgen.Queries, id uuid.UUID) (dbgen.Attribute, []dbgen.AttributeOption, error) {
	a, err := q.GetAttributeForUpdate(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, nil, httpx.NotFound("Atributo não encontrado.")
	}
	if err != nil {
		return a, nil, fmt.Errorf("catalog: ler atributo: %w", err)
	}
	options, err := q.ListOptions(ctx, []uuid.UUID{id})
	if err != nil {
		return a, nil, fmt.Errorf("catalog: listar opções: %w", err)
	}
	return a, options, nil
}

// UpdateAttribute edita um atributo. Em uso, o tipo e o "gera variação" não mudam.
func (s *Service) UpdateAttribute(ctx context.Context, id uuid.UUID, in AttributeInput) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		a, options, err := lockAttribute(ctx, q, id)
		if err != nil {
			return err
		}
		if in.Slug == "" {
			in.Slug = a.Slug
		}
		in, err := in.clean()
		if err != nil {
			return err
		}
		if in.InputType != a.InputType || in.IsVariant != a.IsVariant {
			used, err := q.AttributeInUse(ctx, id)
			if err != nil {
				return fmt.Errorf("catalog: conferir uso: %w", err)
			}
			if used {
				return httpx.Conflict("O atributo está em uso: o tipo e a geração de variações não mudam.")
			}
		}
		before := attributeSnapshot(a, options)
		a.Name, a.Slug, a.InputType, a.IsVariant, a.Status = in.Name, in.Slug, in.InputType, in.IsVariant, in.Status
		a.Position = int32(in.Position) //nolint:gosec // validada
		if err := q.UpdateAttribute(ctx, dbgen.UpdateAttributeParams{
			ID: id, Name: a.Name, Slug: a.Slug, InputType: a.InputType, IsVariant: a.IsVariant, Status: a.Status, Position: a.Position,
		}); err != nil {
			return attributeError(err)
		}
		saved, err := saveOptions(ctx, q, id, in.Options, options)
		if err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "attribute.update", EntityType: "attribute", EntityID: id, Changes: audit.Diff(before, attributeSnapshot(a, saved))})
	})
}

// DeleteAttribute exclui (logicamente) um atributo que nenhum produto usa.
func (s *Service) DeleteAttribute(ctx context.Context, id uuid.UUID) error {
	return database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		a, options, err := lockAttribute(ctx, q, id)
		if err != nil {
			return err
		}
		used, err := q.AttributeInUse(ctx, id)
		if err != nil {
			return fmt.Errorf("catalog: conferir uso: %w", err)
		}
		if used {
			return httpx.Conflict("O atributo está em uso por um produto. Desative-o em vez de excluir.")
		}
		ids := make([]uuid.UUID, 0, len(options))
		for _, o := range options {
			ids = append(ids, o.ID)
		}
		if err := q.SoftDeleteOptions(ctx, ids); err != nil {
			return fmt.Errorf("catalog: excluir opções: %w", err)
		}
		if err := q.SoftDeleteAttribute(ctx, id); err != nil {
			return fmt.Errorf("catalog: excluir atributo: %w", err)
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "attribute.delete", EntityType: "attribute", EntityID: id, Changes: audit.Diff(attributeSnapshot(a, options), nil)})
	})
}
