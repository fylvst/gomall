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
	"github.com/cloudwego/biz-demo/gomall/app/order/biz/service"
	order "github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/order"
)

// OrderServiceImpl implements the last service interface defined in the IDL.
type OrderServiceImpl struct {
	placeOrderService  *service.PlaceOrderService
	updateOrderService *service.UpdateOrderService
	getOrderService    *service.GetOrderService
}

// PlaceOrder implements the OrderServiceImpl interface.
func (s *OrderServiceImpl) PlaceOrder(ctx context.Context, req *order.PlaceOrderReq) (resp *order.PlaceOrderResp, err error) {
	resp, err = s.placeOrderService.PlaceOrder(ctx, req)
	return resp, err
}

// ListOrder implements the OrderServiceImpl interface.
func (s *OrderServiceImpl) ListOrder(ctx context.Context, req *order.ListOrderReq) (resp *order.ListOrderResp, err error) {
	resp, err = s.getOrderService.ListOrder(ctx, req)
	return resp, err
}

func (s *OrderServiceImpl) ListOrderByUserAndShop(ctx context.Context, req *order.ListOrderByUserAndShopReq) (resp *order.ListOrderResp, err error) {
	resp, err = s.getOrderService.ListOrderByUserAndShop(ctx, req)
	return resp, err
}

// MarkOrderPaid implements the OrderServiceImpl interface.
func (s *OrderServiceImpl) MarkOrderPaid(ctx context.Context, req *order.OrderPaidReq) (resp *order.OrderPaidResp, err error) {
	resp, err = s.updateOrderService.MarkOrderPaid(ctx, req)
	return resp, err
}

func (s *OrderServiceImpl) GetOrderById(ctx context.Context, req *order.GetOrderReq) (resp *order.GetOrderResp, err error) {
	resp, err = s.getOrderService.GetByOrderId(ctx, req)
	return resp, err
}

func (s *OrderServiceImpl) GetOrderByIdWithCheck(ctx context.Context, req *order.GetOrderByIdWithCheckReq) (resp *order.GetOrderResp, err error) {
	resp, err = s.getOrderService.GetByOrderIdWithCheck(ctx, req)
	return resp, err
}

func (s *OrderServiceImpl) UpdateOrderAddress(ctx context.Context, req *order.UpdateOrderAddressReq) (resp *order.UpdateOrderAddressResp, err error) {
	resp, err = s.updateOrderService.UpdateOrderAddress(ctx, req)
	return resp, err
}
