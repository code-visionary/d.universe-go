// Package api provides the official zero-dependency Go client and OpenAPI-synced
// models for all 122 d. Universe public integration operations, built on
// github.com/code-visionary/d.universe-go/core.
package api

//go:generate go -C ../tools/gen run . --mode openapi --openapi ../../spec/dapp-api-universe.yml --out ../../api/types_gen.go
