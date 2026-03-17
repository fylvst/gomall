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
	"github.com/cloudwego/biz-demo/gomall/app/order/biz/model"
	"github.com/cloudwego/biz-demo/gomall/app/order/infra/mq/producer"
	mq1 "github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/mq"
	order "github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/order"
	"github.com/cloudwego/kitex/pkg/klog"
	"gorm.io/gorm"
)

type UpdateOrderService struct {
	db       *gorm.DB
	prodcuer *producer.OrderProducer
}

func NewUpdateOrderService(db *gorm.DB, orderProducer *producer.OrderProducer) *UpdateOrderService {
	return &UpdateOrderService{db: db, prodcuer: orderProducer}
}

func (s *UpdateOrderService) MarkOrderPaid(ctx context.Context, req *order.OrderPaidReq) (resp *order.OrderPaidResp, err error) {
	if req == nil || req.TradeNo == "" || req.OrderId == 0 {
		return nil, bizInvalidArgument("trade_no and order_id are required")
	}
	o, err := model.GetOrder(s.db, ctx, req.OrderId)
	if err != nil {
		return nil, convertOrderBizError(err)
	}
	if o.OrderState == model.OrderStateCanceled {
		return nil, bizOrderStateError("order has been canceled")
	}
	err = model.OrderPaid(s.db, ctx, req.OrderId, req.TradeNo)
	if err != nil {
		klog.Errorf("update order failed:%v", err)
		return nil, err
	}
	return &order.OrderPaidResp{}, nil
}

func (s *UpdateOrderService) CancelOrder(ctx context.Context, req *order.CancelOrderReq) (resp *order.CancelOrderResp, err error) {
	if req == nil || req.OrderId == 0 {
		return nil, bizInvalidArgument("order_id is required")
	}
	_, err = model.GetOrder(s.db, ctx, req.OrderId)
	if err != nil {
		klog.Errorf("Get order err:%v", err)
		return nil, convertOrderBizError(err)
	}
	err = model.CancelOrder(s.db, ctx, req.OrderId)
	if err != nil {
		klog.Errorf("cancel order failed %v", err)
		return nil, err
	}
	return &order.CancelOrderResp{}, nil
}

func (s *UpdateOrderService) UpdateOrderAddress(ctx context.Context, req *order.UpdateOrderAddressReq) (resp *order.UpdateOrderAddressResp, err error) {
	if req == nil || req.OrderId == 0 || req.Address == nil {
		return nil, bizInvalidArgument("order_id and address are required")
	}
	if req.UserId == 0 || req.ShopId == 0 {
		return nil, bizInvalidArgument("user_id and shop_id are required")
	}

	o, err := model.CheckOrderUserAndShop(s.db, ctx, req.OrderId, req.UserId, req.ShopId)
	if err != nil {
		klog.Errorf("CheckOrderUserAndShop.err:%v", err)
		return nil, convertOrderBizError(err)
	}

	targetOrderID := o.OrderId
	if o.ParentOrderId != 0 {
		targetOrderID = o.ParentOrderId
	}

	consignee := model.Consignee{
		Street:   req.Address.Street,
		District: req.Address.District,
		City:     req.Address.City,
		Province: req.Address.Province,
		ZipCode:  req.Address.ZipCode,
	}
	if err = model.UpdateOrderAddress(s.db, ctx, targetOrderID, consignee); err != nil {
		klog.Errorf("update address failed:%v", err)
		return nil, err
	}
	return &order.UpdateOrderAddressResp{}, nil
}

func (s *UpdateOrderService) OrderTimeout(ctx context.Context, orderId int64) error {
	o, err := model.GetOrder(s.db, ctx, orderId)
	if err != nil {
		klog.Errorf("Get order err:%v", err)
		return err
	}
	if o.OrderState != model.OrderStatePlaced {
		return nil
	}
	err = model.TimeoutOrder(s.db, ctx, orderId)
	err = s.prodcuer.PublishOrderTimeoutEvent(ctx, &mq1.OrderTimeoutEvent{OrderId: orderId, ProductId: o.OrderItems[0].ProductId})
	if err != nil {
		return err
	}
	return nil
}
