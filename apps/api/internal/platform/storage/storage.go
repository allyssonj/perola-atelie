// Package storage guarda os arquivos enviados pelo painel: em disco no
// desenvolvimento e nos testes, no Cloudflare R2 (API S3) em produção.
package storage

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

// cacheControl: a chave tem UUID e nunca é sobrescrita, então o cache é longo.
const cacheControl = "public, max-age=31536000, immutable"

// Object é um arquivo guardado.
type Object struct {
	Key      string
	Modified time.Time
}

// Storage é onde os arquivos ficam. As chaves usam "/" e são geradas pela API.
type Storage interface {
	Put(ctx context.Context, key, contentType string, data []byte) error
	// Delete de um arquivo que não existe não é erro.
	Delete(ctx context.Context, key string) error
	List(ctx context.Context, prefix string) ([]Object, error)
	// URL é o endereço público de leitura.
	URL(key string) string
}

func publicURL(base, key string) string { return strings.TrimRight(base, "/") + "/" + key }

// Disk guarda os arquivos em um diretório local.
type Disk struct {
	root *os.Root
	base string
}

// NewDisk abre (criando) o diretório. base é o endereço público dos arquivos.
func NewDisk(dir, base string) (*Disk, error) {
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("storage: criar %s: %w", dir, err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("storage: abrir %s: %w", dir, err)
	}
	return &Disk{root: root, base: base}, nil
}

// Put grava o arquivo.
func (d *Disk) Put(_ context.Context, key, _ string, data []byte) error {
	if err := d.root.MkdirAll(path.Dir(key), 0o750); err != nil {
		return fmt.Errorf("storage: criar pasta de %s: %w", key, err)
	}
	if err := d.root.WriteFile(key, data, 0o640); err != nil {
		return fmt.Errorf("storage: gravar %s: %w", key, err)
	}
	return nil
}

// Delete apaga o arquivo.
func (d *Disk) Delete(_ context.Context, key string) error {
	if err := d.root.Remove(key); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("storage: apagar %s: %w", key, err)
	}
	return nil
}

// List devolve os arquivos sob o prefixo (uma pasta).
func (d *Disk) List(_ context.Context, prefix string) ([]Object, error) {
	var out []Object
	err := fs.WalkDir(d.root.FS(), strings.TrimRight(prefix, "/"), func(key string, e fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil || e.IsDir() {
			return err
		}
		info, err := e.Info()
		if err != nil {
			return err
		}
		out = append(out, Object{Key: key, Modified: info.ModTime()})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("storage: listar %s: %w", prefix, err)
	}
	return out, nil
}

// Path é o caminho do arquivo no disco (varredura nos testes e diagnóstico).
func (d *Disk) Path(key string) string { return filepath.Join(d.root.Name(), filepath.FromSlash(key)) }

// URL devolve o endereço público.
func (d *Disk) URL(key string) string { return publicURL(d.base, key) }

// Handler serve os arquivos para o desenvolvimento (sem listar pastas).
func (d *Disk) Handler(prefix string) http.Handler {
	files := http.StripPrefix(prefix, http.FileServerFS(d.root.FS()))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		info, err := d.root.Stat(strings.TrimPrefix(r.URL.Path, prefix))
		if err != nil || info.IsDir() {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", cacheControl)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		files.ServeHTTP(w, r)
	})
}

// R2Options são as credenciais do bucket.
type R2Options struct {
	AccountID, Bucket, AccessKeyID, SecretAccessKey string
	// PublicURL é o domínio próprio ligado ao bucket.
	PublicURL string
	// Endpoint substitui o endereço da conta (testes).
	Endpoint string
}

// R2 grava no Cloudflare R2 pela API S3.
type R2 struct {
	client       *s3.Client
	bucket, base string
}

// NewR2 cria o cliente.
func NewR2(o R2Options) *R2 {
	endpoint := o.Endpoint
	if endpoint == "" {
		endpoint = "https://" + o.AccountID + ".r2.cloudflarestorage.com"
	}
	return &R2{
		bucket: o.Bucket,
		base:   o.PublicURL,
		client: s3.New(s3.Options{
			Region:       "auto",
			BaseEndpoint: aws.String(endpoint),
			UsePathStyle: true,
			Credentials:  credentials.NewStaticCredentialsProvider(o.AccessKeyID, o.SecretAccessKey, ""),
			// O R2 não aceita os checksums que o SDK passou a mandar por padrão.
			RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
			ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
		}),
	}
}

// Put grava o objeto.
func (r *R2) Put(ctx context.Context, key, contentType string, data []byte) error {
	_, err := r.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: &r.bucket, Key: &key, Body: bytes.NewReader(data),
		ContentType: &contentType, CacheControl: aws.String(cacheControl),
	})
	if err != nil {
		return fmt.Errorf("storage: gravar %s: %w", key, err)
	}
	return nil
}

// Delete apaga o objeto.
func (r *R2) Delete(ctx context.Context, key string) error {
	if _, err := r.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &r.bucket, Key: &key}); err != nil {
		return fmt.Errorf("storage: apagar %s: %w", key, err)
	}
	return nil
}

// List devolve os objetos sob o prefixo.
func (r *R2) List(ctx context.Context, prefix string) ([]Object, error) {
	var out []Object
	pages := s3.NewListObjectsV2Paginator(r.client, &s3.ListObjectsV2Input{Bucket: &r.bucket, Prefix: &prefix})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("storage: listar %s: %w", prefix, err)
		}
		for _, o := range page.Contents {
			out = append(out, Object{Key: aws.ToString(o.Key), Modified: aws.ToTime(o.LastModified)})
		}
	}
	return out, nil
}

// URL devolve o endereço público.
func (r *R2) URL(key string) string { return publicURL(r.base, key) }
