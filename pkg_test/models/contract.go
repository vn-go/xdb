package models

import (
	"time"
	"github.com/vn-go/xdb"
)

type Contract struct {
	xdb.Model[Contract]
	BaseModel
	ID        int `db:"pk;auto"`
	UserID    int `db:"idx:idx_contract_user"`
	StartDate time.Time
	EndDate   time.Time
	Type      string `db:"size:50"` // probation, permanent, seasonal...
	Note      string `db:"size:255"`
}

func init() {
	xdb.ModelRegistry.Add(&Contract{})

}
