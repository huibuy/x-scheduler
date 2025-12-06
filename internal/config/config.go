package config

import (
	"github.com/bestsolana/go-kit/core/stores/redis"
	"github.com/bestsolana/go-kit/rest"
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
