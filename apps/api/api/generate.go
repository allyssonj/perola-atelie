// Package api reúne o contrato OpenAPI e dispara a geração de código.
package api

//go:generate go tool oapi-codegen -config oapi-codegen.yaml openapi.yaml
