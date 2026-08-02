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
	"github.com/cloudwego/biz-demo/gomall/app/checkout/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/app/checkout/biz/dal/redis"
	"github.com/cloudwego/biz-demo/gomall/app/checkout/biz/service"
	"github.com/cloudwego/biz-demo/gomall/app/checkout/infra/mq/consumer"
	"github.com/cloudwego/biz-demo/gomall/app/checkout/infra/mq/producer"
	config_contract "github.com/cloudwego/biz-demo/gomall/common/config-contract"
	"github.com/cloudwego/biz-demo/gomall/common/idgen"
	"net"
	_ "net/http/pprof"
	"strings"

	"github.com/cloudwego/biz-demo/gomall/app/checkout/conf"
	"github.com/cloudwego/biz-demo/gomall/app/checkout/infra/mq"
	"github.com/cloudwego/biz-demo/gomall/app/checkout/infra/rpc"
	"github.com/cloudwego/biz-demo/gomall/common/mtl"
	"github.com/cloudwego/biz-demo/gomall/common/serversuite"
	"github.com/cloudwego/biz-demo/gomall/common/utils"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/checkout/checkoutservice"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/cloudwego/kitex/server"
	"github.com/joho/godotenv"
	"gopkg.in/natefinch/lumberjack.v2"
)

var serviceName string

func initServices() (*CheckoutServiceImpl, *consumer.CheckoutConsumer) {
	p := producer.NewCheckoutProducer(mq.Brokers)
	db := mysql.GetDB()
	redisClient := redis.GetRedisClient()
	idGen, err := idgen.NewSnowflake(2)
	if err != nil {
		panic(err)
	}
	orderOutboxService := service.NewOrderOutboxService(db)
	return &CheckoutServiceImpl{
			checkoutService:     service.NewCheckoutService(redisClient, p, idGen, db),
			notificationService: service.NewHandlePaymentNotificationService(p),
		}, consumer.NewCheckoutConsumer(conf.GetConf().Kafka.Brokers,
			config_contract.GetConf().Kafka.Consumer.CheckoutGroupId,
			[]string{config_contract.GetConf().Kafka.Topic.OrderCreated}, orderOutboxService)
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
	rpc.InitClient()
	mq.Init()
	opts := kitexInit()

	checkoutService, checkoutConsumer := initServices()
	svr := checkoutservice.NewServer(checkoutService, opts...)

	go checkoutConsumer.Start(context.Background())
	defer checkoutConsumer.Close()

	err := svr.Run()
	if err != nil {
		klog.Error(err.Error())
	}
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
	opts = append(opts, server.WithSuite(serversuite.CommonServerSuite{
		CurrentServiceName: serviceName,
		RegistryAddr:      conf.GetConf().Registry.RegistryAddress[0],
		Limit:             conf.GetConf().Limit.ConnectionLimit,
		Burst:             conf.GetConf().Limit.Burst,
		Rate:              conf.GetConf().Limit.Rate,
	}))

	return
}
