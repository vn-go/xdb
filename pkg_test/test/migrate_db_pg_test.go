package test

// import (
// 	"github.com/vn-go/xdb"
// 	"github.com/vn-go/xdb/tenantDB"
// 	"testing"

// 	_ "github.com/vn-go/xdb/pkg_test/models"

// 	"github.com/stretchr/testify/assert"
// )

// func TestPGGenerateSQLCreateTable(t *testing.T) {
// 	pgDsn := "postgres://postgres:123456@localhost:5432/a001?sslmode=disable"
// 	// create new migrate instance
// 	db, err := tenantDB.Open("postgres", pgDsn)

// 	assert.NoError(t, err)

// 	migrator, err := xdb.NewMigrator(db)
// 	assert.NoError(t, err)
// 	err = migrator.DoMigrates()
// 	assert.NoError(t, err)

// 	// fmt.Println(sql)

// }
