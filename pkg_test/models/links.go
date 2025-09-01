package models

import "github.com/vn-go/xdb"

func init() {
	xdb.ModelRegistry.Add(
		&Contract{},
		&User{},

		&Department{},
		&Position{},
		&Contract{},
		&User{},
	)
}
