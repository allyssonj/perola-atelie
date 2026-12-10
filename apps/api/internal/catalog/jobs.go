package catalog

import (
	"context"
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/riverqueue/river"

	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/storage"
)

// orphanAge protege um envio em andamento: o arquivo é gravado antes do registro.
const orphanAge = 24 * time.Hour

// RevalidateArgs avisa a landing de que a lista pública mudou.
type RevalidateArgs struct{}

// Kind identifica a tarefa na fila.
func (RevalidateArgs) Kind() string { return "catalog.revalidate" }

// InsertOpts limita as tentativas: depois disso o cache de uma hora resolve.
func (RevalidateArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: 8} }

// RevalidateWorker descarta o cache e chama o `/api/revalidate` do site.
type RevalidateWorker struct {
	river.WorkerDefaults[RevalidateArgs]
	Cache *Cache
	// URL vazia: não há site para avisar.
	URL, Token string
}

// Work executa o aviso.
func (w *RevalidateWorker) Work(ctx context.Context, _ *river.Job[RevalidateArgs]) error {
	if err := w.Cache.Bump(ctx); err != nil {
		return err
	}
	if w.URL == "" {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, w.URL, nil)
	if err != nil {
		return fmt.Errorf("catalog: montar aviso: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+w.Token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("catalog: avisar o site: %w", err)
	}
	_ = resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("catalog: o site respondeu %d ao aviso", resp.StatusCode)
	}
	return nil
}

// DeleteObjectArgs apaga um arquivo cujo registro foi excluído.
type DeleteObjectArgs struct {
	Key string `json:"key"`
}

// Kind identifica a tarefa na fila.
func (DeleteObjectArgs) Kind() string { return "catalog.delete_object" }

// DeleteObjectWorker apaga o arquivo.
type DeleteObjectWorker struct {
	river.WorkerDefaults[DeleteObjectArgs]
	Storage storage.Storage
}

// Work apaga o arquivo.
func (w *DeleteObjectWorker) Work(ctx context.Context, job *river.Job[DeleteObjectArgs]) error {
	return w.Storage.Delete(ctx, job.Args.Key)
}

// SweepArgs procura arquivos sem registro no banco.
type SweepArgs struct{}

// Kind identifica a tarefa na fila.
func (SweepArgs) Kind() string { return "catalog.sweep_objects" }

// SweepWorker apaga arquivos órfãos com mais de um dia.
type SweepWorker struct {
	river.WorkerDefaults[SweepArgs]
	Storage storage.Storage
	DB      dbgen.DBTX
}

// Work faz a varredura.
func (w *SweepWorker) Work(ctx context.Context, _ *river.Job[SweepArgs]) error {
	objects, err := w.Storage.List(ctx, objectPrefix)
	if err != nil {
		return err
	}
	var old []string
	for _, o := range objects {
		if time.Since(o.Modified) > orphanAge {
			old = append(old, o.Key)
		}
	}
	for batch := range slices.Chunk(old, 500) {
		known, err := dbgen.New(w.DB).ListKnownStorageKeys(ctx, batch)
		if err != nil {
			return fmt.Errorf("catalog: conferir arquivos: %w", err)
		}
		for _, key := range batch {
			if slices.Contains(known, key) {
				continue
			}
			if err := w.Storage.Delete(ctx, key); err != nil {
				return err
			}
		}
	}
	return nil
}

// PeriodicJobs são as tarefas agendadas do catálogo.
func PeriodicJobs() []*river.PeriodicJob {
	return []*river.PeriodicJob{
		river.NewPeriodicJob(river.PeriodicInterval(24*time.Hour),
			func() (river.JobArgs, *river.InsertOpts) { return SweepArgs{}, nil },
			&river.PeriodicJobOpts{RunOnStart: true}),
	}
}
