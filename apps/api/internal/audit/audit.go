// Package audit registra quem fez o quê, quando e de onde, e serve a consulta
// desses registros ao super admin.
//
// O que NUNCA entra em `changes`: senha, token, código, segredo de 2FA e texto
// de mensagens ou anotações. Cada chamador monta o mapa campo a campo.
package audit

import (
	"context"
	"encoding/json"
	"fmt"
	"net/netip"
	"reflect"
	"strings"

	"github.com/google/uuid"

	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
)

// Entry é um registro a gravar.
type Entry struct {
	// Actor vazio usa quem está no contexto (WithActor).
	Actor      uuid.UUID
	Action     string
	EntityType string
	EntityID   uuid.UUID
	Changes    Changes
}

// Change é o antes e o depois de um campo.
type Change struct {
	From any `json:"from"`
	To   any `json:"to"`
}

// Changes mapeia o campo à mudança.
type Changes map[string]Change

// Diff compara dois retratos e devolve só o que mudou. Criação: before nil;
// exclusão: after nil.
func Diff(before, after map[string]any) Changes {
	out := Changes{}
	for k, v := range after {
		if old, ok := before[k]; !ok || !reflect.DeepEqual(old, v) {
			out[k] = Change{From: before[k], To: v}
		}
	}
	for k, v := range before {
		if _, ok := after[k]; !ok {
			out[k] = Change{From: v}
		}
	}
	return out
}

type actorKey struct{}

// WithActor guarda no contexto quem está agindo (o middleware de sessão chama).
func WithActor(ctx context.Context, id uuid.UUID) context.Context {
	return context.WithValue(ctx, actorKey{}, id)
}

// Record grava o registro. Passe a transação da própria escrita: sem registro,
// não há mudança. IP, navegador e request_id vêm do contexto da requisição
// (nos comandos de terminal ficam vazios).
func Record(ctx context.Context, db dbgen.DBTX, e Entry) error {
	if e.Actor == uuid.Nil {
		e.Actor, _ = ctx.Value(actorKey{}).(uuid.UUID)
	}
	params := dbgen.InsertAuditLogParams{
		ActorUserID: nullUUID(e.Actor),
		Action:      e.Action,
		EntityType:  e.EntityType,
		EntityID:    nullUUID(e.EntityID),
		UserAgent:   optional(strings.ToValidUTF8(httpx.UserAgent(ctx), "")),
		RequestID:   optional(httpx.RequestID(ctx)),
	}
	if addr, err := netip.ParseAddr(httpx.ClientIP(ctx)); err == nil {
		addr = addr.Unmap()
		params.Ip = &addr
	}
	if len(e.Changes) > 0 {
		raw, err := json.Marshal(e.Changes)
		if err != nil {
			return fmt.Errorf("audit: serializar mudanças: %w", err)
		}
		params.Changes = raw
	}
	if err := dbgen.New(db).InsertAuditLog(ctx, params); err != nil {
		return fmt.Errorf("audit: gravar %s: %w", e.Action, err)
	}
	return nil
}

func nullUUID(id uuid.UUID) uuid.NullUUID { return uuid.NullUUID{UUID: id, Valid: id != uuid.Nil} }

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
