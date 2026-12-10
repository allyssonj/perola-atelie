package mailer

import (
	"context"
	"sync"
)

// Recorder guarda as mensagens em memória. Serve aos testes de quem usa o Mailer.
type Recorder struct {
	mu   sync.Mutex
	sent []Message
	// Err, se definido, faz Send falhar (sem gravar).
	Err error
}

// Send grava a mensagem.
func (r *Recorder) Send(_ context.Context, msg Message) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.Err != nil {
		return r.Err
	}
	r.sent = append(r.sent, msg)
	return nil
}

// Sent devolve uma cópia das mensagens enviadas.
func (r *Recorder) Sent() []Message {
	r.mu.Lock()
	defer r.mu.Unlock()

	return append([]Message(nil), r.sent...)
}
