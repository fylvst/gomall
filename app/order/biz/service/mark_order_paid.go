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

package service

import (
	"context"
	"fmt"
	"github.com/cloudwego/biz-demo/gomall/app/order/biz/dal/mysql"
	"github.com/cloudwego/biz-demo/gomall/app/order/biz/model"
	"github.com/cloudwego/biz-demo/gomall/app/order/conf"
	"github.com/cloudwego/biz-demo/gomall/app/order/infra/mq/producer"
	order "github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/order"
	"github.com/cloudwego/kitex/pkg/klog"
)

type MarkOrderPaidService struct {
	ctx           context.Context
	kafkaProducer *producer.OrderProducer
} // NewMarkOrderPaidService new MarkOrderPaidService
func NewMarkOrderPaidService(ctx context.Context) *MarkOrderPaidService {
	return &MarkOrderPaidService{ctx: ctx, kafkaProducer: producer.NewOrderProducer(conf.GetConf().Kafka.Brokers)}
}

// Run create note info
func (s *MarkOrderPaidService) Run(req *order.OrderPaidReq) (resp *order.OrderPaidResp, err error) {
	// Finish your business logic.
	if req.TradeNo == "" || req.CheckoutId == "" {
		err = fmt.Errorf("trade_no or checkout_id can not be empty")
		return
	}
	o, err := model.GetOrderByCheckoutId(mysql.DB, s.ctx, req.CheckoutId)
	if o.OrderState == model.OrderStateCanceled {
		err = fmt.Errorf("order has been canceled")
		return
	}
	err = model.OrderPaid(mysql.DB, s.ctx, req.CheckoutId, req.TradeNo)

	if err != nil {
		klog.Errorf("update order failed:%v", err)
		return nil, err
	}

	resp = &order.OrderPaidResp{}
	return
}
