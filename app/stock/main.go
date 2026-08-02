// Copyright 2024 CloudWeGo Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"context"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/dal/redis"
	"github.com/cloudwego/biz-demo/gomall/app/stock/biz/service"
	"github.com/cloudwego/biz-demo/gomall/app/stock/infra/mq"
	config_contract "github.com/cloudwego/biz-demo/gomall/common/config-contract"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/stock/stockservice"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/cloudwego/biz-demo/gomall/app/stock/conf"
	"github.com/cloudwego/biz-demo/gomall/common/mtl"
	"github.com/cloudwego/biz-demo/gomall/common/serversuite"
	"github.com/cloudwego/biz-demo/gomall/common/utils"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/cloudwego/kitex/server"
	"github.com/joho/godotenv"
	"github.com/kitex-contrib/obs-opentelemetry/provider"
	"gopkg.in/natefinch/lumberjack.v2"
)

var serviceName string

func initServices() (*StockServiceImpl, *mq.StockConsumer) {
	is := service.NewInventoryService(mysql.GetDB(), redis.GetClient())
	err := is.WarmUpInventory(context.Background())
	if err != nil {
		panic(err)
	}
	is.StartInventorySync(context.Background())
	confirmDeductService := service.NewConfirmDeductService(is)
	rollbackDeductService := service.NewRollbackDeductService(is)
	return &StockServiceImpl{
			getStockService:       service.NewGetStockService(is),
			deductStockService:    service.NewDeductStockService(is),
			confirmDeductService:  confirmDeductService,
			rollbackDeductService: rollbackDeductService,
		}, mq.NewStockConsumer(conf.GetConf().Kafka.Brokers,
			config_contract.GetConf().Kafka.Consumer.InventoryGroupId,
			[]string{config_contract.GetConf().Kafka.Topic.ConfirmDeduct, config_contract.GetConf().Kafka.Topic.RollbackDeduct},
			confirmDeductService,
			rollbackDeductService)
}

func main() {
	_ = godotenv.Load()
	serviceName = conf.GetConf().Kitex.Service
	mtl.InitLog(&lumberjack.Logger{
		Filename:   conf.GetConf().Kitex.LogFileName,
		MaxSize:    conf.GetConf().Kitex.LogMaxSize,
		MaxBackups: conf.GetConf().Kitex.LogMaxBackups,
		MaxAge:     conf.GetConf().Kitex.LogMaxAge,
	})
	mtl.InitTracing(serviceName)
	mtl.InitMetric(serviceName, conf.GetConf().Kitex.MetricsPort, conf.GetConf().Registry.RegistryAddress[0])
	config_contract.InitConf("../../common/config-contract/conf.yaml")
	opts := kitexInit()

	stockService, stockConsumer := initServices()

	ctx, cancel := context.WithCancel(context.Background())
	go stockConsumer.Start(ctx)

	svr := stockservice.NewServer(stockService, opts...)
	go func() {
		if err := svr.Run(); err != nil {
			klog.Errorf("stock server exit: %v", err)
		}
	}()

	// ---------- Signal handling ----------
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	klog.Infof("shutdown signal received")

	// ---------- graceful shutdown ----------
	cancel()
	stockConsumer.Close()
	svr.Stop()

	klog.Infof("stock service exit")
}

func kitexInit() (opts []server.Option) {
	address := conf.GetConf().Kitex.Address
	if strings.HasPrefix(address, ":") {
		localIp := utils.MustGetLocalIPv4()
		address = localIp + address
	}
	addr, err := net.ResolveTCPAddr("tcp", address)
	if err != nil {
		panic(err)
	}
	opts = append(opts, server.WithServiceAddr(addr))

	_ = provider.NewOpenTelemetryProvider(
		provider.WithSdkTracerProvider(mtl.TracerProvider),
		provider.WithEnableMetrics(false),
	)

	opts = append(opts, server.WithSuite(serversuite.CommonServerSuite{
		CurrentServiceName: serviceName,
		RegistryAddr:      conf.GetConf().Registry.RegistryAddress[0],
		Limit:             conf.GetConf().Limit.ConnectionLimit,
		Burst:             conf.GetConf().Limit.Burst,
		Rate:              conf.GetConf().Limit.Rate,
	}))
	return
}
