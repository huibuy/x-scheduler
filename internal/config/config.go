package config

import (
	"go-kit/core/stores/redis"
	"go-kit/rest"
)

type Config struct {
	rest.RestConf
	MySQLSourceW string
	MySQLSourceR string
	Redis        *redis.RedisConf
	Telemetry    Telemetry
}

type Telemetry struct {
	ProjectId        string
	GoogleCloudTrace bool
}
