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
	"github.com/cloudwego/biz-demo/gomall/app/payment/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/app/payment/biz/dal/pay"
	"github.com/cloudwego/biz-demo/gomall/app/payment/biz/service"
	"github.com/cloudwego/biz-demo/gomall/app/payment/infra/mq/consumer"
	config_contract "github.com/cloudwego/biz-demo/gomall/common/config-contract"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/cloudwego/biz-demo/gomall/app/payment/conf"
	"github.com/cloudwego/biz-demo/gomall/app/payment/middleware"
	"github.com/cloudwego/biz-demo/gomall/common/mtl"
	"github.com/cloudwego/biz-demo/gomall/common/serversuite"
	"github.com/cloudwego/biz-demo/gomall/common/utils"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/payment/paymentservice"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/cloudwego/kitex/server"
	"github.com/joho/godotenv"
	"gopkg.in/natefinch/lumberjack.v2"
)

var serviceName string
var paymentStateService *service.PaymentStateService

func initServices() *PaymentServiceImpl {
	paymentStateService = service.NewPaymentStateService(mysql.GetDB())
	return &PaymentServiceImpl{
		payService: service.NewAliPayService(mysql.GetDB(), pay.GetAliPayClient()),
	}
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

	paymentConsumer := consumer.NewPaymentConsumer(conf.GetConf().Kafka.Brokers,
		config_contract.GetConf().Kafka.Consumer.PaymentGroupId,
		[]string{
			config_contract.GetConf().Kafka.Topic.PaymentSuccess,
			config_contract.GetConf().Kafka.Topic.PaymentFailed,
		}, paymentStateService)
	ctx, cancel := context.WithCancel(context.Background())
	go paymentConsumer.Start(ctx)

	svr := paymentservice.NewServer(initServices(), opts...)
	go func() {
		if err := svr.Run(); err != nil {
			klog.Errorf("payment server exit: %v", err)
		}
	}()

	// ---------- Signal handling ----------
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	klog.Infof("shutdown signal received")

	// ---------- graceful shutdown ----------
	cancel()
	paymentConsumer.Close()
	svr.Stop()

	klog.Infof("payment service exit")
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

	opts = append(opts,
		server.WithMiddleware(middleware.ServerMiddleware),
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
