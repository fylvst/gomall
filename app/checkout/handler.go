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

	"github.com/cloudwego/biz-demo/gomall/app/checkout/biz/service"
	checkout "github.com/cloudwego/biz-demo/gomall/rpc_gen/kitex_gen/checkout"
)

// CheckoutServiceImpl implements the last service interface defined in the IDL.
type CheckoutServiceImpl struct {
	checkoutService     *service.CheckoutService
	notificationService *service.HandlePaymentNotificationService
}

// PlaceOrder keeps backward compatibility for legacy calls.
func (s *CheckoutServiceImpl) PlaceOrder(ctx context.Context, req *checkout.CheckoutReq) (resp *checkout.CheckoutResp, err error) {
	return s.checkoutService.Checkout(ctx, req)
}

func (s *CheckoutServiceImpl) Checkout(ctx context.Context, req *checkout.CheckoutReq) (resp *checkout.CheckoutResp, err error) {
	return s.checkoutService.Checkout(ctx, req)
}

func (s *CheckoutServiceImpl) FlashSale(ctx context.Context, req *checkout.FlashSaleReq) (resp *checkout.FlashSaleResp, err error) {
	return s.checkoutService.FlashSale(ctx, req)
}

func (s *CheckoutServiceImpl) HandlePaymentNotification(ctx context.Context, req *checkout.PaymentNotificationRequest) (resp *checkout.PaymentNotificationResp, err error) {
	return s.notificationService.Run(ctx, req)
}
