package contact

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
)

// ErrNotFound: a mensagem não existe (ou foi excluída).
var ErrNotFound = errors.New("contact: mensagem não encontrada")

// Message é uma mensagem gravada, como o restante do sistema a enxerga.
type Message struct {
	ID          uuid.UUID
	Name        string
	Phone       string
	Email       *string
	Interest    string
	Body        string
	Source      string
	CreatedAt   time.Time
	NotifiedAt  *time.Time
	Anonymized  bool
	ConsentText string
}

// Store grava e lê mensagens.
type Store struct {
	pool *pgxpool.Pool
}

// NewStore cria o Store.
func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

type insertParams struct {
	Clean
	ConsentAt time.Time
	IPHash    []byte
}

// insert grava dentro da transação recebida (o e-mail é enfileirado na mesma).
func (*Store) insert(ctx context.Context, tx pgx.Tx, p insertParams) (dbgen.InsertContactMessageRow, error) {
	row, err := dbgen.New(tx).InsertContactMessage(ctx, dbgen.InsertContactMessageParams{
		Name:               p.Name,
		Phone:              p.Phone,
		Email:              p.Email,
		Interest:           p.Interest,
		Message:            p.Message,
		Source:             p.Source,
		ConsentAt:          p.ConsentAt,
		ConsentTextVersion: p.ConsentTextVersion,
		IpHash:             p.IPHash,
	})
	if err != nil {
		return row, fmt.Errorf("contact: gravar mensagem: %w", err)
	}
	return row, nil
}

// Get lê uma mensagem pelo ID.
func (s *Store) Get(ctx context.Context, id uuid.UUID) (Message, error) {
	row, err := dbgen.New(s.pool).GetContactMessage(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return Message{}, ErrNotFound
	}
	if err != nil {
		return Message{}, fmt.Errorf("contact: ler mensagem: %w", err)
	}
	return Message{
		ID:          row.ID,
		Name:        row.Name,
		Phone:       row.Phone,
		Email:       row.Email,
		Interest:    row.Interest,
		Body:        row.Message,
		Source:      row.Source,
		CreatedAt:   row.CreatedAt,
		NotifiedAt:  row.NotifiedAt,
		Anonymized:  row.AnonymizedAt != nil,
		ConsentText: row.ConsentTextVersion,
	}, nil
}

// MarkNotified registra que o e-mail de aviso foi enviado.
func (s *Store) MarkNotified(ctx context.Context, id uuid.UUID) error {
	if err := dbgen.New(s.pool).MarkContactMessageNotified(ctx, id); err != nil {
		return fmt.Errorf("contact: marcar aviso enviado: %w", err)
	}
	return nil
}
