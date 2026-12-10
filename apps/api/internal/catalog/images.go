package catalog

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	dbgen "github.com/allyssonj/perola-atelie/apps/api/db/gen"
	"github.com/allyssonj/perola-atelie/apps/api/internal/audit"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/database"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/httpx"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/images"
	"github.com/allyssonj/perola-atelie/apps/api/internal/platform/validate"
)

const maxImages = 10

// objectPrefix é a pasta das fotos no armazenamento.
const objectPrefix = "produtos/"

// ImageEdit é a nova posição (a da lista) e o texto alternativo de uma foto.
type ImageEdit struct {
	ID  uuid.UUID
	Alt string
}

func cleanAlt(field, alt string) (string, error) {
	alt = validate.CleanLine(alt)
	if n := utf8.RuneCountInString(alt); n < 3 || n > 200 {
		return "", httpx.Invalid(field, validate.CodeRequired, "Descreva a foto em 3 a 200 caracteres (texto alternativo).")
	}
	return alt, nil
}

func altList(rows []dbgen.ProductImage) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Alt)
	}
	return out
}

// imageChange audita a mudança nas fotos, pela lista de textos na ordem.
func imageChange(ctx context.Context, tx pgx.Tx, action string, productID uuid.UUID, before []dbgen.ProductImage) error {
	after, err := dbgen.New(tx).ListImages(ctx, productID)
	if err != nil {
		return fmt.Errorf("catalog: listar fotos: %w", err)
	}
	return audit.Record(ctx, tx, audit.Entry{
		Action: action, EntityType: "product", EntityID: productID,
		Changes: audit.Changes{"images": {From: altList(before), To: altList(after)}},
	})
}

// AddImage trata a foto, guarda o arquivo e a registra no fim da lista.
func (s *Service) AddImage(ctx context.Context, productID uuid.UUID, alt string, file io.Reader) error {
	alt, err := cleanAlt("alt", alt)
	if err != nil {
		return err
	}
	if _, err := dbgen.New(s.pool).GetProduct(ctx, productID); errors.Is(err, pgx.ErrNoRows) {
		return httpx.NotFound("Produto não encontrado.")
	} else if err != nil {
		return fmt.Errorf("catalog: ler produto: %w", err)
	}

	img, err := images.Process(ctx, file)
	switch {
	case errors.Is(err, images.ErrTooLarge):
		return httpx.Invalid("file", validate.CodeTooLong, "A foto passa de 10 MB ou de 40 megapixels.")
	case errors.Is(err, images.ErrUnsupported):
		return httpx.Invalid("file", validate.CodeInvalid, "Envie uma foto JPEG, PNG ou WebP.")
	case err != nil:
		return err
	}

	name, err := uuid.NewV7()
	if err != nil {
		return fmt.Errorf("catalog: gerar nome do arquivo: %w", err)
	}
	key := objectPrefix + productID.String() + "/" + name.String() + img.Ext
	if err := s.storage.Put(ctx, key, img.ContentType, img.Data); err != nil {
		return err
	}

	err = database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		if _, err := lockProduct(ctx, q, productID); err != nil {
			return err
		}
		rows, err := q.ListImages(ctx, productID)
		if err != nil {
			return fmt.Errorf("catalog: listar fotos: %w", err)
		}
		if len(rows) >= maxImages {
			return httpx.Conflict(fmt.Sprintf("O produto já tem %d fotos. Exclua uma antes de enviar outra.", maxImages))
		}
		var position int32
		if len(rows) > 0 {
			position = rows[len(rows)-1].Position + 1
		}
		if err := q.CreateImage(ctx, dbgen.CreateImageParams{
			ProductID: productID, StorageKey: key, Alt: alt, Position: position,
			Width: int32(img.Width), Height: int32(img.Height), //nolint:gosec // até 1600
		}); err != nil {
			return fmt.Errorf("catalog: gravar foto: %w", err)
		}
		if err := imageChange(ctx, tx, "product.image_add", productID, rows); err != nil {
			return err
		}
		return s.Changed(ctx, tx)
	})
	if err != nil {
		// Sem registro, o arquivo sobra; a varredura também o pegaria.
		if delErr := s.storage.Delete(context.WithoutCancel(ctx), key); delErr != nil {
			s.logger.WarnContext(ctx, "arquivo órfão", "key", key, "error", delErr)
		}
		return err
	}
	s.Refresh(ctx)
	return nil
}

// ArrangeImages grava a ordem e os textos. A lista precisa ter todas as fotos.
func (s *Service) ArrangeImages(ctx context.Context, productID uuid.UUID, edits []ImageEdit) error {
	for i := range edits {
		alt, err := cleanAlt("images."+strconv.Itoa(i)+".alt", edits[i].Alt)
		if err != nil {
			return err
		}
		edits[i].Alt = alt
	}
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		if _, err := lockProduct(ctx, q, productID); err != nil {
			return err
		}
		rows, err := q.ListImages(ctx, productID)
		if err != nil {
			return fmt.Errorf("catalog: listar fotos: %w", err)
		}
		sent := make([]uuid.UUID, 0, len(edits))
		for _, e := range edits {
			sent = append(sent, e.ID)
		}
		have := make([]uuid.UUID, 0, len(rows))
		for _, r := range rows {
			have = append(have, r.ID)
		}
		if len(sent) != len(have) || !slices.Equal(sortIDs(sent), sortIDs(have)) {
			return httpx.Conflict("As fotos mudaram. Recarregue a página e tente de novo.")
		}
		for i, e := range edits {
			if err := q.UpdateImage(ctx, dbgen.UpdateImageParams{ID: e.ID, Alt: e.Alt, Position: int32(i)}); err != nil {
				return fmt.Errorf("catalog: ordenar fotos: %w", err)
			}
		}
		if err := imageChange(ctx, tx, "product.images_update", productID, rows); err != nil {
			return err
		}
		return s.Changed(ctx, tx)
	})
	if err == nil {
		s.Refresh(ctx)
	}
	return err
}

// DeleteImage remove o registro; o arquivo é apagado em segundo plano.
func (s *Service) DeleteImage(ctx context.Context, productID, imageID uuid.UUID) error {
	err := database.InTx(ctx, s.pool, func(tx pgx.Tx) error {
		q := dbgen.New(tx)
		if _, err := lockProduct(ctx, q, productID); err != nil {
			return err
		}
		rows, err := q.ListImages(ctx, productID)
		if err != nil {
			return fmt.Errorf("catalog: listar fotos: %w", err)
		}
		i := slices.IndexFunc(rows, func(r dbgen.ProductImage) bool { return r.ID == imageID })
		if i < 0 {
			return httpx.NotFound("Foto não encontrada.")
		}
		if err := q.DeleteImage(ctx, imageID); err != nil {
			return fmt.Errorf("catalog: excluir foto: %w", err)
		}
		if _, err := s.jobs.InsertTx(ctx, tx, DeleteObjectArgs{Key: rows[i].StorageKey}, nil); err != nil {
			return fmt.Errorf("catalog: enfileirar exclusão do arquivo: %w", err)
		}
		if err := imageChange(ctx, tx, "product.image_delete", productID, rows); err != nil {
			return err
		}
		return s.Changed(ctx, tx)
	})
	if err == nil {
		s.Refresh(ctx)
	}
	return err
}
