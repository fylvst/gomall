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

package rpc

import (
	"sync"
	"time"

	"github.com/cloudwego/biz-demo/gomall/app/facade/conf"
	"github.com/cloudwego/biz-demo/gomall/app/facade/infra/mtl"
	"github.com/cloudwego/biz-demo/gomall/common/clientsuite"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/cart/cartservice"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/checkout/checkoutservice"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/email/emailservice"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/order/orderservice"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/payment/paymentservice"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/product/productcatalogservice"
	"github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/user/userservice"
	"github.com/cloudwego/kitex/client"
	"github.com/cloudwego/kitex/pkg/circuitbreak"
	cp "github.com/cloudwego/kitex/pkg/connpool"
	"github.com/cloudwego/kitex/pkg/rpcinfo"
	prometheus "github.com/kitex-contrib/monitor-prometheus"
)

var (
	ProductClient  productcatalogservice.Client
	UserClient     userservice.Client
	CartClient     cartservice.Client
	CheckoutClient checkoutservice.Client
	OrderClient    orderservice.Client
	PaymentClient  paymentservice.Client
	EmailClient    emailservice.Client
	once           sync.Once
	err            error
	registryAddr   string
	commonSuite    client.Option
)

func InitClient() {
	once.Do(func() {
		registryAddr = conf.GetConf().Hertz.RegistryAddr
		if conf.GetConf().Env == "k8s" {
			registryAddr = ""
		}
		commonSuite = client.WithSuite(clientsuite.CommonGrpcClientSuite{RegistryAddr: registryAddr, CurrentServiceName: "facade"})
		initProductClient()
		initUserClient()
		initCartClient()
		initCheckoutClient()
		initOrderClient()
		initPaymentClient()
		initEmailClient()
	})
}

func serviceOptions(address string) []client.Option {
	opts := []client.Option{commonSuite}
	if conf.GetConf().Env == "k8s" {
		opts = append(opts, client.WithHostPorts(clientsuite.ResolveHostPort(address)))
	}
	return opts
}

func initProductClient() {
	opts := serviceOptions(conf.GetConf().RPC.ProductService.Address)

	cbs := circuitbreak.NewCBSuite(func(ri rpcinfo.RPCInfo) string {
		return circuitbreak.RPCInfo2Key(ri)
	})
	cbs.UpdateServiceCBConfig("user/product/GetProduct", circuitbreak.CBConfig{Enable: true, ErrRate: 0.5, MinSample: 2})

	opts = append(opts, client.WithCircuitBreaker(cbs), client.WithLongConnection(cp.IdleConfig{
		MaxIdlePerAddress: 1000, // 每个后端的最大空闲连接数，压测建议设大
		MaxIdleGlobal:     2000, // 全局最大空闲连接数
		MaxIdleTimeout:    60 * time.Second,
	}))
	opts = append(opts, client.WithTracer(prometheus.NewClientTracer("", "", prometheus.WithDisableServer(true), prometheus.WithRegistry(mtl.Registry))))

	ProductClient, err = productcatalogservice.NewClient("product", opts...)
	if err != nil {
		panic(err)
	}
}

func initUserClient() {
	UserClient, err = userservice.NewClient("user", serviceOptions(conf.GetConf().RPC.UserService.Address)...)
	if err != nil {
		panic(err)
	}
}

func initCartClient() {
	CartClient, err = cartservice.NewClient("cart", serviceOptions(conf.GetConf().RPC.CartService.Address)...)
	if err != nil {
		panic(err)
	}
}

func initCheckoutClient() {
	CheckoutClient, err = checkoutservice.NewClient("checkout", serviceOptions(conf.GetConf().RPC.CheckoutService.Address)...)
	if err != nil {
		panic(err)
	}
}

func initOrderClient() {
	OrderClient, err = orderservice.NewClient("order", serviceOptions(conf.GetConf().RPC.OrderService.Address)...)
	if err != nil {
		panic(err)
	}
}

func initPaymentClient() {
	PaymentClient, err = paymentservice.NewClient("payment", serviceOptions(conf.GetConf().RPC.PaymentService.Address)...)
	if err != nil {
		panic(err)
	}
}

func initEmailClient() {
	EmailClient, err = emailservice.NewClient("email", serviceOptions(conf.GetConf().RPC.EmailService.Address)...)
	if err != nil {
		panic(err)
	}
}
