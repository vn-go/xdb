package models

import "github.com/vn-go/xdb"

type Department struct {
	xdb.Model[Department]

	ID       int    `db:"pk;auto"`
	Name     string `db:"size:100;uk:uq_dept_name"`
	Code     string `db:"size:50;uk:uq_dept_code"`
	ParentID *int
	BaseModel
}

func init() {
	(&Department{}).AddForeignKey("ParentID", &Department{}, "ID", &xdb.CascadeOption{
		OnDelete: false,
		OnUpdate: false,
	})

}
