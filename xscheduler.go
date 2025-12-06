package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"x-scheduler/internal/config"
	"x-scheduler/internal/handler"
	"x-scheduler/internal/scheduler"
	"x-scheduler/internal/svc"

	"github.com/bestsolana/go-kit/core/conf"
	"github.com/bestsolana/go-kit/rest"
)

var configFile = flag.String("f", "etc/xscheduler.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)
	remoteConf, err := conf.NewRemoteConfig("cloud-run", "x-scheduler")
	if err != nil {
		log.Fatalf("LoadConfig FromConfig service failed, err(%s)", err.Error())
	}
	remoteConf.Load(&c)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	ctx := svc.NewServiceContext(c)
	handler.RegisterHandlers(server, ctx)

	s := scheduler.NewScheduler(context.Background(), ctx)
	go s.Run()

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
