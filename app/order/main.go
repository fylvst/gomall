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
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/order/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/app/order/biz/dal/redis"
	"github.com/cloudwego/biz-demo/gomall/app/order/biz/service"
	"github.com/cloudwego/biz-demo/gomall/app/order/conf"
	"github.com/cloudwego/biz-demo/gomall/app/order/infra/mq/consumer"
	"github.com/cloudwego/biz-demo/gomall/app/order/infra/mq/producer"
	config_contract "github.com/cloudwego/biz-demo/gomall/common/config-contract"
	"github.com/cloudwego/biz-demo/gomall/common/idgen"
	"github.com/cloudwego/biz-demo/gomall/common/mtl"
	"github.com/cloudwego/biz-demo/gomall/common/serversuite"
	"github.com/cloudwego/biz-demo/gomall/common/utils"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/order/orderservice"
	"github.com/cloudwego/kitex/pkg/klog"
	"github.com/cloudwego/kitex/server"
	"github.com/joho/godotenv"
	redis1 "github.com/redis/go-redis/v9"
	"gopkg.in/natefinch/lumberjack.v2"
	"gorm.io/gorm"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

var serviceName string

func normalizeRocketMQNameServer(raw string) string {
	addr := strings.TrimSpace(raw)
	if addr == "" {
		return "127.0.0.1:9876"
	}
	addr = strings.ReplaceAll(addr, "localhost:", "127.0.0.1:")
	if addr == "localhost" {
		return "127.0.0.1"
	}

	// Resolve hostname to IP using Go's standard resolver.
	// This correctly follows CNAME chains (e.g. K8s ExternalName services:
	// rocketmq-namesrv -> host.minikube.internal -> host IP),
	// which the RocketMQ Go client's internal resolver may not handle.
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		klog.Warnf("rocketmq: invalid nameserver address %q: %v", addr, err)
		return addr
	}
	// Already an IP, return as-is
	if net.ParseIP(host) != nil {
		return addr
	}
	ips, err := net.LookupHost(host)
	if err != nil {
		klog.Warnf("rocketmq: failed to resolve %q, using raw address: %v", host, err)
		return addr
	}
	resolved := net.JoinHostPort(ips[0], port)
	klog.Infof("rocketmq: resolved %s -> %s", addr, resolved)
	return resolved
}

func initServices(db *gorm.DB, redisCli *redis1.Client, idGen service.IDGenerator) (*OrderServiceImpl, *consumer.OrderConsumer) {
	orderProducer := producer.NewOrderProducer(conf.GetConf().Kafka.Brokers)
	nameServer := normalizeRocketMQNameServer(conf.GetConf().RocketMQ.NameServer)
	delayproducer, err := producer.NewDelayProducer(nameServer)
	if err != nil {
		panic(fmt.Errorf("init delay producer failed with name_server=%q: %w", nameServer, err))
	}
	updateService := service.NewUpdateOrderService(db, orderProducer)
	createService := service.NewPlaceOrderService(db, idGen, orderProducer, delayproducer, redisCli)
	return &OrderServiceImpl{
			placeOrderService:  createService,
			updateOrderService: updateService,
			getOrderService:    service.NewGetOrderService(db),
		}, consumer.NewOrderConsumer(conf.GetConf().Kafka.Brokers,
			config_contract.GetConf().Kafka.Consumer.OrderGroupId,
			[]string{
				config_contract.GetConf().Kafka.Topic.OrderCreate,
				config_contract.GetConf().Kafka.Topic.OrderOutboxCDC,
				config_contract.GetConf().Kafka.Topic.OrderPaid,
				config_contract.GetConf().Kafka.Topic.OrderCancel}, updateService, createService)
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
	idGen, err := idgen.NewSnowflake(int64(1))
	if err != nil {
		panic(err)
	}
	opts := kitexInit()

	fmt.Printf("group id:%s\n", config_contract.GetConf().Kafka.Consumer.OrderGroupId)

	orderService, orderConsumer := initServices(mysql.GetDB(), redis.GetRedisClient(), idGen)
	svr := orderservice.NewServer(orderService, opts...)
	go func() {
		if err := svr.Run(); err != nil {
			klog.Errorf("order server exit: %v", err)
		}
	}()

	ctx, cancel := context.WithCancel(context.Background())
	go orderConsumer.Start(ctx)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	klog.Infof("shutdown signal received")

	cancel()
	orderConsumer.Close()
	svr.Stop()

	klog.Infof("order service exit")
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
		RegistryAddr:       conf.GetConf().Registry.RegistryAddress[0],
		Limit:              conf.GetConf().Limit.ConnectionLimit,
		Burst:              conf.GetConf().Limit.Burst,
		Rate:               conf.GetConf().Limit.Rate,
	}))
	return
}
