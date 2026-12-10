package main

import (
	"io/fs"

	"github.com/allyssonj/perola-atelie/apps/api/db"
)

// migrationsFS devolve as migrações embutidas, já sem o prefixo "migrations/".
func migrationsFS() fs.FS {
	sub, err := fs.Sub(db.Migrations, "migrations")
	if err != nil {
		panic(err) // o diretório é embutido na compilação: não pode faltar
	}
	return sub
}
