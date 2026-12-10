// Package suppliers cuida dos fornecedores.
package suppliers

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/audit"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/database"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/validate"
)

// Input são os dados de um fornecedor, como chegam do painel.
type Input struct {
	LegalName, TradeName, Document, ContactName, Phone, Email string
	Zip, Street, Number, Complement, District, City, State    string
	Notes, Status                                             string
}

// clean valida e normaliza; devolve já no formato das colunas.
func (in Input) clean() (dbgen.CreateSupplierParams, error) {
	var errs validate.Errors
	line := func(field, label, value string, minLen, maxLen int) string {
		value = validate.CleanLine(value)
		errs.Length(field, label, value, minLen, maxLen)
		return value
	}
	out := dbgen.CreateSupplierParams{
		LegalName:   line("legalName", "A razão social ou nome", in.LegalName, 2, 150),
		TradeName:   line("tradeName", "O nome fantasia", in.TradeName, 0, 150),
		ContactName: line("contactName", "O contato", in.ContactName, 0, 100),
		Street:      line("street", "A rua", in.Street, 0, 150),
		Number:      line("number", "O número", in.Number, 0, 20),
		Complement:  line("complement", "O complemento", in.Complement, 0, 100),
		District:    line("district", "O bairro", in.District, 0, 100),
		City:        line("city", "A cidade", in.City, 0, 100),
		State:       strings.ToUpper(strings.TrimSpace(in.State)),
		Notes:       validate.CleanText(in.Notes),
		Status:      in.Status,
	}
	if strings.TrimSpace(in.Document) != "" {
		value, kind, ok := validate.Document(in.Document)
		if !ok {
			errs.Add("document", validate.CodeInvalid, "CPF ou CNPJ inválido.")
		} else {
			out.Document, out.DocumentType = &value, &kind
		}
	}
	if strings.TrimSpace(in.Phone) != "" {
		digits, ok := validate.Phone(in.Phone)
		if !ok {
			errs.Add("phone", validate.CodeInvalidPh, "Informe o DDD e o número.")
		}
		out.Phone = digits
	}
	if strings.TrimSpace(in.Email) != "" {
		email, ok := validate.Email(in.Email)
		if !ok {
			errs.Add("email", validate.CodeInvalidEm, "E-mail inválido.")
		}
		out.Email = email
	}
	if zip := strings.NewReplacer("-", "", ".", "", " ", "").Replace(in.Zip); zip != "" {
		if len(zip) != 8 || strings.Trim(zip, "0123456789") != "" {
			errs.Add("zip", validate.CodeInvalid, "O CEP tem 8 números.")
		}
		out.Zip = zip
	}
	if out.State != "" && !validate.State(out.State) {
		errs.Add("state", validate.CodeInvalid, "UF inválida.")
	}
	if utf8.RuneCountInString(out.Notes) > 2000 {
		errs.Add("notes", validate.CodeTooLong, "As observações podem ter até 2000 caracteres.")
	}
	if out.Status != "active" && out.Status != "inactive" {
		errs.Add("status", validate.CodeInvalid, "Situação inválida.")
	}
	if errs.Any() {
		return out, &httpx.Error{Status: 422, Fields: errs.List()}
	}
	return out, nil
}

// snapshot é o retrato para a auditoria: sem observações (texto livre) e com o
// CPF mascarado.
func snapshot(s dbgen.Supplier) map[string]any {
	document := ""
	if s.Document != nil {
		document = *s.Document
		if len(document) == 11 {
			document = "***." + document[3:6] + "." + document[6:9] + "-**"
		}
	}
	return map[string]any{
		"legalName": s.LegalName, "tradeName": s.TradeName, "document": document,
		"contactName": s.ContactName, "phone": s.Phone, "email": s.Email,
		"city": s.City, "state": s.State, "status": s.Status,
	}
}

func writeError(err error) error {
	if database.IsUniqueViolation(err) {
		return httpx.Taken("document", "Já existe um fornecedor com este CPF/CNPJ.")
	}
	return fmt.Errorf("suppliers: gravar: %w", err)
}

func (h *Handler) create(ctx context.Context, in Input) (dbgen.Supplier, error) {
	var out dbgen.Supplier
	params, err := in.clean()
	if err != nil {
		return out, err
	}
	err = database.InTx(ctx, h.pool, func(tx pgx.Tx) error {
		s, err := dbgen.New(tx).CreateSupplier(ctx, params)
		if err != nil {
			return writeError(err)
		}
		out = s
		return audit.Record(ctx, tx, audit.Entry{Action: "supplier.create", EntityType: "supplier", EntityID: s.ID, Changes: audit.Diff(nil, snapshot(s))})
	})
	return out, err
}

func lock(ctx context.Context, q *dbgen.Queries, id uuid.UUID) (dbgen.Supplier, error) {
	s, err := q.GetSupplierForUpdate(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return s, httpx.NotFound("Fornecedor não encontrado.")
	}
	if err != nil {
		return s, fmt.Errorf("suppliers: ler: %w", err)
	}
	return s, nil
}

func (h *Handler) update(ctx context.Context, id uuid.UUID, in Input) (dbgen.Supplier, error) {
	var out dbgen.Supplier
	p, err := in.clean()
	if err != nil {
		return out, err
	}
	err = database.InTx(ctx, h.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		before, err := lock(ctx, q, id)
		if err != nil {
			return err
		}
		out, err = q.UpdateSupplier(ctx, dbgen.UpdateSupplierParams{
			ID: id, LegalName: p.LegalName, TradeName: p.TradeName, DocumentType: p.DocumentType, Document: p.Document,
			ContactName: p.ContactName, Phone: p.Phone, Email: p.Email, Zip: p.Zip, Street: p.Street, Number: p.Number,
			Complement: p.Complement, District: p.District, City: p.City, State: p.State, Notes: p.Notes, Status: p.Status,
		})
		if err != nil {
			return writeError(err)
		}
		changes := audit.Diff(snapshot(before), snapshot(out))
		return audit.Record(ctx, tx, audit.Entry{Action: "supplier.update", EntityType: "supplier", EntityID: id, Changes: changes})
	})
	return out, err
}

func (h *Handler) delete(ctx context.Context, id uuid.UUID) error {
	return database.InTx(ctx, h.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		s, err := lock(ctx, q, id)
		if err != nil {
			return err
		}
		used, err := q.SupplierHasMovements(ctx, uuid.NullUUID{UUID: id, Valid: true})
		if err != nil {
			return fmt.Errorf("suppliers: conferir uso: %w", err)
		}
		if used {
			return httpx.Conflict("O fornecedor tem movimentações de estoque. Desative-o em vez de excluir.")
		}
		if err := q.SoftDeleteSupplier(ctx, id); err != nil {
			return fmt.Errorf("suppliers: excluir: %w", err)
		}
		return audit.Record(ctx, tx, audit.Entry{Action: "supplier.delete", EntityType: "supplier", EntityID: id, Changes: audit.Diff(snapshot(s), nil)})
	})
}
