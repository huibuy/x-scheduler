package model

import "github.com/bestsolana/go-kit/core/stores/sqlx"

var _ SchedulerLogModel = (*customSchedulerLogModel)(nil)

type (
	// SchedulerLogModel is an interface to be customized, add more methods here,
	// and implement the added methods in customSchedulerLogModel.
	SchedulerLogModel interface {
		schedulerLogModel
	}

	customSchedulerLogModel struct {
		*defaultSchedulerLogModel
	}
)

// NewSchedulerLogModel returns a model for the database table.
func NewSchedulerLogModel(conn sqlx.SqlConn) SchedulerLogModel {
	return &customSchedulerLogModel{
		defaultSchedulerLogModel: newSchedulerLogModel(conn),
	}
}
