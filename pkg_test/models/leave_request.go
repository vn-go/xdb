package models

import (
	"time"
	"github.com/vn-go/xdb"
)

type LeaveRequest struct {
	xdb.Model[LeaveRequest]
	BaseModel
	ID         int `db:"pk;auto"`
	EmployeeId int `db:"idx"`
	StartDate  time.Time
	EndDate    time.Time
	Reason     string `db:"size:255"`
	Status     string `db:"size:20"` // pending, approved, rejected
}

func init() {
	xdb.ModelRegistry.Add(&LeaveRequest{})
	(&LeaveRequest{}).AddForeignKey("EmployeeId", &Employee{}, "ID", nil)

}
