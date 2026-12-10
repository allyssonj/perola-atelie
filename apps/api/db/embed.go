// Package db embute as migrações SQL no binário.
package db

import "embed"

// Migrations contém os arquivos de migrations/ (formato goose).
//
//go:embed migrations/*.sql
var Migrations embed.FS
