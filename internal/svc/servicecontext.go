package svc

import (
	"github.com/bestsolana/go-kit/core/stores/redis"
	"github.com/bestsolana/go-kit/core/stores/sqlx"
	"x-scheduler/internal/config"
	"x-scheduler/internal/model"
)

type ServiceContext struct {
	Config             config.Config
	TaskModelW         model.TaskModel
	TaskModelR         model.TaskModel
	SchedulerLogModelW model.SchedulerLogModel
	SchedulerLogModelR model.SchedulerLogModel
	Redis              *redis.Redis
	RedisLocker        redis.Locker
}

func NewServiceContext(c config.Config) *ServiceContext {
	rd := redis.New(c.Redis.Host)
	if c.Telemetry.GoogleCloudTrace {
		sqlx.SetProjectId(c.Telemetry.ProjectId)
		rd = rd.WithProjectId(c.Telemetry.ProjectId)
	}
	mysqlW := sqlx.NewMysql(c.MySQLSourceW)
	mysqlR := sqlx.NewMysql(c.MySQLSourceR)

	return &ServiceContext{
		Config:             c,
		TaskModelW:         model.NewTaskModel(mysqlW),
		TaskModelR:         model.NewTaskModel(mysqlR),
		SchedulerLogModelW: model.NewSchedulerLogModel(mysqlW),
		SchedulerLogModelR: model.NewSchedulerLogModel(mysqlR),
		Redis:              rd,
		RedisLocker:        redis.NewLocker(rd),
	}
}
