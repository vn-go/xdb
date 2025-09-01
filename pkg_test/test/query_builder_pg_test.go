package test

import (
	"testing"
	_ "github.com/vn-go/xdb"
)

func TestQueryBuilderPG(t *testing.T) {
	pgDsn := "postgres://postgres:postgres@localhost:5432/testdb?sslmode=disable"
	t.Log(pgDsn)
}
